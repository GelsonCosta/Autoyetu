# Guia Completo: Backend de Workflow Automation em Go

## Sumário

1. [Visão Geral do Sistema](#1-visão-geral-do-sistema)
2. [Arquitetura e Estrutura do Projeto](#2-arquitetura-e-estrutura-do-projeto)
3. [Configuração do Projeto (Gin + Gorm)](#3-configuração-do-projeto)
4. [Modelos de Dados (Gorm)](#4-modelos-de-dados)
5. [Autenticação JWT](#5-autenticação-jwt)
6. [CRUD de Workflows](#6-crud-de-workflows)
7. [Sistema de Credenciais com Encriptação](#7-sistema-de-credenciais)
8. [Orquestrador de Workflows](#8-orquestrador-de-workflows)
   - 8.1 [Máquina de Estados Formal](#81-máquina-de-estados-formal)
   - 8.2 [Recuperação Automática com Integridade](#82-recuperação-automática-com-integridade)
9. [Redis - Fila de Jobs e Estado dos Steps](#9-redis---fila-de-jobs-e-estado-dos-steps)
10. [Worker Pool - Controle de Goroutines](#10-worker-pool---controle-de-goroutines)
11. [Retry e Step Idempotência](#11-retry-e-step-idempotência)
12. [Template Engine (stdlib Go)](#12-template-engine)
13. [Executores de Nodes](#13-executores-de-nodes)
14. [Histórico de Execuções](#14-histórico-de-execuções)
15. [WebSockets para Realtime](#15-websockets-para-realtime)
16. [Cron e Agendamento](#16-cron-e-agendamento)
17. [Observabilidade e Logs Refinados](#17-observabilidade-e-logs-refinados)
18. [Docker e Migrações](#18-docker-e-migrações)
19. [Integração com Frontend](#19-integração-com-frontend)

---

## 1. Visão Geral do Sistema

### O que é?

Uma plataforma de automação de workflows similar ao n8n ou Node-RED. O utilizador cria fluxos visuais conectando nodes, e o sistema executa esses fluxos automaticamente.

### Como funciona?

```
Utilizador cria workflow no frontend (React Flow)
    ->
Salva no backend (nodes + connections)
    ->
Clica "Execute"
    ->
Backend recebe request  ->  Cria registro de execução
    ->
Orquestrador lê os nodes  ->  Ordena topologicamente
    ->
Para cada node, chama o executor correspondente
    ->
Cada executor processa e retorna dados para o próximo node
    ->
Resultado final salvo no histórico
```

### Nodes suportados (apenas 2 para começar)

| Node | Tipo | Função |
|------|------|--------|
| **Manual Trigger** | Trigger | Ponto de entrada. Quando o utilizador clica "Execute", este node inicia o fluxo |
| **HTTP Request** | Action | Faz uma requisição HTTP para uma API externa, com suporte a templates |

### Fluxo de dados

```
Manual Trigger  ->  (context vazio)  ->  HTTP Request  ->  (context com resposta da API)
```

O **context** é um `map[string]any` que passa de node para node. Cada node adiciona sua resposta ao context com um nome escolhido pelo utilizador.

Exemplo:
```go
// Manual Trigger executa  ->  context = {}
// HTTP Request busca users  ->  context = {
//   "users": {
//     "httpResponse": {
//       "status": 200,
//       "data": [{id: 1, name: "John"}, ...]
//     }
//   }
// }
```

---

## 2. Arquitetura e Estrutura do Projeto

### Estrutura de pastas

```
backend/
+-- cmd/
|   +-- api/
|       +-- main.go              # Ponto de entrada
+-- internal/
|   +-- config/
|   |   +-- config.go            # Configuracao via env vars
|   +-- model/
|   |   +-- workflow.go          # Workflow, Node, Connection
|   |   +-- credential.go        # Credential
|   |   +-- execution.go         # Execution
|   +-- handler/
|   |   +-- auth.go              # Login/Register
|   |   +-- workflow.go          # CRUD workflows
|   |   +-- credential.go        # CRUD credenciais
|   |   +-- execution.go         # Historico
|   |   +-- execute.go           # Executar workflow
|   +-- service/
|   |   +-- auth.go              # Autenticacao
|   |   +-- workflow.go          # Workflows
|   |   +-- credential.go        # Credenciais
|   +-- middleware/
|   |   +-- auth.go              # JWT
|   +-- orchestrator/
|   |   +-- engine.go            # Motor
|   |   +-- state_machine.go     # Maquina de estados
|   |   +-- recovery.go          # Recuperacao
|   |   +-- integrity.go         # Integridade
|   |   +-- retry.go             # Retry
|   |   +-- pool.go              # Worker pool
|   |   +-- topo_sort.go         # Ordenacao
|   |   +-- executors/
|   |       +-- registry.go
|   |       +-- manual_trigger.go
|   |       +-- http_request.go
|   +-- realtime/
|   |   +-- websocket.go         # WebSocket
|   +-- redis/
|       +-- client.go            # Redis client
+-- pkg/
|   +-- encryption/
|   |   +-- encryption.go        # AES-256
|   +-- template/
|       +-- template.go          # Template stdlib
+-- go.mod
+-- go.sum
+-- docker-compose.yml
```

### Fluxo de uma requisição

```
HTTP Request (Gin)
     ->  Middleware (CORS, JWT)
         ->  Handler (decodifica request, valida)
             ->  Service (lógica de negócio)
                 ->  Repository (Gorm - acesso ao DB)
                     ->  Response JSON
```

---

## 3. Configuração do Projeto

### go.mod

```bash
mkdir workflow-backend
cd workflow-backend
go mod init github.com/seuusuario/workflow-backend
```

### Dependências

```bash
# Gin (HTTP framework)
go get github.com/gin-gonic/gin

# Gorm (ORM)
go get gorm.io/gorm
go get gorm.io/driver/postgres

# JWT
go get github.com/golang-jwt/jwt/v5

# Password hashing
go get golang.org/x/crypto

# Environment variables
go get github.com/joho/godotenv

# UUID
go get github.com/google/uuid
```

### go.mod resultante

```go
module github.com/seuusuario/workflow-backend

go 1.22

require (
    github.com/gin-gonic/gin v1.10.0
    github.com/golang-jwt/jwt/v5 v5.2.1
    github.com/google/uuid v1.6.0
    github.com/joho/godotenv v1.5.1
    golang.org/x/crypto v0.23.0
    gorm.io/driver/postgres v1.5.9
    gorm.io/gorm v1.25.10
)
```

### config/config.go

Este arquivo lê variáveis de ambiente e as expõe como struct tipada.

```go
package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    Port          string
    DatabaseURL   string
    JWTSecret     string
    EncryptionKey string
}

func Load() *Config {
    godotenv.Load(".env")
    godotenv.Load("../.env")

    return &Config{
        Port:          getEnv("PORT", "8080"),
        DatabaseURL:   getEnv("DATABASE_URL", ""),
        JWTSecret:     getEnv("JWT_SECRET", "secret"),
        EncryptionKey: getEnv("ENCRYPTION_KEY", "12345678901234567890123456789012"),
    }
}

func getEnv(key, fallback string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return fallback
}
```

### .env

```
PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/workflow?sslmode=disable
JWT_SECRET=minha_chave_secreta_muda_em_producao
ENCRYPTION_KEY=12345678901234567890123456789012
```

### main.go (ponto de entrada)

```go
package main

import (
    "log"
    "github.com/gin-gonic/gin"
    "github.com/seuusuario/workflow-backend/internal/config"
    "github.com/seuusuario/workflow-backend/internal/handler"
    "github.com/seuusuario/workflow-backend/internal/middleware"
    "github.com/seuusuario/workflow-backend/internal/model"
    "github.com/seuusuario/workflow-backend/internal/orchestrator/executors"
    "github.com/seuusuario/workflow-backend/internal/realtime"
    "github.com/seuusuario/workflow-backend/pkg/encryption"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func main() {
    // 1. Carregar configuração
    cfg := config.Load()

    // 2. Conectar ao banco
    db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
    if err != nil {
        log.Fatal("Falha ao conectar ao banco:", err)
    }

    // 3. Auto-migrar modelos (cria tabelas automaticamente)
    db.AutoMigrate(
        &model.User{},
        &model.Workflow{},
        &model.Node{},
        &model.Connection{},
        &model.Credential{},
        &model.Execution{},
    )

    // 4. Inicializar encriptação
    encryption.Init(cfg.EncryptionKey)

    // 5. Criar hub SSE (realtime)
    sseHub := realtime.NewHub()
    go sseHub.Run()

    // 6. Registrar executores
    executorRegistry := executors.NewRegistry()
    executorRegistry.Register("MANUAL_TRIGGER", executors.ManualTrigger)
    executorRegistry.Register("HTTP_REQUEST", executors.HTTPRequest)

    // 7. Configurar Gin
    r := gin.Default()

    // CORS (para o frontend)
    r.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    // 8. Injetar dependências nos handlers
    authHandler := handler.NewAuthHandler(db, cfg)
    workflowHandler := handler.NewWorkflowHandler(db)
    credentialHandler := handler.NewCredentialHandler(db)
    executionHandler := handler.NewExecutionHandler(db)
    executeHandler := handler.NewExecuteHandler(db, executorRegistry, sseHub)

    // 9. Rotas públicas
    r.POST("/api/auth/register", authHandler.Register)
    r.POST("/api/auth/login", authHandler.Login)

    // 10. Rotas protegidas (requerem JWT)
    auth := r.Group("/api")
    auth.Use(middleware.AuthRequired(cfg.JWTSecret))
    {
        // Workflows
        auth.POST("/workflows", workflowHandler.Create)
        auth.GET("/workflows", workflowHandler.List)
        auth.GET("/workflows/:id", workflowHandler.Get)
        auth.PUT("/workflows/:id", workflowHandler.Update)
        auth.DELETE("/workflows/:id", workflowHandler.Delete)

        // Executar workflow
        auth.POST("/workflows/:id/execute", executeHandler.Execute)

        // Credenciais
        auth.POST("/credentials", credentialHandler.Create)
        auth.GET("/credentials", credentialHandler.List)
        auth.GET("/credentials/:id", credentialHandler.Get)
        auth.PUT("/credentials/:id", credentialHandler.Update)
        auth.DELETE("/credentials/:id", credentialHandler.Delete)

        // Execuções (histórico)
        auth.GET("/executions", executionHandler.List)
        auth.GET("/executions/:id", executionHandler.Get)
    }

    // 11. SSE endpoint (realtime)
    r.GET("/api/events", func(c *gin.Context) {
        sseHub.HandleSSE(c, cfg.JWTSecret)
    })

    // 12. Iniciar servidor
    log.Printf("Servidor iniciando na porta %s", cfg.Port)
    r.Run(":" + cfg.Port)
}
```

**Por que cada parte existe:**

- `AutoMigrate` - Cria/actualiza tabelas automaticamente. Em produção, usar migrações reais.
- `encryption.Init` - Precisa ser chamado uma vez no início para configurar a chave AES.
- `sseHub` - Hub central para enviar eventos em tempo real para todos os clients conectados.
- `executorRegistry` - Mapa que conecta o tipo do node (string) à função que o executa.

---

## 4. Modelos de Dados

### model/workflow.go

Estes são os modelos Gorm. Cada struct representa uma tabela no banco.

```go
package model

import (
    "time"
    "gorm.io/gorm"
)

// User - Utilizador do sistema
type User struct {
    ID           uint           `json:"id" gorm:"primaryKey"`
    Name         string         `json:"name" gorm:"size:100;not null"`
    Email        string         `json:"email" gorm:"size:255;uniqueIndex;not null"`
    PasswordHash string         json:"-" gorm:"size:255;not null"`
    Role         string         `json:"role" gorm:"size:20;default:user"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
    DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// Workflow - Um fluxo de automação
type Workflow struct {
    ID          string       `json:"id" gorm:"type:uuid;primaryKey"`
    Name        string       `json:"name" gorm:"size:255;not null"`
    UserID      uint         `json:"user_id" gorm:"not null"`
    User        User         `json:"user" gorm:"foreignKey:UserID"`
    Nodes       []Node       `json:"nodes" gorm:"foreignKey:WorkflowID"`
    Connections []Connection `json:"connections" gorm:"foreignKey:WorkflowID"`
    CreatedAt   time.Time    `json:"created_at"`
    UpdatedAt   time.Time    `json:"updated_at"`
}

// Node - Um step dentro do workflow
type Node struct {
    ID           string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID   string         `json:"workflow_id" gorm:"type:uuid;not null"`
    Name         string         `json:"name" gorm:"size:255;not null"`
    Type         string         `json:"type" gorm:"size:50;not null"` // MANUAL_TRIGGER, HTTP_REQUEST
    PositionX    float64        `json:"position_x"`
    PositionY    float64        `json:"position_y"`
    Data         JSON           `json:"data" gorm:"type:jsonb"` // Config do node (endpoint, method, etc)
    CredentialID *string        `json:"credential_id" gorm:"type:uuid"`
    Credential   *Credential    `json:"credential,omitempty" gorm:"foreignKey:CredentialID"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
}

// Connection - Conexão entre dois nodes
type Connection struct {
    ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID string    `json:"workflow_id" gorm:"type:uuid;not null"`
    FromNodeID string    `json:"from_node_id" gorm:"type:uuid;not null"`
    ToNodeID   string    `json:"to_node_id" gorm:"type:uuid;not null"`
    FromOutput string    `json:"from_output" gorm:"default:main"`
    ToInput    string    `json:"to_input" gorm:"default:main"`
    CreatedAt  time.Time `json:"created_at"`
}

// JSON - Tipo customizado para campos JSON no Gorm
// Permite salvar e ler map[string]any diretamente
type JSON map[string]any

// Scan - Implementa a interface sql.Scanner para ler do banco
func (j *JSON) Scan(value interface{}) error {
    if value == nil {
        *j = make(JSON)
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("failed to scan JSON: %v", value)
    }
    result := make(JSON)
    if err := json.Unmarshal(bytes, &result); err != nil {
        return err
    }
    *j = result
    return nil
}

// Value - Implementa a interface driver.Valuer para salvar no banco
func (j JSON) Value() (driver.Value, error) {
    if j == nil {
        return "{}", nil
    }
    return json.Marshal(j)
}
```

**Por que `JSON` tipo customizado?**

O Gorm não sabe automaticamente como salvar `map[string]any` no PostgreSQL. O tipo `JSON` implementa duas interfaces:
- `sql.Scanner` - Para LER do banco (converte bytes  ->  map)
- `driver.Valuer` - Para ESCREVER no banco (converte map  ->  bytes)

Isto permite salvar e ler dados flexíveis como `{ "endpoint": "https://api.com", "method": "GET" }` sem criar uma tabela separada para cada configuração de node.

### model/credential.go

```go
package model

import "time"

type Credential struct {
    ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string    `json:"name" gorm:"size:255;not null"`
    Value     string    `json:"value" gorm:"type:text;not null"` // Encriptado
    Type      string    `json:"type" gorm:"size:50;not null"`    // OPENAI, ANTHROPIC, GEMINI
    UserID    uint      `json:"user_id" gorm:"not null"`
    User      User      `json:"user" gorm:"foreignKey:UserID"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateCredentialRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=255"`
    Value string `json:"value" binding:"required"`
    Type  string `json:"type" binding:"required,oneof=OPENAI ANTHROPIC GEMINI"`
}
```

### model/execution.go

```go
package model

import (
    "time"
    "gorm.io/datatypes"
)

type Execution struct {
    ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID     string         `json:"workflow_id" gorm:"type:uuid;not null"`
    Workflow       Workflow       `json:"workflow" gorm:"foreignKey:WorkflowID"`
    Status         string         `json:"status" gorm:"size:20;default:RUNNING"` // RUNNING, SUCCESS, FAILED
    Error          *string        `json:"error,omitempty" gorm:"type:text"`
    Output         datatypes.JSON `json:"output" gorm:"type:jsonb"`
    StartedAt      time.Time      `json:"started_at"`
    CompletedAt    *time.Time     `json:"completed_at,omitempty"`
    InngestEventID string         `json:"event_id" gorm:"size:255;uniqueIndex"`
    CreatedAt      time.Time      `json:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at"`
}
```

**Por que `datatypes.JSON` no Execution?**

O output de uma execução pode ser qualquer coisa (texto, objeto, array). `datatypes.JSON` (do pacote `gorm.io/datatypes`) permite salvar e ler JSON diretamente sem definir a estrutura antecipadamente.

---

## 5. Autenticação JWT

### pkg/jwt/jwt.go

```go
package jwt

import (
    "time"
    jwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID uint   `json:"user_id"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(userID uint, role, secret string) (string, error) {
    claims := Claims{
        UserID: userID,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func ValidateToken(tokenString, secret string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
        return []byte(secret), nil
    })
    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("token inválido")
    }

    return claims, nil
}
```

### internal/middleware/auth.go

```go
package middleware

import (
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
    "github.com/seuusuario/workflow-backend/pkg/jwt"
)

func AuthRequired(secret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extrair token do header Authorization
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token não fornecido"})
            return
        }

        // Formato: "Bearer <token>"
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "formato de token inválido"})
            return
        }

        // Validar token
        claims, err := jwt.ValidateToken(parts[1], secret)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
            return
        }

        // Guardar dados do utilizador no contexto Gin
        c.Set("userID", claims.UserID)
        c.Set("userRole", claims.Role)
        c.Next()
    }
}
```

**Como funciona o fluxo:**

```
1. Frontend envia request com header: Authorization: Bearer eyJhbG...
2. Middleware extrai o token
3. ValidateToken verifica a assinatura HMAC e a expiração
4. Se válido, guarda userID e role no contexto Gin
5. Handler pode aceder com c.Get("userID")
```

### handler/auth.go

```go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/seuusuario/workflow-backend/pkg/jwt"
    "github.com/seuusuario/workflow-backend/pkg/password"
    "gorm.io/gorm"
)

type AuthHandler struct {
    db        *gorm.DB
    jwtSecret string
}

type RegisterRequest struct {
    Name     string `json:"name" binding:"required,min=2,max=100"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Hash da password
    hashedPassword, err := password.Hash(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar password"})
        return
    }

    user := model.User{
        Name:         req.Name,
        Email:        req.Email,
        PasswordHash: hashedPassword,
        Role:         "user",
    }

    if err := h.db.Create(&user).Error; err != nil {
        c.JSON(http.StatusConflict, gin.H{"error": "email já existe"})
        return
    }

    // Gerar token
    token, err := jwt.GenerateToken(user.ID, user.Role, h.jwtSecret)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var user model.User
    if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
        return
    }

    // Verificar password
    if !password.Compare(req.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
        return
    }

    token, err := jwt.GenerateToken(user.ID, user.Role, h.jwtSecret)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}
```

### pkg/password/password.go

```go
package password

import "golang.org/x/crypto/bcrypt"

func Hash(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func Compare(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

**Por que bcrypt com custo 14?**

O custo 14 significa ~2^14 = 16384 iterações. Ã‰ o equilíbrio entre segurança (lento para brute-force) e performance (~250ms para hash). Mais alto = mais seguro mas mais lento.

---

## 6. CRUD de Workflows

### handler/workflow.go

```go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/seuusuario/workflow-backend/internal/model"
    "gorm.io/gorm"
)

type WorkflowHandler struct {
    db *gorm.DB
}

func (h *WorkflowHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name string `json:"name" binding:"required,min=2,max=255"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    workflow := model.Workflow{
        ID:     uuid.New().String(),
        Name:   req.Name,
        UserID: userID,
    }

    if err := h.db.Create(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
        return
    }

    c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    var workflows []model.Workflow
    h.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&workflows)

    c.JSON(http.StatusOK, gin.H{"workflows": workflows})
}

func (h *WorkflowHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    result := h.db.
        Preload("Nodes").
        Preload("Connections").
        Where("id = ? AND user_id = ?", id, userID).
        First(&workflow)

    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    // Verificar se o workflow pertence ao utilizador
    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var req struct {
        Name        *string              `json:"name"`
        Nodes       []model.Node         `json:"nodes"`
        Connections []model.Connection   `json:"connections"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Actualizar nome se fornecido
    if req.Name != nil {
        workflow.Name = *req.Name
    }

    // Actualizar nodes e connections dentro de uma transação
    tx := h.db.Begin()

    // Actualizar nome
    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
        return
    }

    // Se nodes foram fornecidos, substituir todos
    if req.Nodes != nil {
        // Apagar connections existentes
        tx.Where("workflow_id = ?", id).Delete(&model.Connection{})
        // Apagar nodes existentes
        tx.Where("workflow_id = ?", id).Delete(&model.Node{})

        // Inserir novos nodes
        for i := range req.Nodes {
            req.Nodes[i].WorkflowID = id
            if req.Nodes[i].ID == "" {
                req.Nodes[i].ID = uuid.New().String()
            }
        }
        tx.Create(&req.Nodes)

        // Inserir novas connections
        for i := range req.Connections {
            req.Connections[i].WorkflowID = id
            if req.Connections[i].ID == "" {
                req.Connections[i].ID = uuid.New().String()
            }
        }
        if len(req.Connections) > 0 {
            tx.Create(&req.Connections)
        }
    }

    tx.Commit()

    // Retornar workflow actualizado
    h.db.Preload("Nodes").Preload("Connections").First(&workflow, "id = ?", id)
    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    result := h.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Workflow{})
    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}
```

**Por que usamos transação no Update?**

Quando actualizamos nodes, precisamos de:
1. Apagar connections antigas
2. Apagar nodes antigos
3. Inserir nodes novos
4. Inserir connections novas

Se algo falhar no meio, ficamos com dados inconsistentes. A transação garante que tudo ou nada é executado.

**Por que `Preload("Nodes")`?**

Gorm por padrão não carrega related objects (eager loading). `Preload` faz JOIN automaticamente e popula o slice `Nodes` e `Connections` do workflow.

---

## 7. Sistema de Credenciais

### pkg/encryption/encryption.go

```go
package encryption

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "errors"
    "io"
)

var key []byte

func Init(encryptionKey string) error {
    if len(encryptionKey) < 32 {
        return errors.New("ENCRYPTION_KEY deve ter pelo menos 32 caracteres")
    }
    key = []byte(encryptionKey[:32])
    return nil
}

func Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    aesGCM, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, aesGCM.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func Decrypt(ciphertext string) (string, error) {
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    aesGCM, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonceSize := aesGCM.NonceSize()
    if len(data) < nonceSize {
        return "", errors.New("ciphertext muito curto")
    }

    nonce, encryptedData := data[:nonceSize], data[nonceSize:]
    plaintext, err := aesGCM.Open(nil, nonce, encryptedData, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}
```

**Como funciona AES-256-GCM?**

```
Texto original: "sk-abc123minha-chave-openai"
    ->
Encrypt(plaintext):
    1. Gera nonce aleatório (12 bytes)
    2. Encripta com AES-256 (bloco de 32 bytes)
    3. Adiciona tag de autenticação (GCM)
    4. Retorna: nonce + ciphertext + tag
    5. Codifica em Base64 para salvar no banco
    ->
Texto encriptado: "c2stYWJjMTIz..." (salvo no banco)
```

**Por que AES-256-GCM e não só AES?**

GCM (Galois/Counter Mode) inclui autenticação. Se alguém alterar o ciphertext, o decrypt falha. Isto protege contra:
- Tampering (alteração de dados)
- Replay attacks (reenvio de dados antigos)

### handler/credential.go

```go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/seuusuario/workflow-backend/internal/model"
    "github.com/seuusuario/workflow-backend/pkg/encryption"
    "gorm.io/gorm"
)

type CredentialHandler struct {
    db *gorm.DB
}

func (h *CredentialHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req model.CreateCredentialRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Encriptar valor antes de salvar
    encryptedValue, err := encryption.Encrypt(req.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar credencial"})
        return
    }

    cred := model.Credential{
        ID:     uuid.New().String(),
        Name:   req.Name,
        Value:  encryptedValue,
        Type:   req.Type,
        UserID: userID,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar credencial"})
        return
    }

    // Retornar sem o valor encriptado por segurança
    cred.Value = "***"
    c.JSON(http.StatusCreated, cred)
}

func (h *CredentialHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    // Desencriptar valor
    decryptedValue, err := encryption.Decrypt(cred.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao desencriptar"})
        return
    }
    cred.Value = decryptedValue

    c.JSON(http.StatusOK, cred)
}

func (h *CredentialHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    var creds []model.Credential
    h.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&creds)

    // Mascarar valores na listagem
    for i := range creds {
        creds[i].Value = "***"
    }

    c.JSON(http.StatusOK, gin.H{"credentials": creds})
}

func (h *CredentialHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    var req struct {
        Name  *string `json:"name"`
        Value *string `json:"value"`
        Type  *string `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        cred.Name = *req.Name
    }
    if req.Value != nil {
        encryptedValue, err := encryption.Encrypt(*req.Value)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar"})
            return
        }
        cred.Value = encryptedValue
    }
    if req.Type != nil {
        cred.Type = *req.Type
    }

    h.db.Save(&cred)
    c.JSON(http.StatusOK, gin.H{"message": "credencial actualizada"})
}

func (h *CredentialHandler) Delete(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    result := h.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Credential{})
    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "credencial eliminada"})
}
```

**Regra importante: nunca retornar o valor encriptado**

Na listagem, retornamos `"***"` em vez do valor real. Só o endpoint GET individual retorna o valor desencriptado, e mesmo assim apenas para o próprio utilizador.

---

## 8. Orquestrador de Workflows

Esta é a **parte mais importante** do sistema. O orquestrador é quem realmente executa o workflow.

### internal/orchestrator/topo_sort.go

**Ordenação Topológica** - Determina a ordem correta de execução dos nodes.

```go
package orchestrator

import "errors"

var ErrCycleDetected = errors.New("ciclo detectado no workflow")

// TopologicalSort ordena nodes baseado nas connections
// Retorna a ordem correta de execução
func TopologicalSort(nodes []NodeData, connections []ConnectionData) ([]NodeData, error) {
    if len(nodes) == 0 {
        return nil, nil
    }

    // Construir grafo de adjacência e grau de entrada
    adjacency := make(map[string][]string)    // from -> [to1, to2]
    inDegree := make(map[string]int)          // node -> quantos nodes apontam para ele

    for _, node := range nodes {
        adjacency[node.ID] = []string{}
        inDegree[node.ID] = 0
    }

    for _, conn := range connections {
        adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
        inDegree[conn.ToNodeID]++
    }

    // Filas: nodes com grau de entrada 0 (sem dependências)
    var queue []string
    for _, node := range nodes {
        if inDegree[node.ID] == 0 {
            queue = append(queue, node.ID)
        }
    }

    // BFS - Processar fila
    nodeMap := make(map[string]NodeData)
    for _, node := range nodes {
        nodeMap[node.ID] = node
    }

    var sorted []NodeData
    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]
        sorted = append(sorted, nodeMap[current])

        for _, neighbor := range adjacency[current] {
            inDegree[neighbor]--
            if inDegree[neighbor] == 0 {
                queue = append(queue, neighbor)
            }
        }
    }

    // Se nem todos os nodes foram processados, há um ciclo
    if len(sorted) != len(nodes) {
        return nil, ErrCycleDetected
    }

    return sorted, nil
}

// Tipos de dados para o sort
type NodeData struct {
    ID   string
    Type string
    Data map[string]any
}

type ConnectionData struct {
    FromNodeID string
    ToNodeID   string
}
```

**Por que ordenação topológica?**

Se temos: `A  ->  B  ->  C`, não podemos executar C antes de B, nem B antes de A. A ordenação topológica garante que cada node é executado depois de todos os seus inputs.

**Algoritmo: BFS com grau de entrada (Kahn's Algorithm)**

```
1. Contar quantos nodes apontam para cada node (in-degree)
2. Começar pelos nodes com in-degree 0 (sem dependências)
3. Para cada node processado, diminuir in-degree dos seus vizinhos
4. Quando in-degree = 0, adicionar à fila
5. Se sobraram nodes, há um ciclo (impossível executar)
```

### internal/orchestrator/engine.go

```go
package orchestrator

import (
    "context"
    "fmt"
    "log"
    "github.com/seuusuario/workflow-backend/internal/realtime"
)

// WorkflowContext - O "sangue" que passa entre nodes
// Cada node recebe este map e adiciona seus resultados
type WorkflowContext = map[string]any

// Executor - Função que executa um tipo específico de node
type Executor func(ctx context.Context, params ExecutorParams) (WorkflowContext, error)

// ExecutorParams - Parâmetros passados para cada executor
type ExecutorParams struct {
    NodeID     string
    NodeType   string
    Data       map[string]any      // Config do node (endpoint, method, etc)
    UserID     uint
    Context    WorkflowContext     // Dados dos nodes anteriores
    WorkflowID string
    SSEHub     *realtime.Hub      // Para enviar updates em tempo real
}

// Engine - Motor de orquestração
type Engine struct {
    executors map[string]Executor  // Mapa tipo -> executor
}

// NewEngine - Cria um novo motor
func NewEngine() *Engine {
    return &Engine{
        executors: make(map[string]Executor),
    }
}

// Register - Registra um executor para um tipo de node
func (e *Engine) Register(nodeType string, executor Executor) {
    e.executors[nodeType] = executor
}

// Execute - Executa o workflow completo
func (e *Engine) Execute(
    ctx context.Context,
    workflowID string,
    nodes []NodeData,
    connections []ConnectionData,
    userID uint,
    sseHub *realtime.Hub,
) (WorkflowContext, error) {

    // 1. Ordenar nodes topologicamente
    sorted, err := TopologicalSort(nodes, connections)
    if err != nil {
        return nil, fmt.Errorf("falha ao ordenar nodes: %w", err)
    }

    // 2. Context inicial (vazio)
    wfContext := make(WorkflowContext)

    // 3. Executar cada node na ordem
    for _, node := range sorted {
        executor, ok := e.executors[node.Type]
        if !ok {
            log.Printf("Aviso: sem executor para tipo %s, ignorando", node.Type)
            continue
        }

        // Enviar evento "loading" via SSE
        sseHub.Broadcast(realtime.Event{
            Type:   "node-status",
            NodeID: node.ID,
            Status: "loading",
        })

        log.Printf("Executando node %s (tipo: %s)", node.ID, node.Type)

        // Executar o node
        params := ExecutorParams{
            NodeID:     node.ID,
            NodeType:   node.Type,
            Data:       node.Data,
            UserID:     userID,
            Context:    wfContext,
            WorkflowID: workflowID,
            SSEHub:     sseHub,
        }

        newContext, err := executor(ctx, params)
        if err != nil {
            // Enviar evento "error" via SSE
            sseHub.Broadcast(realtime.Event{
                Type:   "node-status",
                NodeID: node.ID,
                Status: "error",
            })
            return nil, fmt.Errorf("falha no node %s: %w", node.ID, err)
        }

        // Merge do resultado no context
        // Cada executor retorna apenas o que adicionou
        for k, v := range newContext {
            wfContext[k] = v
        }

        // Enviar evento "success" via SSE
        sseHub.Broadcast(realtime.Event{
            Type:   "node-status",
            NodeID: node.ID,
            Status: "success",
        })

        log.Printf("Node %s executado com sucesso", node.ID)
    }

    return wfContext, nil
}
```

**Por que cada executor retorna um novo map em vez de modificar o context diretamente?**

Isolamento. Cada executor só sabe do seu próprio output. Se modificasse o context diretamente, um executor poderia acidentalmente sobrescrever dados de outro. Retornar um map novo garante que só os dados do executor são adicionados.

---

## 8.1 Maquina de Estados Formal

### Modelo de Estados

`
                    +-----------------+
                    |     QUEUED      | <-- Job submetido a fila
                    +--------+--------+
                             | Worker pega o job
                             v
                    +-----------------+
                    |    RUNNING      | <-- A executar nodes
                    +--------+--------+
                             |
                +------------+------------+
                v            v            v
         +----------+  +----------+  +----------+
         | SUCCESS  |  |  FAILED  |  | CANCELLED|
         | (final)  |  | (final)  |  | (final)  |
         +----------+  +----+-----+  +----------+
                            |
                      retries > 0?
                      +-----+-----+
                     sim         nao
                      |           |
                      v           v
               +----------+  +----------+
               | RETRYING |  |  FAILED  |
               +----+-----+  | (final)  |
                    |         +----------+
                    v
             +----------+
             | RUNNING  | (tenta novamente)
             +----------+

         +----------+
         |  PAUSED  | <-- Pausado pelo utilizador
         +----------+
`

### internal/orchestrator/state_machine.go

`go
package orchestrator

import (
    "fmt"
    "time"
)

// ExecutionStatus - Estados possiveis de uma execucao
type ExecutionStatus string

const (
    StatusQueued    ExecutionStatus = "QUEUED"
    StatusRunning   ExecutionStatus = "RUNNING"
    StatusPaused    ExecutionStatus = "PAUSED"
    StatusRetrying  ExecutionStatus = "RETRYING"
    StatusSuccess   ExecutionStatus = "SUCCESS"
    StatusFailed    ExecutionStatus = "FAILED"
    StatusCancelled ExecutionStatus = "CANCELLED"
)

// Transicoes validas
var validTransitions = map[ExecutionStatus][]ExecutionStatus{
    StatusQueued:    {StatusRunning, StatusCancelled},
    StatusRunning:   {StatusSuccess, StatusFailed, StatusRetrying, StatusCancelled},
    StatusPaused:    {StatusRunning, StatusCancelled},
    StatusRetrying:  {StatusRunning, StatusFailed},
}

// IsTerminal - Verifica se o estado e final
func (s ExecutionStatus) IsTerminal() bool {
    return s == StatusSuccess || s == StatusFailed || s == StatusCancelled
}

// CanTransitionTo - Verifica se a transicao e valida
func (s ExecutionStatus) CanTransitionTo(next ExecutionStatus) bool {
    allowed, ok := validTransitions[s]
    if !ok {
        return false
    }
    for _, valid := range allowed {
        if valid == next {
            return true
        }
    }
    return false
}

// StateMachine - Maquina de estados para execucoes
type StateMachine struct {
    ExecutionID string
    Status      ExecutionStatus
    RetryCount  int
    MaxRetries  int
    LastError   string
    StartedAt   *time.Time
    UpdatedAt   time.Time
}

// NewStateMachine - Cria nova maquina de estados
func NewStateMachine(executionID string, maxRetries int) *StateMachine {
    now := time.Now()
    return &StateMachine{
        ExecutionID: executionID,
        Status:      StatusQueued,
        MaxRetries:  maxRetries,
        StartedAt:   nil,
        UpdatedAt:   now,
    }
}

// Transition - Executa transicao de estado
func (sm *StateMachine) Transition(next ExecutionStatus, errMsg string) error {
    if !sm.Status.CanTransitionTo(next) {
        return fmt.Errorf("transicao invalida: %s -> %s", sm.Status, next)
    }

    now := time.Now()
    sm.Status = next
    sm.UpdatedAt = now

    if next == StatusRunning && sm.StartedAt == nil {
        sm.StartedAt = &now
    }

    if errMsg != "" {
        sm.LastError = errMsg
    }

    if next == StatusRetrying {
        sm.RetryCount++
    }

    return nil
}

// ShouldRetry - Verifica se deve tentar novamente
func (sm *StateMachine) ShouldRetry() bool {
    return sm.Status == StatusRetrying && sm.RetryCount < sm.MaxRetries
}

// ToFailed - Transicao final para falha
func (sm *StateMachine) ToFailed(errMsg string) {
    sm.Status = StatusFailed
    sm.LastError = errMsg
    sm.UpdatedAt = time.Now()
}

// ToSuccess - Transicao final para sucesso
func (sm *StateMachine) ToSuccess() {
    sm.Status = StatusSuccess
    sm.UpdatedAt = time.Now()
}

// ToCancelled - Transicao para cancelado
func (sm *StateMachine) ToCancelled() {
    sm.Status = StatusCancelled
    sm.UpdatedAt = time.Now()
}
`

### Uso no orquestrador

`go
func (e *Engine) Execute(ctx context.Context, execID string, ...) (WorkflowContext, error) {
    sm := NewStateMachine(execID, 3)

    // QUEUED -> RUNNING
    if err := sm.Transition(StatusRunning, ""); err != nil {
        return nil, err
    }
    e.updateExecutionStatus(execID, sm)

    for _, node := range sorted {
        newContext, err := executor(ctx, params)

        if err != nil {
            // RUNNING -> RETRYING
            sm.Transition(StatusRetrying, err.Error())
            e.updateExecutionStatus(execID, sm)

            if sm.ShouldRetry() {
                // RETRYING -> RUNNING
                sm.Transition(StatusRunning, "")
                e.updateExecutionStatus(execID, sm)
                // ... retry logic
            } else {
                // RETRYING -> FAILED
                sm.ToFailed(err.Error())
                e.updateExecutionStatus(execID, sm)
                return nil, err
            }
        }
    }

    // RUNNING -> SUCCESS
    sm.ToSuccess()
    e.updateExecutionStatus(execID, sm)

    return finalContext, nil
}
`

---

## 8.2 Recuperacao Automatica com Integridade

### O problema

`
1. Utilizador executa workflow
2. Worker comeca a processar (status: RUNNING)
3. SERVIDOR CAI (crash, restart, deploy)
4. Execucao ficou com status "RUNNING" para sempre
5. Utilizador ve "em execucao" mas nada acontece
`

### A solucao: Recovery Agent

`go
// internal/orchestrator/recovery.go

package orchestrator

import (
    "context"
    "log"
    "time"
    "gorm.io/gorm"
)

// RecoveryAgent - Agente de recuperacao automatica
type RecoveryAgent struct {
    db       *gorm.DB
    pool     *WorkerPool
    interval time.Duration
    stopped  bool
}

func NewRecoveryAgent(db *gorm.DB, pool *WorkerPool) *RecoveryAgent {
    return &RecoveryAgent{
        db:       db,
        pool:     pool,
        interval: 30 * time.Second,
    }
}

// Start - Inicia o agente
func (r *RecoveryAgent) Start() {
    go func() {
        ticker := time.NewTicker(r.interval)
        defer ticker.Stop()
        log.Println("Recovery agent iniciado")

        for range ticker.C {
            if r.stopped { return }
            r.RecoverStuckExecutions()
        }
    }()
}

// Stop - Para o agente
func (r *RecoveryAgent) Stop() { r.stopped = true }

// RecoverStuckExecutions - Detecta e recupera execucoes interrompidas
func (r *RecoveryAgent) RecoverStuckExecutions() {
    ctx := context.Background()
    threshold := time.Now().Add(-5 * time.Minute)

    var stuckExecutions []Execution
    r.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
        Find(&stuckExecutions)

    if len(stuckExecutions) == 0 { return }

    log.Printf("Recovery: encontradas %d execucoes interrompidas", len(stuckExecutions))

    for _, exec := range stuckExecutions {
        r.recoverExecution(exec)
    }
}

// recoverExecution - Recupera uma execucao
func (r *RecoveryAgent) recoverExecution(exec Execution) {
    ctx := context.Background()
    log.Printf("Recovery: a recuperar execucao %s", exec.ID)

    // 1. Verificar integridade
    checker := NewIntegrityChecker(r.db)
    ok, reason := checker.CheckExecutionIntegrity(ctx, exec.ID)
    if !ok {
        log.Printf("Recovery: integridade falhou - %s", reason)
        r.markAsFailed(exec.ID, reason)
        return
    }

    // 2. Re-submeter para a fila
    submitted := r.pool.Submit(Job{
        ExecutionID: exec.ID,
        WorkflowID:  exec.WorkflowID,
        UserID:      exec.UserID,
        Callback: func(ctx context.Context) {
            // Re-executar - engine verifica idempotencia
        },
    })

    if submitted {
        log.Printf("Recovery: execucao %s re-submetida", exec.ID)
    } else {
        r.markAsFailed(exec.ID, "Fila cheia durante recuperacao")
    }
}

// markAsFailed - Marca execucao como falhada
func (r *RecoveryAgent) markAsFailed(execID, reason string) {
    r.db.Model(&Execution{}).Where("id = ?", execID).Updates(map[string]any{
        "status":       "FAILED",
        "error":        reason,
        "completed_at": time.Now(),
        "updated_at":   time.Now(),
    })
}
`

### IntegrityChecker - Verificacao de integridade

`go
// internal/orchestrator/integrity.go

package orchestrator

import (
    "context"
    "log"
    "time"
    "gorm.io/gorm"
)

// IntegrityChecker - Verifica integridade dos dados
type IntegrityChecker struct {
    db *gorm.DB
}

func NewIntegrityChecker(db *gorm.DB) *IntegrityChecker {
    return &IntegrityChecker{db: db}
}

// CheckExecutionIntegrity - Verifica se uma execucao e recuperavel
func (ic *IntegrityChecker) CheckExecutionIntegrity(ctx context.Context, execID string) (bool, string) {
    var exec Execution
    if err := ic.db.First(&exec, "id = ?", execID).Error; err != nil {
        return false, "Execucao nao encontrada"
    }

    // Verificar 1: Workflow ainda existe?
    var workflow Workflow
    if err := ic.db.First(&workflow, "id = ?", exec.WorkflowID).Error; err != nil {
        return false, "Workflow associado nao existe"
    }

    // Verificar 2: Nodes do workflow ainda existem?
    var nodeCount int64
    ic.db.Model(&Node{}).Where("workflow_id = ?", exec.WorkflowID).Count(&nodeCount)
    if nodeCount == 0 {
        return false, "Workflow nao tem nodes"
    }

    // Verificar 3: Execucao nao esta num estado terminal
    if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
        return false, "Execucao ja esta num estado final"
    }

    return true, "OK"
}

// RepairOrphanedExecutions - Marca execucoes orfas como falhadas
func (ic *IntegrityChecker) RepairOrphanedExecutions(ctx context.Context) {
    threshold := time.Now().Add(-10 * time.Minute)

    var orphaned []Execution
    ic.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
        Find(&orphaned)

    for _, exec := range orphaned {
        ic.db.Model(&exec).Updates(map[string]any{
            "status":       "FAILED",
            "error":        "Execucao interrompida - recuperacao automatica falhou",
            "completed_at": time.Now(),
        })
        log.Printf("Integrity: execucao %s marcada como falhada (orfa)", exec.ID)
    }
}
`

### Integracao no main.go

`go
func main() {
    // ... setup normal ...

    pool := orchestrator.NewWorkerPool(10, 100)
    pool.Start()
    defer pool.Stop()

    recovery := orchestrator.NewRecoveryAgent(db, pool)
    recovery.Start()
    defer recovery.Stop()

    integrity := orchestrator.NewIntegrityChecker(db)

    // Na inicializacao: verificar integridade e recuperar
    integrity.RepairOrphanedExecutions(ctx)
    recovery.RecoverStuckExecutions()

    // ... resto do setup ...
}
`

### Cenarios de recuperacao

| Cenario | O que acontece | Resultado |
|---------|---------------|-----------|
| Servidor crasha durante step 2 | Step 1 e 2 ficam no Redis | Retoma do step 3 |
| Servidor crasha entre steps | Step 1 fica no Redis | Retoma do step 2 |
| Servidor crasha antes de comecar | Job fica na fila Redis | Worker pega e executa |
| Workflow apagado durante execucao | Integrity check falha | Marca como FAILED |
| Todos os nodes apagados | Integrity check falha | Marca como FAILED |
| Fila cheia durante recovery | Submit retorna false | Marca como FAILED |
| Execucao ja completou mas status nao atualizou | Detecta estado inconsistente | Corrige status |

### Garantias de integridade (ACID)

1. **Atomicidade** - Ou a recuperacao funciona toda ou nada e alterado
2. **Consistencia** - So recupera execucoes cujo workflow e nodes ainda existem
3. **Isolamento** - Cada execucao e recuperada independentemente
4. **Durabilidade** - Resultados ficam no Redis (temporario) e Postgres (permanente)

---

## 9. Redis - Fila de Jobs e Estado dos Steps

### Dependencia

`ash
go get github.com/redis/go-redis/v9
`

### docker-compose.yml

`yaml
services:
  postgres:
    image: postgres:16-alpine
    # ... igual

  redis:
    image: redis:7-alpine
    container_name: workflow-redis
    ports:
      - "6379:6379"
    volumes:
      - redisdata:/data
    restart: unless-stopped

volumes:
  pgdata:
  redisdata:
`

### Arquitectura Redis + Postgres

`
DURANTE EXECUCAO:
  Redis  -> step results (rapido, temporario, TTL 1h)
  Redis  -> fila de jobs (persistente)
  Redis  -> lock anti-duplicatas
  Redis  -> metricas

QUANDO TERMINA:
  Postgres -> resultado final permanente
  Redis    -> cleanup dos step results
`

### internal/redis/client.go

`go
package redis

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/redis/go-redis/v9"
)

var Client *redis.Client

func Init(addr string) {
    Client = redis.NewClient(&redis.Options{
        Addr:     addr,
        PoolSize: 20,
    })
    if err := Client.Ping(context.Background()).Err(); err != nil {
        panic(fmt.Sprintf("Redis falhou: %v", err))
    }
}

// === FILA DE JOBS ===

type Job struct {
    ExecutionID string json:"execution_id"
    WorkflowID  string json:"workflow_id"
    UserID      uint   json:"user_id"
}

func EnqueueJob(ctx context.Context, job Job) error {
    data, _ := json.Marshal(job)
    return Client.RPush(ctx, "workflow:jobs", data).Err()
}

func DequeueJob(ctx context.Context) (*Job, error) {
    result, err := Client.BLPop(ctx, 0, "workflow:jobs").Result()
    if err != nil { return nil, err }
    var job Job
    json.Unmarshal([]byte(result[1]), &job)
    return &job, nil
}

func QueueSize(ctx context.Context) int64 {
    size, _ := Client.LLen(ctx, "workflow:jobs").Result()
    return size
}

// === ESTADO DOS STEPS ===

type StepState struct {
    NodeID   string         json:"node_id"
    Output   map[string]any json:"output"
    Status   string         json:"status"
    Duration int64          json:"duration_ms"
}

func SaveStepState(ctx context.Context, execID, nodeID string, state StepState) error {
    key := fmt.Sprintf("step:%s:%s", execID, nodeID)
    data, _ := json.Marshal(state)
    return Client.Set(ctx, key, data, 1*time.Hour).Err() // TTL 1 hora
}

func GetStepState(ctx context.Context, execID, nodeID string) (*StepState, error) {
    key := fmt.Sprintf("step:%s:%s", execID, nodeID)
    data, err := Client.Get(ctx, key).Result()
    if err == redis.Nil { return nil, nil }
    if err != nil { return nil, err }
    var state StepState
    json.Unmarshal([]byte(data), &state)
    return &state, nil
}

func CleanupStepStates(ctx context.Context, execID string) {
    pattern := fmt.Sprintf("step:%s:*", execID)
    iter := Client.Scan(ctx, 0, pattern, 100).Iterator()
    for iter.Next(ctx) {
        Client.Del(ctx, iter.Val())
    }
}

// === LOCK ===

func AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
    return Client.SetNX(ctx, "lock:"+key, "1", ttl).Result()
}

func ReleaseLock(ctx context.Context, key string) {
    Client.Del(ctx, "lock:"+key)
}

// === METRICAS ===

func IncrMetric(ctx context.Context, name string) {
    today := time.Now().Format("2006-01-02")
    key := fmt.Sprintf("metrics:%s:%s", name, today)
    Client.Incr(ctx, key)
    Client.Expire(ctx, key, 30*24*time.Hour)
}

func GetMetric(ctx context.Context, name string) int64 {
    today := time.Now().Format("2006-01-02")
    key := fmt.Sprintf("metrics:%s:%s", name, today)
    val, _ := Client.Get(ctx, key).Int64()
    return val
}
`

### Uso no Orquestrador

`go
func (e *Engine) Execute(ctx context.Context, execID string, ...) (WorkflowContext, error) {
    // Lock
    acquired, _ := redis.AcquireLock(ctx, execID, 5*time.Minute)
    if !acquired { return nil, fmt.Errorf("ja em execucao") }
    defer redis.ReleaseLock(ctx, execID)

    for _, node := range sorted {
        // Verificar idempotencia
        cached, _ := redis.GetStepState(ctx, execID, node.ID)
        if cached != nil && cached.Status == "success" {
            // Usar cache, nao executar
            for k, v := range cached.Output { wfContext[k] = v }
            continue
        }

        // Executar
        start := time.Now()
        newContext, err := executor(ctx, params)
        duration := time.Since(start).Milliseconds()

        // Guardar no Redis (rapido)
        redis.SaveStepState(ctx, execID, node.ID, StepState{
            NodeID: node.ID, Output: newContext, 
            Status: "success", Duration: duration,
        })
        redis.IncrMetric(ctx, "nodes:executed")
    }

    // Guardar resultado FINAL no Postgres (permanente)
    outputBytes, _ := json.Marshal(finalContext)
    execution.Status = "SUCCESS"
    execution.Output = outputBytes
    e.db.Save(&execution)

    // Limpar Redis
    redis.CleanupStepStates(ctx, execID)
    redis.IncrMetric(ctx, "workflows:executed")

    return finalContext, nil
}
`

### Comparacao

| Operacao | So Postgres | Redis + Postgres |
|----------|-------------|------------------|
| Guardar step result | INSERT (~5ms) | SET Redis (~0.1ms) |
| Idempotencia check | SELECT (~3ms) | GET Redis (~0.1ms) |
| Fila de jobs | Go channel (perde) | Redis BLPOP (persiste) |
| Resultado final | UPDATE Postgres | Mantem igual |
| Cleanup | Nao existia | DEL Redis (~0.1ms) |

### O que fica onde

| Dados | Redis | Postgres | Motivo |
|-------|-------|----------|--------|
| Job queue | SIM | NAO | Persistente, rapido |
| Step results | SIM (TTL 1h) | NAO | Temporario, rapido |
| Lock execucao | SIM | NAO | TTL automatico |
| Metricas | SIM | NAO | Contadores rapidos |
| Execution final | NAO | SIM | Permanente |
| Execution logs | NAO | SIM | Historico |
| Credenciais | NAO | SIM | Permanente |
| Workflows | NAO | SIM | Permanente |

---

## 10. Worker Pool - Controle de Goroutines

### O problema sem pool

```go
// Cada execute cria uma goroutine sem limite
go func() {
    h.engine.Execute(...)
}()

// 1000 requests simultâneos = 1000 goroutines
// Cada uma pode fazer requests HTTP, usar memória, etc.
// Resultado: OOM (Out of Memory) ou crash
```

### A solução: Worker Pool

```go
// internal/orchestrator/pool.go

package orchestrator

import (
    "context"
    "log"
    "sync"
)

// Job - Uma execução de workflow a processar
type Job struct {
    ExecutionID string
    WorkflowID  string
    UserID      uint
    Callback    func(ctx context.Context) // O que executar
}

// WorkerPool - Pool de workers para processar jobs
type WorkerPool struct {
    jobs    chan Job
    workers int
    quit    chan bool
    wg      sync.WaitGroup
}

// NewWorkerPool - Cria uma pool com N workers
func NewWorkerPool(workers int, queueSize int) *WorkerPool {
    return &WorkerPool{
        jobs:    make(chan Job, queueSize),
        workers: workers,
        quit:    make(chan bool),
    }
}

// Start - Inicia todos os workers
func (p *WorkerPool) Start() {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker(i)
    }
    log.Printf("Worker pool iniciada: %d workers, fila de %d jobs", 
        p.workers, cap(p.jobs))
}

// Stop - Para todos os workers (graceful shutdown)
func (p *WorkerPool) Stop() {
    close(p.quit)
    p.wg.Wait()
    log.Println("Worker pool parada")
}

// Submit - Envia um job para a fila
func (p *WorkerPool) Submit(job Job) bool {
    select {
    case p.jobs <- job:
        return true
    default:
        // Fila cheia - job recusado
        log.Printf("Fila cheia, job recusado: %s", job.ExecutionID)
        return false
    }
}

// Stats - Retorna estatísticas da pool
func (p *WorkerPool) Stats() map[string]int {
    return map[string]int{
        "workers":   p.workers,
        "queue_size": cap(p.jobs),
        "queue_used": len(p.jobs),
    }
}

// worker - Loop de cada worker
func (p *WorkerPool) worker(id int) {
    defer p.wg.Done()
    
    for {
        select {
        case job := <-p.jobs:
            log.Printf("Worker %d processando execution %s", id, job.ExecutionID)
            
            ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
            job.Callback(ctx)
            cancel()
            
            log.Printf("Worker %d concluiu execution %s", id, job.ExecutionID)
            
        case <-p.quit:
            log.Printf("Worker %d parando", id)
            return
        }
    }
}
```

### Como usar no handler

```go
// No main.go
pool := orchestrator.NewWorkerPool(
    10,  // 10 workers (execuções simultâneas)
    100, // Fila de até 100 jobs pendentes
)
pool.Start()
defer pool.Stop()

// No handler
func (h *ExecuteHandler) Execute(c *gin.Context) {
    // Criar execution record
    execution := model.Execution{Status: "RUNNING"}
    h.db.Create(&execution)

    // Submeter para a pool (NÃƒO criar goroutine direta)
    submitted := h.pool.Submit(orchestrator.Job{
        ExecutionID: execution.ID,
        WorkflowID:  workflowID,
        UserID:      userID,
        Callback: func(ctx context.Context) {
            // Executar workflow aqui
            output, err := h.engine.Execute(ctx, ...)
            // Actualizar execution no banco
        },
    })

    if !submitted {
        // Fila cheia
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "error": "sistema ocupado, tente novamente",
        })
        return
    }

    c.JSON(http.StatusAccepted, gin.H{
        "execution_id": execution.ID,
        "status":       "QUEUED", // Não RUNNING - ainda não começou
    })
}
```

### Configuração recomendada

| Ambiente | Workers | Queue Size | Justificação |
|----------|---------|------------|--------------|
| Desenvolvimento | 2-5 | 10 | Poucos utilizadores |
| Produção pequena | 10-20 | 100 | 10-50 utilizadores |
| Produção média | 50-100 | 500 | 100-500 utilizadores |
| Produção grande | 100+ | 1000+ | Mais de 500 utilizadores |

### O que acontece quando a fila enche

```
Utilizador clica "Execute"
    ->
Handler tenta submeter job
    ->
Fila cheia (100 jobs pendentes)
    ->
Handler responde 503: "sistema ocupado"
    ->
Frontend mostra: "Sistema ocupado, tente novamente em alguns segundos"
```

### Como o utilizador vê o estado

```typescript
// Estado da execução pode ser:
type ExecutionStatus = 
  | "QUEUED"    // Na fila, esperando worker
  | "RUNNING"   // Worker processando
  | "SUCCESS"   // Concluído com sucesso
  | "FAILED"    // Falhou

// Frontend pode mostrar:
if (status === "QUEUED") {
  // "Na fila... posição: 3 de 10"
}
if (status === "RUNNING") {
  // Mostrar nodes a executar
}
```

### Métricas para monitorização

```go
// Expor métricas via endpoint
r.GET("/api/metrics", func(c *gin.Context) {
    stats := pool.Stats()
    c.JSON(http.StatusOK, gin.H{
        "workers":    stats["workers"],
        "queue_used": stats["queue_used"],
        "queue_size": stats["queue_size"],
        "load":       float64(stats["queue_used"]) / float64(stats["queue_size"]) * 100,
    })
})
```

**Resumo: Pool = Controle**

| Sem Pool | Com Pool |
|----------|----------|
| Goroutines ilimitadas | Máximo N workers |
| Memória pode explodir | Memória controlada |
| Sem fila | Fila com limite |
| 503 não possível | 503 quando saturado |
| Sem métricas | Métricas de carga |

---

## 10. Template Engine (stdlib Go)

Usamos `text/template` do Go. Sem customizações, sem bugs.

### pkg/template/template.go

```go
package template

import (
    "bytes"
    "text/template"
    "fmt"
)

// Render processa um template com os dados do context
// Suporta: {{variable}}, {{variable.field}}, {{index .array 0}}
func Render(templateStr string, context map[string]any) (string, error) {
    if templateStr == "" {
        return "", nil
    }

    // Criar template com a função "json" disponível
    funcMap := template.FuncMap{
        "json": func(v any) string {
            bytes, _ := json.Marshal(v)
            return string(bytes)
        },
    }

    tmpl, err := template.New("expr").Funcs(funcMap).Parse(templateStr)
    if err != nil {
        return "", fmt.Errorf("template inválido: %w", err)
    }

    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, context); err != nil {
        return "", fmt.Errorf("falha ao executar template: %w", err)
    }

    return buf.String(), nil
}

// ExtractVariables retorna nomes das variáveis disponíveis
func ExtractVariables(context map[string]any) []string {
    var vars []string
    for k := range context {
        vars = append(vars, k)
    }
    return vars
}
```

### Como usar o template

```go
context := map[string]any{
    "users": map[string]any{
        "httpResponse": map[string]any{
            "status": 200,
            "data": []any{
                map[string]any{"id": float64(1), "name": "John"},
                map[string]any{"id": float64(2), "name": "Jane"},
            },
        },
    },
}

// Acesso direto a campo
result, _ := template.Render("https://api.com/users/{{index .users.httpResponse.data 0}}/posts", context)
// Result: "https://api.com/users/1/posts"

// Acesso a campo aninhado
result, _ = template.Render("Nome: {{index .users.httpResponse.data 0 .name}}", context)
// Result: "Nome: John"

// JSON stringify
result, _ = template.Render("{{json .users.httpResponse.data}}", context)
// Result: "[{\"id\":1,\"name\":\"John\"},{\"id\":2,\"name\":\"Jane\"}]"
```

### Sintaxe do template Go

```
{{.variable}}                     ->  Valor direto
{{.variable.field}}               ->  Campo aninhado
{{index .array 0}}                ->  Primeiro elemento do array
{{index .array 0 "field"}}        ->  Campo do primeiro elemento
{{json .variable}}                ->  JSON stringify
{{if .condition}}sim{{else}}não{{end}}   ->  Condicional
{{range .items}}{{.name}}{{end}}  ->  Loop
```

**Por que isto é melhor que o engine custom?**

1. **Zero bugs** - Ã‰ a stdlib do Go, testada por milhões de projetos
2. **Zero código** - Não precisamos manter engine custom
3. **Zero dependências** - Não precisa de pacotes externos
4. **Syntax familiar** - Qualquer developer Go já conhece

---

## 11. Executores de Nodes

### internal/orchestrator/executors/registry.go

```go
package executors

import "github.com/seuusuario/workflow-backend/internal/orchestrator"

// Registry - Mapa global de executores
// Cada node type mapeia para uma função executora
var Registry = map[string]orchestrator.Executor{}

// Register - Adiciona um executor ao registry
func Register(nodeType string, executor orchestrator.Executor) {
    Registry[nodeType] = executor
}
```

### internal/orchestrator/executors/manual_trigger.go

```go
package executors

import (
    "context"
    "github.com/seuusuario/workflow-backend/internal/orchestrator"
)

// ManualTrigger - Ponto de entrada do workflow
// Não faz nada além de passar o context adiante
func ManualTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    // O manual trigger simplesmente retorna o context vazio (ou com dados iniciais)
    // Não precisa de fazer nada - é o ponto de partida
    return params.Context, nil
}
```

**Por que o Manual Trigger não faz nada?**

O Manual Trigger é apenas o ponto de entrada. Quando o utilizador clica "Execute", o orquestrador começa por ele. O context inicial é vazio `{}`, e o trigger passa isso adiante para o próximo node.

### internal/orchestrator/executors/http_request.go

```go
package executors

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "github.com/seuusuario/workflow-backend/internal/orchestrator"
    "github.com/seuusuario/workflow-backend/internal/model"
    "github.com/seuusuario/workflow-backend/pkg/encryption"
    "github.com/seuusuario/workflow-backend/pkg/template"
    "gorm.io/gorm"
)

// HttpRequestData - Configuração do node HTTP Request
// Vem do campo "data" do node no banco
type HttpRequestData struct {
    Endpoint     string `json:"endpoint"`     // URL com templates
    Method       string `json:"method"`       // GET, POST, PUT, DELETE
    Body         string `json:"body"`         // Body com templates (para POST/PUT)
    VariableName string `json:"variableName"` // Nome da variável no context
    CredentialID string `json:"credentialId"` // ID da credencial (opcional)
}

// HttpRequest - Executa uma requisição HTTP
func HttpRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    // 1. Extrair config do node
    dataBytes, _ := json.Marshal(params.Data)
    var data HttpRequestData
    if err := json.Unmarshal(dataBytes, &data); err != nil {
        return nil, fmt.Errorf("config inválida: %w", err)
    }

    // 2. Validar
    if data.Endpoint == "" {
        return nil, fmt.Errorf("endpoint é obrigatório")
    }
    if data.VariableName == "" {
        data.VariableName = "httpRequest"
    }

    // 3. Renderizar template do endpoint
    endpoint, err := template.Render(data.Endpoint, params.Context)
    if err != nil {
        return nil, fmt.Errorf("falha ao renderizar endpoint: %w", err)
    }

    // 4. Determinar método
    method := strings.ToUpper(data.Method)
    if method == "" {
        method = "GET"
    }

    // 5. Preparar body (se POST/PUT/PATCH)
    var bodyReader io.Reader
    if method == "POST" || method == "PUT" || method == "PATCH" {
        if data.Body != "" {
            renderedBody, err := template.Render(data.Body, params.Context)
            if err != nil {
                return nil, fmt.Errorf("falha ao renderizar body: %w", err)
            }
            bodyReader = bytes.NewBufferString(renderedBody)
        }
    }

    // 6. Criar request
    req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
    if err != nil {
        return nil, fmt.Errorf("falha ao criar request: %w", err)
    }

    // 7. Headers
    if method == "POST" || method == "PUT" || method == "PATCH" {
        req.Header.Set("Content-Type", "application/json")
    }

    // 8. Adicionar credencial (se fornecida)
    if data.CredentialID != "" && params.DB != nil {
        var cred model.Credential
        if err := params.DB.Where("id = ? AND user_id = ?", data.CredentialID, params.UserID).First(&cred).Error; err == nil {
            decryptedValue, err := encryption.Decrypt(cred.Value)
            if err == nil {
                req.Header.Set("Authorization", "Bearer "+decryptedValue)
            }
        }
    }

    // 9. Executar request
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("falha ao executar request: %w", err)
    }
    defer resp.Body.Close()

    // 10. Ler resposta
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("falha ao ler resposta: %w", err)
    }

    // 11. Tentar parsear como JSON
    var responseData any
    if err := json.Unmarshal(respBody, &responseData); err != nil {
        responseData = string(respBody)
    }

    // 12. Montar resultado
    result := map[string]any{
        "httpResponse": map[string]any{
            "status":     resp.StatusCode,
            "statusText": resp.Status,
            "data":       responseData,
        },
    }

    // 13. Criar novo context com o resultado
    newContext := make(orchestrator.WorkflowContext)
    for k, v := range params.Context {
        newContext[k] = v
    }
    newContext[data.VariableName] = result

    return newContext, nil
}
```

**Fluxo detalhado do HTTP Request:**

```
1. Lê config: { endpoint: "https://api.com/{{users.id}}", method: "GET", variableName: "userDetails" }
2. Renderiza template: "https://api.com/{{users.id}}"  ->  "https://api.com/42"
3. Cria request HTTP com o método correto
4. Se tem credencial: desencripta e adiciona header Authorization
5. Executa o request
6. Lê a resposta e tenta parsear como JSON
7. Monta: { "userDetails": { "httpResponse": { "status": 200, "data": {...} } } }
8. Retorna este map como novo context
```

---

## 12. Histórico de Execuções

### handler/execute.go

Este é o handler que liga tudo: recebe o request, cria a execução, chama o orquestrador.

```go
package handler

import (
    "net/http"
    "time"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/seuusuario/workflow-backend/internal/model"
    "github.com/seuusuario/workflow-backend/internal/orchestrator"
    "github.com/seuusuario/workflow-backend/internal/realtime"
    "gorm.io/gorm"
)

type ExecuteHandler struct {
    db       *gorm.DB
    engine   *orchestrator.Engine
    sseHub   *realtime.Hub
}

func (h *ExecuteHandler) Execute(c *gin.Context) {
    userID := c.GetUint("userID")
    workflowID := c.Param("id")

    // 1. Buscar workflow com nodes e connections
    var workflow model.Workflow
    if err := h.db.
        Preload("Nodes").
        Preload("Connections").
        Where("id = ? AND user_id = ?", workflowID, userID).
        First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    // 2. Criar registro de execução
    execution := model.Execution{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        Status:     "RUNNING",
        StartedAt:  time.Now(),
    }
    h.db.Create(&execution)

    // 3. Converter para tipos do orquestrador
    var nodes []orchestrator.NodeData
    for _, n := range workflow.Nodes {
        nodes = append(nodes, orchestrator.NodeData{
            ID:   n.ID,
            Type: n.Type,
            Data: map[string]any(n.Data),
        })
    }

    var connections []orchestrator.ConnectionData
    for _, conn := range workflow.Connections {
        connections = append(connections, orchestrator.ConnectionData{
            FromNodeID: conn.FromNodeID,
            ToNodeID:   conn.ToNodeID,
        })
    }

    // 4. Executar em goroutine (não bloquear o response)
    go func() {
        ctx := context.Background()
        output, err := h.engine.Execute(ctx, workflowID, nodes, connections, userID, h.sseHub)

        // 5. Actualizar execução
        now := time.Now()
        execution.CompletedAt = &now

        if err != nil {
            errMsg := err.Error()
            execution.Status = "FAILED"
            execution.Error = &errMsg
            h.db.Save(&execution)

            // Enviar evento de falha
            h.sseHub.Broadcast(realtime.Event{
                Type:    "execution-completed",
                Status:  "failed",
            })
            return
        }

        // Sucesso
        outputBytes, _ := json.Marshal(output)
        execution.Status = "SUCCESS"
        execution.Output = outputBytes
        h.db.Save(&execution)

        // Enviar evento de sucesso
        h.sseHub.Broadcast(realtime.Event{
            Type:    "execution-completed",
            Status:  "success",
        })
    }()

    // 6. Responder imediatamente (não esperar a execução)
    c.JSON(http.StatusAccepted, gin.H{
        "execution_id": execution.ID,
        "status":       "RUNNING",
    })
}
```

**Por que executamos em goroutine?**

Se executássemos sincronamente, o frontend ficaria à espera (potencialmente minutos) pela resposta. Em vez disso:
1. Criamos a execução
2. Respondemos imediatamente com o ID
3. Executamos em background
4. Actualizamos o status quando terminar
5. O frontend recebe updates via SSE

**Fluxo completo:**

```
Frontend: POST /api/workflows/abc/execute
    ->
Backend: Cria execution (status=RUNNING)
    ->
Backend: Responde 202 { execution_id: "xyz", status: "RUNNING" }
    -> (em goroutine)
Backend: engine.Execute(nodes, connections)
    ->
Para cada node:
     ->  SSE: { type: "node-status", nodeId: "node1", status: "loading" }
     ->  Executor processa
     ->  SSE: { type: "node-status", nodeId: "node1", status: "success" }
    ->
Backend: Atualiza execution (status=SUCCESS, output={...})
    ->
Backend: SSE: { type: "execution-completed", status: "success" }
```

### handler/execution.go

```go
package handler

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/seuusuario/workflow-backend/internal/model"
    "gorm.io/gorm"
)

type ExecutionHandler struct {
    db *gorm.DB
}

func (h *ExecutionHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    if page < 1 { page = 1 }
    if limit < 1 || limit > 100 { limit = 10 }
    offset := (page - 1) * limit

    var executions []model.Execution
    h.db.
        Preload("Workflow").
        Joins("JOIN workflows ON workflows.id = executions.workflow_id").
        Where("workflows.user_id = ?", userID).
        Order("executions.started_at DESC").
        Limit(limit).
        Offset(offset).
        Find(&executions)

    var total int64
    h.db.
        Model(&model.Execution{}).
        Joins("JOIN workflows ON workflows.id = executions.workflow_id").
        Where("workflows.user_id = ?", userID).
        Count(&total)

    c.JSON(http.StatusOK, gin.H{
        "executions":  executions,
        "page":        page,
        "limit":       limit,
        "total":       total,
        "totalPages":  (total + int64(limit) - 1) / int64(limit),
    })
}

func (h *ExecutionHandler) Get(c *gin.Context) {
    id := c.Param("id")

    var execution model.Execution
    if err := h.db.
        Preload("Workflow").
        Where("id = ?", id).
        First(&execution).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    c.JSON(http.StatusOK, execution)
}
```

---

## 13. WebSockets para Realtime

### Dependência adicional

```bash
go get github.com/gorilla/websocket
```

### internal/realtime/websocket.go

```go
package realtime

import (
    "crypto/rand"
    "encoding/hex"
    "encoding/json"
    "log"
    "net/http"
    "sync"
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "github.com/seuusuario/workflow-backend/pkg/jwt"
)

// Event - Evento enviado via WebSocket
type Event struct {
    Type    string `json:"type"`
    NodeID  string `json:"nodeId,omitempty"`
    Status  string `json:"status,omitempty"`
    Step    string `json:"step,omitempty"`
    Retry   int    `json:"retry,omitempty"`
    Message string `json:"message,omitempty"`
    Output  any    `json:"output,omitempty"`
}

// Client - Um client WebSocket conectado
type Client struct {
    ID     string
    UserID uint
    Conn   *websocket.Conn
    Send   chan []byte
}

// Hub - Hub central de WebSocket
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Permitir todas as origens em dev
    },
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
            log.Printf("WebSocket client conectado: %s (user: %d)", client.ID, client.UserID)

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.Send)
            }
            h.mu.Unlock()
            log.Printf("WebSocket client desconectado: %s", client.ID)

        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.Send <- message:
                default:
                    close(client.Send)
                    delete(h.clients, client)
                }
            }
            h.mu.RUnlock()
        }
    }
}

// Broadcast - Envia evento para todos os clients
func (h *Hub) Broadcast(event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        log.Printf("Erro ao serializar evento: %v", err)
        return
    }
    h.broadcast <- data
}

// BroadcastToUser - Envia evento apenas para um utilizador específico
func (h *Hub) BroadcastToUser(userID uint, event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        return
    }
    h.mu.RLock()
    defer h.mu.RUnlock()
    for client := range h.clients {
        if client.UserID == userID {
            select {
            case client.Send <- data:
            default:
            }
        }
    }
}

// HandleWebSocket - Handler do endpoint WebSocket
func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
    // Validar token via query string
    token := c.Query("token")
    if token == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "token não fornecido"})
        return
    }

    claims, err := jwt.ValidateToken(token, jwtSecret)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
        return
    }

    // Upgrade para WebSocket
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("Erro ao fazer upgrade WebSocket: %v", err)
        return
    }

    client := &Client{
        ID:     generateID(),
        UserID: claims.UserID,
        Conn:   conn,
        Send:   make(chan []byte, 256),
    }

    h.register <- client

    // Goroutine para enviar mensagens ao client
    go h.writePump(client)
    // Goroutine para ler mensagens do client (keepalive)
    go h.readPump(client)
}

func (h *Hub) writePump(client *Client) {
    defer func() {
        h.unregister <- client
        client.Conn.Close()
    }()

    for message := range client.Send {
        if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
            return
        }
    }
}

func (h *Hub) readPump(client *Client) {
    defer func() {
        h.unregister <- client
        client.Conn.Close()
    }()

    client.Conn.SetReadLimit(512)
    for {
        _, _, err := client.Conn.ReadMessage()
        if err != nil {
            break
        }
    }
}

func generateID() string {
    b := make([]byte, 16)
    rand.Read(b)
    return hex.EncodeToString(b)
}
```

**Por que WebSockets em vez de SSE?**

| Característica | SSE | WebSocket |
|---------------|-----|-----------|
| Direção | Server  ->  Client | Bidirecional |
| Protocolo | HTTP | Protocolo próprio |
| Reconexão | Automática no browser | Manual (precisa de lógica) |
| Tipos de mensagem | Apenas texto | Texto + Binário |
| Headers custom | Não suporta | Suporta |
| Firewall friendly | Maiså®¹æ˜-> bloqueado | Mais robusto |
| Node.js backend | Nativo | Precisa de lib |
| Go backend | Precisa de lib | Precisa de lib (gorilla/websocket) |

WebSocket é mais robusto para aplicações reais porque:
1. **Bidirecional** - O frontend pode enviar comandos (ex: "parar execução")
2. **Mais controle** - Podes enviar diferentes tipos de mensagem
3. **Melhor performance** - Menos overhead que HTTP long-polling
4. **Reconexão inteligente** - Podes implementar backoff exponencial no frontend

### Como o frontend conecta

```typescript
const token = getStoredToken();
const ws = new WebSocket(`ws://localhost:8080/api/ws?token=${token}`);

ws.onopen = () => {
  console.log("Conectado ao realtime");
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  switch (data.type) {
    case "node-status":
      updateNodeStatus(data.nodeId, data.status);
      break;
    case "execution-completed":
      refreshExecutions();
      break;
    case "execution-log":
      appendLog(data.message);
      break;
  }
};

ws.onclose = () => {
  // Reconexão com backoff exponencial
  setTimeout(() => reconnect(), 3000);
};

ws.onerror = (error) => {
  console.error("WebSocket error:", error);
};
```

### Rota no main.go

```go
// Substituir o endpoint SSE por WebSocket
r.GET("/api/ws", func(c *gin.Context) {
    sseHub.HandleWebSocket(c, cfg.JWTSecret)
})
```

---

## 10. Retry e Step Idempotência

### internal/orchestrator/retry.go

```go
package orchestrator

import (
    "time"
    "log"
)

// RetryConfig - Configuração de retry para um executor
type RetryConfig struct {
    MaxRetries  int           // Número máximo de retries (padrão: 3)
    InitialWait time.Duration // Espera inicial antes do retry (padrão: 1s)
    MaxWait     time.Duration // Espera máxima entre retries (padrão: 30s)
    Backoff     float64       // Multiplicador de backoff (padrão: 2.0)
}

// DefaultRetryConfig - Configuração padrão
func DefaultRetryConfig() RetryConfig {
    return RetryConfig{
        MaxRetries:  3,
        InitialWait: 1 * time.Second,
        MaxWait:     30 * time.Second,
        Backoff:     2.0,
    }
}

// RetryableExecutor - Executor com retry automático
type RetryableExecutor struct {
    Executor Executor
    Config   RetryConfig
}

// Execute - Executa com retry em caso de falha
func (r *RetryableExecutor) Execute(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
    var lastErr error
    
    for attempt := 0; attempt <= r.Config.MaxRetries; attempt++ {
        if attempt > 0 {
            // Calcular tempo de espera com backoff exponencial
            waitTime := r.Config.InitialWait
            for i := 1; i < attempt; i++ {
                waitTime = time.Duration(float64(waitTime) * r.Config.Backoff)
                if waitTime > r.Config.MaxWait {
                    waitTime = r.Config.MaxWait
                }
            }
            
            log.Printf("Retry %d/%d para node %s, esperando %v", 
                attempt, r.Config.MaxRetries, params.NodeID, waitTime)
            
            // Enviar evento de retry via WebSocket
            params.SSEHub.BroadcastToUser(params.UserID, Event{
                Type:   "node-retry",
                NodeID: params.NodeID,
                Step:   fmt.Sprintf("retry_%d", attempt),
                Retry:  attempt,
                Message: fmt.Sprintf("Tentativa %d de %d", attempt, r.Config.MaxRetries),
            })
            
            time.Sleep(waitTime)
        }
        
        // Tentar executar
        result, err := r.Executor(ctx, params)
        if err == nil {
            return result, nil
        }
        
        lastErr = err
        log.Printf("Node %s falhou (tentativa %d/%d): %v", 
            params.NodeID, attempt+1, r.Config.MaxRetries+1, err)
    }
    
    return nil, fmt.Errorf("falha após %d tentativas: %w", r.Config.MaxRetries+1, lastErr)
}
```

### internal/orchestrator/idempotency.go

```go
package orchestrator

import (
    "context"
    "crypto/sha256"
    "fmt"
    "gorm.io/gorm"
)

// StepResult - Resultado de um step executado
type StepResult struct {
    ID           string `gorm:"primaryKey"`
    ExecutionID  string `gorm:"index"`
    NodeID       string `gorm:"index"`
    StepHash     string `gorm:"index"` // Hash do input + node config
    Output       []byte // JSON do resultado
    Status       string // "success" | "error"
    ErrorMessage string
    CreatedAt    time.Time
}

// IdempotencyManager - Gerencia idempotência dos steps
type IdempotencyManager struct {
    db *gorm.DB
}

func NewIdempotencyManager(db *gorm.DB) *IdempotencyManager {
    // Auto-migrate a tabela de resultados
    db.AutoMigrate(&StepResult{})
    return &IdempotencyManager{db: db}
}

// GetStepResult - Verifica se o step já foi executado
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, input any) (*StepResult, error) {
    hash := computeHash(input)
    
    var result StepResult
    err := m.db.Where("execution_id = ? AND node_id = ? AND step_hash = ?", 
        executionID, nodeID, hash).First(&result).Error
    
    if err == gorm.ErrRecordNotFound {
        return nil, nil // Step não executado ainda
    }
    if err != nil {
        return nil, err
    }
    return &result, nil
}

// SaveStepResult - Guarda o resultado do step
func (m *IdempotencyManager) SaveStepResult(ctx context.Context, execID, nodeID string, input, output any, status, errMsg string) error {
    hash := computeHash(input)
    outputJSON, _ := json.Marshal(output)
    
    result := StepResult{
        ID:           fmt.Sprintf("%s-%s", execID, nodeID),
        ExecutionID:  execID,
        NodeID:       nodeID,
        StepHash:     hash,
        Output:       outputJSON,
        Status:       status,
        ErrorMessage: errMsg,
    }
    
    return m.db.Save(&result).Error
}

func computeHash(input any) string {
    data, _ := json.Marshal(input)
    hash := sha256.Sum256(data)
    return fmt.Sprintf("%x", hash)
}
```

### Como usar no orquestrador

```go
// No engine.go, adicionar idempotência e retry
func (e *Engine) Execute(...) (WorkflowContext, error) {
    idempotencyMgr := NewIdempotencyManager(e.db)
    
    for _, node := range sorted {
        // 1. Verificar se o step já foi executado (idempotência)
        cached, _ := idempotencyMgr.GetStepResult(ctx, executionID, node.ID, node.Data)
        if cached != nil && cached.Status == "success" {
            // Usar resultado cacheado
            var cachedOutput map[string]any
            json.Unmarshal(cached.Output, &cachedOutput)
            for k, v := range cachedOutput {
                wfContext[k] = v
            }
            continue
        }
        
        // 2. Executar com retry
        executor := &RetryableExecutor{
            Executor: e.executors[node.Type],
            Config:   DefaultRetryConfig(),
        }
        
        newContext, err := executor.Execute(ctx, params)
        if err != nil {
            // Guardar erro
            idempotencyMgr.SaveStepResult(ctx, executionID, node.ID, 
                node.Data, nil, "error", err.Error())
            return nil, err
        }
        
        // 3. Guardar resultado (idempotência)
        idempotencyMgr.SaveStepResult(ctx, executionID, node.ID, 
            node.Data, newContext, "success", "")
        
        // Merge no context
        for k, v := range newContext {
            wfContext[k] = v
        }
    }
    
    return wfContext, nil
}
```

**Por que idempotência?**

Se um workflow tem 5 nodes e o node 3 falha:
- **Sem idempotência**: Retry executa nodes 1, 2, 3, 4, 5 novamente
- **Com idempotência**: Retry executa apenas node 3 (nodes 1 e 2 já têm resultado guardado)

Isto economiza chamadas HTTP, tempo, e quota de APIs externas.

---

## 14. Cron e Agendamento

### Dependência

```bash
go get github.com/robfig/cron/v3
```

### internal/scheduler/scheduler.go

```go
package scheduler

import (
    "context"
    "log"
    "time"
    "github.com/robfig/cron/v3"
    "gorm.io/gorm"
)

// ScheduledWorkflow - Workflow agendado
type ScheduledWorkflow struct {
    ID         string    `json:"id" gorm:"primaryKey"`
    WorkflowID string    `json:"workflow_id" gorm:"type:uuid;not null"`
    CronExpr   string    `json:"cron_expr" gorm:"size:100;not null"` // Ex: "0 9 * * 1-5"
    Enabled    bool      `json:"enabled" gorm:"default:true"`
    LastRun    *time.Time `json:"last_run"`
    NextRun    *time.Time `json:"next_run"`
    CreatedAt  time.Time `json:"created_at"`
}

// Scheduler - Agendador de workflows
type Scheduler struct {
    db       *gorm.DB
    cron     *cron.Cron
    executor func(ctx context.Context, workflowID string) error
}

func NewScheduler(db *gorm.DB, executor func(ctx context.Context, workflowID string) error) *Scheduler {
    return &Scheduler{
        db:       db,
        cron:     cron.New(cron.WithSeconds()),
        executor: executor,
    }
}

// Start - Inicia o agendador
func (s *Scheduler) Start() {
    // Carregar workflows agendados do banco
    var scheduled []ScheduledWorkflow
    s.db.Where("enabled = ?", true).Find(&scheduled)
    
    for _, sched := range scheduled {
        s.addJob(sched)
    }
    
    s.cron.Start()
    log.Printf("Agendador iniciado com %d jobs", len(scheduled))
}

// Stop - Para o agendador
func (s *Scheduler) Stop() {
    ctx := s.cron.Stop()
    <-ctx.Done()
}

// AddSchedule - Adiciona um novo agendamento
func (s *Scheduler) AddSchedule(workflowID, cronExpr string) error {
    sched := ScheduledWorkflow{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        CronExpr:   cronExpr,
        Enabled:    true,
    }
    
    if err := s.db.Create(&sched).Error; err != nil {
        return err
    }
    
    s.addJob(sched)
    return nil
}

// RemoveSchedule - Remove um agendamento
func (s *Scheduler) RemoveSchedule(id string) error {
    return s.db.Where("id = ?", id).Delete(&ScheduledWorkflow{}).Error
}

func (s *Scheduler) addJob(sched ScheduledWorkflow) {
    s.cron.AddFunc(sched.CronExpr, func() {
        log.Printf("Executando workflow agendado: %s", sched.WorkflowID)
        
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
        defer cancel()
        
        if err := s.executor(ctx, sched.WorkflowID); err != nil {
            log.Printf("Erro ao executar workflow agendado %s: %v", sched.WorkflowID, err)
        }
        
        // Actualizar último e próximo run
        now := time.Now()
        s.db.Model(&sched).Updates(map[string]any{
            "last_run": now,
        })
    })
}

// ListSchedules - Lista agendamentos
func (s *Scheduler) ListSchedules() []ScheduledWorkflow {
    var scheduled []ScheduledWorkflow
    s.db.Find(&scheduled)
    return scheduled
}
```

### Exemplos de expressões cron

```
"0 9 * * 1-5"      ->  Todos os dias às 9h (seg-sex)
"0 */2 * * *"      ->  A cada 2 horas
"30 8 * * 1"       ->  Toda segunda às 8:30
"0 0 1 * *"        ->  Primeiro dia de cada mês à meia-noite
"*/5 * * * *"      ->  A cada 5 minutos
```

### Rotas para gerir agendamentos

```go
// No main.go
auth.POST("/workflows/:id/schedule", schedulerHandler.CreateSchedule)
auth.DELETE("/schedules/:id", schedulerHandler.DeleteSchedule)
auth.GET("/schedules", schedulerHandler.ListSchedules)
```

### handler/schedule.go

```go
type ScheduleHandler struct {
    scheduler *scheduler.Scheduler
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
    workflowID := c.Param("id")
    
    var req struct {
        CronExpr string `json:"cron_expr" binding:"required"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Validar expressão cron
    if _, err := cron.ParseStandard(req.CronExpr); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "expressão cron inválida"})
        return
    }
    
    if err := h.scheduler.AddSchedule(workflowID, req.CronExpr); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar agendamento"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{"message": "agendamento criado"})
}
```

---

## 15. Observabilidade e Logs Refinados

### internal/logger/logger.go

```go
package logger

import (
    "log/slog"
    "os"
    "time"
)

// LogLevel - Nível de log
type LogLevel string

const (
    LogLevelDebug LogLevel = "debug"
    LogLevelInfo  LogLevel = "info"
    LogLevelWarn  LogLevel = "warn"
    LogLevelError LogLevel = "error"
)

// Setup - Configura o logger
func Setup(level LogLevel) {
    var logLevel slog.Level
    switch level {
    case LogLevelDebug:
        logLevel = slog.LevelDebug
    case LogLevelInfo:
        logLevel = slog.LevelInfo
    case LogLevelWarn:
        logLevel = slog.LevelWarn
    case LogLevelError:
        logLevel = slog.LevelError
    default:
        logLevel = slog.LevelInfo
    }
    
    handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
        Level: logLevel,
    })
    
    slog.SetDefault(slog.New(handler))
}

// Log de workflow execution - Mensagens refinadas para o utilizador
type WorkflowLog struct {
    Timestamp   time.Time `json:"timestamp"`
    ExecutionID string    `json:"execution_id"`
    WorkflowID  string    `json:"workflow_id"`
    NodeID      string    `json:"node_id,omitempty"`
    NodeType    string    `json:"node_type,omitempty"`
    Status      string    `json:"status"`
    Message     string    `json:"message"`
    Details     any       `json:"details,omitempty"`
    Duration    string    `json:"duration,omitempty"`
}

// Log functions refinadas para o utilizador

func LogWorkflowStarted(executionID, workflowID string) {
    slog.Info("Workflow iniciado",
        "component", "orchestrator",
        "execution_id", executionID,
        "workflow_id", workflowID,
    )
}

func LogNodeStarted(executionID, nodeID, nodeType string) {
    slog.Info("Node iniciado",
        "component", "orchestrator",
        "execution_id", executionID,
        "node_id", nodeID,
        "node_type", nodeType,
    )
}

func LogNodeCompleted(executionID, nodeID string, duration time.Duration) {
    slog.Info("Node concluído",
        "component", "orchestrator",
        "execution_id", executionID,
        "node_id", nodeID,
        "duration_ms", duration.Milliseconds(),
    )
}

func LogNodeFailed(executionID, nodeID, nodeType, reason string) {
    slog.Error("Node falhou",
        "component", "orchestrator",
        "execution_id", executionID,
        "node_id", nodeID,
        "node_type", nodeType,
        "reason", reason,
    )
}

func LogRetryAttempt(executionID, nodeID string, attempt, maxRetries int) {
    slog.Warn("Retry em andamento",
        "component", "retry",
        "execution_id", executionID,
        "node_id", nodeID,
        "attempt", attempt,
        "max_retries", maxRetries,
    )
}

func LogWorkflowCompleted(executionID string, duration time.Duration) {
    slog.Info("Workflow concluído",
        "component", "orchestrator",
        "execution_id", executionID,
        "duration_ms", duration.Milliseconds(),
    )
}

func LogWorkflowFailed(executionID, reason string) {
    slog.Error("Workflow falhou",
        "component", "orchestrator",
        "execution_id", executionID,
        "reason", reason,
    )
}
```

### Model para logs de execução

```go
// execution_log.go
type ExecutionLog struct {
    ID          string    `json:"id" gorm:"primaryKey"`
    ExecutionID string    `json:"execution_id" gorm:"index"`
    NodeID      string    `json:"node_id,omitempty"`
    NodeType    string    `json:"node_type,omitempty"`
    Level       string    `json:"level"` // info, warn, error
    Message     string    `json:"message" gorm:"type:text"`
    Details     JSON      `json:"details" gorm:"type:jsonb"`
    CreatedAt   time.Time `json:"created_at"`
}
```

### Handler para visualização de logs

```go
// handler/logs.go
func (h *LogHandler) GetExecutionLogs(c *gin.Context) {
    executionID := c.Param("id")
    
    var logs []ExecutionLog
    h.db.Where("execution_id = ?", executionID).
        Order("created_at ASC").
        Find(&logs)
    
    c.JSON(http.StatusOK, gin.H{"logs": logs})
}
```

### Formato de log para utilizadores

```
INFO  Workflow iniciado (execução: abc-123)
INFO  Node HTTP Request iniciado (GET https://api.com/users)
INFO  Node HTTP Request concluído (200 OK) - 234ms
WARN  Node HTTP Request falhou, retry 1/3 (timeout)
INFO  Node HTTP Request concluído (200 OK) - 187ms
INFO  Workflow concluído (sucesso) - 1.2s total
```

### O que o utilizador vê no frontend

```json
{
  "status": "SUCCESS",
  "duration": "1.2s",
  "nodes_executed": 3,
  "logs": [
    {
      "time": "14:32:01",
      "level": "info",
      "message": "Manual Trigger executado"
    },
    {
      "time": "14:32:01",
      "level": "info",
      "message": "HTTP Request: GET https://api.com/users"
    },
    {
      "time": "14:32:01",
      "level": "success",
      "message": "Resposta recebida: 200 OK (234ms)"
    },
    {
      "time": "14:32:01",
      "level": "info",
      "message": "Dados guardados como variável 'users'"
    }
  ]
}
```

### Em caso de erro

```json
{
  "status": "FAILED",
  "error": {
    "message": "HTTP Request falhou após 3 tentativas",
    "node": "HTTP_REQUEST",
    "reason": "Connection refused",
    "details": {
      "endpoint": "https://api.invalid.com/users",
      "attempts": 3,
      "last_error": "dial tcp: lookup api.invalid.com: no such host"
    }
  },
  "logs": [
    {
      "time": "14:32:01",
      "level": "info",
      "message": "HTTP Request: GET https://api.invalid.com/users"
    },
    {
      "time": "14:32:02",
      "level": "error",
      "message": "Falha na conexão: Connection refused"
    },
    {
      "time": "14:32:03",
      "level": "warn",
      "message": "Retry 1/3 após 1s"
    },
    {
      "time": "14:32:06",
      "level": "error",
      "message": "Falha na conexão: Connection refused"
    },
    {
      "time": "14:32:12",
      "level": "warn",
      "message": "Retry 2/3 após 3s"
    },
    {
      "time": "14:32:42",
      "level": "error",
      "message": "Workflow falhou após 3 tentativas"
    }
  ]
}
```

**Por que isto é melhor que logs brutos?**

1. **Mensagens claras** - "HTTP Request falhou" em vez de "error: dial tcp: lookup api.invalid.com"
2. **Contexto** - Sabe qual node falhou, qual era o endpoint, quantas tentativas
3. **Timeline** - Vê exatamente quando cada coisa aconteceu
4. **Acciónvel** - O utilizador sabe o que fazer: "Verificar se o URL está correto"

---

## 16. Docker e Migrações

### docker-compose.yml

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:16-alpine
    container_name: workflow-db
    environment:
      POSTGRES_USER: user
      POSTGRES_PASSWORD: password
      POSTGRES_DB: workflow
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  pgdata:
```

### Migrações com Gorm

Em vez de arquivos SQL separados, usamos `AutoMigrate` do Gorm:

```go
// No main.go
db.AutoMigrate(
    &model.User{},
    &model.Workflow{},
    &model.Node{},
    &model.Connection{},
    &model.Credential{},
    &model.Execution{},
)
```

**Quando usar AutoMigrate vs SQL manual?**

- **Desenvolvimento**: AutoMigrate é perfeito. Cria e actualiza tabelas automaticamente.
- **Produção**: Usar migrate ou goose para controlo exacto de versões da schema.

---

## 17. Integração com Frontend

### Estrutura de API que o frontend espera

```typescript
// Todas as respostas seguem este formato:
{
  "data": T,                    // Para respostas únicas
  "items": T[],                 // Para listas
  "pagination": {               // Para listas paginadas
    "page": number,
    "limit": number,
    "total": number,
    "totalPages": number
  }
}

// Erros:
{
  "error": "mensagem de erro"
}
```

### Endpoints disponíveis

| Método | Rota | Auth | Descrição |
|--------|------|------|-----------|
| POST | `/api/auth/register` | Não | Criar conta |
| POST | `/api/auth/login` | Não | Login |
| POST | `/api/workflows` | Sim | Criar workflow |
| GET | `/api/workflows` | Sim | Listar workflows |
| GET | `/api/workflows/:id` | Sim | Buscar workflow com nodes |
| PUT | `/api/workflows/:id` | Sim | Actualizar workflow |
| DELETE | `/api/workflows/:id` | Sim | Eliminar workflow |
| POST | `/api/workflows/:id/execute` | Sim | Executar workflow |
| POST | `/api/credentials` | Sim | Criar credencial |
| GET | `/api/credentials` | Sim | Listar credenciais |
| GET | `/api/credentials/:id` | Sim | Buscar credencial |
| PUT | `/api/credentials/:id` | Sim | Actualizar credencial |
| DELETE | `/api/credentials/:id` | Sim | Eliminar credencial |
| GET | `/api/executions` | Sim | Listar execuções |
| GET | `/api/executions/:id` | Sim | Buscar execução |
| GET | `/api/executions/:id/logs` | Sim | Logs da execução |
| WS | `/api/ws?token=xxx` | Token | WebSocket realtime |
| POST | `/api/workflows/:id/schedule` | Sim | Criar agendamento |
| DELETE | `/api/schedules/:id` | Sim | Eliminar agendamento |
| GET | `/api/schedules` | Sim | Listar agendamentos |

### Como o frontend deve enviar tokens

```typescript
// Todas as requests autenticadas precisam do header:
headers: {
  "Authorization": `Bearer ${token}`
}

// O token vem do login:
const response = await fetch("/api/auth/login", {
  method: "POST",
  body: JSON.stringify({ email, password })
});
const { token } = await response.json();
// Guardar token (localStorage ou cookie)
```

### Como o frontend conecta ao WebSocket

```typescript
const token = getStoredToken();
const ws = new WebSocket(`ws://localhost:8080/api/ws?token=${token}`);

ws.onopen = () => {
  console.log("Conectado ao realtime");
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  switch (data.type) {
    case "node-status":
      updateNodeStatus(data.nodeId, data.status);
      break;
    case "node-retry":
      showRetryMessage(data.nodeId, data.retry, data.message);
      break;
    case "execution-completed":
      refreshExecutions();
      break;
    case "execution-log":
      appendLog(data.message);
      break;
  }
};

ws.onclose = () => {
  // Reconexão com backoff exponencial
  setTimeout(() => reconnect(), 3000);
};
```

### Como o frontend executa um workflow

```typescript
const executeWorkflow = async (workflowId: string) => {
  const response = await fetch(`/api/workflows/${workflowId}/execute`, {
    method: "POST",
    headers: {
      "Authorization": `Bearer ${token}`,
      "Content-Type": "application/json"
    }
  });
  
  const { execution_id, status } = await response.json();
  // execution_id: "abc-123"
  // status: "RUNNING"
  
  // O SSE vai notificar quando terminar
};
```

### Como o frontend mostra o estado dos nodes

```typescript
// Estados possíveis dos nodes
type NodeStatus = "initial" | "loading" | "success" | "error";

// Cores correspondentes
const statusColors = {
  initial: "#94a3b8",   // Cinza
  loading: "#3b82f6",   // Azul (com animação)
  success: "#22c55e",   // Verde
  error: "#ef4444"      // Vermelho
};

// Aplicar no React Flow
const nodeStyle = {
  border: `2px solid ${statusColors[nodeStatus]}`,
  // loading: adicionar animação CSS de pulsar
};
```

### Estrutura de pastas recomendada para o frontend

```
frontend/
"œ"€"€ app/
"‚   "œ"€"€ (auth)/
"‚   "‚   "œ"€"€ login/page.tsx
"‚   "‚   "”"€"€ register/page.tsx
"‚   "”"€"€ (dashboard)/
"‚       "œ"€"€ workflows/
"‚       "‚   "œ"€"€ page.tsx              # Lista de workflows
"‚       "‚   "”"€"€ [id]/page.tsx         # Editor visual (React Flow)
"‚       "œ"€"€ credentials/
"‚       "‚   "”"€"€ page.tsx              # CRUD credenciais
"‚       "”"€"€ executions/
"‚           "œ"€"€ page.tsx              # Lista de execuções
"‚           "”"€"€ [id]/page.tsx         # Detalhe da execução
"œ"€"€ components/
"‚   "œ"€"€ nodes/
"‚   "‚   "œ"€"€ manual-trigger.tsx        # Componente visual do node
"‚   "‚   "œ"€"€ http-request.tsx
"‚   "‚   "”"€"€ animated-edge.tsx         # Edge animado
"‚   "”"€"€ ui/                           # shadcn/ui components
"œ"€"€ hooks/
"‚   "œ"€"€ use-sse.ts                    # Hook para conexão SSE
"‚   "”"€"€ use-node-status.ts           # Hook para status dos nodes
"”"€"€ lib/
    "œ"€"€ api.ts                        # Fetch wrapper com auth
    "”"€"€ sse.ts                        # Cliente SSE
```

---

## Resumo: O que construímos

| Componente | O que faz | Por que existe |
|-----------|-----------|----------------|
| **Models (Gorm)** | Representam tabelas no banco | Estrutura de dados tipada |
| **JWT Auth** | Autentica requests | Segurança - só utilizadores autenticados |
| **Workflow CRUD** | Gerir workflows | Utilizador precisa criar/editar workflows |
| **Credentials** | Guardar chaves de API encriptadas | Segurança - chaves nunca ficam expostas |
| **Orchestrator** | Executa workflows step-by-step | Motor central do sistema |
| **Topological Sort** | Ordena nodes | Garante ordem correta de execução |
| **Executors** | Processam cada tipo de node | Lógica específica de cada node |
| **Template Engine** | Processa variáveis nos nodes | Permite passar dados entre nodes |
| **SSE** | Updates em tempo real | Feedback visual durante execução |
| **Execution History** | Regista cada execução | Auditoria e debugging |

### Fluxo completo de ponta a ponta

```
1. Utilizador cria workflow no frontend
    ->  POST /api/workflows (salva nodes + connections)

2. Utilizador configura nodes
    ->  PUT /api/workflows/:id (actualiza nodes com configs)

3. Utilizador clica "Execute"
    ->  POST /api/workflows/:id/execute

4. Backend cria execution record
    ->  Execution{ status: "RUNNING" }

5. Orquestrador:
   a. Carrega workflow do banco
   b. Ordena nodes (topological sort)
   c. Para cada node:
      - Envia SSE: "loading"
      - Chama executor correspondente
      - Executor processa (HTTP request, etc)
      - Envia SSE: "success"
      - Adiciona resultado ao context
   d. Actualiza execution: status="SUCCESS", output={...}

6. Frontend recebe via SSE:
   - Nodes mudam de cor (loading  ->  success)
   - Lista de execuções actualiza
```

---

## Dicas Importantes

### 1. Tratamento de erros
Sempre retornar erros com HTTP status code correto:
- 400: Request inválido (dados em falta ou formato errado)
- 401: Não autenticado
- 403: Não autorizado (não tem permissão)
- 404: Recurso não encontrado
- 500: Erro interno do servidor

### 2. Validação
Sempre validar dados de entrada no handler:
```go
var req struct {
    Name string `json:"name" binding:"required,min=2,max=255"`
}
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
}
```

### 3. Logging
Usar `log` do Go para debug:
```go
log.Printf("Executando node %s (tipo: %s)", node.ID, node.Type)
```

### 4. Performance
- Usar `db.Preload()` em vez de queries N+1
- Usar índices no banco para queries frequentes
- Usar goroutines para operações longas (execução de workflows)

### 5. Segurança
- Nunca retornar passwords ou tokens em listagens
- Encriptar credenciais antes de salvar
- Validar sempre o ownership (o utilizador só acede aos seus recursos)
- Usar HTTPS em produção

---

Fim do guia. Qualquer dúvida, perguntar!

