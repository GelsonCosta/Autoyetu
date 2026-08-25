package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	goredis "github.com/redis/go-redis/v9"
)

// CredentialConfig holds Redis connection configuration.
type CredentialConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
	URL      string `json:"url"`
	TLS      bool   `json:"tls"`
}

func getRedisClient(params orchestrator.ExecutorParams) (*goredis.Client, error) {
	var cfg CredentialConfig

	if host, _ := params.Data["host"].(string); host != "" {
		cfg.Host = host
		cfg.Port = maputil.GetInt(params.Data, "port", 6379)
		cfg.Password = maputil.GetString(params.Data, "password", "")
		cfg.DB = maputil.GetInt(params.Data, "db", 0)
		cfg.URL = maputil.GetString(params.Data, "url", "")
	} else {
		credID := maputil.GetString(params.Data, "credentialId", "")
		if credID == "" {
			return nil, fmt.Errorf("nenhuma credencial do Redis selecionada (credentialId obrigatório)")
		}

		if params.DB == nil {
			return nil, fmt.Errorf("banco de dados do sistema indisponível para carregar credencial")
		}

		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err != nil {
			return nil, fmt.Errorf("credencial do Redis não encontrada: %w", err)
		}

		decryptedValue, err := encryption.Decrypt(cred.Value)
		if err != nil {
			return nil, fmt.Errorf("falha ao desencriptar credencial: %w", err)
		}

		if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
			cfg.URL = strings.TrimSpace(decryptedValue)
		}
	}

	if cfg.URL != "" {
		opt, err := goredis.ParseURL(cfg.URL)
		if err != nil {
			return nil, fmt.Errorf("URL do Redis inválida: %w", err)
		}
		return goredis.NewClient(opt), nil
	}

	port := cfg.Port
	if port <= 0 {
		port = 6379
	}
	host := cfg.Host
	if host == "" {
		host = "localhost"
	}

	return goredis.NewClient(&goredis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Password: cfg.Password,
		DB:       cfg.DB,
	}), nil
}

// ExecuteRedis is the main executor for Redis operations.
func ExecuteRedis(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rdb, err := getRedisClient(params)
	if err != nil {
		return nil, err
	}
	defer rdb.Close()

	connCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := rdb.Ping(connCtx).Err(); err != nil {
		return nil, fmt.Errorf("falha ao conectar ao servidor Redis: %w", err)
	}

	operation := maputil.GetString(params.Data, "operation", "get")

	switch operation {
	case "get":
		return executeGet(connCtx, rdb, params)
	case "set":
		return executeSet(connCtx, rdb, params)
	case "del":
		return executeDel(connCtx, rdb, params)
	case "incr":
		return executeIncr(connCtx, rdb, params)
	case "expire":
		return executeExpire(connCtx, rdb, params)
	case "publish":
		return executePublish(connCtx, rdb, params)
	case "hgetall":
		return executeHGetAll(connCtx, rdb, params)
	case "hset":
		return executeHSet(connCtx, rdb, params)
	case "keys":
		return executeKeys(connCtx, rdb, params)
	default:
		return nil, fmt.Errorf("operação desconhecida: %s", operation)
	}
}

func executeGet(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para get")
	}

	val, err := rdb.Get(ctx, key).Result()
	if err != nil {
		if err == goredis.Nil {
			return orchestrator.WorkflowContext{
				"data":   nil,
				"found":  false,
				"key":    key,
				"value":  nil,
			}, nil
		}
		return nil, fmt.Errorf("erro ao buscar chave %s no Redis: %w", key, err)
	}

	var parsedJSON any
	isJSON := false
	if err := json.Unmarshal([]byte(val), &parsedJSON); err == nil {
		isJSON = true
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"key":    key,
			"value":  val,
			"found":  true,
			"json":   parsedJSON,
			"isJson": isJSON,
		},
		"value": val,
		"found": true,
		"key":   key,
	}, nil
}

func executeSet(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para set")
	}

	valueRaw := maputil.GetString(params.Data, "value", "")
	value, _ := template.Interpolate(valueRaw, params.Context)

	ttlSeconds := maputil.GetInt(params.Data, "ttl", 0)
	var expiration time.Duration
	if ttlSeconds > 0 {
		expiration = time.Duration(ttlSeconds) * time.Second
	}

	if err := rdb.Set(ctx, key, value, expiration).Err(); err != nil {
		return nil, fmt.Errorf("erro ao salvar chave %s no Redis: %w", key, err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"success": true,
			"key":     key,
			"value":   value,
			"ttl":     ttlSeconds,
		},
		"success": true,
		"key":     key,
	}, nil
}

func executeDel(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para del")
	}

	keys := strings.Fields(key)
	deletedCount, err := rdb.Del(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao deletar chave(s) no Redis: %w", err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"deletedCount": deletedCount,
			"success":      true,
			"keys":         keys,
		},
		"deletedCount": deletedCount,
		"success":      true,
	}, nil
}

func executeIncr(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para incr")
	}

	incrBy := maputil.GetInt64(params.Data, "incrementBy", 1)
	newVal, err := rdb.IncrBy(ctx, key, incrBy).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao incrementar chave %s no Redis: %w", key, err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"key":      key,
			"newValue": newVal,
			"incrBy":   incrBy,
		},
		"newValue": newVal,
		"key":      key,
	}, nil
}

func executeExpire(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para expire")
	}

	ttlSeconds := maputil.GetInt(params.Data, "ttl", 0)
	if ttlSeconds <= 0 {
		return nil, fmt.Errorf("ttl deve ser maior que 0 para expire")
	}

	success, err := rdb.Expire(ctx, key, time.Duration(ttlSeconds)*time.Second).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao definir TTL na chave %s: %w", key, err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"key":     key,
			"ttl":     ttlSeconds,
			"success": success,
		},
		"success": success,
	}, nil
}

func executePublish(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	channelRaw := maputil.GetString(params.Data, "channel", "")
	channel, _ := template.Interpolate(channelRaw, params.Context)
	if channel == "" {
		return nil, fmt.Errorf("campo channel é obrigatório para publish")
	}

	messageRaw := maputil.GetString(params.Data, "message", "")
	message, _ := template.Interpolate(messageRaw, params.Context)

	receivers, err := rdb.Publish(ctx, channel, message).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao publicar mensagem no canal Redis %s: %w", channel, err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"channel":   channel,
			"message":   message,
			"receivers": receivers,
			"success":   true,
		},
		"receivers": receivers,
		"success":   true,
	}, nil
}

func executeHGetAll(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para hgetall")
	}

	hashData, err := rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao ler hash %s no Redis: %w", key, err)
	}

	return orchestrator.WorkflowContext{
		"data":  hashData,
		"key":   key,
		"total": len(hashData),
	}, nil
}

func executeHSet(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	keyRaw := maputil.GetString(params.Data, "key", "")
	key, _ := template.Interpolate(keyRaw, params.Context)
	if key == "" {
		return nil, fmt.Errorf("campo key é obrigatório para hset")
	}

	var fields map[string]any
	switch v := params.Data["hashFields"].(type) {
	case map[string]any:
		fields = v
	case string:
		interpolated, _ := template.Interpolate(v, params.Context)
		_ = json.Unmarshal([]byte(interpolated), &fields)
	}

	if len(fields) == 0 {
		return nil, fmt.Errorf("nenhum campo fornecido para hset")
	}

	if err := rdb.HSet(ctx, key, fields).Err(); err != nil {
		return nil, fmt.Errorf("erro ao definir campos na hash %s no Redis: %w", key, err)
	}

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"key":     key,
			"fields":  fields,
			"success": true,
		},
		"success": true,
		"key":     key,
	}, nil
}

func executeKeys(ctx context.Context, rdb *goredis.Client, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	patternRaw := maputil.GetString(params.Data, "pattern", "*")
	pattern, _ := template.Interpolate(patternRaw, params.Context)
	if pattern == "" {
		pattern = "*"
	}

	keys, err := rdb.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar chaves com padrão %s no Redis: %w", pattern, err)
	}

	return orchestrator.WorkflowContext{
		"data":    keys,
		"total":   len(keys),
		"pattern": pattern,
	}, nil
}
