# Autoyetu Backend

## Estrutura do Projeto

```
backend/
├── cmd/
│   └── api/              # Entry point da aplicação
│       └── main.go
├── internal/             # Código privado da aplicação
│   ├── config/           # Carregamento de configurações
│   ├── handler/          # HTTP handlers (controllers)
│   ├── middleware/        # HTTP middlewares
│   ├── model/            # Entidades de domínio
│   ├── repository/       # Camada de acesso a dados
│   ├── router/           # Configuração de rotas
│   ├── server/           # Ciclo de vida do servidor HTTP
│   └── service/          # Lógica de negócio
├── pkg/                  # Código reutilizável / exportável
│   ├── database/         # Conexão e utilitários de base de dados
│   ├── logger/           # Logging estruturado
│   └── validator/        # Validação de inputs
├── migrations/           # Ficheiros de migração SQL
├── go.mod
├── Taskfile.yml          # Automação de tarefas (task runner)
└── README.md
```

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.21+
- [Task](https://taskfile.dev/installation/) (task runner)

## Começar

```bash
# Ver tarefas disponíveis
task

# Executar o servidor
task run

# Compilar o binário
task build

# Correr testes
task test

# Formatar código
task fmt
```
