package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	EncryptionKey string

	// Configurações do Banco de Dados
	DBMaxOpenConns       int
	DBMaxIdleConns       int
	DBConnMaxLifetimeHrs int

	// NOVO: Configurações de Concorrência
	WorkerPoolSize       int // Workers externos consumindo a fila Redis
	EngineWorkerPoolSize int // Goroutines internas processando ramos do DAG
	SandboxPoolSize      int // VMs QuickJS para o Node CODE

	// Loggs Limit
	MaxNodeRunsLogged int

	RedisPoolSize int
	DBPrepareStmt bool
}

func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	return &Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:password@localhost:5433/autoyetu?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", "minha_chave_secreta_muda_em_producao"),
		EncryptionKey: getEnv("ENCRYPTION_KEY", "12345678901234567890123456789012"),

		DBMaxOpenConns:       getEnvInt("DB_MAX_OPEN_CONNS", 50),
		DBMaxIdleConns:       getEnvInt("DB_MAX_IDLE_CONNS", 25),
		DBConnMaxLifetimeHrs: getEnvInt("DB_CONN_MAX_LIFETIME_HRS", 1),

		// Defaults seguros para concorrência
		WorkerPoolSize:       getEnvInt("WORKER_POOL_SIZE", 10),
		EngineWorkerPoolSize: getEnvInt("ENGINE_WORKER_POOL_SIZE", 10),
		SandboxPoolSize:      getEnvInt("SANDBOX_POOL_SIZE", 8),

		// Default: Se um node rodar mais de 500 vezes (ex: em um loop),
		// paramos de gravar o Input/Output no banco para não estourar a tabela.
		MaxNodeRunsLogged: getEnvInt("MAX_NODE_RUNS_LOGGED", 500),
		RedisPoolSize:     getEnvInt("REDIS_POOL_SIZE", 20),
		// Desativado por padrão para compatibilidade com o modo transaction do PgBouncer
		DBPrepareStmt: getEnvBool("DB_PREPARE_STMT", false),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val := os.Getenv(key); val != "" {
		return val == "true" || val == "1"
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
