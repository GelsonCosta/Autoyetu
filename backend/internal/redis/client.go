package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

var Client *goredis.Client

func Init(addr string) error {
    Client = goredis.NewClient(&goredis.Options{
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
    ExecutionID    string            `json:"execution_id"`
    WorkflowID     string            `json:"workflow_id"`
    UserID         uint              `json:"user_id"`
    Version        int               `json:"version,omitempty"`
    InitialContext map[string]any    `json:"initial_context,omitempty"`
    TraceContext   map[string]string `json:"trace_context,omitempty"`
}

func EnqueueJob(ctx context.Context, job Job) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }

    // Injeta o contexto do trace atual no mapa para enviar pelo Redis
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

func AcknowledgeJob(ctx context.Context, rawJob string) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }
    return Client.LRem(ctx, "workflow:processing", 1, rawJob).Err()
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

// === LOCK COM HEARTBEAT ===

// AcquireLock adquire um lock distribuído e retorna um token único.
// Se o Redis estiver em baixo (Client == nil), retorna um token vazio e nil erro,
// permitindo que o sistema degradado continue (sem proteção contra concorrência, mas a funcionar).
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