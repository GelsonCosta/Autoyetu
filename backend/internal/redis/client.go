package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client

func Init(addr string) error {
	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		PoolSize: 20,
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

// === FILA DE JOBS ===

type Job struct {
	ExecutionID string `json:"execution_id"`
	WorkflowID  string `json:"workflow_id"`
	UserID      uint   `json:"user_id"`
}

func EnqueueJob(ctx context.Context, job Job) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	data, _ := json.Marshal(job)
	return Client.RPush(ctx, "workflow:jobs", data).Err()
}

func DequeueJob(ctx context.Context) (*Job, error) {
	if Client == nil {
		return nil, fmt.Errorf("redis não inicializado")
	}
	result, err := Client.BLPop(ctx, 0, "workflow:jobs").Result()
	if err != nil {
		return nil, err
	}
	var job Job
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

func QueueSize(ctx context.Context) int64 {
	if Client == nil {
		return 0
	}
	size, _ := Client.LLen(ctx, "workflow:jobs").Result()
	return size
}

// === ESTADO DOS STEPS ===

type StepState struct {
	NodeID   string         `json:"node_id"`
	Output   map[string]any `json:"output"`
	Status   string         `json:"status"`
	Duration int64          `json:"duration_ms"`
}

func SaveStepState(ctx context.Context, execID, nodeID string, state StepState) error {
	if Client == nil {
		return nil
	}
	key := fmt.Sprintf("step:%s:%s", execID, nodeID)
	data, _ := json.Marshal(state)
	return Client.Set(ctx, key, data, 1*time.Hour).Err()
}

func GetStepState(ctx context.Context, execID, nodeID string) (*StepState, error) {
	if Client == nil {
		return nil, nil
	}
	key := fmt.Sprintf("step:%s:%s", execID, nodeID)
	data, err := Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state StepState
	if err := json.Unmarshal([]byte(data), &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func CleanupStepStates(ctx context.Context, execID string) {
	if Client == nil {
		return
	}
	pattern := fmt.Sprintf("step:%s:*", execID)
	iter := Client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		Client.Del(ctx, iter.Val())
	}
}

// === LOCK ===

func AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if Client == nil {
		return true, nil
	}
	return Client.SetNX(ctx, "lock:"+key, "1", ttl).Result()
}

func ReleaseLock(ctx context.Context, key string) {
	if Client == nil {
		return
	}
	Client.Del(ctx, "lock:"+key)
}

// === METRICAS ===

func IncrMetric(ctx context.Context, name string) {
	if Client == nil {
		return
	}
	today := time.Now().Format("2006-01-02")
	key := fmt.Sprintf("metrics:%s:%s", name, today)
	Client.Incr(ctx, key)
	Client.Expire(ctx, key, 30*24*time.Hour)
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
