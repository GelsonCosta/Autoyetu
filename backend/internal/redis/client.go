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

// DefaultQueueStaleAfter é o tempo predefinido a partir do qual uma tarefa
// presa na lista de processamento é considerada órfã.
const DefaultQueueStaleAfter = 10 * time.Minute

// RequeueStaleProcessingJobs devolve à fila de trabalho as tarefas que ficaram
// presas na lista de processamento.
//
// A implementação anterior limitava-se a remover a marca temporal do conjunto
// auxiliar e deixava a entrada crua na lista para sempre. Como essa entrada só
// é removida pela confirmação da tarefa, a interrupção de um Worker deixava-a
// lá indefinidamente e a lista crescia a cada incidente: o nome prometia uma
// recolocação que nunca acontecia.
//
// A decisão assenta em duas condições, e não numa só:
//
//   - o bloqueio de execução tem de estar ausente, porque enquanto existir há um
//     Worker vivo a processá-la, mesmo que demore mais do que o limiar;
//   - a marca temporal tem de ser mais antiga do que maxAge, para não apanhar a
//     janela entre a retirada da tarefa e a aquisição do bloqueio.
//
// Recolocar uma tarefa cuja execução entretanto já esteja a ser processada é
// inofensivo: o Worker que a apanhar falha a aquisição do bloqueio e ignora-a,
// sem marcar a execução como falhada (ver o tratamento de erro em pool.go).
func RequeueStaleProcessingJobs(ctx context.Context, maxAge time.Duration) {
	if Client == nil {
		return
	}
	if maxAge <= 0 {
		maxAge = DefaultQueueStaleAfter
	}

	entries, err := Client.LRange(ctx, "workflow:processing", 0, -1).Result()
	if err != nil || len(entries) == 0 {
		return
	}

	cutoff := time.Now().Add(-maxAge).Unix()

	for _, entry := range entries {
		var job Job
		if err := json.Unmarshal([]byte(entry), &job); err != nil || job.ExecutionID == "" {
			// Entrada ilegível: não há execução a que a associar, logo não há como
			// a recuperar. Removê-la é a única saída que não a arrasta para sempre.
			Client.LRem(ctx, "workflow:processing", 1, entry)
			continue
		}

		// Um Worker vivo renova o bloqueio enquanto trabalha, pelo que a sua
		// presença é sinal de que não há nada a repor.
		if Client.Exists(ctx, "lock:"+job.ExecutionID).Val() > 0 {
			continue
		}

		score, err := Client.ZScore(ctx, "workflow:processing:times", job.ExecutionID).Result()
		if err == nil && int64(score) > cutoff {
			continue
		}

		pipe := Client.TxPipeline()
		pipe.LRem(ctx, "workflow:processing", 1, entry)
		pipe.ZRem(ctx, "workflow:processing:times", job.ExecutionID)
		pipe.RPush(ctx, "workflow:jobs", entry)
		if _, err := pipe.Exec(ctx); err != nil {
			log.Printf("Redis: falha ao recolocar a tarefa %s na fila: %v", job.ExecutionID, err)
			continue
		}
		log.Printf("Redis: tarefa %s estava presa há mais de %v e foi recolocada na fila", job.ExecutionID, maxAge)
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
