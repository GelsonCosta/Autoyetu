# Autoyetu Backend

## Estrutura do Projeto

```
backend/
├── cmd/
│   ├── api/              # Entry point da API HTTP / WebSockets
│   │   └── main.go
│   ├── worker/           # Entry point do Worker de segundo plano
│   │   └── main.go
│   ├── seed/             # Seeder de dados iniciais (Admin, etc)
│   └── migrate/          # Utilitário de migrações
├── internal/             # Código privado da aplicação
│   ├── config/           # Carregamento de configurações (.env)
│   ├── handler/          # HTTP handlers (controllers)
│   ├── middleware/       # HTTP middlewares (Auth, Workspace, RateLimit)
│   ├── model/            # Entidades de domínio e banco de dados
│   ├── node_definition/  # Descritores e registo de nodes
│   ├── orchestrator/     # Motor de execução DAG, WorkerPool, Sandbox
│   │   ├── executors/    # Executores nativos (HTTP, Code, If, Switch, etc)
│   │   └── sandbox/      # Isolamento QuickJS para scripts de utilizador
│   ├── realtime/         # Gestor de WebSockets (Hub com Redis Pub/Sub)
│   ├── redis/            # Cliente Redis e filas de jobs
│   └── scheduler/        # Agendador de workflows por cron
├── pkg/                  # Código reutilizável / exportável
│   ├── encryption/       # Encriptação AES-256 para credenciais
│   ├── template/         # Motor de interpolação de variáveis {{ }}
│   └── tracing/          # OpenTelemetry Tracing (Jaeger)
├── go.mod
├── Taskfile.yml          # Automação de tarefas (task runner)
└── README.md
```

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.22+
- [Task](https://taskfile.dev/installation/) (task runner)
- Docker & Docker Compose (para Postgres, PgBouncer e Redis)

## Começar

```bash
# Ver tarefas disponíveis
task

# Executar a API HTTP
task be:api

# Executar o Worker de segundo plano
task be:worker

# Executar API + Worker em paralelo
task be:dev

# Compilar binários (API e Worker)
task be:build

# Iniciar infraestrutura (Postgres, PgBouncer e Redis)
task db:pgbouncer:up

# Correr testes
task be:test
```

