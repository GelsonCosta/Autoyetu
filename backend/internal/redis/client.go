package redis

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	json "github.com/goccy/go-json"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

var Client *goredis.Client

func Init(addr string, poolSize int) error {
	if poolSize <= 0 {
		poolSize = 20
	}
	Client = goredis.NewClient(&goredis.Options{
		Addr:     addr,
		PoolSize: poolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := Client.Ping(ctx).Err(); err != nil {
		log.Printf("Aviso: Conexão com Redis (%s) falhou: %v. Operações de cache/lock Redis ficarão indisponíveis.", addr, err)
		return err
	}
	log.Printf("Conectado ao Redis com sucesso (%s)", addr)
	return nil
}

type Job struct {
	ExecutionID    string            `json:"execution_id"`
	WorkflowID     string            `json:"workflow_id"`
	UserID         uint              `json:"user_id"`
	WorkspaceID    string            `json:"workspace_id"`
	Version        int               `json:"version,omitempty"`
	InitialContext map[string]any    `json:"initial_context,omitempty"`
	TraceContext   map[string]string `json:"trace_context,omitempty"`
	ExecOptions    json.RawMessage   `json:"exec_options,omitempty"`
	IsFreshJob     bool              `json:"is_fresh_job,omitempty"` // NOVO
}

func EnqueueJob(ctx context.Context, job Job) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}

	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	job.TraceContext = carrier

	data, _ := json.Marshal(job)
	return Client.RPush(ctx, "workflow:jobs", data).Err()
}

func DequeueJob(ctx context.Context) (*Job, string, error) {
	if Client == nil {
		return nil, "", fmt.Errorf("redis não inicializado")
	}

	result, err := Client.BRPopLPush(ctx, "workflow:jobs", "workflow:processing", 2*time.Second).Result()
	if err == goredis.Nil {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}

	var job Job
	if err := json.Unmarshal([]byte(result), &job); err != nil {
		return nil, "", err
	}
	return &job, result, nil
}

func AcknowledgeJob(ctx context.Context, executionID, rawJob string) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	pipe := Client.TxPipeline()
	pipe.LRem(ctx, "workflow:processing", 1, rawJob)
	pipe.ZRem(ctx, "workflow:processing:times", executionID)
	_, err := pipe.Exec(ctx)
	return err
}

func MarkJobProcessing(ctx context.Context, executionID string) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	return Client.ZAdd(ctx, "workflow:processing:times", goredis.Z{
		Score:  float64(time.Now().Unix()),
		Member: executionID,
	}).Err()
}

func RequeueStaleProcessingJobs(ctx context.Context, maxAge time.Duration) {
	if Client == nil {
		return
	}

	cutoff := time.Now().Add(-maxAge).Unix()

	staleJobs, err := Client.ZRangeByScore(ctx, "workflow:processing:times", &goredis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%d", cutoff),
	}).Result()
	if err != nil || len(staleJobs) == 0 {
		return
	}

	for _, execID := range staleJobs {
		Client.ZRem(ctx, "workflow:processing:times", execID)
		log.Printf("Redis: Job %s estava preso no processamento há mais de %v. Marcado para limpeza.", execID, maxAge)
	}
}

func RequeueStaleJobs(ctx context.Context) {
	if Client == nil {
		return
	}
	for {
		val, err := Client.LPop(ctx, "workflow:processing").Result()
		if err == goredis.Nil {
			break
		}
		if err != nil {
			log.Printf("Erro ao limpar workflow:processing: %v", err)
			break
		}
		Client.RPush(ctx, "workflow:jobs", val)
		log.Printf("Recuperado job preso na lista de processamento: %s", val)
	}
}

func QueueSize(ctx context.Context) int64 {
	if Client == nil {
		return 0
	}
	size, _ := Client.LLen(ctx, "workflow:jobs").Result()
	return size
}

func QueueWaiting(ctx context.Context) int64 {
	if Client == nil {
		return 0
	}
	size, _ := Client.LLen(ctx, "workflow:jobs").Result()
	return size
}

func QueueProcessing(ctx context.Context) int64 {
	if Client == nil {
		return 0
	}
	size, _ := Client.LLen(ctx, "workflow:processing").Result()
	return size
}

func QueueStats(ctx context.Context) (waiting int64, processing int64, total int64) {
	if Client == nil {
		return 0, 0, 0
	}
	pipe := Client.Pipeline()
	waitCmd := pipe.LLen(ctx, "workflow:jobs")
	procCmd := pipe.LLen(ctx, "workflow:processing")
	_, _ = pipe.Exec(ctx)

	waiting = waitCmd.Val()
	processing = procCmd.Val()
	total = waiting + processing
	return waiting, processing, total
}

func AcquireLock(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if Client == nil {
		return "", nil
	}
	token := uuid.New().String()
	ok, err := Client.SetNX(ctx, "lock:"+key, token, ttl).Result()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("lock já detido")
	}
	return token, nil
}

func ExtendLock(ctx context.Context, key, token string, ttl time.Duration) bool {
	if Client == nil || token == "" {
		return false
	}
	script := `
    if redis.call("get", KEYS[1]) == ARGV[1] then
        return redis.call("pexpire", KEYS[1], ARGV[2])
    else
        return 0
    end
    `
	res, err := Client.Eval(ctx, script, []string{"lock:" + key}, token, int(ttl.Milliseconds())).Result()
	if err != nil || res == nil {
		return false
	}
	return res.(int64) == 1
}

func ReleaseLock(ctx context.Context, key, token string) {
	if Client == nil || token == "" {
		return
	}
	script := `
    if redis.call("get", KEYS[1]) == ARGV[1] then
        return redis.call("del", KEYS[1])
    else
        return 0
    end
    `
	Client.Eval(ctx, script, []string{"lock:" + key}, token)
}

func IncrMetric(ctx context.Context, name string) {
	if Client == nil {
		return
	}
	today := time.Now().Format("2006-01-02")
	key := fmt.Sprintf("metrics:%s:%s", name, today)

	pipe := Client.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 30*24*time.Hour)
	_, _ = pipe.Exec(ctx)
}

func IncrExecutionRate(ctx context.Context) {
	if Client == nil {
		return
	}
	nowSec := time.Now().Unix()
	key := fmt.Sprintf("metrics:rate:sec:%d", nowSec)

	pipe := Client.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 30*time.Second)
	_, _ = pipe.Exec(ctx)
}

func GetExecutionsPerSecond(ctx context.Context) float64 {
	if Client == nil {
		return 0.0
	}
	nowSec := time.Now().Unix()
	keys := make([]string, 5)
	for i := 0; i < 5; i++ {
		keys[i] = fmt.Sprintf("metrics:rate:sec:%d", nowSec-int64(i)-1)
	}

	vals, err := Client.MGet(ctx, keys...).Result()
	if err != nil {
		return 0.0
	}

	var total int64
	for _, val := range vals {
		if val != nil {
			if s, ok := val.(string); ok {
				if n, err := strconv.ParseInt(s, 10, 64); err == nil {
					total += n
				}
			}
		}
	}

	return float64(total) / 5.0
}

func GetMetric(ctx context.Context, name string) int64 {
	if Client == nil {
		return 0
	}
	today := time.Now().Format("2006-01-02")
	key := fmt.Sprintf("metrics:%s:%s", name, today)
	val, _ := Client.Get(ctx, key).Int64()
	return val
}

func PublishEvent(ctx context.Context, channel string, data []byte) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	return Client.Publish(ctx, channel, data).Err()
}

// PublishCustomNodeUpdate notifica o Worker que um custom node mudou
func PublishCustomNodeUpdate(ctx context.Context, payload []byte) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	return Client.Publish(ctx, "custom_nodes:updates", payload).Err()
}

// SubscribeCustomNodeUpdates subscreve o canal de atualizações
func SubscribeCustomNodeUpdates(ctx context.Context) *goredis.PubSub {
	if Client == nil {
		return nil
	}
	return Client.Subscribe(ctx, "custom_nodes:updates")
}
