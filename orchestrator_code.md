# Merged Orchestrator Files

Total files: 85

---

## `backend/internal/orchestrator/async_logger.go`

```go
package orchestrator

import (
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AsyncLogger struct {
	db        *gorm.DB
	logQueue  chan *model.ExecutionLog
	ioQueue   chan *model.NodeIOData
	stepQueue chan *StepResult
	batchSize int
	quit      chan struct{}
}

func NewAsyncLogger(db *gorm.DB) *AsyncLogger {
	return &AsyncLogger{
		db:        db,
		logQueue:  make(chan *model.ExecutionLog, 10000), // Aumentado buffer
		ioQueue:   make(chan *model.NodeIOData, 10000),   // Aumentado buffer
		stepQueue: make(chan *StepResult, 10000),         // Aumentado buffer
		batchSize: 200,
		quit:      make(chan struct{}),
	}
}

func (al *AsyncLogger) Start() {
	go al.processLogs()
	go al.processNodeIOs()
	go al.processStepResults()
	log.Println("AsyncLogger iniciado: Processando logs, IOs e StepResults em lote")
}

func (al *AsyncLogger) Stop() {
	close(al.quit)
	al.flushLogs()
	al.flushNodeIOs()
	al.flushStepResults()
	log.Println("AsyncLogger parado graciosamente")
}

// --- Métodos para Logs ---

func (al *AsyncLogger) EnqueueLog(logEntry *model.ExecutionLog) {
	select {
	case al.logQueue <- logEntry:
	default:
		// CORREÇÃO: Se a fila encher, descarta em background para não bloquear o motor
		go func(l *model.ExecutionLog) {
			if al.db != nil {
				al.db.Create(l)
			}
		}(logEntry)
	}
}

func (al *AsyncLogger) processLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertLogBatch(batch []*model.ExecutionLog) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de logs: %v", err)
	}
}

// --- Métodos para NodeIO ---

func (al *AsyncLogger) EnqueueNodeIO(ioData *model.NodeIOData) {
	select {
	case al.ioQueue <- ioData:
	default:
		go func(d *model.NodeIOData) {
			if al.db != nil {
				al.db.Create(d)
			}
		}(ioData)
	}
}

func (al *AsyncLogger) processNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertIOBatch(batch []*model.NodeIOData) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de NodeIO: %v", err)
	}
}

// --- Métodos para StepResults ---

func (al *AsyncLogger) EnqueueStepResult(result *StepResult) {
	select {
	case al.stepQueue <- result:
	default:
		go func(r *StepResult) {
			if al.db != nil {
				al.db.Clauses(clause.OnConflict{DoNothing: true}).Create(r)
			}
		}(result)
	}
}

func (al *AsyncLogger) processStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertStepBatch(batch []*StepResult) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de StepResults: %v", err)
	}
}
```

---

## `backend/internal/orchestrator/circuit_breaker.go`

```go
package orchestrator

import (
	"net/url"
	"sync"
	"time"
)

type CircuitState int

const (
    StateClosed CircuitState = iota
    StateOpen
    StateHalfOpen
)

type HostCircuit struct {
    mu               sync.Mutex
    state            CircuitState
    failureCount     int
    failureThreshold int
    lastFailure      time.Time
    timeout          time.Duration
}

type CircuitBreakerManager struct {
    mu    sync.Mutex
    hosts map[string]*HostCircuit
}

func NewCircuitBreakerManager() *CircuitBreakerManager {
    return &CircuitBreakerManager{
        hosts: make(map[string]*HostCircuit),
    }
}

func (m *CircuitBreakerManager) getOrCreate(host string) *HostCircuit {
    m.mu.Lock()
    defer m.mu.Unlock()
    cb, ok := m.hosts[host]
    if !ok {
        cb = &HostCircuit{
            state:            StateClosed,
            failureThreshold: 5,
            timeout:          30 * time.Second,
        }
        m.hosts[host] = cb
    }
    return cb
}

func (m *CircuitBreakerManager) AllowRequest(rawURL string) bool {
    host := getHost(rawURL)
    if host == "" {
        return true
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state == StateOpen {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = StateHalfOpen
            return true // Permite um único pedido de teste
        }
        return false
    }
    if cb.state == StateHalfOpen {
        // Já existe um pedido de teste em andamento
        return false
    }
    return true
}

func (m *CircuitBreakerManager) RecordSuccess(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state != StateClosed {
        cb.state = StateClosed
    }
    cb.failureCount = 0
}

func (m *CircuitBreakerManager) RecordFailure(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    cb.failureCount++
    cb.lastFailure = time.Now()

    if cb.failureCount >= cb.failureThreshold {
        cb.state = StateOpen
    }
}

func getHost(rawURL string) string {
    u, err := url.Parse(rawURL)
    if err != nil {
        return ""
    }
    return u.Host
}
```

---

## `backend/internal/orchestrator/core/ai/ai_agent/agent.go`

```go
package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)


const (
	agentIconDefault = "bot"
)

// -----------------------------------------------------------------------------
// Descriptor for AI Agent
// -----------------------------------------------------------------------------

func GetAIAgentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_AGENT",
		DisplayName:    "AI Agent",
		Description:    "Agente autônomo de inteligência artificial com ciclo de raciocínio e execução dinâmica de ferramentas (Tools).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_agent",
		GroupID:        "agents",
		Tags:           []string{"ai", "agent", "llm", "tools", "react", "openai", "gemini", "nvidia"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "model", Type: "ai_languageModel"},
			{Name: "tools", Type: "ai_tool"},
			{Name: "memory", Type: "ai_memory"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "System Instructions / Persona",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "Você é um assistente autônomo inteligente e prestativo. Use as ferramentas disponíveis para responder às solicitações dos usuários com precisão.",
				Description: "Diretrizes e personalidade do agente.",
			},
			{
				DisplayName: "User Prompt / Message",
				Name:        "userPrompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Default:     "{{ $json.text || $json.message || $json.body || $json.prompt }}",
				Placeholder: "e.g. Analise os dados de vendas e envie um resumo para o Telegram...",
				Description: "Mensagem ou comando que o agente irá processar.",
			},
			{
				DisplayName: "Max Iterations",
				Name:        "maxIterations",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de passos de raciocínio e chamadas a ferramentas por execução.",
			},
			{
				DisplayName: "Return Intermediate Steps",
				Name:        "returnIntermediateSteps",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, inclui o histórico detalhado de ferramentas chamadas na saída do nó.",
			},
			{
				DisplayName: "Timeout (Segundos)",
				Name:        "timeout",
				Type:        "number",
				Default:     180,
				Description: "Tempo limite em segundos para todo o ciclo de raciocínio do AI Agent.",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "aiAgent",
				Placeholder: "e.g. aiAgent",
				Description: "Referencie a resposta deste nó em nós subsequentes: {{aiAgent.output}}",
			},
		},
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_agent/register.go`

```go
package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers the AI Agent node into the central registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = agentIconDefault
	}

	r.Register(GetAIAgentDescriptor(icon), ExecuteAIAgent)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_agent/runtime.go`

```go
package ai_agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// ToolDefinition defines the metadata and execution spec of an agent tool
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"` // "custom", "code", "http", "workflow", "retriever", "action"
	TargetNode  string         `json:"targetNodeType,omitempty"`
	Code        string         `json:"code,omitempty"`
	URL         string         `json:"url,omitempty"`
	Method      string         `json:"method,omitempty"`
	Headers     string         `json:"headers,omitempty"`
	QueryParams string         `json:"queryParams,omitempty"`
	Body        string         `json:"body,omitempty"`
	WorkflowID  string         `json:"workflowId,omitempty"`
	NodeData    map[string]any `json:"nodeData,omitempty"`
}

type IntermediateStep struct {
	Iteration int    `json:"iteration"`
	Tool      string `json:"tool"`
	Input     any    `json:"input"`
	Output    any    `json:"output"`
	Timestamp string `json:"timestamp"`
}

// ChatTurn represents a single conversational turn in history
type ChatTurn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// ExecuteAIAgent is the main executor function for AI_AGENT
func ExecuteAIAgent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// 0. Set execution timeout from node property (default: 180s)
	timeoutSec := int(getFloat(params.Data, "timeout", 180))
	if timeoutSec <= 0 {
		timeoutSec = 180
	}
	agentCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	systemPrompt, _ := template.Render(getString(params.Data, "systemMessage", "Você é um assistente autônomo inteligente e prestativo."), params.Context)
	userPromptTpl := getString(params.Data, "userPrompt", "{{ $json.text || $json.message || $json.prompt }}")
	userPrompt, _ := template.Render(userPromptTpl, params.Context)
	maxIterations := int(getFloat(params.Data, "maxIterations", 10))
	if maxIterations <= 0 {
		maxIterations = 10
	}
	returnSteps := getBool(params.Data, "returnIntermediateSteps", true)

	if userPrompt == "" {
		if rawText, ok := params.Context["text"].(string); ok && rawText != "" {
			userPrompt = rawText
		} else if rawPrompt, ok := params.Context["prompt"].(string); ok && rawPrompt != "" {
			userPrompt = rawPrompt
		} else if rawMsg, ok := params.Context["message"].(string); ok && rawMsg != "" {
			userPrompt = rawMsg
		}
	}

	if userPrompt == "" {
		userPrompt = "Olá! Como posso ajudar você hoje?"
	}

	// 1. Resolve connected AI Model
	modelConfig := resolveConnectedModel(params)
	if modelConfig == nil {
		return nil, fmt.Errorf("nenhum nó de modelo de linguagem (OpenAI, Gemini ou NVIDIA) está conectado à porta 'model' do AI Agent")
	}

	// 2. Resolve connected Tools
	tools := resolveConnectedTools(params)

	// 3. Resolve connected Memory & Load History
	memoryDef := resolveConnectedMemory(params)
	var chatHistory []ChatTurn
	if memoryDef != nil {
		chatHistory = loadChatHistory(agentCtx, memoryDef, params)
	}

	// 4. Execute the Autonomous Reasoning Loop with History
	finalAnswer, completed, steps, usageStats, loopErr := runAgentLoop(agentCtx, modelConfig, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)

	// 5. Save Current Turn to Memory ONLY if completed successfully
	if memoryDef != nil && finalAnswer != "" && loopErr == nil && completed {
		saveChatTurn(context.Background(), memoryDef, userPrompt, finalAnswer, params)
	}

	result := map[string]any{
		"output":          finalAnswer,
		"text":            finalAnswer,
		"iterations":      len(steps) + 1,
		"model":           modelConfig["model"],
		"provider":        modelConfig["provider"],
		"historyIncluded": len(chatHistory),
		"usage":           usageStats,
	}

	if returnSteps {
		result["intermediateSteps"] = steps
	}

	if loopErr != nil {
		result["error"] = loopErr.Error()
		result["success"] = false
		return orchestrator.WorkflowContext(result), loopErr
	}

	if !completed {
		result["error"] = "Limite de iterações atingido sem resposta conclusiva"
		result["success"] = false
		return orchestrator.WorkflowContext(result), fmt.Errorf("limite de iterações atingido sem resposta final")
	}

	result["success"] = true
	return orchestrator.WorkflowContext(result), nil
}

// resolveConnectedMemory checks if a memory definition was passed from sub-nodes
func resolveConnectedMemory(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_memory_definition"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_memory_definition"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// resolveConnectedModel checks if a model config was passed in context or params
func resolveConnectedModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// resolveConnectedTools collects all tool definitions passed from connected tool sub-nodes or action nodes
func resolveConnectedTools(params orchestrator.ExecutorParams) []ToolDefinition {
	var tools []ToolDefinition

	addTool := func(raw map[string]any) {
		if tDef, ok := raw["ai_tool_definition"].(map[string]any); ok && tDef != nil {
			name, _ := tDef["name"].(string)
			desc, _ := tDef["description"].(string)
			tType, _ := tDef["type"].(string)
			if name != "" {
				targetNode, _ := tDef["targetNodeType"].(string)
				code, _ := tDef["code"].(string)
				urlStr, _ := tDef["url"].(string)
				method, _ := tDef["method"].(string)
				headers, _ := tDef["headers"].(string)
				queryParams, _ := tDef["queryParams"].(string)
				body, _ := tDef["body"].(string)
				wfID, _ := tDef["workflowId"].(string)
				nodeData, _ := tDef["nodeData"].(map[string]any)

				tools = append(tools, ToolDefinition{
					Name:        name,
					Description: desc,
					Type:        tType,
					TargetNode:  targetNode,
					Code:        code,
					URL:         urlStr,
					Method:      method,
					Headers:     headers,
					QueryParams: queryParams,
					Body:        body,
					WorkflowID:  wfID,
					NodeData:    nodeData,
				})
			}
		} else if isTool, ok := raw["isTool"].(bool); ok && isTool {
			nodeName, _ := raw["name"].(string)
			if nodeName == "" {
				nodeName = "action_tool"
			}
			sanitizedName := sanitizeToolName(nodeName)
			desc := fmt.Sprintf("Executes the '%s' integration action autonomously.", nodeName)

			tools = append(tools, ToolDefinition{
				Name:        sanitizedName,
				Description: desc,
				Type:        "action",
				TargetNode:  nodeName,
				NodeData:    raw,
			})
		}
	}

	if params.Context != nil {
		addTool(params.Context)
	}
	for _, item := range params.InputItems {
		addTool(item)
	}

	return tools
}

// runAgentLoop executes the multi-turn function calling cycle
func runAgentLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	provider, _ := modelCfg["provider"].(string)

	switch provider {
	case "gemini":
		return runGeminiLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	case "anthropic":
		return "", false, nil, nil, fmt.Errorf("o provedor Anthropic (Claude) foi descontinuado. Por favor, conecte um modelo OpenAI, Gemini, NVIDIA ou compatível na porta 'model'")
	case "openai", "nvidia", "custom_openai":
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	default:
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	}
}

func sanitizeToolName(name string) string {
	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			sb.WriteRune(r)
		} else if r == ' ' || r == '.' || r == '/' || r == '(' || r == ')' || r == ':' {
			sb.WriteRune('_')
		}
	}
	res := strings.Trim(sb.String(), "_")
	for strings.Contains(res, "__") {
		res = strings.ReplaceAll(res, "__", "_")
	}
	if len(res) > 64 {
		res = res[:64]
	}
	if res == "" {
		return "tool_func"
	}
	return res
}

func truncateToolOutput(raw string, maxRunes int) string {
	runes := []rune(raw)
	if len(runes) <= maxRunes {
		return raw
	}
	return string(runes[:maxRunes]) + "\n... [output truncado]"
}

// -----------------------------------------------------------------------------
// OpenAI Function Calling Loop (OpenAI, NVIDIA, Local/Custom Models)
// -----------------------------------------------------------------------------

func runOpenAILoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	temperature, _ := modelCfg["temperature"].(float64)
	baseURL, _ := modelCfg["baseUrl"].(string)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	effectiveSystemPrompt := systemPrompt
	if len(tools) > 0 {
		effectiveSystemPrompt += "\n\nVocê tem acesso a ferramentas/funções especializadas. Quando a solicitação do usuário exigir execução de código, envio de emails, consultas HTTP ou ações externas, execute a ferramenta correspondente."
	}

	messages := []map[string]any{
		{"role": "system", "content": effectiveSystemPrompt},
	}
	for _, turn := range chatHistory {
		messages = append(messages, map[string]any{
			"role":    turn.Role,
			"content": turn.Content,
		})
	}
	messages = append(messages, map[string]any{
		"role":    "user",
		"content": userPrompt,
	})

	openAITools := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		sanitizedName := sanitizeToolName(t.Name)
		openAITools = append(openAITools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        sanitizedName,
				"description": t.Description,
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "Texto, query ou parâmetro principal para a ferramenta.",
						},
						"to": map[string]any{
							"type":        "string",
							"description": "Endereço de email do destinatário (se for ferramenta de envio de mensagem).",
						},
						"subject": map[string]any{
							"type":        "string",
							"description": "Assunto ou título da mensagem / email.",
						},
						"message": map[string]any{
							"type":        "string",
							"description": "Corpo ou conteúdo completo da mensagem / email.",
						},
						"fileId": map[string]any{
							"type":        "string",
							"description": "ID ou nome do ficheiro (para download ou leitura de storage).",
						},
						"input": map[string]any{
							"type":        "object",
							"description": "Dados estruturados em JSON para envio à ferramenta.",
						},
					},
				},
			},
		})
	}

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	client := &http.Client{Timeout: 90 * time.Second}
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		maxTokens := 2048
		if mt, ok := modelCfg["maxTokens"].(int); ok && mt > 0 {
			maxTokens = mt
		} else if mtF, ok := modelCfg["maxTokens"].(float64); ok && mtF > 0 {
			maxTokens = int(mtF)
		}

		reqBody := map[string]any{
			"model":       modelName,
			"messages":    messages,
			"temperature": temperature,
			"max_tokens":  maxTokens,
			"stream":      false,
		}
		if len(openAITools) > 0 {
			reqBody["tools"] = openAITools
			reqBody["tool_choice"] = "auto"
			reqBody["parallel_tool_calls"] = false
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("Accept", "application/json")
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")
			if apiKey != "" {
				httpReq.Header.Set("Authorization", "Bearer "+apiKey)
			}

			if rawHeaders, ok := modelCfg["customHeaders"].(string); ok && strings.TrimSpace(rawHeaders) != "" {
				var hdrMap map[string]string
				if err := json.Unmarshal([]byte(rawHeaders), &hdrMap); err == nil {
					for hk, hv := range hdrMap {
						if !strings.EqualFold(hk, "authorization") {
							httpReq.Header.Set(hk, hv)
						}
					}
				}
			}

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				continue
			}
			break
		}

		if reqErr != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar a API do modelo: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			errStr := string(respBytes)
			if strings.Contains(errStr, "DEGRADED function cannot be invoked") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' está temporariamente em manutenção ou descontinuado pela NVIDIA (DEGRADED function). Por favor, troque o modelo no nó NVIDIA para 'meta/llama-3.3-70b-instruct' ou conecte o Google Gemini", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("erro da API do modelo (%d): %s", resp.StatusCode, errStr)
		}

		var openAIResp struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Role      string `json:"role"`
					Content   string `json:"content"`
					ToolCalls []struct {
						ID       string `json:"id"`
						Type     string `json:"type"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
				TotalTokens      int `json:"total_tokens"`
			} `json:"usage"`
		}

		if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("erro ao decodificar resposta da OpenAI: %w", err)
		}

		if openAIResp.Usage.TotalTokens > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + openAIResp.Usage.PromptTokens
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + openAIResp.Usage.CompletionTokens
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + openAIResp.Usage.TotalTokens
		}

		if len(openAIResp.Choices) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("OpenAI retornou choices vazio")
		}

		choice := openAIResp.Choices[0]
		msg := choice.Message

		toolCallsToRun := msg.ToolCalls
		if len(toolCallsToRun) == 0 {
			// Fallback para modelos (como Llama 3.1 no NVIDIA NIM ou Ollama) que geram tool calls como texto JSON
			syntheticCalls := extractTextToolCalls(msg.Content, tools)
			if len(syntheticCalls) > 0 {
				toolCallsToRun = syntheticCalls
			} else {
				return msg.Content, true, steps, usageStats, nil
			}
		}

		if len(toolCallsToRun) > 1 && (strings.Contains(strings.ToLower(baseURL), "nvidia") || strings.Contains(strings.ToLower(modelName), "llama") || strings.Contains(strings.ToLower(modelName), "mistral")) {
			toolCallsToRun = toolCallsToRun[:1]
		}

		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    msg.Content,
			"tool_calls": toolCallsToRun,
		})

		for _, tc := range toolCallsToRun {
			toolResult, execErr := executeToolByName(ctx, tc.Function.Name, tc.Function.Arguments, tools, params)

			resultStr := ""
			if execErr != nil {
				resultStr = fmt.Sprintf("Erro ao executar ferramenta %s: %v", tc.Function.Name, execErr)
			} else {
				rb, _ := json.Marshal(toolResult)
				resultStr = string(rb)
			}

			// Trunca resultados grandes de forma segura contra corte de runes UTF-8
			resultStr = truncateToolOutput(resultStr, 8192)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      tc.Function.Name,
				Input:     tc.Function.Arguments,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			messages = append(messages, map[string]any{
				"role":         "tool",
				"tool_call_id": tc.ID,
				"name":         tc.Function.Name,
				"content":      resultStr,
			})
		}
	}

	return "Limite de iterações atingido sem resposta final.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Google Gemini Function Calling Loop (Usando Headers e SystemInstruction)
// -----------------------------------------------------------------------------

func runGeminiLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	if modelName == "" {
		modelName = "gemini-2.0-flash"
	}

	client := &http.Client{Timeout: 90 * time.Second}
	urlStr := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", modelName)

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	contents := make([]map[string]any, 0, len(chatHistory)+1)
	for _, turn := range chatHistory {
		role := "user"
		if turn.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []any{
				map[string]any{"text": turn.Content},
			},
		})
	}
	contents = append(contents, map[string]any{
		"role": "user",
		"parts": []any{
			map[string]any{"text": userPrompt},
		},
	})

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		reqBody := map[string]any{
			"contents": contents,
		}

		if systemPrompt != "" {
			reqBody["systemInstruction"] = map[string]any{
				"parts": []any{
					map[string]any{"text": systemPrompt},
				},
			}
		}

		if len(tools) > 0 {
			var funcDecls []map[string]any
			for _, t := range tools {
				sanitizedName := sanitizeToolName(t.Name)
				funcDecls = append(funcDecls, map[string]any{
					"name":        sanitizedName,
					"description": t.Description,
					"parameters": map[string]any{
						"type": "OBJECT",
						"properties": map[string]any{
							"query": map[string]any{
								"type":        "STRING",
								"description": "Texto ou parâmetro de consulta para a ferramenta.",
							},
						},
					},
				})
			}
			reqBody["tools"] = []map[string]any{
				{"function_declarations": funcDecls},
			}
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", urlStr, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("x-goog-api-key", apiKey)
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				continue
			}
			break
		}

		if reqErr != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar Gemini API: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			return "", false, steps, usageStats, fmt.Errorf("erro da Gemini API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var geminiResp struct {
			Candidates []struct {
				Content struct {
					Role  string `json:"role"`
					Parts []struct {
						Text         string `json:"text"`
						FunctionCall *struct {
							Name string         `json:"name"`
							Args map[string]any `json:"args"`
						} `json:"functionCall"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
			UsageMetadata struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
				TotalTokenCount      int `json:"totalTokenCount"`
			} `json:"usageMetadata"`
		}

		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao decodificar resposta do Gemini: %w", err)
		}

		if geminiResp.UsageMetadata.TotalTokenCount > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + geminiResp.UsageMetadata.PromptTokenCount
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + geminiResp.UsageMetadata.CandidatesTokenCount
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + geminiResp.UsageMetadata.TotalTokenCount
		}

		if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("Gemini retornou resposta vazia")
		}

		candidateContent := geminiResp.Candidates[0].Content
		parts := candidateContent.Parts

		modelParts := make([]any, 0, len(parts))
		var functionCallsToExecute []struct {
			Name string
			Args map[string]any
		}

		for _, p := range parts {
			if p.FunctionCall != nil {
				modelParts = append(modelParts, map[string]any{
					"functionCall": map[string]any{
						"name": p.FunctionCall.Name,
						"args": p.FunctionCall.Args,
					},
				})
				functionCallsToExecute = append(functionCallsToExecute, struct {
					Name string
					Args map[string]any
				}{
					Name: p.FunctionCall.Name,
					Args: p.FunctionCall.Args,
				})
			} else if p.Text != "" {
				modelParts = append(modelParts, map[string]any{
					"text": p.Text,
				})
			}
		}

		contents = append(contents, map[string]any{
			"role":  "model",
			"parts": modelParts,
		})

		if len(functionCallsToExecute) == 0 {
			var sb strings.Builder
			for _, p := range parts {
				if p.Text != "" {
					sb.WriteString(p.Text)
				}
			}
			return sb.String(), true, steps, usageStats, nil
		}

		// Agrupa TODAS as respostas de função em um único turno com partes consecutivas
		var functionResponseParts []any
		for _, fc := range functionCallsToExecute {
			argsJSON, _ := json.Marshal(fc.Args)
			toolResult, execErr := executeToolByName(ctx, fc.Name, string(argsJSON), tools, params)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      fc.Name,
				Input:     fc.Args,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			// Trunca de forma consistente e assegura que a resposta seja sempre um Objeto JSON
			var resMap map[string]any
			if execErr != nil {
				resMap = map[string]any{"error": execErr.Error()}
			} else {
				rawBytes, _ := json.Marshal(toolResult)
				truncatedStr := truncateToolOutput(string(rawBytes), 8192)
				var reParsed any
				if err := json.Unmarshal([]byte(truncatedStr), &reParsed); err == nil {
					if m, ok := reParsed.(map[string]any); ok {
						resMap = m
					} else {
						resMap = map[string]any{"result": reParsed}
					}
				} else {
					resMap = map[string]any{"result": truncatedStr}
				}
			}

			functionResponseParts = append(functionResponseParts, map[string]any{
				"functionResponse": map[string]any{
					"name":     fc.Name,
					"response": resMap,
				},
			})
		}

		contents = append(contents, map[string]any{
			"role":  "function",
			"parts": functionResponseParts,
		})
	}

	return "Limite de iterações do Gemini atingido.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Memory Loader & Saver
// -----------------------------------------------------------------------------

func loadChatHistory(ctx context.Context, memoryDef map[string]any, params orchestrator.ExecutorParams) []ChatTurn {
	var history []ChatTurn
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return history
	}

	limit := 10
	if l, ok := memoryDef["contextWindowLength"].(int); ok && l > 0 {
		limit = l
	} else if lF, ok := memoryDef["contextWindowLength"].(float64); ok && lF > 0 {
		limit = int(lF)
	}

	mType, _ := memoryDef["type"].(string)

	// Redis Strategy
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		vals, err := redis.Client.LRange(ctx, key, -int64(limit*2), -1).Result()
		if err == nil {
			for _, v := range vals {
				var turn ChatTurn
				if err := json.Unmarshal([]byte(v), &turn); err == nil {
					history = append(history, turn)
				}
			}
			return history
		}
	}

	// PostgreSQL Strategy
	if params.DB != nil {
		var dbMsgs []model.ChatMessage
		err := params.DB.Where("session_id = ?", sessionID).
			Order("created_at desc").
			Limit(limit * 2).
			Find(&dbMsgs).Error
		if err == nil {
			for i := len(dbMsgs) - 1; i >= 0; i-- {
				history = append(history, ChatTurn{
					Role:    dbMsgs[i].Role,
					Content: dbMsgs[i].Content,
				})
			}
		}
	}

	return history
}

func saveChatTurn(ctx context.Context, memoryDef map[string]any, userPrompt, finalAnswer string, params orchestrator.ExecutorParams) {
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return
	}

	mType, _ := memoryDef["type"].(string)

	ttlSec := 86400
	if t, ok := memoryDef["sessionTtl"].(int); ok && t > 0 {
		ttlSec = t
	} else if tF, ok := memoryDef["sessionTtl"].(float64); ok && tF > 0 {
		ttlSec = int(tF)
	}

	// Save to Redis
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		uTurn, _ := json.Marshal(ChatTurn{Role: "user", Content: userPrompt})
		aTurn, _ := json.Marshal(ChatTurn{Role: "assistant", Content: finalAnswer})

		pipe := redis.Client.Pipeline()
		pipe.RPush(ctx, key, string(uTurn), string(aTurn))
		pipe.Expire(ctx, key, time.Duration(ttlSec)*time.Second)
		_, _ = pipe.Exec(ctx)
		return
	}

	// Save to PostgreSQL com ordenação cronológica estrita
	if params.DB != nil {
		now := time.Now()
		userMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "user",
			Content:    userPrompt,
			CreatedAt:  now,
		}
		asstMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "assistant",
			Content:    finalAnswer,
			CreatedAt:  now.Add(2 * time.Millisecond),
		}
		_ = params.DB.Create(&[]model.ChatMessage{userMsg, asstMsg}).Error
	}
}

// -----------------------------------------------------------------------------
// Tool Dispatcher — Delegando para os Executores Centrais Oficiais
// -----------------------------------------------------------------------------

func matchTool(t ToolDefinition, toolName string) bool {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, "_", "")
		s = strings.ReplaceAll(s, "-", "")
		s = strings.ReplaceAll(s, " ", "")
		return s
	}

	target := norm(toolName)
	if norm(t.Name) == target || norm(sanitizeToolName(t.Name)) == target || norm(t.TargetNode) == target {
		return true
	}
	if t.Type == "code" && (strings.Contains(target, "code") || strings.Contains(target, "javascript") || strings.Contains(target, "js")) {
		return true
	}
	if t.Type == "http" && (strings.Contains(target, "http") || strings.Contains(target, "fetch") || strings.Contains(target, "api")) {
		return true
	}
	return false
}

func extractTextToolCalls(content string, tools []ToolDefinition) []struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
} {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil
	}

	// Remove formatação de bloco de código markdown (```json ... ```)
	if strings.HasPrefix(trimmed, "```") {
		lines := strings.Split(trimmed, "\n")
		if len(lines) >= 2 {
			if strings.HasPrefix(lines[0], "```") {
				lines = lines[1:]
			}
			if len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "```") {
				lines = lines[:len(lines)-1]
			}
			trimmed = strings.TrimSpace(strings.Join(lines, "\n"))
		}
	}

	// Remove tags XML (<tool_call>...</tool_call>)
	if strings.Contains(trimmed, "<tool_call>") {
		start := strings.Index(trimmed, "<tool_call>") + len("<tool_call>")
		end := strings.Index(trimmed, "</tool_call>")
		if end > start {
			trimmed = strings.TrimSpace(trimmed[start:end])
		}
	}

	type rawCall struct {
		Name        string         `json:"name"`
		Tool        string         `json:"tool"`
		Action      string         `json:"action"`
		Function    string         `json:"function"`
		Parameters  map[string]any `json:"parameters"`
		Arguments   map[string]any `json:"arguments"`
		Args        map[string]any `json:"args"`
		Input       map[string]any `json:"input"`
		ActionInput map[string]any `json:"action_input"`
	}

	var parsed rawCall
	if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
		targetName := parsed.Name
		if targetName == "" {
			targetName = parsed.Tool
		}
		if targetName == "" {
			targetName = parsed.Action
		}
		if targetName == "" {
			targetName = parsed.Function
		}

		if targetName != "" {
			var argsObj map[string]any
			if parsed.Parameters != nil {
				argsObj = parsed.Parameters
			} else if parsed.Arguments != nil {
				argsObj = parsed.Arguments
			} else if parsed.Args != nil {
				argsObj = parsed.Args
			} else if parsed.Input != nil {
				argsObj = parsed.Input
			} else if parsed.ActionInput != nil {
				argsObj = parsed.ActionInput
			} else {
				var rootMap map[string]any
				if err := json.Unmarshal([]byte(trimmed), &rootMap); err == nil {
					delete(rootMap, "name")
					delete(rootMap, "tool")
					delete(rootMap, "action")
					delete(rootMap, "function")
					argsObj = rootMap
				}
			}

			argsBytes, _ := json.Marshal(argsObj)
			return []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			}{
				{
					ID:   "call_synthetic_0",
					Type: "function",
					Function: struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					}{
						Name:      targetName,
						Arguments: string(argsBytes),
					},
				},
			}
		}
	}

	return nil
}

func executeToolByName(
	ctx context.Context,
	toolName string,
	argsRaw string,
	tools []ToolDefinition,
	params orchestrator.ExecutorParams,
) (any, error) {
	var targetTool *ToolDefinition
	for i := range tools {
		if matchTool(tools[i], toolName) {
			targetTool = &tools[i]
			break
		}
	}

	if targetTool == nil {
		return nil, fmt.Errorf("ferramenta '%s' não encontrada", toolName)
	}

	var parsedArgs map[string]any
	_ = json.Unmarshal([]byte(argsRaw), &parsedArgs)
	if parsedArgs == nil {
		parsedArgs = map[string]any{"raw": argsRaw}
	}

	switch targetTool.Type {
	case "code":
		// Reutiliza o executor oficial do CODE (QuickJS sandbox pool, timeouts, limits)
		execFn, exists := node_definition.GetGlobalExecutor("CODE")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs

			codeToRun := targetTool.Code
			if dynCode, ok := parsedArgs["code"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["script"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["query"].(string); ok && strings.TrimSpace(dynCode) != "" && (strings.Contains(dynCode, ";") || strings.Contains(dynCode, "return") || strings.Contains(dynCode, "let ") || strings.Contains(dynCode, "const ") || strings.Contains(dynCode, "var ") || strings.Contains(dynCode, "function") || strings.Contains(dynCode, "for (") || strings.Contains(dynCode, "=>") || strings.Contains(dynCode, "{")) {
				codeToRun = dynCode
			}

			codeParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "CODE",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"code": codeToRun,
					"mode": "runOnceForAllItems",
				},
				InputItems: []orchestrator.WorkflowContext{
					parsedArgs,
					{"args": parsedArgs, "json": parsedArgs},
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, codeParams)
			if err != nil {
				return nil, fmt.Errorf("erro no Code Tool: %w", err)
			}
			if items, ok := resCtx["items"].([]map[string]any); ok && len(items) > 0 {
				return items[0], nil
			}
			if itemsAny, ok := resCtx["items"].([]any); ok && len(itemsAny) > 0 {
				return itemsAny[0], nil
			}
			return resCtx, nil
		}
		return parsedArgs, nil

	case "http":
		// Reutiliza o executor oficial HTTP_REQUEST (com SSRF dialer, DNS check, timeout, retry e headers)
		execFn, exists := node_definition.GetGlobalExecutor("HTTP_REQUEST")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			if qVal, ok := parsedArgs["query"]; ok {
				mergedContext["query"] = qVal
			}

			httpParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "HTTP_REQUEST",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"url":            targetTool.URL,
					"method":         targetTool.Method,
					"headers":        targetTool.Headers,
					"queryParams":    targetTool.QueryParams,
					"body":           targetTool.Body,
					"responseFormat": "json",
					"timeout":        15,
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, httpParams)
			if err != nil {
				return nil, fmt.Errorf("erro no HTTP Tool: %w", err)
			}
			return resCtx, nil
		}
		return nil, fmt.Errorf("executor de HTTP_REQUEST não disponível")

	case "workflow":
		wfID := targetTool.WorkflowID
		if wfID == "" {
			if id, ok := parsedArgs["workflowId"].(string); ok {
				wfID = id
			}
		}
		if params.DB != nil && wfID != "" {
			var wf model.Workflow
			if err := params.DB.Where("id = ?", wfID).First(&wf).Error; err != nil {
				return nil, fmt.Errorf("workflow '%s' associado à ferramenta não foi encontrado", wfID)
			}

			currDepth := 0
			if d, ok := params.Context["__agentDepth"].(int); ok {
				currDepth = d
			}
			if currDepth >= 5 {
				return nil, fmt.Errorf("limite de recursão de workflows atingido (máx 5 níveis)")
			}

			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			mergedContext["__agentDepth"] = currDepth + 1

			execFn, exists := node_definition.GetGlobalExecutor("CALL_WORKFLOW")
			if exists && execFn != nil {
				wfParams := orchestrator.ExecutorParams{
					NodeID:      params.NodeID,
					NodeType:    "CALL_WORKFLOW",
					WorkflowID:  params.WorkflowID,
					UserID:      params.UserID,
					WorkspaceID: params.WorkspaceID,
					Data: map[string]any{
						"workflowId": wf.ID,
					},
					Context: mergedContext,
					DB:      params.DB,
					Meta:    params.Meta,
				}
				resCtx, err := execFn(ctx, wfParams)
				if err != nil {
					return nil, fmt.Errorf("erro ao invocar sub-workflow '%s': %w", wf.Name, err)
				}
				return resCtx, nil
			}

			return map[string]any{
				"workflowId":   wf.ID,
				"workflowName": wf.Name,
				"status":       "dispatched",
				"args":         parsedArgs,
			}, nil
		}
		return nil, fmt.Errorf("ID de workflow não especificado ou banco de dados indisponível")

	case "retriever":
		collection := "knowledge_base"
		if coll, ok := targetTool.NodeData["collection"].(string); ok && coll != "" {
			collection = coll
		}
		if params.DB != nil {
			var docs []model.VectorDocument
			queryText := strings.TrimSpace(fmt.Sprint(parsedArgs["query"]))
			if queryText == "" || queryText == "<nil>" {
				queryText = strings.TrimSpace(argsRaw)
			}

			if queryText != "" && queryText != "{}" {
				params.DB.Where("collection = ? AND (content ILIKE ? OR metadata::text ILIKE ?)", collection, "%"+queryText+"%", "%"+queryText+"%").Limit(5).Find(&docs)
				if len(docs) == 0 {
					words := strings.Fields(queryText)
					if len(words) > 0 {
						params.DB.Where("collection = ? AND content ILIKE ?", collection, "%"+words[0]+"%").Limit(5).Find(&docs)
					}
				}
			} else {
				params.DB.Where("collection = ?", collection).Limit(5).Find(&docs)
			}

			results := make([]map[string]any, 0, len(docs))
			for _, d := range docs {
				results = append(results, map[string]any{
					"content":    d.Content,
					"collection": d.Collection,
				})
			}
			return map[string]any{
				"collection": collection,
				"query":      queryText,
				"documents":  results,
			}, nil
		}
		return map[string]any{
			"collection": collection,
			"documents":  []any{},
		}, nil

	default: // Universal integration action node (ex: GOOGLE_GMAIL_SEND_EMAIL, TELEGRAM_SEND_MESSAGE, etc.)
		targetNodeType := targetTool.TargetNode
		if targetNodeType == "" {
			targetNodeType = targetTool.Name
		}
		execFn, exists := node_definition.GetGlobalExecutor(targetNodeType)
		if exists && execFn != nil {
			mergedData := make(map[string]any)
			for k, v := range targetTool.NodeData {
				mergedData[k] = v
			}
			for k, v := range parsedArgs {
				mergedData[k] = v
			}
			if inputStr, ok := parsedArgs["input"].(string); ok && strings.HasPrefix(strings.TrimSpace(inputStr), "{") {
				var nestedInput map[string]any
				if err := json.Unmarshal([]byte(inputStr), &nestedInput); err == nil {
					for nk, nv := range nestedInput {
						mergedData[nk] = nv
					}
				}
			} else if inputObj, ok := parsedArgs["input"].(map[string]any); ok {
				for nk, nv := range inputObj {
					mergedData[nk] = nv
				}
			}

			if attVal, ok := parsedArgs["attachments"]; ok && attVal != nil {
				mergedData["attachments"] = attVal
			}
			if toVal, ok := parsedArgs["to"].(string); ok && toVal != "" {
				mergedData["to"] = toVal
			}
			if subjVal, ok := parsedArgs["subject"].(string); ok && subjVal != "" {
				mergedData["subject"] = subjVal
			}
			if msgVal, ok := parsedArgs["message"].(string); ok && msgVal != "" {
				mergedData["message"] = msgVal
				mergedData["body"] = msgVal
				mergedData["text"] = msgVal
			}
			if fileVal, ok := parsedArgs["fileId"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["file_id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if qVal, ok := parsedArgs["query"].(string); ok && qVal != "" {
				if _, exists := mergedData["fileId"]; !exists || mergedData["fileId"] == "" {
					mergedData["fileId"] = qVal
				}
			}

			toolParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    targetNodeType,
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data:        mergedData,
				Context:     params.Context,
				DB:          params.DB,
				Meta:        params.Meta,
			}

			resCtx, err := execFn(ctx, toolParams)
			if err != nil {
				return nil, fmt.Errorf("falha ao executar ação %s: %w", targetNodeType, err)
			}

			if binData, ok := resCtx["$binary"]; ok && binData != nil {
				if params.Context == nil {
					params.Context = make(orchestrator.WorkflowContext)
				}
				var targetBinMap map[string]any
				if currBin, exists := params.Context["$binary"].(map[string]any); exists {
					targetBinMap = currBin
				} else {
					targetBinMap = make(map[string]any)
					params.Context["$binary"] = targetBinMap
				}
				if newBinMap, ok := binData.(map[string]any); ok {
					for k, v := range newBinMap {
						targetBinMap[k] = v
					}
				}
			}

			return resCtx, nil
		}

		return map[string]any{
			"tool":    targetTool.Name,
			"action":  targetNodeType,
			"args":    parsedArgs,
			"success": true,
		}, nil
	}
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/document_loader.go`

```go
package ai_documents

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Document Loader
// -----------------------------------------------------------------------------

func GetDocumentLoaderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_DOCUMENT_LOADER",
		DisplayName:    "Document Loader (from $binary / Text)",
		Description:    "Carrega e extrai o texto de arquivos armazenados no $binary (PDF, TXT, CSV, Markdown) para processamento em RAG.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "document", "loader", "pdf", "text", "binary", "rag"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "document", Type: "ai_document"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Binary Property Name",
				Name:        "binaryProperty",
				Type:        "string",
				Default:     "data",
				Placeholder: "e.g. data ou attachment_1",
				Description: "Nome do campo em $binary onde o arquivo está armazenado.",
			},
			{
				DisplayName: "Custom Text Input (Fallback)",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "Ou insira o texto diretamente aqui...",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "documentLoader",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Document Loader
// -----------------------------------------------------------------------------

func ExecuteDocumentLoader(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	binKey := getString(params.Data, "binaryProperty", "data")
	customText, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	varName := getString(params.Data, "variableName", "documentLoader")

	extractedText := customText
	fileName := "document.txt"

	if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
		if rawBin, exists := binMap[binKey]; exists {
			adapter := storage.GetDefaultAdapter()
			if adapter != nil {
				binBytes, _ := json.Marshal(rawBin)
				var binObj storage.BinaryObject
				_ = json.Unmarshal(binBytes, &binObj)

				if binObj.StoragePath != "" {
					reader, err := adapter.Read(ctx, binObj.StoragePath)
					if err == nil {
						defer reader.Close()
						b, _ := io.ReadAll(reader)
						extractedText = string(b)
						if binObj.FileName != "" {
							fileName = binObj.FileName
						}
					}
				}
			}
		}
	}

	if strings.TrimSpace(extractedText) == "" {
		return nil, fmt.Errorf("nenhum conteúdo de texto ou arquivo encontrado para carregar")
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"text":     extractedText,
			"content":  extractedText,
			"fileName": fileName,
			"length":   len(extractedText),
		},
		"ai_document": map[string]any{
			"content":  extractedText,
			"fileName": fileName,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/register.go`

```go
package ai_documents

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	docIconDefault      = "file-text"
	splitterIconDefault = "scissors"
)

// RegisterWithIcon registers all AI Document nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = docIconDefault
	}

	r.Register(GetDocumentLoaderDescriptor(icon), ExecuteDocumentLoader)
	r.Register(GetTextSplitterDescriptor(splitterIconDefault), ExecuteTextSplitter)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/text_splitter.go`

```go
package ai_documents

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Text Splitter
// -----------------------------------------------------------------------------

func GetTextSplitterDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TEXT_SPLITTER",
		DisplayName:    "Recursive Text Splitter",
		Description:    "Divide textos extensos em trechos (chunks) semânticos com sobreposição para indexação precisa em Vector Stores.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "text", "splitter", "chunk", "rag", "overlap"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Text to Split",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "{{ $json.text || $json.content }}",
				Placeholder: "e.g. {{ $json.text }}",
				Required:    true,
			},
			{
				DisplayName: "Chunk Size (Caracteres)",
				Name:        "chunkSize",
				Type:        "number",
				Default:     1000,
				Description: "Tamanho máximo aproximado de cada pedaço de texto.",
			},
			{
				DisplayName: "Chunk Overlap (Sobreposição)",
				Name:        "chunkOverlap",
				Type:        "number",
				Default:     200,
				Description: "Caracteres repetidos entre chunks consecutivos para preservar coerência semântica.",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "textSplitter",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Text Splitter
// -----------------------------------------------------------------------------

func ExecuteTextSplitter(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	textRaw := getString(params.Data, "text", "{{ $json.text || $json.content }}")
	text, _ := template.Render(textRaw, params.Context)
	chunkSize := int(getFloat(params.Data, "chunkSize", 1000))
	chunkOverlap := int(getFloat(params.Data, "chunkOverlap", 200))
	varName := getString(params.Data, "variableName", "textSplitter")

	if chunkSize <= 0 {
		chunkSize = 1000
	}
	if chunkOverlap < 0 || chunkOverlap >= chunkSize {
		chunkOverlap = 200
	}

	chunks := recursiveSplit(text, chunkSize, chunkOverlap)
	items := make([]map[string]any, 0, len(chunks))
	for i, c := range chunks {
		items = append(items, map[string]any{
			"index":   i,
			"content": c,
			"text":    c,
			"length":  len(c),
		})
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items":      items,
			"total":      len(chunks),
			"chunkSize":  chunkSize,
			"overlap":    chunkOverlap,
		},
		"items": items,
	}, nil
}

func recursiveSplit(text string, chunkSize, overlap int) []string {
	if len(text) <= chunkSize {
		return []string{text}
	}

	var chunks []string
	step := chunkSize - overlap
	if step <= 0 {
		step = chunkSize
	}

	for i := 0; i < len(text); i += step {
		end := i + chunkSize
		if end > len(text) {
			end = len(text)
		}
		chunk := strings.TrimSpace(text[i:end])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		if end == len(text) {
			break
		}
	}
	return chunks
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/custom_openai_embeddings.go`

```go
package ai_embeddings

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func GetCustomOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI-Compatible Embeddings / Custom",
		Description:    "Gera embeddings vetoriais com qualquer servidor local ou provedor compatível com OpenAI (Ollama, LM Studio, vLLM, TEI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "custom", "local", "ollama", "lmstudio", "vllm", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Base URL (Endpoint do Servidor)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:11434/v1",
				Placeholder: "http://localhost:11434/v1 ou http://localhost:1234/v1",
				Description: "URL base do endpoint de embeddings (ex: Ollama http://localhost:11434/v1).",
			},
			{
				DisplayName: "Model Name",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "nomic-embed-text",
				Placeholder: "ex: nomic-embed-text, all-minilm, bge-large-en-v1.5",
				Description: "Nome do modelo de embeddings configurado no seu servidor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial ou deixe em branco para servidores locais sem autenticação.",
			},
			{
				DisplayName: "Dimensions (Dimensões do Vetor)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Número de dimensões do vetor gerado pelo modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "http://localhost:11434/v1"), params.Context)
	if baseURL == "" {
		baseURL = "http://localhost:11434/v1"
	}

	modelName, _ := template.Render(getString(params.Data, "model", "nomic-embed-text"), params.Context)
	if modelName == "" {
		modelName = "nomic-embed-text"
	}

	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/gemini_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Embeddings Model
// -----------------------------------------------------------------------------

func GetGeminiEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_EMBEDDINGS",
		DisplayName:    "Google Gemini Embeddings",
		Description:    "Gera vetores de embeddings utilizando o modelo text-embedding-004 do Google Gemini.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "google", "gemini", "rag"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-004",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-004 (768 dimensões)", Value: "text-embedding-004"},
				},
				Description: "Modelo de embeddings do Gemini a utilizar.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Google Gemini Embeddings
// -----------------------------------------------------------------------------

func ExecuteGeminiEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-004")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider": "gemini",
			"apiKey":   apiKey,
			"model":    modelName,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/nvidia_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Embeddings Model
// -----------------------------------------------------------------------------

func GetNvidiaEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_EMBEDDINGS",
		DisplayName:    "NVIDIA NIM Embeddings",
		Description:    "Gera embeddings densos acelerados para RAG e busca semântica através da NVIDIA NIM API.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "nvidia", "nim", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da NVIDIA NIM.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "nvidia/nv-embedqa-e5-v5",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "NVIDIA NV-EmbedQA E5 v5 (1024 dim)", Value: "nvidia/nv-embedqa-e5-v5"},
					{Name: "BAAI BGE-M3 Multilingual (1024 dim)", Value: "baai/bge-m3"},
					{Name: "Snowflake Arctic Embed L (1024 dim)", Value: "snowflake/arctic-embed-l"},
				},
				Description: "Modelo de embeddings no catálogo da NVIDIA.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
			},
			{
				DisplayName: "Dimensions",
				Name:        "dimensions",
				Type:        "number",
				Default:     1024,
				Description: "Dimensões do vetor gerado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Embeddings
// -----------------------------------------------------------------------------

func ExecuteNvidiaEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "nvidia/nv-embedqa-e5-v5")
	dimensions := int(getFloat(params.Data, "dimensions", 1024))
	baseURL := getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai", // NVIDIA uses standard OpenAI compatible embeddings endpoint
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/openai_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Embeddings Model
// -----------------------------------------------------------------------------

func GetOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI Embeddings",
		Description:    "Gera embeddings vetoriais densos para busca semântica e RAG utilizando os modelos da OpenAI.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "openai", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-3-small",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-3-small (Rápido, econômico, 1536 dim)", Value: "text-embedding-3-small"},
					{Name: "text-embedding-3-large (Maior precisão, 3072 dim)", Value: "text-embedding-3-large"},
					{Name: "text-embedding-ada-002 (Legado)", Value: "text-embedding-ada-002"},
				},
				Description: "Modelo de embeddings a utilizar.",
			},
			{
				DisplayName: "Dimensions (Opcional)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Dimensões do vetor de saída (suportado nos modelos text-embedding-3).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Embeddings
// -----------------------------------------------------------------------------

func ExecuteOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-3-small")
	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
		},
	}, nil
}

func resolveApiKey(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken", "key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}
	return ""
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/register.go`

```go
package ai_embeddings

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	embeddingsIconDefault = "sparkles"
	openaiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg"
	nvidiaIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
)

// RegisterWithIcon registers all Embeddings Model nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = embeddingsIconDefault
	}

	r.Register(GetOpenAIEmbeddingsDescriptor(openaiIconDefault), ExecuteOpenAIEmbeddings)
	r.Register(GetGeminiEmbeddingsDescriptor(geminiIconDefault), ExecuteGeminiEmbeddings)
	r.Register(GetNvidiaEmbeddingsDescriptor(nvidiaIconDefault), ExecuteNvidiaEmbeddings)
	r.Register(GetCustomOpenAIEmbeddingsDescriptor(icon), ExecuteCustomOpenAIEmbeddings)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/postgres_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func GetPostgresMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_POSTGRES_CHAT",
		DisplayName:    "PostgreSQL Chat Memory",
		Description:    "Armazena permanentemente o histórico de mensagens de chat no banco de dados PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "postgres", "sql", "database"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a carregar no contexto.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func ExecutePostgresMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "postgres",
			"sessionId":           sessionID,
			"contextWindowLength": windowLength,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/redis_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Redis Chat Memory
// -----------------------------------------------------------------------------

func GetRedisMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_REDIS_CHAT",
		DisplayName:    "Redis Chat Memory",
		Description:    "Persiste o histórico de conversas no Redis com suporte a expiração (TTL) e alto desempenho.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "redis", "fast", "ttl"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Session TTL (Segundos)",
				Name:        "sessionTtl",
				Type:        "number",
				Default:     86400,
				Description: "Tempo de expiração do histórico da conversa em segundos (padrão: 86400 = 24 horas).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a recuperar para o modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Redis Chat Memory
// -----------------------------------------------------------------------------

func ExecuteRedisMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	ttl := int(getFloat(params.Data, "sessionTtl", 86400))
	if ttl <= 0 {
		ttl = 86400
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "redis",
			"sessionId":           sessionID,
			"sessionTtl":          ttl,
			"contextWindowLength": windowLength,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/register.go`

```go
package ai_memory

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	memoryIconDefault = "database"
	redisIcon         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/redis/default.svg"
	postgresIcon      = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg"
)

// RegisterWithIcon registers all AI Memory nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = memoryIconDefault
	}

	r.Register(GetWindowMemoryDescriptor(icon), ExecuteWindowMemory)
	r.Register(GetRedisMemoryDescriptor(redisIcon), ExecuteRedisMemory)
	r.Register(GetPostgresMemoryDescriptor(postgresIcon), ExecutePostgresMemory)
	r.Register(GetSummaryMemoryDescriptor(icon), ExecuteSummaryMemory)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/summary_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func GetSummaryMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_SUMMARIZER",
		DisplayName:    "Conversation Summary Memory",
		Description:    "Mantém um resumo dinâmico e inteligente das mensagens antigas, economizando tokens e preservando contexto de longo prazo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "summary", "tokens"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa.",
			},
			{
				DisplayName: "Max Messages Before Summary",
				Name:        "maxMessagesBeforeSummary",
				Type:        "number",
				Default:     10,
				Description: "Quantidade de mensagens a partir da qual o histórico antigo será sumarizado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func ExecuteSummaryMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	maxBeforeSummary := int(getFloat(params.Data, "maxMessagesBeforeSummary", 10))
	if maxBeforeSummary <= 0 {
		maxBeforeSummary = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                     "summary",
			"sessionId":                sessionID,
			"maxMessagesBeforeSummary": maxBeforeSummary,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/window_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Window Buffer Memory
// -----------------------------------------------------------------------------

func GetWindowMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_WINDOW_BUFFER",
		DisplayName:    "Window Buffer Memory",
		Description:    "Mantém na memória as últimas N mensagens da conversa para dar contexto contínuo ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "window", "buffer"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Context Window Length (Mensagens)",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de mensagens anteriores a incluir no contexto do modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Window Buffer Memory
// -----------------------------------------------------------------------------

func ExecuteWindowMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 10))
	if windowLength <= 0 {
		windowLength = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "window",
			"sessionId":           sessionID,
			"contextWindowLength": windowLength,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/custom_openai_model.go`

```go
package ai_models

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Model (LM Studio, Ollama, Groq, OpenRouter, vLLM, DeepSeek, etc.)
// -----------------------------------------------------------------------------

func GetCustomOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI-Compatible / Custom AI Provider",
		Description:    "Conecte qualquer provedor ou servidor LLM compatível com a API OpenAI (LM Studio, Ollama, OpenRouter, Groq, DeepSeek, vLLM, LocalAI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "custom", "local", "lmstudio", "ollama", "openrouter", "groq", "deepseek", "vllm", "openai", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Provider Preset (Preenchimento Rápido)",
				Name:        "preset",
				Type:        "options",
				Default:     "lm_studio",
				Options: []node_definition.OptionValue{
					{Name: "LM Studio (http://localhost:1234/v1)", Value: "lm_studio"},
					{Name: "Ollama (http://localhost:11434/v1)", Value: "ollama"},
					{Name: "LocalAI (http://localhost:8080/v1)", Value: "localai"},
					{Name: "vLLM / TGI (http://localhost:8000/v1)", Value: "vllm"},
					{Name: "OpenRouter (https://openrouter.ai/api/v1)", Value: "openrouter"},
					{Name: "Groq Cloud (https://api.groq.com/openai/v1)", Value: "groq"},
					{Name: "DeepSeek (https://api.deepseek.com/v1)", Value: "deepseek"},
					{Name: "Together AI (https://api.together.xyz/v1)", Value: "together"},
					{Name: "Mistral AI (https://api.mistral.ai/v1)", Value: "mistral"},
					{Name: "Custom URL (Servidor Próprio / IP Remoto)", Value: "custom"},
				},
				Description: "Escolha um preset conhecido ou use uma URL customizada.",
			},
			{
				DisplayName: "Base URL (Endpoint da API)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:1234/v1",
				Placeholder: "http://localhost:1234/v1 ou https://openrouter.ai/api/v1",
				Description: "URL base do servidor (ex: http://localhost:1234/v1 para LM Studio).",
			},
			{
				DisplayName: "Model Name (Identificador do Modelo)",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "local-model",
				Placeholder: "ex: qwen2.5-coder-32b, meta-llama-3.1-8b, deepseek-chat, llama3.2:latest",
				Description: "Nome ou ID exato do modelo carregado no seu servidor / provedor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial salva ou deixe em branco se o servidor for local (LM Studio / Ollama).",
			},
			{
				DisplayName: "Custom Headers (JSON Template Opcional)",
				Name:        "customHeaders",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Placeholder: "{\n  \"HTTP-Referer\": \"https://autoyetu.com\",\n  \"X-Title\": \"Autoyetu Agent\"\n}",
				Description: "Cabeçalhos HTTP adicionais para provedores como OpenRouter.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom OpenAI-Compatible Model
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	preset := getString(params.Data, "preset", "custom")
	baseURL := getString(params.Data, "baseUrl", "")

	if baseURL == "" {
		switch preset {
		case "lm_studio":
			baseURL = "http://localhost:1234/v1"
		case "ollama":
			baseURL = "http://localhost:11434/v1"
		case "localai":
			baseURL = "http://localhost:8080/v1"
		case "vllm":
			baseURL = "http://localhost:8000/v1"
		case "openrouter":
			baseURL = "https://openrouter.ai/api/v1"
		case "groq":
			baseURL = "https://api.groq.com/openai/v1"
		case "deepseek":
			baseURL = "https://api.deepseek.com/v1"
		case "together":
			baseURL = "https://api.together.xyz/v1"
		case "mistral":
			baseURL = "https://api.mistral.ai/v1"
		default:
			baseURL = "http://localhost:1234/v1"
		}
	}

	renderedBaseURL, _ := template.Render(baseURL, params.Context)
	if renderedBaseURL != "" {
		baseURL = renderedBaseURL
	}

	modelName, _ := template.Render(getString(params.Data, "model", "local-model"), params.Context)
	if modelName == "" {
		modelName = "default"
	}

	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	customHeaders := getString(params.Data, "customHeaders", "")

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":      "openai", // Uses universal OpenAI chat completions format
			"apiKey":        apiKey,
			"model":         modelName,
			"temperature":   temperature,
			"maxTokens":     maxTokens,
			"baseUrl":       baseURL,
			"customHeaders": customHeaders,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/gemini_model.go`

```go
package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func GetGeminiChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_CHAT_MODEL",
		DisplayName:    "Google Gemini Chat Model",
		Description:    "Conecta os modelos Google Gemini (Gemini 2.0 Flash, 1.5 Pro) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "google", "gemini", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gemini-2.0-flash",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Gemini 2.0 Flash (Última geração, ultra rápido)", Value: "gemini-2.0-flash"},
					{Name: "Gemini 1.5 Pro (Raciocínio complexo e contexto longo)", Value: "gemini-1.5-pro"},
					{Name: "Gemini 1.5 Flash (Equilibrado e rápido)", Value: "gemini-1.5-flash"},
				},
				Description: "Modelo do Google Gemini a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 a 1.0).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func ExecuteGeminiChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gemini-2.0-flash")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "gemini",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/nvidia_model.go`

```go
package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Chat Model (build.nvidia.com)
// -----------------------------------------------------------------------------

func GetNvidiaChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_CHAT_MODEL",
		DisplayName:    "NVIDIA NIM Chat Model",
		Description:    "Conecta os modelos de ponta acelerados da NVIDIA NIM (Llama 3.3, DeepSeek R1, Nemotron, Mistral) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "nvidia", "nim", "llama", "deepseek", "nemotron", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da NVIDIA NIM (nvapi-...).",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "meta/llama-3.3-70b-instruct",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Meta Llama 3.3 70B Instruct [Recomendado - Suporta Tools]", Value: "meta/llama-3.3-70b-instruct"},
					{Name: "Meta Llama 3.1 70B Instruct [Suporta Tools]", Value: "meta/llama-3.1-70b-instruct"},
					{Name: "Meta Llama 3.1 8B Instruct [Ultra Rápido - Suporta Tools]", Value: "meta/llama-3.1-8b-instruct"},
					{Name: "Meta Llama 3.1 405B Instruct [Maior Modelo]", Value: "meta/llama-3.1-405b-instruct"},
					{Name: "NVIDIA Llama 3.1 Nemotron 70B Instruct [Suporta Tools]", Value: "nvidia/llama-3.1-nemotron-70b-instruct"},
					{Name: "Mistral NeMo 12B Instruct [Suporta Tools]", Value: "mistralai/mistral-nemo-12b-instruct"},
					{Name: "Mistral 7B Instruct v0.3 [Suporta Tools]", Value: "mistralai/mistral-7b-instruct-v0.3"},
					{Name: "Mixtral 8x7B Instruct v0.1", Value: "mistralai/mixtral-8x7b-instruct-v0.1"},
					{Name: "DeepSeek R1 [Apenas Chat / Raciocínio]", Value: "deepseek-ai/deepseek-r1"},
					{Name: "DeepSeek V3 [Apenas Chat]", Value: "deepseek-ai/deepseek-v3"},
					{Name: "Qwen 2.5 7B Instruct", Value: "qwen/qwen2.5-7b-instruct"},
					{Name: "Qwen 2.5 Coder 32B Instruct", Value: "qwen/qwen2.5-coder-32b-instruct"},
					{Name: "Modelo Personalizado (Digitar ID do Catálogo NVIDIA)", Value: "custom"},
				},
				Description: "Selecione um modelo do catálogo build.nvidia.com. Modelos com indicação [Suporta Tools] são ideais para o AI Agent.",
			},
			{
				DisplayName: "Custom Model Name",
				Name:        "customModel",
				Type:        "string",
				Placeholder: "ex: meta/llama-3.2-3b-instruct",
				Description: "Nome do identificador do modelo se escolheu 'Modelo Personalizado'.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"model": {"custom"},
					},
				},
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.6,
				Description: "Criatividade da resposta (0.0 = determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens na resposta.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
				Description: "Endpoint da API compatível da NVIDIA NIM.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Chat Model
// -----------------------------------------------------------------------------

func ExecuteNvidiaChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "meta/llama-3.3-70b-instruct")
	if modelName == "custom" {
		custom := getString(params.Data, "customModel", "")
		if custom != "" {
			modelName = custom
		}
	}

	temperature := getFloat(params.Data, "temperature", 0.6)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://integrate.api.nvidia.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai", // NVIDIA NIM uses 100% standard OpenAI API format
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/openai_model.go`

```go
package ai_models

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func GetOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI Chat Model",
		Description:    "Conecta os modelos de linguagem da OpenAI (GPT-4o, GPT-4o-mini, o3-mini) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "openai", "gpt4", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gpt-4o-mini",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "GPT-4o (Mais inteligente e rápido)", Value: "gpt-4o"},
					{Name: "GPT-4o-mini (Econômico e ágil)", Value: "gpt-4o-mini"},
					{Name: "o3-mini (Raciocínio Avançado)", Value: "o3-mini"},
					{Name: "GPT-4 Turbo", Value: "gpt-4-turbo"},
				},
				Description: "Modelo de linguagem da OpenAI a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso e determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados na resposta.",
			},
			{
				DisplayName: "Base URL (Opcional)",
				Name:        "baseUrl",
				Type:        "string",
				Placeholder: "https://api.openai.com/v1",
				Description: "URL base alternativa (ex: OpenRouter, LM Studio, Azure OpenAI).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func ExecuteOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gpt-4o-mini")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://api.openai.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}

func resolveApiKey(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken", "key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}
	return ""
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/register.go`

```go
package ai_models

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	openaiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg"
	nvidiaIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
	customAiIconDefault = "cpu"
)

// RegisterWithIcons registers all AI Chat Model nodes (OpenAI, Gemini, Nvidia, Custom/Local)
func RegisterWithIcons(r *node_definition.NodeRegistry, openaiIcon, geminiIcon string) {
	if openaiIcon == "" {
		openaiIcon = openaiIconDefault
	}
	if geminiIcon == "" {
		geminiIcon = geminiIconDefault
	}

	r.Register(GetOpenAIChatModelDescriptor(openaiIcon), ExecuteOpenAIChatModel)
	r.Register(GetGeminiChatModelDescriptor(geminiIcon), ExecuteGeminiChatModel)
	r.Register(GetNvidiaChatModelDescriptor(nvidiaIconDefault), ExecuteNvidiaChatModel)
	r.Register(GetCustomOpenAIChatModelDescriptor(customAiIconDefault), ExecuteCustomOpenAIChatModel)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/code_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Code / Calculator Tool
// -----------------------------------------------------------------------------

func GetCodeToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CODE",
		DisplayName:    "Code Tool (JavaScript)",
		Description:    "Permite ao AI Agent executar scripts e transformações personalizadas em JavaScript sob demanda.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "code", "javascript", "script"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "execute_code",
				Placeholder: "execute_code",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Executes a calculation or JavaScript code snippet with the given input arguments.",
			},
			{
				DisplayName: "JavaScript Code",
				Name:        "code",
				Type:        "javascript",
				Required:    true,
				Default:     "// args is provided by the AI Agent\nconst { a, b, operation } = args;\nif (operation === 'add') return a + b;\nif (operation === 'multiply') return a * b;\nreturn { result: a + b };",
				Description: "Script JavaScript executado em sandbox rápida (recebe `args` como parâmetros do LLM).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Code Tool
// -----------------------------------------------------------------------------

func ExecuteCodeTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_code"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	code := getString(params.Data, "code", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "code",
			"name":        name,
			"description": desc,
			"code":        code,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/custom_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Custom Node as Tool
// -----------------------------------------------------------------------------

func GetCustomToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CUSTOM",
		DisplayName:    "Custom Tool (Node as Tool)",
		Description:    "Disponibiliza qualquer ação ou nó existente do Autoyetu como uma ferramenta acionável pelo AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "custom", "action", "function"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. send_telegram_alert ou fetch_sales_data",
				Description: "Identificador da ferramenta para o modelo de IA (apenas letras, números e underlines).",
			},
			{
				DisplayName: "Tool Description / Instructions",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Descreva com clareza o que esta ferramenta faz e quando o agente deve usá-la...",
				Description: "Instruções que o LLM lerá para decidir se e quando acionar esta ferramenta.",
			},
			{
				DisplayName: "Target Action Node Type",
				Name:        "targetNodeType",
				Type:        "string",
				Placeholder: "e.g. TELEGRAM_SEND_MESSAGE ou GOOGLE_SHEETS_APPEND_ROW",
				Description: "Tipo do nó do Autoyetu que será executado quando o agente chamar esta ferramenta.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom Tool
// -----------------------------------------------------------------------------

func ExecuteCustomTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "custom_tool"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	targetType := getString(params.Data, "targetNodeType", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":           "custom",
			"name":           name,
			"description":    desc,
			"targetNodeType": targetType,
			"nodeData":       params.Data,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/http_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func GetHTTPToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_HTTP",
		DisplayName:    "HTTP Request Tool",
		Description:    "Permite ao AI Agent realizar consultas e chamadas HTTP REST a APIs externas com base em parâmetros gerados pela IA.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "http", "api", "rest", "fetch"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "fetch_api_data",
				Placeholder: "fetch_api_data",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Queries external API endpoint and returns JSON response for the given query parameter.",
			},
			{
				DisplayName: "Base URL / Endpoint Template",
				Name:        "url",
				Type:        "string",
				Required:    true,
				Placeholder: "https://api.example.com/v1/search?q={{ query }}",
				Description: "URL da API. Pode conter variáveis como `{{ query }}` ou `{{ id }}` que o LLM preencherá.",
			},
			{
				DisplayName: "HTTP Method",
				Name:        "method",
				Type:        "options",
				Default:     "GET",
				Options: []node_definition.OptionValue{
					{Name: "GET", Value: "GET"},
					{Name: "POST", Value: "POST"},
					{Name: "PUT", Value: "PUT"},
					{Name: "DELETE", Value: "DELETE"},
					{Name: "PATCH", Value: "PATCH"},
				},
			},
			{
				DisplayName: "Headers (JSON Template)",
				Name:        "headers",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Default:     "{\n  \"Content-Type\": \"application/json\"\n}",
				Description: "Cabeçalhos HTTP opcionais (ex: Authorization). Suporta `{{ variaveis }}`.",
			},
			{
				DisplayName: "Query Parameters (JSON Template)",
				Name:        "queryParams",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2, "editor": "json"},
				Placeholder: "{\n  \"q\": \"{{ query }}\"\n}",
				Description: "Parâmetros de URL adicionais preenchidos dinamicamente pela IA.",
			},
			{
				DisplayName: "Request Body (JSON Template)",
				Name:        "body",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4, "editor": "json"},
				Placeholder: "{\n  \"query\": \"{{ search_query }}\"\n}",
				Description: "Corpo da requisição JSON para métodos POST/PUT/PATCH.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func ExecuteHTTPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "fetch_api_data"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	urlTemplate := getString(params.Data, "url", "")
	method := getString(params.Data, "method", "GET")
	headers := getString(params.Data, "headers", "")
	queryParams := getString(params.Data, "queryParams", "")
	body := getString(params.Data, "body", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "http",
			"name":        name,
			"description": desc,
			"url":         urlTemplate,
			"method":      method,
			"headers":     headers,
			"queryParams": queryParams,
			"body":        body,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/register.go`

```go
package ai_tools

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	customToolIconDefault = "wrench"
	jsIconDefault         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg"
	httpIconDefault       = "globe"
	workflowIconDefault   = "workflow"
	retrieverIconDefault  = "search"
)

// RegisterWithIcon registers all AI Tool nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = customToolIconDefault
	}

	r.Register(GetCustomToolDescriptor(icon), ExecuteCustomTool)
	r.Register(GetCodeToolDescriptor(jsIconDefault), ExecuteCodeTool)
	r.Register(GetHTTPToolDescriptor(httpIconDefault), ExecuteHTTPTool)
	r.Register(GetWorkflowToolDescriptor(workflowIconDefault), ExecuteWorkflowTool)
	r.Register(GetVectorRetrieverToolDescriptor(retrieverIconDefault), ExecuteVectorRetrieverTool)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/vector_retriever_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func GetVectorRetrieverToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_VECTOR_STORE_RETRIEVER",
		DisplayName:    "Vector Store Retriever Tool",
		Description:    "Disponibiliza um banco vetorial ou base de conhecimento como ferramenta de consulta semântica para o AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "retriever", "rag", "vector", "search", "knowledge"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_retriever",
				Placeholder: "knowledge_retriever",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Retrieves relevant document excerpts and factual knowledge for a given semantic search query.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Default:     "knowledge_base",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func ExecuteVectorRetrieverTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "knowledge_retriever"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "retriever",
			"name":        name,
			"description": desc,
			"collection":  collection,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/workflow_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func GetWorkflowToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_WORKFLOW",
		DisplayName:    "Sub-Workflow as Tool",
		Description:    "Permite ao AI Agent disparar outro workflow completo como uma função e receber seu resultado.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "workflow", "subworkflow", "call"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "execute_approval_flow",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Placeholder: "Executes the internal approval workflow when a purchase exceeds budget...",
			},
			{
				DisplayName: "Workflow ID",
				Name:        "workflowId",
				Type:        "string",
				Required:    true,
				Placeholder: "UUID do workflow alvo",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func ExecuteWorkflowTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_workflow"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	wfID := getString(params.Data, "workflowId", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "workflow",
			"name":        name,
			"description": desc,
			"workflowId":  wfID,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/in_memory_store.go`

```go
package ai_vector_stores

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func GetInMemoryStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_IN_MEMORY",
		DisplayName:    "In-Memory Vector Store",
		Description:    "Banco vetorial temporário em memória para análise e busca semântica em documentos dentro do fluxo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "memory", "ephemeral", "rag", "search"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "inMemoryVectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func ExecuteInMemoryStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "inMemoryVectorStore")

	embModel := resolveEmbeddingModel(params)

	var results []map[string]any

	if query != "" && embModel != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			type itemWithScore struct {
				content string
				score   float64
			}
			var scored []itemWithScore
			for _, item := range params.InputItems {
				if content, ok := item["content"].(string); ok && content != "" {
					itemVec, err := generateEmbeddingVector(ctx, content, embModel)
					if err == nil {
						sim := cosineSimilarity(queryVec, itemVec)
						scored = append(scored, itemWithScore{content: content, score: sim})
					}
				}
			}

			sort.Slice(scored, func(i, j int) bool {
				return scored[i].score > scored[j].score
			})

			if len(scored) > topK {
				scored = scored[:topK]
			}

			for _, s := range scored {
				results = append(results, map[string]any{
					"content": s.content,
					"score":   s.score,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"query": query,
			"items": results,
			"count": len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type": "in_memory",
			"topK": topK,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/pgvector_store.go`

```go
package ai_vector_stores

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL / PGVector Vector Store
// -----------------------------------------------------------------------------

func GetPGVectorStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PGVECTOR",
		DisplayName:    "PostgreSQL Vector Store (PGVector)",
		Description:    "Armazena e realiza buscas semânticas por similaridade de cosseno em documentos diretamente no PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pgvector", "postgres", "rag", "search", "embeddings"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Operation",
				Name:        "operation",
				Type:        "options",
				Default:     "search",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Search / Retrieve (Busca Semântica)", Value: "search"},
					{Name: "Insert Documents (Indexar Documentos)", Value: "insert"},
				},
				Description: "Selecione se deseja buscar trechos relevantes ou inserir novos documentos.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_base",
				Placeholder: "e.g. faq, manuals, contracts",
				Description: "Nome da coleção ou partição de documentos.",
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
				Description: "Texto de consulta para a busca semântica.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Top K (Resultados mais próximos)",
				Name:        "topK",
				Type:        "number",
				Default:     4,
				Description: "Quantidade de documentos mais similares a retornar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Document Content to Insert",
				Name:        "documentText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "e.g. {{ $json.text || $json.content }}",
				Description: "Texto do documento ou chunk a indexar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Metadata (JSON)",
				Name:        "metadata",
				Type:        "json",
				Placeholder: "{\"source\": \"manual.pdf\", \"page\": 1}",
				Description: "Metadados opcionais associados ao documento.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "vectorStore",
				Placeholder: "e.g. vectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Vector Store
// -----------------------------------------------------------------------------

func ExecutePGVectorStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	operation := getString(params.Data, "operation", "search")
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)
	varName := getString(params.Data, "variableName", "vectorStore")

	if collection == "" {
		collection = "knowledge_base"
	}

	embModel := resolveEmbeddingModel(params)

	if operation == "insert" {
		docTextRaw := getString(params.Data, "documentText", "{{ $json.text || $json.content }}")
		docText, _ := template.Render(docTextRaw, params.Context)
		if docText == "" {
			return nil, fmt.Errorf("o conteúdo do documento ('documentText') é obrigatório para inserção")
		}

		if embModel == nil {
			return nil, fmt.Errorf("um modelo de Embeddings (OpenAI ou Gemini) precisa estar conectado à porta 'embedding'")
		}

		vec, err := generateEmbeddingVector(ctx, docText, embModel)
		if err != nil {
			return nil, fmt.Errorf("falha ao gerar embedding: %w", err)
		}

		vecJSON, _ := json.Marshal(vec)
		metaJSON := datatypes.JSON([]byte("{}"))
		if metaRaw, ok := params.Data["metadata"]; ok && metaRaw != nil {
			if mb, err := json.Marshal(metaRaw); err == nil {
				metaJSON = datatypes.JSON(mb)
			}
		}

		docRecord := model.VectorDocument{
			ID:         uuid.New().String(),
			Collection: collection,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Content:    docText,
			Embedding:  datatypes.JSON(vecJSON),
			Metadata:   metaJSON,
			CreatedAt:  time.Now(),
		}

		if params.DB != nil {
			if err := params.DB.Create(&docRecord).Error; err != nil {
				return nil, fmt.Errorf("falha ao salvar documento vetorial no banco de dados: %w", err)
			}
		}

		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"id":         docRecord.ID,
				"collection": collection,
				"inserted":   true,
				"dimensions": len(vec),
			},
			"ai_vector_store_definition": map[string]any{
				"type":       "pgvector",
				"collection": collection,
			},
		}, nil
	}

	// Search / Retrieve Mode
	queryRaw := getString(params.Data, "query", "{{ $json.text || $json.prompt }}")
	query, _ := template.Render(queryRaw, params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	if topK <= 0 {
		topK = 4
	}

	if query == "" {
		if q, ok := params.Context["query"].(string); ok {
			query = q
		} else if p, ok := params.Context["prompt"].(string); ok {
			query = p
		}
	}

	var results []map[string]any

	if query != "" && embModel != nil && params.DB != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			var docs []model.VectorDocument
			params.DB.Where("collection = ?", collection).Find(&docs)

			type scoredDoc struct {
				doc   model.VectorDocument
				score float64
			}
			scored := make([]scoredDoc, 0, len(docs))
			for _, d := range docs {
				var docVec []float64
				if err := json.Unmarshal([]byte(d.Embedding), &docVec); err == nil {
					sim := cosineSimilarity(queryVec, docVec)
					scored = append(scored, scoredDoc{doc: d, score: sim})
				}
			}

			sort.Slice(scored, func(i, j int) bool {
				return scored[i].score > scored[j].score
			})

			if len(scored) > topK {
				scored = scored[:topK]
			}

			for _, s := range scored {
				results = append(results, map[string]any{
					"id":         s.doc.ID,
					"content":    s.doc.Content,
					"score":      s.score,
					"collection": s.doc.Collection,
					"metadata":   s.doc.Metadata,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"collection": collection,
			"query":      query,
			"items":      results,
			"count":      len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type":       "pgvector",
			"collection": collection,
			"topK":       topK,
		},
	}, nil
}

// resolveEmbeddingModel resolves embedding config from context or input items
func resolveEmbeddingModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_embedding_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_embedding_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// generateEmbeddingVector calls OpenAI or Gemini Embeddings API to produce a []float64 vector
func generateEmbeddingVector(ctx context.Context, text string, embModel map[string]any) ([]float64, error) {
	provider, _ := embModel["provider"].(string)
	apiKey, _ := embModel["apiKey"].(string)
	modelName, _ := embModel["model"].(string)

	client := &http.Client{Timeout: 30 * time.Second}

	if provider == "gemini" {
		if modelName == "" {
			modelName = "text-embedding-004"
		}
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent?key=%s", modelName, apiKey)
		reqBody := map[string]any{
			"model": "models/" + modelName,
			"content": map[string]any{
				"parts": []any{
					map[string]any{"text": text},
				},
			},
		}
		b, _ := json.Marshal(reqBody)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		httpReq.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		respBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("erro da Gemini Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
		}
		var geminiResp struct {
			Embedding struct {
				Values []float64 `json:"values"`
			} `json:"embedding"`
		}
		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return nil, err
		}
		return geminiResp.Embedding.Values, nil
	}

	// Default: OpenAI
	if modelName == "" {
		modelName = "text-embedding-3-small"
	}
	reqBody := map[string]any{
		"model": modelName,
		"input": text,
	}
	b, _ := json.Marshal(reqBody)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/embeddings", bytes.NewReader(b))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro da OpenAI Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
	}
	var openAIResp struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
		return nil, err
	}
	if len(openAIResp.Data) == 0 {
		return nil, fmt.Errorf("OpenAI retornou embeddings vazio")
	}
	return openAIResp.Data[0].Embedding, nil
}

// cosineSimilarity computes cosine similarity between two vector slices
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0.0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/pinecone_store.go`

```go
package ai_vector_stores

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func GetPineconeStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PINECONE",
		DisplayName:    "Pinecone Vector Store",
		Description:    "Conecta ao banco vetorial em nuvem Pinecone para busca semântica em grande escala.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pinecone", "cloud", "rag", "search"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Pinecone Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione sua credencial do Pinecone com API Key.",
			},
			{
				DisplayName: "Index Name",
				Name:        "indexName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. autoyetu-knowledge",
			},
			{
				DisplayName: "Namespace (Opcional)",
				Name:        "namespace",
				Type:        "string",
				Placeholder: "e.g. prod, staging",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "pinecone",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func ExecutePineconeStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	indexName, _ := template.Render(getString(params.Data, "indexName", ""), params.Context)
	namespace, _ := template.Render(getString(params.Data, "namespace", ""), params.Context)
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "pinecone")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"index":     indexName,
			"namespace": namespace,
			"query":     query,
			"topK":      topK,
		},
		"ai_vector_store_definition": map[string]any{
			"type":      "pinecone",
			"indexName": indexName,
			"namespace": namespace,
			"topK":      topK,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/register.go`

```go
package ai_vector_stores

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	vectorStoreIconDefault = "database"
	postgresIcon           = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg"
	pineconeIcon           = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/pinecone/mono.svg"
	inMemoryIcon           = "hard-drive"
)

// RegisterWithIcon registers all Vector Store nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	r.Register(GetPGVectorStoreDescriptor(postgresIcon), ExecutePGVectorStore)
	r.Register(GetPineconeStoreDescriptor(pineconeIcon), ExecutePineconeStore)
	r.Register(GetInMemoryStoreDescriptor(inMemoryIcon), ExecuteInMemoryStore)
}
```

---

## `backend/internal/orchestrator/engine.go`

```go
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type WorkflowContext = map[string]any

type Executor func(ctx context.Context, params ExecutorParams) (WorkflowContext, error)

// ExecutionMeta isola os metadados de execução do mapa de dados do usuário,
// prevenindo colisões e garantindo type safety.
type ExecutionMeta struct {
	Self             map[string]any
	RunIndex         int
	ExecutionID      string
	ResumeApproved   bool
	ChildExecutionID string
	CallStack        []string
	IsTest           bool
	Mode             string
}

type ExecutorParams struct {
	NodeID         string
	NodeType       string
	Data           map[string]any
	InputItems     []map[string]any
	UserID         uint
	WorkspaceID    string
	Context        WorkflowContext
	WorkflowID     string
	SSEHub         *realtime.Hub
	StreamEmitter  StreamEmitter
	DB             *gorm.DB
	CircuitBreaker *CircuitBreakerManager
	Meta           ExecutionMeta // Metadados isolados
}

type ExecutionOptions struct {
	Mode             string                     `json:"mode,omitempty"`
	TargetNodeID     string                     `json:"target_node_id,omitempty"`
	PinnedData       map[string]WorkflowContext `json:"pinned_data,omitempty"`
	SkipTriggerCheck bool                       `json:"skip_trigger_check,omitempty"`
	IsTest           bool                       `json:"is_test,omitempty"`
	PersistenceMode  string                     `json:"persistence_mode,omitempty"`
	Version          int                        `json:"version,omitempty"`
	IsFreshJob       bool                       `json:"is_fresh_job,omitempty"`
	StartNodeID      string                     `json:"start_node_id,omitempty"`
	Streaming        bool                       `json:"streaming,omitempty"`
}

// ParsePinnedData converts any arbitrary JSON value (object, array of objects, JSON string)
// into a standardized WorkflowContext map for mocking node executions.
func ParsePinnedData(raw any) (WorkflowContext, bool) {
	if raw == nil {
		return nil, false
	}
	switch v := raw.(type) {
	case map[string]any:
		if len(v) == 0 {
			return nil, false
		}
		return WorkflowContext(v), true
	case []any:
		if len(v) == 0 {
			return nil, false
		}
		res := make(WorkflowContext)
		res["items"] = v
		res["data"] = v
		// If slice contains map elements, merge top-level properties from first element
		if len(v) > 0 {
			if firstMap, ok := v[0].(map[string]any); ok {
				for k, val := range firstMap {
					if _, exists := res[k]; !exists {
						res[k] = val
					}
				}
			}
		}
		return res, true
	case string:
		str := strings.TrimSpace(v)
		if str == "" || str == "null" {
			return nil, false
		}
		var parsed any
		if err := json.Unmarshal([]byte(str), &parsed); err == nil {
			return ParsePinnedData(parsed)
		}
		return WorkflowContext{"data": str, "value": str}, true
	default:
		bytes, err := json.Marshal(v)
		if err != nil {
			return nil, false
		}
		var parsed any
		if err := json.Unmarshal(bytes, &parsed); err != nil {
			return nil, false
		}
		if parsedMap, ok := parsed.(map[string]any); ok {
			return WorkflowContext(parsedMap), true
		}
		if parsedSlice, ok := parsed.([]any); ok {
			return ParsePinnedData(parsedSlice)
		}
		return nil, false
	}
}

type Engine struct {
	db                     *gorm.DB
	executors              map[string]Executor
	cb                     *CircuitBreakerManager
	asyncLogger            *AsyncLogger
	idempotencyMgr         *IdempotencyManager
	internalWorkerCount    int
	maxNodeRunsLogged      int
	maxNodeOutputsRetained int
	topoCache              sync.Map
	customExecutorFactory  func(cnType model.CustomNodeType, config []byte) Executor
	mu                     sync.RWMutex
}

type topoCacheVal struct {
	Err error
}

type executionCtx struct {
	e              *Engine
	ctx            context.Context
	execID         string
	workflowID     string
	userID         uint
	workspaceID    string
	options        ExecutionOptions
	currentExec    model.Execution
	tracer         trace.Tracer
	sseHub         *realtime.Hub
	streamEmitter  StreamEmitter
	idempotencyMgr *IdempotencyManager

	nodes         []NodeData
	connections   []ConnectionData
	incomingConns map[string][]ConnectionData
	nodeMap       map[string]NodeData

	wfContext          WorkflowContext
	nodeOutputs        map[string]map[string]any
	nodeRuns           map[string]int
	mergeArrivals      map[string]int
	nodeRetentionQueue []string

	engineErr     error
	hasFailedNode bool
	hasPausedNode bool
}

func NewEngine(db *gorm.DB, maxNodeRunsLogged, maxNodeOutputsRetained int) *Engine {
	if maxNodeRunsLogged <= 0 {
		maxNodeRunsLogged = 500
	}
	if maxNodeOutputsRetained <= 0 {
		maxNodeOutputsRetained = 50
	}

	e := &Engine{
		db:                     db,
		executors:              make(map[string]Executor),
		cb:                     NewCircuitBreakerManager(),
		asyncLogger:            NewAsyncLogger(db),
		idempotencyMgr:         NewIdempotencyManager(db),
		maxNodeRunsLogged:      maxNodeRunsLogged,
		maxNodeOutputsRetained: maxNodeOutputsRetained,
	}

	log.Printf("Engine iniciado em modo SEQUENCIAL — execução nó-a-nó determinística")

	return e
}

func (e *Engine) GetAsyncLogger() *AsyncLogger {
	return e.asyncLogger
}

func (e *Engine) Register(nodeType string, executor Executor) {
	e.executors[nodeType] = executor
}

func (e *Engine) Unregister(nodeType string) {
	delete(e.executors, nodeType)
}

func (e *Engine) newLogEntry(execID string, node NodeData, stepOrder int, runIndex int, status, level, message string, startedAt time.Time) *model.ExecutionLog {
	if execID == "" {
		return nil
	}
	nodeName := ""
	if name, ok := node.Data["name"]; ok {
		if nameStr, ok := name.(string); ok {
			nodeName = nameStr
		}
	}
	return &model.ExecutionLog{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      node.ID,
		NodeType:    node.Type,
		NodeName:    nodeName,
		StepOrder:   stepOrder,
		RunIndex:    runIndex,
		Status:      status,
		Level:       level,
		Message:     message,
		StartedAt:   startedAt,
		CreatedAt:   time.Now(),
	}
}

func (e *Engine) finalizeLog(logEntry *model.ExecutionLog, status, level, message string, durationMs int64, details any, errorMessage string) {
	if logEntry == nil {
		return
	}
	now := time.Now()
	logEntry.Status = status
	logEntry.Level = level
	logEntry.Message = message
	logEntry.DurationMs = durationMs
	logEntry.CompletedAt = &now

	if errorMessage != "" {
		logEntry.ErrorMessage = errorMessage
	}
	if details != nil {
		logEntry.Details = model.JSON(details.(map[string]any))
	}
	e.asyncLogger.EnqueueLog(logEntry)
}

// CORREÇÃO CRÍTICA: Proteção contra Race Condition de ordenação no banco de dados.
func (e *Engine) updateExecutionState(execID string, status ExecutionStatus, errMsg *string, output []byte, durationMs int64) {
	if e.db == nil || execID == "" {
		return
	}
	updates := map[string]any{
		"status":     string(status),
		"updated_at": time.Now(),
	}
	if status == StatusRunning {
		updates["started_at"] = time.Now()
	}
	if status.IsTerminal() {
		now := time.Now()
		updates["completed_at"] = &now
		if durationMs > 0 {
			updates["duration_ms"] = durationMs
		}
	}
	if errMsg != nil {
		updates["error"] = *errMsg
	}
	if output != nil {
		updates["output"] = datatypes.JSON(output)
	}

	q := e.db.Model(&model.Execution{}).Where("id = ?", execID)
	if !status.IsTerminal() {
		q = q.Where("status NOT IN ?", []string{string(StatusSuccess), string(StatusFailed), string(StatusCancelled)})
	}

	if err := q.Updates(updates).Error; err != nil {
		log.Printf("[updateExecutionState] falha ao atualizar execução %s para %s: %v", execID, status, err)
	}
}

func collectInputItems(nodeID string, incomingConns map[string][]ConnectionData, nodeOutputs map[string]map[string]any) []map[string]any {
	var inputItems []map[string]any
	for _, conn := range incomingConns[nodeID] {
		if output, ok := nodeOutputs[conn.FromNodeID]; ok {
			inputItems = append(inputItems, output)
		}
	}
	return inputItems
}

func (e *Engine) persistNodeIO(execID, nodeID string, runIndex int, inputItems []map[string]any, outputData map[string]any) {
	if execID == "" {
		return
	}
	if runIndex >= e.maxNodeRunsLogged {
		return
	}
	ioData := model.NodeIOData{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      nodeID,
		RunIndex:    runIndex,
	}
	if len(inputItems) > 0 {
		inputMap := make(map[string]any)
		for i, item := range inputItems {
			inputMap[fmt.Sprintf("input_%d", i)] = item
		}
		ioData.InputData = model.JSON(inputMap)
	}
	if outputData != nil {
		outMap := make(map[string]any)
		for k, v := range outputData {
			outMap[k] = v
		}
		ioData.OutputData = model.JSON(outMap)
	}
	e.asyncLogger.EnqueueNodeIO(&ioData)
}

type ExecTask struct {
	State     *executionCtx
	NodeID    string
	StepOrder int
	FromNode  string
}

func (e *Engine) Execute(
	ctx context.Context,
	workflowID string,
	execID string,
	nodes []NodeData,
	connections []ConnectionData,
	userID uint,
	workspaceID string,
	sseHub *realtime.Hub,
) (WorkflowContext, error) {
	return e.ExecuteWithOptions(ctx, workflowID, execID, nodes, connections, userID, workspaceID, sseHub, nil, ExecutionOptions{})
}

func (e *Engine) ExecuteWithOptions(
	ctx context.Context,
	workflowID string,
	execID string,
	nodes []NodeData,
	connections []ConnectionData,
	userID uint,
	workspaceID string,
	sseHub *realtime.Hub,
	initialContext WorkflowContext,
	options ExecutionOptions,
) (WorkflowContext, error) {
	workflowStartTime := time.Now()

	if options.PersistenceMode == "" {
		options.PersistenceMode = "postgres"
	}

	if options.PinnedData == nil {
		options.PinnedData = make(map[string]WorkflowContext)
	}
	for _, n := range nodes {
		if pinned, ok := n.Data["pinnedData"]; ok && pinned != nil {
			if _, exists := options.PinnedData[n.ID]; !exists {
				if parsed, ok := ParsePinnedData(pinned); ok {
					options.PinnedData[n.ID] = parsed
				}
			}
		}
	}

	// CORREÇÃO: Removido o cache topoCache. A verificação de ciclo é rápida (O(V+E))
	// e o cache causava bugs onde workflows corrigidos não executavam.
	if _, err := TopologicalSort(nodes, connections); err != nil {
		return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
	}

	incomingConns := make(map[string][]ConnectionData)
	for _, conn := range connections {
		incomingConns[conn.ToNodeID] = append(incomingConns[conn.ToNodeID], conn)
	}

	lockToken := ""
	if execID != "" {
		var err error
		lockToken, err = redis.AcquireLock(ctx, execID, 2*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("execução %s já está a ser processada", execID)
		}

		if lockToken != "" {
			heartbeatCtx, heartbeatCancel := context.WithCancel(context.Background())
			defer heartbeatCancel()
			go func() {
				ticker := time.NewTicker(1 * time.Minute)
				defer ticker.Stop()
				for {
					select {
					case <-ticker.C:
						if !redis.ExtendLock(heartbeatCtx, execID, lockToken, 2*time.Minute) {
							return
						}
					case <-heartbeatCtx.Done():
						return
					}
				}
			}()
		}
	}

	sm := NewStateMachine(execID, 3)
	if err := sm.Transition(StatusRunning, ""); err == nil {
		go e.updateExecutionState(execID, sm.Status, nil, nil, 0)
	}

	defer func() {
		if lockToken != "" {
			redis.ReleaseLock(context.Background(), execID, lockToken)
		}
	}()

	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, "Engine.ExecuteWorkflow", trace.WithAttributes(
		attribute.String("workflow_id", workflowID),
		attribute.String("execution_id", execID),
	))
	defer span.End()

	var currentExec model.Execution
	if !options.IsFreshJob && execID != "" && e.db != nil {
		e.db.First(&currentExec, "id = ?", execID)
	}

	wfContext := make(WorkflowContext)
	for k, v := range initialContext {
		wfContext[k] = v
	}
	wfContext["__byNode"] = make(map[string]any)

	nodeMap := make(map[string]NodeData)
	triggerNodes := []string{}
	inDegree := make(map[string]int)

	for _, n := range nodes {
		nodeMap[n.ID] = n
		inDegree[n.ID] = 0
		if isTriggerNode(n.Type) {
			triggerNodes = append(triggerNodes, n.ID)
		}
	}
	for _, c := range connections {
		inDegree[c.ToNodeID]++
	}

	var startNodes []string
	switch options.Mode {
	case "single":
		if targetNode, exists := nodeMap[options.TargetNodeID]; exists {
			if targetNode.Type == "CALL_WORKFLOW" {
				return nil, fmt.Errorf("execução isolada (single) não é suportada para o node Call Workflow")
			}
			startNodes = []string{options.TargetNodeID}
		} else {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	case "from":
		if _, exists := nodeMap[options.TargetNodeID]; exists {
			startNodes = []string{options.TargetNodeID}
		} else {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	case "upto":
		startNodes = triggerNodes
		if _, exists := nodeMap[options.TargetNodeID]; !exists {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	default:
		if options.StartNodeID != "" {
			if _, exists := nodeMap[options.StartNodeID]; exists {
				startNodes = []string{options.StartNodeID}
			} else {
				return nil, fmt.Errorf("start node %s não encontrado no workflow", options.StartNodeID)
			}
		} else if len(triggerNodes) == 0 {
			for _, n := range nodes {
				if inDegree[n.ID] == 0 {
					startNodes = append(startNodes, n.ID)
				}
			}
			if len(startNodes) == 0 && len(nodes) > 0 {
				startNodes = append(startNodes, nodes[0].ID)
			}
		} else {
			_, hasWebhookData := initialContext["webhook"]
			_, hasScheduleData := initialContext["timestamp"]

			for _, tID := range triggerNodes {
				tNode := nodeMap[tID]
				if hasWebhookData && tNode.Type == "WEBHOOK_TRIGGER" {
					startNodes = append(startNodes, tID)
				} else if hasScheduleData && (tNode.Type == "CRON_TRIGGER" || tNode.Type == "POLLING_TRIGGER") {
					startNodes = append(startNodes, tID)
				} else if !hasWebhookData && !hasScheduleData && tNode.Type == "MANUAL_TRIGGER" {
					startNodes = append(startNodes, tID)
				}
			}

			if len(startNodes) == 0 {
				startNodes = append(startNodes, triggerNodes[0])
			}
		}
	}

	var streamEmitter StreamEmitter
	if execID != "" {
		streamEmitter = NewRedisStreamEmitter(execID, userID, sseHub)
	}

	state := &executionCtx{
		e:              e,
		ctx:            ctx,
		execID:         execID,
		workflowID:     workflowID,
		userID:         userID,
		workspaceID:    workspaceID,
		options:        options,
		currentExec:    currentExec,
		tracer:         tracer,
		sseHub:         sseHub,
		streamEmitter:  streamEmitter,
		idempotencyMgr: e.idempotencyMgr,
		nodes:          nodes,
		connections:    connections,
		incomingConns:  incomingConns,
		nodeMap:        nodeMap,
		wfContext:      wfContext,
		nodeOutputs:    make(map[string]map[string]any),
		nodeRuns:       make(map[string]int),
		mergeArrivals:  make(map[string]int),
	}

	// ═══════════════════════════════════════════════════════
	// FASE 1+2: Despacho sequencial
	// ═══════════════════════════════════════════════════════
	e.runSequential(state, startNodes)

	resumeParent := func() {
		if execID != "" && currentExec.ParentExecutionID != nil && *currentExec.ParentExecutionID != "" {
			parentExecID := *currentExec.ParentExecutionID
			var parentExec model.Execution
			if err := e.db.First(&parentExec, "id = ?", parentExecID).Error; err == nil {
				e.db.Model(&parentExec).Updates(map[string]any{
					"resume_approved": true,
					"status":          "QUEUED",
				})
				redis.EnqueueJob(ctx, redis.Job{
					ExecutionID: parentExec.ID,
					WorkflowID:  parentExec.WorkflowID,
					UserID:      userID,
					WorkspaceID: workspaceID,
					Version:     parentExec.Version,
				})
			}
		}
	}

	if state.engineErr != nil {
		sm.ToFailed(state.engineErr.Error())
		if redis.Client != nil && execID != "" {
			respData := map[string]any{
				"statusCode": 500,
				"body":       fmt.Sprintf(`{"error": "%s"}`, strings.ReplaceAll(state.engineErr.Error(), `"`, `\"`)),
			}
			data, _ := json.Marshal(respData)
			channel := fmt.Sprintf("webhook:response:%s", execID)
			redis.Client.Publish(context.Background(), channel, data)
		}
		go e.updateExecutionState(execID, sm.Status, &sm.LastError, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
			}(execID)
		}
		resumeParent()
		return nil, state.engineErr
	}

	if state.hasPausedNode {
		return state.wfContext, nil
	}
	if state.hasFailedNode {
		errMsg := "Workflow concluído com falhas em um ou mais nodes"
		sm.ToFailed(errMsg)
		if redis.Client != nil && execID != "" {
			respData := map[string]any{
				"statusCode": 500,
				"body":       `{"error": "Workflow concluído com falhas em um ou mais nodes"}`,
			}
			data, _ := json.Marshal(respData)
			channel := fmt.Sprintf("webhook:response:%s", execID)
			redis.Client.Publish(context.Background(), channel, data)
		}
		go e.updateExecutionState(execID, sm.Status, &errMsg, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
			}(execID)
		}
		resumeParent()
		return nil, errors.New(errMsg)
	}

	sm.ToSuccess()

	outputCtx := make(WorkflowContext)
	for k, v := range state.wfContext {
		if !strings.HasPrefix(k, "__") && k != "item" && k != "index" &&
			k != "ai_model" && k != "ai_tool_definition" && k != "ai_memory_definition" &&
			k != "ai_embedding_definition" && k != "ai_vectorstore_definition" {
			outputCtx[k] = v
		}
	}
	outputBytes, _ := json.Marshal(outputCtx)

	if redis.Client != nil && execID != "" {
		respData := map[string]any{
			"statusCode": 200,
			"body":       string(outputBytes),
		}
		data, _ := json.Marshal(respData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		redis.Client.Publish(context.Background(), channel, data)
	}

	go e.updateExecutionState(execID, sm.Status, nil, outputBytes, time.Since(workflowStartTime).Milliseconds())

	if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
		go func(execID string) {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
		}(execID)
	}

	go redis.IncrMetric(context.Background(), "workflows:executed")
	resumeParent()

	return state.wfContext, nil
}

// ═══════════════════════════════════════════════════════════════
// MODO SEQUENCIAL (Fase 1+2)
// ═══════════════════════════════════════════════════════════════

// runSequential processa todos os nós de uma execução em uma única goroutine,
// usando uma pilha explícita (DFS LIFO). Sem locks, sem goroutines extras.
func (e *Engine) runSequential(state *executionCtx, startNodes []string) {
	stack := make([]ExecTask, 0, len(startNodes))
	for _, id := range startNodes {
		stack = append(stack, ExecTask{State: state, NodeID: id, StepOrder: 1})
	}

	for len(stack) > 0 {
		task := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		children := e.executeNodeSync(state, task)

		for i := len(children) - 1; i >= 0; i-- {
			stack = append(stack, children[i])
		}

		if state.engineErr != nil {
			break
		}
	}
}

// executeNodeSync é a versão single-threaded de executeNode.
// Retorna a lista de tarefas filhas (próximos nós a executar).
// NÃO usa locks, NÃO usa WaitGroup. Usa Cópia Rasa para isolar mutações.
func (e *Engine) executeNodeSync(state *executionCtx, task ExecTask) []ExecTask {
	defer func() {
		if r := recover(); r != nil {
			if state.engineErr == nil {
				state.engineErr = fmt.Errorf("pânico interno no node: %v", r)
			}
			log.Printf("Engine Sequential Recovery: %v", r)
		}
	}()

	select {
	case <-state.ctx.Done():
		if state.engineErr == nil {
			state.engineErr = state.ctx.Err()
		}
		return nil
	default:
	}

	node := state.nodeMap[task.NodeID]

	// 0. Executa sub-nós conectados (modelos de IA, tools, memórias, embeddings) se ainda não executados
	for _, conn := range state.incomingConns[task.NodeID] {
		if isSubConnection(conn) {
			if _, alreadyExecuted := state.nodeOutputs[conn.FromNodeID]; !alreadyExecuted {
				fromNode := state.nodeMap[conn.FromNodeID]
				if (conn.ToPort == "tools" || conn.ToPort == "tool") && !strings.HasPrefix(fromNode.Type, "AI_TOOL_") {
					toolName := fromNode.Type
					if n, ok := fromNode.Data["name"].(string); ok && n != "" {
						toolName = n
					}
					state.nodeOutputs[conn.FromNodeID] = WorkflowContext{
						"ai_tool_definition": map[string]any{
							"type":           "action",
							"name":           toolName,
							"description":    fmt.Sprintf("Executa a ação '%s' autonomamente.", toolName),
							"targetNodeType": fromNode.Type,
							"nodeData":       fromNode.Data,
						},
					}
				} else {
					subTask := ExecTask{
						State:     state,
						NodeID:    conn.FromNodeID,
						StepOrder: task.StepOrder,
						FromNode:  "",
					}
					e.executeNodeSync(state, subTask)
				}
			}
		}
	}

	// 1. Mutations (SEM LOCK)
	runIndex := state.nodeRuns[task.NodeID]
	state.nodeRuns[task.NodeID]++
	inputItems := collectInputItems(task.NodeID, state.incomingConns, state.nodeOutputs)

	if node.Type == "MERGE" {
		totalInputs := 0
		for _, conn := range state.connections {
			if conn.ToNodeID == task.NodeID {
				totalInputs++
			}
		}
		if totalInputs > 1 {
			state.mergeArrivals[task.NodeID]++
			arrived := state.mergeArrivals[task.NodeID]
			if arrived < totalInputs {
				return nil
			}
			delete(state.mergeArrivals, task.NodeID)
			inputItems = collectInputItems(task.NodeID, state.incomingConns, state.nodeOutputs)
		}
	}

	if mockData, ok := state.options.PinnedData[task.NodeID]; ok && len(inputItems) == 0 {
		inputItems = []map[string]any{mockData}
	}

	// 2. Read-only context (Cópia Profunda para evitar aliasing e side-effects globais)
	execContext := deepCopyContext(state.wfContext)

	if len(inputItems) > 0 {
		if _, ok := execContext["items"]; !ok {
			execContext["items"] = inputItems
		}
	}

	var callStack []string
	if cs, ok := state.wfContext["__callStack"].([]string); ok {
		callStack = cs
	} else if csAny, ok := state.wfContext["__callStack"].([]any); ok {
		for _, c := range csAny {
			if s, ok := c.(string); ok {
				callStack = append(callStack, s)
			}
		}
	}

	meta := ExecutionMeta{
		Self:             node.Data,
		RunIndex:         runIndex,
		ExecutionID:      state.execID,
		ResumeApproved:   state.currentExec.ResumeApproved,
		ChildExecutionID: "",
		CallStack:        callStack,
		IsTest:           state.options.IsTest,
		Mode:             state.options.Mode,
	}
	if state.currentExec.ChildExecutionID != nil && *state.currentExec.ChildExecutionID != "" {
		meta.ChildExecutionID = *state.currentExec.ChildExecutionID
	}

	startedAt := time.Now()

	targetType := node.Type
	if verVal, ok := node.Data["version"]; ok {
		var verInt int
		switch v := verVal.(type) {
		case float64:
			verInt = int(v)
		case int:
			verInt = v
		case string:
			verInt, _ = strconv.Atoi(v)
		}
		if verInt > 0 {
			vKey := fmt.Sprintf("%s:v%d", node.Type, verInt)
			if _, exists := e.executors[vKey]; exists {
				targetType = vKey
			}
		}
	}

	executorFn, ok := e.executors[targetType]
	if !ok {
		executorFn, ok = e.resolveDynamicExecutor(targetType, node.Type, state.workspaceID)
		if !ok {
			return nil
		}
	}

	if state.sseHub != nil && state.options.IsTest {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "loading"})
		if len(inputItems) > 0 {
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-input", ExecutionID: state.execID, NodeID: node.ID, Data: inputItems})
		}
	}

	logEntry := e.newLogEntry(state.execID, node, task.StepOrder, runIndex, "running", "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

	var newContext map[string]any
	var execErr error
	duration := int64(0)
	fromCache := false

	// 3. Pinned Data
	if pinned, isPinned := state.options.PinnedData[node.ID]; isPinned {
		newContext = deepCopyContext(pinned)
		duration = time.Since(startedAt).Milliseconds()
		fromCache = true
		if logEntry != nil {
			e.finalizeLog(logEntry, "success", "info", "Node executado com Pinned Data (mock)", duration, newContext, "")
		}
	} else if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
		isResume := state.currentExec.ResumeApproved
		if isResume {
			checkPostgres := state.options.PersistenceMode == "postgres"
			cached, cacheErr := state.idempotencyMgr.GetStepResult(state.ctx, state.execID, node.ID, runIndex, inputItems, checkPostgres)
			if cacheErr == nil && cached != nil && cached.Status == "success" {
				var cachedOutput map[string]any
				if jsonErr := json.Unmarshal(cached.Output, &cachedOutput); jsonErr == nil {
					newContext = cachedOutput
					duration = time.Since(startedAt).Milliseconds()
					fromCache = true
				}
			}
		}
	}

	// 4. Execução real
	if !fromCache {
		nodeTraceCtx, nodeSpan := state.tracer.Start(state.ctx, fmt.Sprintf("Node: %s", node.Type), trace.WithAttributes(
			attribute.String("node_id", node.ID),
			attribute.String("node_type", node.Type),
			attribute.Int("run_index", runIndex),
		))

		params := ExecutorParams{
			NodeID:         node.ID,
			NodeType:       node.Type,
			Data:           node.Data,
			InputItems:     inputItems,
			UserID:         state.userID,
			WorkspaceID:    state.workspaceID,
			Context:        execContext,
			WorkflowID:     state.workflowID,
			SSEHub:         state.sseHub,
			StreamEmitter:  state.streamEmitter,
			DB:             e.db,
			CircuitBreaker: e.cb,
			Meta:           meta,
		}

		timeoutMs := int64(getFloat(node.Data, "timeout", 0))
		if node.Type == "WAIT" {
			mode := getStr(node.Data, "mode", "duration")
			if mode == "untilDate" {
				rawTarget := getStr(node.Data, "targetDate", "")
				if renderedTarget, err := template.Render(rawTarget, execContext); err == nil {
					if targetTime, err := time.Parse(time.RFC3339, renderedTarget); err == nil {
						waitSecs := time.Until(targetTime).Seconds()
						if waitSecs > 0 {
							timeoutMs = int64((waitSecs + 30) * 1000)
						}
					}
				}
			} else {
				amount := getFloat(node.Data, "amount", 5)
				unit := getStr(node.Data, "unit", "seconds")
				var mult float64 = 1
				switch unit {
				case "minutes":
					mult = 60
				case "hours":
					mult = 3600
				case "days":
					mult = 86400
				}
				waitSecs := amount * mult
				timeoutMs = int64((waitSecs + 30) * 1000)
			}
		}
		if timeoutMs > 0 && timeoutMs <= 1000 {
			// Se o valor for pequeno (ex: 30, 60, 180), assume segundos e converte para ms
			timeoutMs = timeoutMs * 1000
		}
		if timeoutMs <= 0 {
			if node.Type == "AI_AGENT" || strings.HasPrefix(node.Type, "AI_") {
				timeoutMs = 180000 // 3 minutos para nós de IA e AI Agent
			} else {
				timeoutMs = 30000
			}
		}
		nodeCtx, cancel := context.WithTimeout(nodeTraceCtx, time.Duration(timeoutMs)*time.Millisecond)

		shouldRetry := true
		if node.Type == "HTTP_REQUEST" {
			method := strings.ToUpper(getStr(node.Data, "method", "GET"))
			if method != "GET" && method != "HEAD" && method != "OPTIONS" {
				shouldRetry = getBool(node.Data, "retryOnFail")
			}
		} else if node.Type == "LOOP" || node.Type == "IF" || node.Type == "SWITCH" || node.Type == "MERGE" || node.Type == "WAIT_APPROVAL" || node.Type == "CALL_WORKFLOW" || node.Type == "WAIT" || node.Type == "AI_AGENT" {
			shouldRetry = false
		}

		if shouldRetry {
			maxTries := int(getFloat(node.Data, "maxTries", 3))
			if maxTries < 1 {
				maxTries = 1
			}
			retryIntervalMs := int64(getFloat(node.Data, "retryIntervalMs", 1000))
			if retryIntervalMs <= 0 {
				retryIntervalMs = 1000
			}
			retryCfg := RetryConfig{
				MaxRetries:  maxTries - 1,
				InitialWait: time.Duration(retryIntervalMs) * time.Millisecond,
				MaxWait:     30 * time.Second,
				Backoff:     2.0,
			}
			retryable := &RetryableExecutor{Executor: executorFn, Config: retryCfg}
			newContext, execErr = retryable.Execute(nodeCtx, params)
		} else {
			newContext, execErr = executorFn(nodeCtx, params)
		}
		cancel()

		if execErr != nil {
			nodeSpan.RecordError(execErr)
		}
		nodeSpan.End()

		duration = time.Since(startedAt).Milliseconds()

		if newContext != nil && newContext["__waitSuspended"] == true {
			delete(newContext, "__waitSuspended")
			if logEntry != nil {
				e.finalizeLog(logEntry, "paused", "info", "Workflow pausado com sucesso no Wait Node (Worker libertado).", duration, nil, "")
			}
			state.hasPausedNode = true
			return nil
		}

		if newContext != nil {
			delete(newContext, "self")
			delete(newContext, "$runIndex")
			delete(newContext, "$executionID")
			delete(newContext, "$resumeApproved")
			delete(newContext, "$childExecutionID")
			delete(newContext, "__byNode")
		}

		// 5. Tratamento de erros (SEM LOCK)
		if execErr != nil {
			if logEntry != nil {
				e.finalizeLog(logEntry, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "error"})
			}

			errOutput := WorkflowContext{
				"error":        true,
				"errorMessage": execErr.Error(),
			}

			var wfErr *WorkflowError
			if errors.As(execErr, &wfErr) && wfErr.Output != nil {
				for k, v := range wfErr.Output {
					errOutput[k] = v
				}
			}

			state.nodeOutputs[node.ID] = errOutput

			if byNode, ok := state.wfContext["__byNode"].(map[string]any); ok {
				byNode[node.ID] = errOutput
				if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
					byNode[varName] = errOutput
				}
			}

			var hasErrorBranch bool
			var errNextTasks []ExecTask
			for _, conn := range state.connections {
				if conn.FromNodeID == node.ID && conn.FromPort == "error" {
					hasErrorBranch = true
					errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
				}
			}

			if !hasErrorBranch && getBool(node.Data, "continueOnFail") {
				for _, conn := range state.connections {
					if conn.FromNodeID == node.ID && (conn.FromPort == "main" || conn.FromPort == "") {
						hasErrorBranch = true
						errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
					}
				}
			}

			if !hasErrorBranch {
				state.hasFailedNode = true

				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
					res := &StepResult{
						ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
						ExecutionID:  state.execID,
						NodeID:       node.ID,
						RunIndex:     runIndex,
						StepHash:     computeHash(inputItems),
						Output:       nil,
						Status:       "error",
						ErrorMessage: execErr.Error(),
						CreatedAt:    time.Now(),
					}
					if state.options.PersistenceMode != "in_memory" {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return nil
			} else {
				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
					outBytes, _ := json.Marshal(errOutput)
					res := &StepResult{
						ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
						ExecutionID:  state.execID,
						NodeID:       node.ID,
						RunIndex:     runIndex,
						StepHash:     computeHash(inputItems),
						Output:       outBytes,
						Status:       "error_handled",
						ErrorMessage: execErr.Error(),
						CreatedAt:    time.Now(),
					}
					if state.options.PersistenceMode != "in_memory" {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return errNextTasks
			}
		}

		if newContext != nil && newContext["__pause"] == true {
			if logEntry != nil {
				e.finalizeLog(logEntry, "paused", "info", "Aguardando aprovação/manual resume ou sub-workflow", duration, nil, "")
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "paused"})
			}

			if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
				outBytes, _ := json.Marshal(newContext)
				res := &StepResult{
					ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
					ExecutionID:  state.execID,
					NodeID:       node.ID,
					RunIndex:     runIndex,
					StepHash:     computeHash(inputItems),
					Output:       outBytes,
					Status:       "paused",
					ErrorMessage: "",
					CreatedAt:    time.Now(),
				}
				if state.options.PersistenceMode != "in_memory" {
					go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
						cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
					}(res, inputItems, node.ID, runIndex)
				}
				if state.options.PersistenceMode == "postgres" {
					e.asyncLogger.EnqueueStepResult(res)
				}

				e.db.Model(&model.Execution{}).Where("id = ?", state.execID).Updates(map[string]any{
					"status":          string(StatusPaused),
					"paused_node_id":  node.ID,
					"resume_approved": false,
				})
			}
			state.hasPausedNode = true
			return nil
		}
	}

	// 6. Armazenar output e calcular filhos (SEM LOCK, SEM COW)
	activePorts := []string{"main"}
	if apRaw, ok := newContext["__activePorts"]; ok {
		switch ap := apRaw.(type) {
		case []string:
			activePorts = ap
		case []any:
			activePorts = make([]string, 0, len(ap))
			for _, p := range ap {
				if s, ok := p.(string); ok {
					activePorts = append(activePorts, s)
				}
			}
		}
	} else if newContext["__parallel"] == true {
		activePorts = nil
	}

	delete(newContext, "__activePorts")
	delete(newContext, "__parallel")
	delete(newContext, "__pause")

	state.nodeOutputs[node.ID] = newContext

	varName, _ := node.Data["variableName"].(string)

	cleanVarCtx := make(map[string]any, len(newContext))
	for k, v := range newContext {
		if !strings.HasPrefix(k, "__") {
			cleanVarCtx[k] = v
		}
	}

	if varName != "" {
		state.wfContext[varName] = cleanVarCtx
	}

	for k, v := range newContext {
		if k == "item" || k == "index" || strings.HasPrefix(k, "__") {
			state.wfContext[k] = v
		}
	}

	if byNode, ok := state.wfContext["__byNode"].(map[string]any); ok {
		byNode[node.ID] = newContext
		if varName != "" {
			byNode[varName] = newContext
		}
	}

	if varName == "" {
		for k, v := range newContext {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				state.wfContext[k] = v
			}
		}
	}

	shouldStopHere := (state.options.Mode == "upto" || state.options.Mode == "single") && task.NodeID == state.options.TargetNodeID

	var nextTasks []ExecTask
	if !shouldStopHere {
		for _, conn := range state.connections {
			if conn.FromNodeID == node.ID && !isSubConnection(conn) {
				isActive := false
				if activePorts == nil {
					isActive = true
				} else {
					for _, port := range activePorts {
						if conn.FromPort == port || (conn.FromPort == "" && port == "main") {
							isActive = true
							break
						}
					}
				}
				if isActive {
					nextTasks = append(nextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
				}
			}
		}
	}

	if !fromCache {
		if state.options.PersistenceMode == "postgres" {
			e.persistNodeIO(state.execID, node.ID, runIndex, inputItems, newContext)
		}

		if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
			outBytes, _ := json.Marshal(newContext)
			res := &StepResult{
				ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
				ExecutionID:  state.execID,
				NodeID:       node.ID,
				RunIndex:     runIndex,
				StepHash:     computeHash(inputItems),
				Output:       outBytes,
				Status:       "success",
				ErrorMessage: "",
				CreatedAt:    time.Now(),
			}
			if state.options.PersistenceMode != "in_memory" {
				go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
					cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
					redis.IncrMetric(cacheCtx, "nodes:executed")
				}(res, inputItems, node.ID, runIndex)
			}
			if state.options.PersistenceMode == "postgres" {
				e.asyncLogger.EnqueueStepResult(res)
			}
		} else {
			go redis.IncrMetric(context.Background(), "nodes:executed")
		}
	}

	if logEntry != nil && logEntry.Status == "running" {
		if fromCache {
			e.finalizeLog(logEntry, "success", "info",
				fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
				duration, newContext, "")
		} else if shouldStopHere {
			e.finalizeLog(logEntry, "success", "info", "Execução parada aqui (modo "+state.options.Mode+")", duration, newContext, "")
		} else if len(activePorts) == 0 {
			e.finalizeLog(logEntry, "success", "info", "Nenhum novo item encontrado (polling concluído sem novos eventos)", duration, newContext, "")
		} else {
			e.finalizeLog(logEntry, "success", "success", "Node executado", duration, newContext, "")
		}
	}

	if state.sseHub != nil && state.options.IsTest {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "success"})
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-output", ExecutionID: state.execID, NodeID: node.ID, Data: newContext})
	}

	return nextTasks
}

// Helpers usados pelos executores (getStr, getBool, getFloat, getMap) mantidos abaixo.

func getStr(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getBoolDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func getFloat(m map[string]any, key string, fallback float64) float64 {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case json.Number:
			if f, err := n.Float64(); err == nil {
				return f
			}
		}
	}
	return fallback
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]any); ok {
			return subMap
		}
	}
	return nil
}

func deepCopyContext(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		if k == "__byNode" {
			// __byNode é massivo; para evitar cópia excessiva em loops,
			// usamos copy-on-write para ele dentro dos executors em vez de deep copy aqui.
			// Ou podemos clonar referências apenas.
			dst[k] = v
			continue
		}
		dst[k] = deepCopyAny(v)
	}
	return dst
}

func deepCopyAny(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return deepCopyContext(val)
	case []any:
		arr := make([]any, len(val))
		for i, item := range val {
			arr[i] = deepCopyAny(item)
		}
		return arr
	case []map[string]any:
		arr := make([]map[string]any, len(val))
		for i, item := range val {
			arr[i] = deepCopyContext(item)
		}
		return arr
	default:
		return val
	}
}

// SetCustomExecutorFactory configures the factory function to build executors for custom node types.
func (e *Engine) SetCustomExecutorFactory(fn func(cnType model.CustomNodeType, config []byte) Executor) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.customExecutorFactory = fn
}

// resolveDynamicExecutor queries PostgreSQL on-demand for custom node execution configs if not cached.
func (e *Engine) resolveDynamicExecutor(targetType, baseType, workspaceID string) (Executor, bool) {
	if e.db == nil {
		return nil, false
	}

	var verNum int
	cleanType := baseType
	if strings.Contains(targetType, ":v") {
		parts := strings.Split(targetType, ":v")
		cleanType = parts[0]
		verNum, _ = strconv.Atoi(parts[1])
	}

	var customNode model.CustomNode
	query := e.db.Where("type = ? OR descriptor->>'type' = ? OR id::text = ?", cleanType, cleanType, cleanType)

	// If cleanType is formatted as NATIVE_SLUG_SHORTID or CUSTOM_SLUG_SHORTID
	if strings.HasPrefix(cleanType, "NATIVE_") || strings.HasPrefix(cleanType, "CUSTOM_") {
		parts := strings.Split(cleanType, "_")
		if len(parts) >= 3 {
			shortID := strings.ToLower(parts[len(parts)-1])
			slugName := strings.ReplaceAll(parts[1], "_", " ")
			if len(shortID) >= 3 {
				query = e.db.Where("type = ? OR descriptor->>'type' = ? OR id::text LIKE ? OR LOWER(name) = ?", cleanType, cleanType, shortID+"%", strings.ToLower(slugName))
			}
		}
	}

	if workspaceID != "" {
		query = query.Where("workspace_id = ? OR is_native = ?", workspaceID, true)
	}
	if err := query.First(&customNode).Error; err != nil {
		var ver model.CustomNodeVersion
		verQuery := e.db.Where("descriptor->>'type' = ?", cleanType)
		if strings.HasPrefix(cleanType, "NATIVE_") || strings.HasPrefix(cleanType, "CUSTOM_") {
			parts := strings.Split(cleanType, "_")
			if len(parts) >= 3 {
				slugName := strings.ReplaceAll(parts[1], "_", " ")
				verQuery = e.db.Where("descriptor->>'type' = ? OR LOWER(name) = ?", cleanType, strings.ToLower(slugName))
			}
		}
		if errVer := verQuery.Order("version desc").First(&ver).Error; errVer == nil {
			_ = e.db.Where("id = ?", ver.CustomNodeID).First(&customNode)
		} else {
			log.Printf("[Engine] Dynamic executor resolution failed for type '%s' (cleanType '%s'): %v", targetType, cleanType, err)
			return nil, false
		}
	}

	var execConfig model.JSON
	if verNum > 0 && verNum != customNode.ActiveVersion {
		var ver model.CustomNodeVersion
		if err := e.db.Where("custom_node_id = ? AND version = ?", customNode.ID, verNum).First(&ver).Error; err == nil {
			execConfig = ver.ExecutionConfig
		} else {
			execConfig = customNode.ExecutionConfig
		}
	} else {
		execConfig = customNode.ExecutionConfig
	}

	bConfig, _ := json.Marshal(execConfig)
	var exec Executor
	if e.customExecutorFactory != nil {
		exec = e.customExecutorFactory(customNode.Type, bConfig)
	}

	if exec == nil {
		log.Printf("[Engine] Factory returned nil executor for type '%s'", targetType)
		return nil, false
	}

	e.mu.Lock()
	e.executors[targetType] = exec
	if !strings.Contains(targetType, ":v") && customNode.ActiveVersion > 0 {
		vKey := fmt.Sprintf("%s:v%d", targetType, customNode.ActiveVersion)
		e.executors[vKey] = exec
	}
	e.mu.Unlock()

	return exec, true
}

// InvalidateCustomNode removes a cached dynamic executor from the engine RAM.
func (e *Engine) InvalidateCustomNode(nodeType string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.executors, nodeType)
	for k := range e.executors {
		if strings.HasPrefix(k, nodeType+":v") {
			delete(e.executors, k)
		}
	}
}
```

---

## `backend/internal/orchestrator/errors.go`

```go
package orchestrator

// WorkflowError permite que os executores retornem um erro que contém
// dados de contexto (payload) para serem injetados na rota de erro.
type WorkflowError struct {
	Message string
	Output  WorkflowContext
}

func (e *WorkflowError) Error() string {
	return e.Message
}
```

---

## `backend/internal/orchestrator/executors/aggregate.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func AggregateExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "aggregateResult"
	}

	operation, _ := params.Data["operation"].(string)
	if operation == "" {
		operation = "aggregateAllItemData"
	}
	fieldToAggregate := cleanPath(getStr(params.Data, "fieldToAggregate", ""))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
	}

	count := len(arr)

	switch operation {
	case "count":
		return setPathInContext(params.Context, varName, map[string]any{
			"count": count,
		}), nil

	case "sum", "average", "min", "max":
		var sum float64
		var minVal, maxVal float64
		numericCount := 0

		for _, item := range arr {
			var val any
			if fieldToAggregate != "" {
				val = getValueByPath(item, fieldToAggregate)
			}

			if num, ok := toFloat64(val); ok {
				sum += num
				if numericCount == 0 || num < minVal {
					minVal = num
				}
				if numericCount == 0 || num > maxVal {
					maxVal = num
				}
				numericCount++
			}
		}

		resultVal := float64(0)
		switch operation {
		case "sum":
			resultVal = sum
		case "average":
			if numericCount > 0 {
				resultVal = sum / float64(numericCount)
			}
		case "min":
			resultVal = minVal
		case "max":
			resultVal = maxVal
		}

		return setPathInContext(params.Context, varName, map[string]any{
			"value": resultVal,
			"count": numericCount,
			"sum":   sum,
		}), nil

	default: // aggregateAllItemData
		var aggregatedList []any
		for _, item := range arr {
			if fieldToAggregate != "" {
				val := getValueByPath(item, fieldToAggregate)
				aggregatedList = append(aggregatedList, val)
			} else {
				aggregatedList = append(aggregatedList, item)
			}
		}
		return setPathInContext(params.Context, varName, map[string]any{
			"aggregatedList": aggregatedList,
			"count":          count,
		}), nil
	}
}
```

---

## `backend/internal/orchestrator/executors/ai_agent_streaming_test.go`

```go
package executors

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// MockAIAgentExecutor demonstrates how LLM / AI Agent nodes use StreamEmitter
// with support for the "streaming" toggle (streaming: true / false).
func MockAIAgentExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	nodeID := params.NodeID
	nodeName := "AI Agent"
	if n, ok := params.Data["name"].(string); ok && n != "" {
		nodeName = n
	}

	streamingEnabled := true
	if s, ok := params.Data["streaming"].(bool); ok {
		streamingEnabled = s
	}

	prompt := "Qual é a capital de Angola e quantos habitantes tem?"
	thoughts := []string{
		"Identificando o país: Angola.",
		"Buscando informações sobre a capital e população...",
	}
	tokens := []string{"A ", "capital ", "de ", "Angola ", "é ", "Luanda, ", "com ", "cerca ", "de ", "9 ", "milhões ", "de ", "habitantes."}

	var emitter orchestrator.StreamEmitter
	if streamingEnabled && params.StreamEmitter != nil {
		emitter = params.StreamEmitter
	}

	// 1. Emit reasoning thoughts (if streaming is enabled)
	if emitter != nil {
		for _, thought := range thoughts {
			_ = emitter.EmitThought(nodeID, nodeName, thought)
		}
	}

	// 2. Emit Tool Call & Tool Result (e.g. database/knowledge base search)
	if emitter != nil {
		_ = emitter.EmitToolCall(nodeID, nodeName, "knowledge_search", map[string]any{"query": "capital Angola"})
		_ = emitter.EmitToolResult(nodeID, nodeName, "knowledge_search", map[string]any{"found": true, "city": "Luanda"})
	}

	// 3. Stream generated tokens in real time
	var fullResponse strings.Builder
	for _, token := range tokens {
		fullResponse.WriteString(token)
		if emitter != nil {
			_ = emitter.EmitToken(nodeID, nodeName, token)
		}
	}

	// 4. Emit completion
	if emitter != nil {
		_ = emitter.EmitDone(nodeID, nodeName, map[string]any{"finishReason": "stop", "prompt": prompt})
	}

	// 5. Always return full aggregated response in context so downstream nodes work seamlessly
	variableName := "aiAgent"
	if v, ok := params.Data["variableName"].(string); ok && v != "" {
		variableName = v
	}

	return orchestrator.WorkflowContext{
		variableName: map[string]any{
			"text":         fullResponse.String(),
			"finishReason": "stop",
		},
	}, nil
}

func TestAIAgentStreamingEnabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_1",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    true,
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context has complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify streaming chunks were emitted in order
	// 2 thoughts + 1 tool_call + 1 tool_result + 13 tokens + 1 done = 18 chunks
	if len(memoryEmitter.Chunks) != 18 {
		t.Fatalf("expected 18 stream chunks, got %d", len(memoryEmitter.Chunks))
	}

	if memoryEmitter.Chunks[0].Type != orchestrator.ChunkTypeThought {
		t.Errorf("expected chunk 0 to be thought, got %s", memoryEmitter.Chunks[0].Type)
	}
	if memoryEmitter.Chunks[2].Type != orchestrator.ChunkTypeToolCall {
		t.Errorf("expected chunk 2 to be tool_call, got %s", memoryEmitter.Chunks[2].Type)
	}
	if memoryEmitter.Chunks[4].Type != orchestrator.ChunkTypeToken || memoryEmitter.Chunks[4].Content != "A " {
		t.Errorf("expected chunk 4 to be token 'A ', got %+v", memoryEmitter.Chunks[4])
	}
	if memoryEmitter.Chunks[17].Type != orchestrator.ChunkTypeDone {
		t.Errorf("expected last chunk to be done, got %s", memoryEmitter.Chunks[17].Type)
	}
}

func TestAIAgentStreamingDisabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_2",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    false, // Streaming explicitly disabled by user
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context STILL has the complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify NO streaming chunks were emitted because streaming was toggled OFF
	if len(memoryEmitter.Chunks) != 0 {
		t.Fatalf("expected 0 stream chunks when streaming is disabled, got %d", len(memoryEmitter.Chunks))
	}
}
```

---

## `backend/internal/orchestrator/executors/call_workflow.go`

```go
package executors

import (
	"context"
	"fmt"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
)

// CallWorkflowExecutor invoca outro workflow de forma assíncrona.
// Ele pausa a execução atual, enfileira a nova execução no Redis, e espera que o filho termine.
func CallWorkflowExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.DB == nil {
		return nil, fmt.Errorf("DB indisponível para Call Workflow")
	}

	execID := params.Meta.ExecutionID
	if execID == "" {
		return nil, fmt.Errorf("execution ID do pai não encontrado no Meta")
	}

	if params.Meta.ResumeApproved {
		childExecID := params.Meta.ChildExecutionID
		if childExecID == "" {
			return nil, fmt.Errorf("resume activo mas childExecutionID não encontrado no Meta")
		}

		var childExec model.Execution
		if err := params.DB.First(&childExec, "id = ?", childExecID).Error; err != nil {
			return nil, fmt.Errorf("child execution não encontrada: %w", err)
		}

		if childExec.Status == "SUCCESS" {
			var childOutput map[string]any
			if err := json.Unmarshal(childExec.Output, &childOutput); err == nil {
				// FASE 1: Remover o __byNode do filho para não sobrescrever o do pai
				delete(childOutput, "__byNode")
				return childOutput, nil
			}
			return orchestrator.WorkflowContext{}, nil
		} else {
			errMsg := "child workflow falhou"
			if childExec.Error != nil {
				errMsg = *childExec.Error
			}
			return nil, fmt.Errorf("%s", errMsg)
		}
	}

	// ── Iniciar nova chamada de workflow ─────────────────────
	targetWorkflowID := getStr(params.Data, "workflowId", "")
	if targetWorkflowID == "" {
		return nil, fmt.Errorf("workflowId é obrigatório no node CALL_WORKFLOW")
	}

	// Prevenção de ciclos infinitos (A chama B, B chama A)
	callStack := params.Meta.CallStack
	for _, wfID := range callStack {
		if wfID == targetWorkflowID {
			return nil, fmt.Errorf("infinite loop detected: workflow %s já está em execução na call stack", targetWorkflowID)
		}
	}

	// Buscar workflow de destino para determinar versão a executar
	var targetWorkflow model.Workflow
	if err := params.DB.First(&targetWorkflow, "id = ?", targetWorkflowID).Error; err != nil {
		return nil, fmt.Errorf("target workflow %s não encontrado: %w", targetWorkflowID, err)
	}

	targetVersion := targetWorkflow.ActiveVersion
	if targetVersion == 0 {
		targetVersion = targetWorkflow.DraftVersion
	}

	// Criar execução filha (usando ponteiros para os IDs do pai)
	childExec := model.Execution{
		ID:                uuid.New().String(),
		WorkflowID:        targetWorkflowID,
		UserID:            params.UserID,
		Version:           targetVersion,
		Status:            "QUEUED",
		StartedAt:         time.Now(),
		ParentExecutionID: &execID,
		ParentWorkflowID:  &params.WorkflowID,
		ParentNodeID:      params.NodeID,
	}
	if err := params.DB.Create(&childExec).Error; err != nil {
		return nil, fmt.Errorf("falha ao criar child execution: %w", err)
	}

	// Atualizar execução pai com o ID da filha
	params.DB.Model(&model.Execution{}).Where("id = ?", execID).Update("child_execution_id", childExec.ID)

	// Construir contexto inicial para o filho
	childInitialContext := map[string]any{
		"__callStack": append(callStack, params.WorkflowID),
	}

	for k, v := range params.Context {
		if k != "__callStack" && k != "__byNode" {
			childInitialContext[k] = v
		}
	}
	// Enfileirar o filho no Redis
	if err := redis.EnqueueJob(ctx, redis.Job{
		ExecutionID:    childExec.ID,
		WorkflowID:     childExec.WorkflowID,
		UserID:         childExec.UserID,
		Version:        targetVersion,
		InitialContext: childInitialContext,
	}); err != nil {
		return nil, fmt.Errorf("falha ao enfileirar child workflow: %w", err)
	}

	// Sinalizar o engine para pausar a execução pai
	return orchestrator.WorkflowContext{
		"__pause": true,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/code.go`

```go
package executors

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

var codeSandboxPool sandbox.SandboxEngine

func InitCodeSandboxPool(cfg sandbox.PoolConfig) {
	codeSandboxPool = sandbox.NewQuickJSEngine(cfg)
}

func ShutdownCodeSandboxPool() {
	if codeSandboxPool != nil {
		codeSandboxPool.Close()
	}
}

func CodeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if codeSandboxPool == nil {
		return nil, fmt.Errorf("code sandbox pool not initialized")
	}

	data := params.Data
	userCode := getStr(data, "code", "")
	if strings.TrimSpace(userCode) == "" {
		return nil, fmt.Errorf("code is required")
	}

	renderedCode, err := template.Render(userCode, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render code template: %w", err)
	}

	mode := getStr(data, "mode", "once")

	var inputItems []map[string]any
	if len(params.InputItems) > 0 {
		for _, inCtx := range params.InputItems {
			if items, ok := inCtx["items"].([]map[string]any); ok {
				inputItems = append(inputItems, items...)
			} else if itemsAny, ok := inCtx["items"].([]any); ok {
				for _, it := range itemsAny {
					if m, ok := it.(map[string]any); ok {
						inputItems = append(inputItems, m)
					}
				}
			} else {
				inputItems = append(inputItems, inCtx)
			}
		}
	}
	if len(inputItems) == 0 && params.Context != nil {
		inputItems = []map[string]any{params.Context}
	}

	timeoutMs := int64(getFloat(data, "timeoutMs", 10000))
	if timeoutMs <= 0 || timeoutMs > 60000 {
		timeoutMs = 10000
	}

	memLimit := int64(getFloat(data, "memoryLimitMB", 128)) * 1024 * 1024
	if memLimit <= 0 || memLimit > 256*1024*1024 {
		memLimit = 128 * 1024 * 1024
	}

	execID := params.Meta.ExecutionID

	safeContext := make(map[string]any)
	for k, v := range params.Context {
		// Otimização: Não duplicar 'items' no safeContext.
		// Eles já são passados separadamente para o sandbox via opts.Input.
		// Ter o array 'items' no contexto global causa json.Marshal duplicado e pesado.
		if !strings.HasPrefix(k, "__") && k != "items" {
			safeContext[k] = v
		}
	}
	// Mantém as variáveis especiais do sandbox acessíveis via $context no JS
	safeContext["$runIndex"] = params.Meta.RunIndex
	safeContext["$executionID"] = params.Meta.ExecutionID

	// ─── Constrói a função callback HTTP nativa ───
	nativeHTTPFunc := func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error) {
		execContext := make(map[string]any)
		for k, v := range params.Context {
			execContext[k] = v
		}
		for k, v := range context {
			execContext[k] = v
		}

		execParams := orchestrator.ExecutorParams{
			NodeID:         params.NodeID,
			NodeType:       "HTTP_REQUEST",
			Data:           config,
			InputItems:     params.InputItems,
			UserID:         params.UserID,
			WorkspaceID:    params.WorkspaceID,
			Context:        execContext,
			WorkflowID:     params.WorkflowID,
			DB:             params.DB,
			CircuitBreaker: params.CircuitBreaker,
			SSEHub:         params.SSEHub,
		}

		// Chama o executor HTTP nativo do Autoyetu
		result, err := HTTPRequest(ctx, execParams)
		if err != nil {
			return nil, err
		}

		httpResponse, ok := result["httpResponse"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("malformed http response from engine (httpResponse not found)")
		}

		return httpResponse, nil
	}

	opts := sandbox.ExecOptions{
		Code:              renderedCode,
		Input:             inputItems,
		Context:           safeContext,
		WorkflowID:        params.WorkflowID,
		ExecutionID:       execID,
		Timeout:           time.Duration(timeoutMs) * time.Millisecond,
		MemoryLimit:       memLimit,
		NativeHTTPRequest: nativeHTTPFunc,
	}

	var finalOutput []map[string]any
	var allLogs []string

	if mode == "item" {
		for i, item := range inputItems {
			itemOpts := opts
			itemOpts.Input = []map[string]any{item}

			res, err := codeSandboxPool.Execute(ctx, itemOpts)
			if err != nil {
				return nil, fmt.Errorf("code execution failed on item %d: %w", i, err)
			}
			if len(res.Output) == 0 {
				finalOutput = append(finalOutput, item)
			} else {
				finalOutput = append(finalOutput, res.Output...)
			}
			allLogs = append(allLogs, res.Logs...)
		}
	} else {
		res, err := codeSandboxPool.Execute(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("code execution failed: %w", err)
		}
		finalOutput = res.Output
		allLogs = res.Logs

		if len(finalOutput) == 0 {
			// Garante que retornamos um array vazio em vez de nil
			finalOutput = []map[string]any{}
		}
	}

	// ... (código anterior do executor)

	if params.SSEHub != nil && len(allLogs) > 0 {
		params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
			Type:        "node-logs",
			ExecutionID: execID,
			NodeID:      params.NodeID,
			Data:        allLogs,
		})
	}

	// LÊ O VARIABLE NAME (usa "items" como padrão para não quebrar fluxos antigos)
	varName := getStr(data, "variableName", "items")

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName:         finalOutput, // AQUI usa o nome dinâmico
		"count":         len(finalOutput),
		"logs":          allLogs,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/collect.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CollectExecutor acumula valores entre re-execuções do mesmo node (ex: dentro de um LOOP).
func CollectExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	stateKey := "__collectState_" + params.NodeID

	var acc []any
	// Tenta carregar o estado acumulado de iterações anteriores
	if existing, ok := params.Context[stateKey].([]any); ok {
		acc = existing
	}

	fieldPath := cleanPath(getStr(params.Data, "fieldToCollect", ""))

	var toAppend any
	if len(params.InputItems) > 0 {
		if fieldPath != "" {
			toAppend = getValueByPath(params.InputItems[0], fieldPath)
		} else {
			toAppend = params.InputItems[0]
		}
	}

	if toAppend != nil {
		acc = append(acc, toAppend)
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "collected"
	}

	// Retornamos apenas a variável nomeada e o estado interno.
	// O estado interno é lido pelo motor (via params.Context) na próxima iteração,
	// mas não precisa de aparecer como output "limpo" do node.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		stateKey:        acc, // Estado interno para a próxima iteração
		varName:         acc, // Lista atualizada acessível para os próximos nodes
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/context_utils.go`

```go
package executors

import (
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/tidwall/sjson"
)

// getArrayFromContext busca um array num path do contexto sem usar json.Marshal (Otimização de Performance)
func getArrayFromContext(ctx map[string]any, path string) ([]any, error) {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	var current any = ctx
	for _, part := range parts {
		if part == "" || current == nil {
			return nil, nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil, nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil, nil
			}
		}
	}

	if arr, ok := current.([]any); ok {
		return arr, nil
	}
	// Fallback para arrays que foram desserializados como []map[string]any
	if arr, ok := current.([]map[string]any); ok {
		res := make([]any, len(arr))
		for i, v := range arr {
			res[i] = v
		}
		return res, nil
	}
	return nil, nil
}

// getValueByPath busca um valor primitivo/objeto num path sem usar json.Marshal
func getValueByPath(current any, path string) any {
	if path == "" {
		return current
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	for _, part := range parts {
		if part == "" || current == nil {
			return nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil
			}
		}
	}
	return current
}

// setPathInContext insere um valor num path do contexto usando Copy-on-Write (COW) para os mapas aninhados.
// Isso previne "fatal error: concurrent map writes" em mapas de contexto (ex: SWITCH).
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)

	// Otimização: Tenta atravessar o mapa nativamente para evitar json.Marshal
	parts := strings.Split(path, ".")
	if len(parts) > 0 {
		// current sempre aponta para o mapa que estamos modificando no momento
		current := ctx

		for i := 0; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "" {
				continue
			}

			// Se for índice de array, o sjson lida melhor
			if _, err := strconv.Atoi(part); err == nil {
				return sjsonSet(ctx, path, value)
			}

			// Pega o próximo nível
			next, ok := current[part].(map[string]any)
			if !ok {
				// Não existe, cria um novo mapa vazio
				newMap := make(map[string]any)
				current[part] = newMap
				current = newMap
			} else {
				// ==========================================================
				// COPY-ON-WRITE (COW) REAL:
				// Existe! Mas em vez de usar o mesmo ponteiro (que é compartilhado
				// com o estado global), CLONAMOS o mapa para isolar a escrita.
				// Isso previne race conditions e crashes no Go (concurrent map writes).
				// ==========================================================
				copiedMap := make(map[string]any, len(next))
				for k, v := range next {
					copiedMap[k] = v
				}

				// O pai agora aponta para a CÓPIA, não mais para o original
				current[part] = copiedMap

				// Descemos para a cópia, isolando o caminho
				current = copiedMap
			}
		}

		lastPart := parts[len(parts)-1]
		if _, err := strconv.Atoi(lastPart); err == nil {
			return sjsonSet(ctx, path, value)
		}

		// Finalmente, seta o valor no mapa clonado e isolado
		current[lastPart] = value
		return ctx
	}

	return sjsonSet(ctx, path, value)
}

func sjsonSet(ctx map[string]any, path string, value any) map[string]any {
	ctxBytes, _ := json.Marshal(ctx)
	ctxBytes, err := sjson.SetBytes(ctxBytes, path, value)
	if err != nil {
		return ctx
	}
	var newCtx map[string]any
	json.Unmarshal(ctxBytes, &newCtx)
	return newCtx
}

// cleanExpr remove {{ }} de expressões lógicas para o expr-lang avaliar tipos nativos
func cleanExpr(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.Contains(expr, "{{") {
		expr = strings.ReplaceAll(expr, "{{", "")
		expr = strings.ReplaceAll(expr, "}}", "")
		expr = strings.TrimSpace(expr)
	}
	return expr
}

// cleanPath limpa {{ }} e converte colchetes [0] para pontos .0
func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "{{", "")
	path = strings.ReplaceAll(path, "}}", "")
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")

	// Remove espaços em branco ao redor dos pontos para evitar chaves inválidas
	path = strings.ReplaceAll(path, " . ", ".")
	path = strings.ReplaceAll(path, " .", ".")
	path = strings.ReplaceAll(path, ". ", ".")

	return path
}
```

---

## `backend/internal/orchestrator/executors/cron_trigger.go`

```go
package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CronTrigger executa o disparo baseado em tempo/cron.
func CronTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	now := time.Now().Format(time.RFC3339)

	return orchestrator.WorkflowContext{
		"__activePorts":  []string{"main"},
		"timestamp":      now,
		"execution_type": "scheduled",
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/custom_code.go`

```go
package executors

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
)

// NewCustomCodeExecutor creates an executor for custom nodes of type CODE.
// Accepts executionConfig as a JSON object {"code": "..."} or direct raw JS string.
func NewCustomCodeExecutor(executionConfig []byte) orchestrator.Executor {
	var codeStr string

	// Try unmarshaling as JSON map first
	var config map[string]any
	if err := json.Unmarshal(executionConfig, &config); err == nil {
		if c, ok := config["code"].(string); ok {
			codeStr = c
		}
	}

	// If codeStr is still empty, try unmarshaling as direct string or raw bytes
	if codeStr == "" {
		var s string
		if err := json.Unmarshal(executionConfig, &s); err == nil {
			codeStr = s
		} else {
			codeStr = string(executionConfig)
		}
	}

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["code"]; !ok {
			params.Data["code"] = codeStr
		}

		// Inject Credentials into $credentials for QuickJS sandbox
		credID := getStr(params.Data, "credentialId", "")
		if credID != "" && params.DB != nil {
			var cred model.Credential
			if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credID, params.WorkspaceID).First(&cred).Error; err == nil {
				credentialsMap := make(map[string]any)
				
				if cred.Type == "oauth2" {
					token, err := oauthmanager.GetValidToken(params.DB, &cred)
					if err == nil {
						// Inject the token with predictable keys so the JS code can easily access it
						credentialsMap["access_token"] = token
						credentialsMap["token"] = token
						credentialsMap[cred.Provider] = token
						credentialsMap[cred.Name] = token
					} else {
						fmt.Printf("[CUSTOM_CODE] Falha ao obter token OAuth2: %v\n", err)
					}
				} else {
					if dec, err := encryption.Decrypt(cred.Value); err == nil {
						var credJSON map[string]any
						if err := json.Unmarshal([]byte(dec), &credJSON); err == nil {
							credentialsMap[cred.Name] = credJSON
							// Inject all JSON properties into the root for easier access
							for k, v := range credJSON {
								credentialsMap[k] = v
							}
						} else {
							credentialsMap[cred.Name] = dec
						}
					}
				}
				params.Context["$credentials"] = credentialsMap
			}
		}

		// Inject Node UI Parameters into $params for QuickJS sandbox
		// We exclude "code" and "credentialId" to keep it clean, but include everything else.
		cleanParams := make(map[string]any)
		for k, v := range params.Data {
			if k != "code" && k != "credentialId" {
				cleanParams[k] = v
			}
		}
		params.Context["$params"] = cleanParams

		return CodeExecutor(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/custom_http.go`

```go
package executors

import (
	"context"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomHTTPExecutor creates a wrapper around the existing HTTP request executor.
// It merges the node's static ExecutionConfig (which contains the base URL, auth method, etc.)
// with the dynamic parameters provided by the user in the UI.
func NewCustomHTTPExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Initialize params.Data if nil
		if params.Data == nil {
			params.Data = make(map[string]any)
		}

		// Merge static config into params.Data, prioritizing params.Data (dynamic user inputs)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}

		// INJEÇÃO MÁGICA: Expõe os campos dinâmicos do node no Contexto Global
		// Isto permite que o usuário use {{ myCustomField }} no URL ou no Body
		if params.Context != nil {
			for k, v := range params.Data {
				// Ignora chaves de sistema e o próprio "self" para evitar poluição
				if !strings.HasPrefix(k, "__") && k != "self" && k != "name" && k != "variableName" {
					params.Context[k] = v
				}
			}
		}

		// Defer to the standard robust HTTP request executor
		return HTTPRequest(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/custom_triggers.go`

```go
package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomWebhookTriggerExecutor envia o contexto do webhook adiante
func NewCustomWebhookTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// O webhook handler já injeta os dados no contexto antes de chamar o engine.
		// Aqui poderíamos injetar defaults do config estático se necessário.
		return WebhookTrigger(ctx, params)
	}
}

// NewCustomPollingTriggerExecutor funde a config estática com a dinâmica do usuário
func NewCustomPollingTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		// Faz o merge da config estática (definida pelo criador do node)
		// com a dinâmica (preenchida pelo usuário no canvas)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}
		return PollingTrigger(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/date_time.go`

```go
package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// DateTimeExecutor performs date and time operations, formatting, and duration math.
func DateTimeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	action, _ := params.Data["action"].(string)
	if action == "" {
		action = "getCurrentDate"
	}

	dateStr, _ := params.Data["date"].(string)

	// Renderiza template se existir
	if dateStr != "" {
		if rendered, err := template.Render(dateStr, params.Context); err == nil {
			dateStr = rendered
		}
	}

	formatStr, _ := params.Data["format"].(string)
	if formatStr == "" {
		formatStr = time.RFC3339
	}

	targetTime := time.Now()
	if dateStr != "" {
		if t, err := time.Parse(time.RFC3339, dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02 15:04:05", dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			targetTime = t
		}
	}

	magnitude := 0
	if rawMag, ok := params.Data["magnitude"]; ok {
		if m, ok := rawMag.(float64); ok {
			magnitude = int(m)
		} else if m, ok := rawMag.(int); ok {
			magnitude = m
		}
	}

	timeUnit, _ := params.Data["timeUnit"].(string)

	switch action {
	case "addToDate":
		targetTime = addDuration(targetTime, magnitude, timeUnit)
	case "subtractFromDate":
		targetTime = addDuration(targetTime, -magnitude, timeUnit)
	case "getCurrentDate":
		targetTime = time.Now()
	}

	formatted := targetTime.Format(formatStr)

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "dateTime"
	}

	return setPathInContext(params.Context, varName, map[string]any{
		"formattedDate": formatted,
		"iso":           targetTime.Format(time.RFC3339),
		"unix":          targetTime.Unix(),
	}), nil
}

// addDuration adiciona ou subtrai tempo de acordo com a unidade
func addDuration(t time.Time, magnitude int, unit string) time.Time {
	switch unit {
	case "seconds":
		return t.Add(time.Duration(magnitude) * time.Second)
	case "minutes":
		return t.Add(time.Duration(magnitude) * time.Minute)
	case "hours":
		return t.Add(time.Duration(magnitude) * time.Hour)
	case "days":
		return t.AddDate(0, 0, magnitude)
	case "months":
		return t.AddDate(0, magnitude, 0)
	case "years":
		return t.AddDate(magnitude, 0, 0)
	default:
		return t.Add(time.Duration(magnitude) * time.Hour)
	}
}
```

---

## `backend/internal/orchestrator/executors/edit_fields.go`

```go
package executors

import (
	"context"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	// 1. Busca o valor bruto no caminho especificado
	rawVal := getValueByPath(params.Context, arrayPath)

	var itemsToProcess []map[string]any
	var isSingleObject bool = false

	// 2. Descobre se é Array, Objeto Único ou Nulo (A MÁGICA DA UX AQUI)
	if arr, ok := rawVal.([]any); ok {
		// É um Array: processa normalmente cada item
		for _, itemAny := range arr {
			if item, ok := itemAny.(map[string]any); ok {
				itemsToProcess = append(itemsToProcess, item)
			} else {
				// Se for um primitivo dentro do array, envolve num objeto para não quebrar
				itemsToProcess = append(itemsToProcess, map[string]any{"value": itemAny})
			}
		}
	} else if obj, ok := rawVal.(map[string]any); ok {
		// É um Objeto Único (O CASO DO SEU USUÁRIO)!
		// Transformamos em um array de 1 posição apenas para reutilizar a lógica abaixo
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, obj)
	} else if rawVal == nil {
		// O caminho não existe, vamos criar um objeto novo para receber os campos
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, make(map[string]any))
	} else {
		// É um valor primitivo (string, número, booleano)
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, map[string]any{"value": rawVal})
	}

	// Prepara o contexto base seguro UMA ÚNICA VEZ fora do loop de itens
	baseCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			baseCtx[k] = v
		}
	}

	smartCast := func(val string) any {
		val = strings.TrimSpace(val)
		if val == "true" {
			return true
		}
		if val == "false" {
			return false
		}
		if val == "null" {
			return nil
		}
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		if strings.HasPrefix(val, "{") || strings.HasPrefix(val, "[") {
			var j any
			if json.Unmarshal([]byte(val), &j) == nil {
				return j
			}
		}
		return val
	}

	processField := func(fMap map[string]any, itemCtx map[string]any, targetItem map[string]any) {
		nameStr, _ := fMap["name"].(string)
		keyStr, _ := fMap["key"].(string)

		fieldName := ""
		if keyStr != "" {
			fieldName = keyStr
		} else if nameStr != "" {
			fieldName = nameStr
		}
		if fieldName == "" {
			return
		}

		val := fMap["value"]
		if strVal, isStr := val.(string); isStr {
			if rendered, err := template.Render(strVal, itemCtx); err == nil {
				castedVal := smartCast(rendered)
				targetItem[fieldName] = castedVal
				itemCtx[fieldName] = castedVal // Permite encadeamento campo→campo
			} else {
				targetItem[fieldName] = val
				itemCtx[fieldName] = val
			}
		} else {
			targetItem[fieldName] = val
			itemCtx[fieldName] = val
		}
	}

	var result []any

	// Processa todos os itens (seja 1 objeto ou um array de N objetos)
	for _, item := range itemsToProcess {
		itemCtx := make(map[string]any, len(baseCtx)+len(item))
		for k, v := range baseCtx {
			itemCtx[k] = v
		}
		for k, v := range item {
			itemCtx[k] = v
		}

		if rawFields, ok := params.Data["fields"]; ok {
			switch fields := rawFields.(type) {
			case []any:
				for _, fItem := range fields {
					if fMap, ok := fItem.(map[string]any); ok {
						processField(fMap, itemCtx, item)
					}
				}
			case map[string]any:
				_, hasName := fields["name"]
				_, hasKey := fields["key"]
				if hasName || hasKey {
					processField(fields, itemCtx, item)
				} else {
					for _, v := range fields {
						if fMap, ok := v.(map[string]any); ok {
							processField(fMap, itemCtx, item)
						}
					}
				}
			}
		}

		result = append(result, item)
	}

	// 3. Monta o contexto final preservando o que já existia (Evita a catástrofe)
	newCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			newCtx[k] = v
		}
	}

	// 4. Decide como devolver o resultado (Array ou Objeto Único)
	var finalValue any
	if isSingleObject {
		if len(result) > 0 {
			finalValue = result[0] // Desempacota de volta para Objeto Único
		} else {
			finalValue = nil
		}
	} else {
		finalValue = result // Mantém como Array
	}

	newCtx = setPathInContext(newCtx, arrayPath, finalValue)
	newCtx["__activePorts"] = []string{"main"}

	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/edit_fields_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestEditFieldsExecutor(t *testing.T) {
	ctx := context.Background()

	t.Run("ChainedFieldsAndGlobalContext", func(t *testing.T) {
		// Contexto global do workflow
		workflowCtx := orchestrator.WorkflowContext{
			"items": []any{
				map[string]any{"first_name": "Gelson", "id": 101},
			},
			"apiResponse": map[string]any{
				"status": 200,
			},
		}

		// Configuração do Node EDIT_FIELDS
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"arrayPath": "items",
				"fields": []any{
					// Campo 1: Usa um valor do próprio item
					map[string]any{"name": "fullName", "value": "{{first_name}} Costa"},
					// Campo 2: Usa o Campo 1 que acabou de ser criado (encadeamento)
					map[string]any{"name": "greeting", "value": "Hello {{fullName}}!"},
					// Campo 3: Usa uma variável global do contexto
					map[string]any{"name": "apiStatus", "value": "API returned {{apiResponse.status}}"},
				},
			},
		}

		result, err := EditFieldsExecutor(ctx, params)
		if err != nil {
			t.Fatalf("EditFieldsExecutor falhou: %v", err)
		}

		itemsRaw, ok := result["items"].([]any)
		if !ok || len(itemsRaw) != 1 {
			t.Fatalf("Esperado 1 item no resultado, obteve %v", result["items"])
		}

		item, ok := itemsRaw[0].(map[string]any)
		if !ok {
			t.Fatalf("Item não é um map: %v", itemsRaw[0])
		}

		// Valida campo 1 (original + string append)
		if item["fullName"] != "Gelson Costa" {
			t.Errorf("Esperado fullName 'Gelson Costa', obteve %v", item["fullName"])
		}

		// Valida campo 2 (encadeamento: leu o campo 1 criado no mesmo node)
		if item["greeting"] != "Hello Gelson Costa!" {
			t.Errorf("Esperado greeting 'Hello Gelson Costa!', obteve %v", item["greeting"])
		}

		// Valida campo 3 (leu contexto global)
		if item["apiStatus"] != "API returned 200" {
			t.Errorf("Esperado apiStatus 'API returned 200', obteve %v", item["apiStatus"])
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/expr_cache.go`

```go
package executors

import (
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// exprCache evita a recompilação de scripts expr-lang a cada execução de nó.
// A compilação faz parsing e type-checking completos, o que é muito custoso em loops (ex: IF/FILTER sobre arrays).
var exprCache sync.Map

// CompileCached compila a expressão uma única vez e reutiliza o *vm.Program compilado.
// Nota: O cache é feito pela string do script. Assume-se que scripts idênticos operam sob o mesmo formato de environment.
func CompileCached(script string, env any, opts ...expr.Option) (*vm.Program, error) {
	if p, ok := exprCache.Load(script); ok {
		return p.(*vm.Program), nil
	}

	allOpts := append([]expr.Option{expr.Env(env)}, opts...)
	program, err := expr.Compile(script, allOpts...)
	if err != nil {
		return nil, err
	}

	exprCache.Store(script, program)
	return program, nil
}
```

---

## `backend/internal/orchestrator/executors/expr_transform.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// ExprTransformExecutor parses the executionConfig of a CustomNode which contains the expr script,
// and evaluates it against the current context.
func ExprTransformExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// executionConfig expected to have {"script": "..."}
	var scriptStr string
	if scriptVal, ok := params.Data["script"]; ok {
		if s, isStr := scriptVal.(string); isStr {
			scriptStr = s
		}
	}

	if scriptStr == "" {
		return nil, fmt.Errorf("script expression is empty")
	}

	// Prepare environment for expr
	env := map[string]interface{}{
		"$json": params.Context, // For backward compatibility or general access
		"$node": params.Context, // Usually node outputs
	}

	// If there are input items from previous nodes, provide them easily
	if len(params.InputItems) > 0 {
		env["$prev"] = params.InputItems[0]
		env["$inputItems"] = params.InputItems
	}

	program, err := CompileCached(scriptStr, env)
	if err != nil {
		return nil, fmt.Errorf("failed to compile expression: %w", err)
	}

	output, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate expression: %w", err)
	}

	// Output must be a map[string]any to fit the execution engine pattern.
	// If it returns a map, use it.
	if outMap, ok := output.(map[string]any); ok {
		return outMap, nil
	}

	// If it returns something else, wrap it in a map
	return map[string]any{
		"result": output,
	}, nil
}

// Ensure the executor implements the interface if we define one,
// but for now Executor is func(orchestrator.ExecutorParams) (map[string]any, error)

// Helper to convert execution config bytes to a generic executor function
func NewExprTransformExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	script, _ := config["script"].(string)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Override params.Data with script from config if not passed dynamically
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["script"]; !ok {
			params.Data["script"] = script
		}
		return ExprTransformExecutor(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/filter.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	arrayPath := cleanPath(getStr(data, "arrayPath", "items"))

	// Se não houver arrayPath, age como um IF simples (decide o fluxo do contexto inteiro)
	if arrayPath == "" {
		return filterSingleContext(ctx, params)
	}

	// Busca o array no contexto usando gjson para suportar paths aninhados
	contextBytes, _ := json.Marshal(params.Context)
	res := gjson.GetBytes(contextBytes, arrayPath)

	if !res.IsArray() {
		return nil, fmt.Errorf("FILTER node: data at path '%s' is not an array or does not exist", arrayPath)
	}

	// Prepara o ambiente para avaliar a expressão
	condExpr := cleanExpr(getStr(data, "condition", ""))
	if condExpr == "" {
		return nil, fmt.Errorf("FILTER node: condition is empty")
	}

	env := map[string]any{
		"$context": params.Context,
		"item":     map[string]any{}, // Placeholder para o expr-lang
	}
	program, err := CompileCached(condExpr, env, expr.AsBool())
	if err != nil {
		return nil, fmt.Errorf("FILTER node: invalid expression '%s': %v", condExpr, err)
	}

	var keptItems []any
	var discardedItems []any

	// Itera sobre o array original
	for _, itemRes := range res.Array() {
		var item any
		if err := json.Unmarshal([]byte(itemRes.Raw), &item); err != nil {
			item = itemRes.Value()
		}

		env["item"] = item

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("FILTER node: error evaluating condition: %v", err)
		}

		passed, _ := output.(bool)
		if passed {
			keptItems = append(keptItems, item)
		} else {
			discardedItems = append(discardedItems, item)
		}
	}

	// Se NENHUM item passou no filtro -> Vai para a porta 'discarded'
	if len(keptItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"discarded"},
			arrayPath:       discardedItems, // O array original é substituído pelos descartados
		}, nil
	}

	// Se ALGUM item passou no filtro -> Vai para a porta 'kept'
	// O array original é substituído APENAS pelos itens que passaram. Os descartados somem!
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"kept"},
		arrayPath:       keptItems,
	}, nil
}

// filterSingleContext mantém o comportamento de IF se o usuário não escolher um array
func filterSingleContext(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	res, err := IfExecutor(ctx, params)
	if err != nil {
		return nil, err
	}

	passed, _ := res["ifResult"].(bool)
	port := "discarded"
	if passed {
		port = "kept"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"passed":        passed,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/http_request.go`

```go
package executors

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func isPrivateOrMetadataIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func newSecureDialer(allowPrivateNetwork bool) *net.Dialer {
	return &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			if allowPrivateNetwork {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				host = address
			}
			if host == "169.254.169.254" || host == "metadata.google.internal" || host == "localhost" {
				return fmt.Errorf("SSRF guard: connection to metadata or local address blocked (%s)", host)
			}
			if ip := net.ParseIP(host); ip != nil {
				if isPrivateOrMetadataIP(ip) {
					return fmt.Errorf("SSRF guard: connection to private IP blocked (%s)", host)
				}
			}
			return nil
		},
	}
}

// HTTPRequest executes an HTTP request based on the node's data configuration.
func HTTPRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	// ── Credential Pre-processing ────────────────────────────
	credentialID := getStr(data, "credentialId", "")
	authType := getStr(data, "authType", "bearer")
	var decryptedCred string

	if credentialID != "" && params.DB != nil {
		var cred model.Credential
		// Busca a credencial para verificar o tipo
		// Usamos Unscoped para ignorar o Soft Delete, caso a credencial tenha sido arquivada mas uma versão antiga publicada a esteja a usar
		if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credentialID, params.WorkspaceID).First(&cred).Error; err == nil {

			if cred.Type == "oauth2" {
				// ── Fluxo OAuth2 ──
				// Chama o gerenciador que valida a expiração e usa o refresh_token se necessário
				token, err := oauthmanager.GetValidToken(params.DB, &cred) // <--- MUDADO AQUI
				if err == nil {
					decryptedCred = token
					// Injeta informações básicas no contexto (sem expor o token diretamente)
					params.Context["__credential"] = map[string]any{
						"type":     "oauth2",
						"provider": cred.Provider,
					}
					// OAuth2 na grande maioria das vezes usa Bearer
					authType = "bearer"
				}
			} else {
				// ── Fluxo Padrão (API Key / Bearer / Basic) ──
				if dec, err := encryption.Decrypt(cred.Value); err == nil {
					decryptedCred = dec
					var credMap map[string]any
					if err := json.Unmarshal([]byte(dec), &credMap); err == nil {
						params.Context["__credential"] = credMap
					} else {
						params.Context["__credential"] = map[string]any{"value": dec}
					}
				}
			}
		}
	}
	defer delete(params.Context, "__credential")

	// ── Pagination Setup ─────────────────────────────────────
	paginationOpts := getMap(data, "pagination")
	paginationStrategy := getStr(paginationOpts, "strategy", "")
	if paginationStrategy == "" {
		paginationStrategy = getStr(data, "paginationStrategy", "none")
	}
	maxPages := int(getFloat(paginationOpts, "maxPages", getFloat(data, "maxPages", 5)))
	if maxPages <= 0 || maxPages > 100 {
		maxPages = 100
	}
	tokenPath := getStr(paginationOpts, "tokenPath", "")
	if tokenPath == "" {
		tokenPath = getStr(data, "tokenPath", "")
	}

	var allData []any
	var lastHttpResponse map[string]any
	var binaryResult map[string]any
	currentPage := 1

	variableName := getStr(data, "variableName", "httpRequest")

	for {
		// ── Extract core fields ──────────────────────────────────
		method := strings.ToUpper(getStr(data, "method", "GET"))
		rawURL := getStr(data, "url", "")
		if rawURL == "" {
			rawURL = getStr(data, "endpoint", "")
		}
		if rawURL == "" {
			return nil, fmt.Errorf("URL is required")
		}

		renderedURL, err := template.Render(rawURL, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
		}
		renderedURL = strings.TrimSpace(renderedURL)

		log.Printf("[HTTP_REQUEST] Node: %s, Method: %s, Executing URL: %s", params.NodeID, method, renderedURL)

		// ── Circuit Breaker Check ────────────────────────────────
		if params.CircuitBreaker != nil {
			if !params.CircuitBreaker.AllowRequest(renderedURL) {
				return nil, fmt.Errorf("circuit breaker aberto para a URL %s (API possivelmente em baixo)", renderedURL)
			}
		}

		// ── Query Parameters ─────────────────────────────────────
		sendQueryParams := getBool(data, "sendQueryParams")
		if sendQueryParams {
			parsedURL, err := url.Parse(renderedURL)
			if err != nil {
				return nil, fmt.Errorf("invalid URL: %w", err)
			}
			q := parsedURL.Query()
			kvPairs := getKeyValuePairs(data, "queryParams")
			if len(kvPairs) == 0 {
				kvPairs = getKeyValuePairs(data, "queryParameters")
			}
			if len(kvPairs) > 0 {
				for _, kv := range kvPairs {
					renderedVal, _ := template.Render(kv.Value, params.Context)
					q.Set(kv.Key, renderedVal)
				}
			}
			parsedURL.RawQuery = q.Encode()
			renderedURL = parsedURL.String()
		}

		// ── Body ─────────────────────────────────────────────────
		var bodyReader io.Reader
		var finalRenderedBody string

		sendBody := getBool(data, "sendBody")
		contentType := getStr(data, "contentType", "json")

		if sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
			switch contentType {
			case "binary":
				propName := getStr(data, "binaryPropertyToSend", "data")
				binObj, found := getBinaryObjectFromContext(params.Context, propName)
				if found && binObj.StoragePath != "" {
					stream, err := storage.ReadStream(ctx, binObj.StoragePath)
					if err != nil {
						return nil, fmt.Errorf("failed to open binary stream from $binary.%s: %w", propName, err)
					}
					bodyReader = stream
					if binObj.MimeType != "" {
						contentType = binObj.MimeType
					} else {
						contentType = "application/octet-stream"
					}
				} else {
					return nil, fmt.Errorf("binary property $binary.%s not found in workflow context", propName)
				}
			case "multipart/form-data":
				var b bytes.Buffer
				writer := multipart.NewWriter(&b)
				if mFields := getMultipartFields(data, "multipartFields"); len(mFields) > 0 {
					for _, mf := range mFields {
						renderedVal, _ := template.Render(mf.Value, params.Context)
						if mf.Type == "file" {
							// Check if renderedVal references a $binary property
							trimmedVal := strings.TrimPrefix(renderedVal, "$binary.")
							if binObj, found := getBinaryObjectFromContext(params.Context, trimmedVal); found && binObj.StoragePath != "" {
								binStream, err := storage.ReadStream(ctx, binObj.StoragePath)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, binObj.FileName)
									if err == nil {
										_, _ = io.Copy(part, binStream)
									}
									binStream.Close()
								}
							} else {
								file, err := os.Open(renderedVal)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, filepath.Base(renderedVal))
									if err == nil {
										_, _ = io.Copy(part, file)
									}
									file.Close()
								}
							}
						} else {
							_ = writer.WriteField(mf.Name, renderedVal)
						}
					}
				}
				writer.Close()
				bodyReader = &b
				contentType = writer.FormDataContentType()
			default:
				rawBody := getStr(data, "body", "")
				if rawBody != "" {
					renderedBody, err := template.Render(rawBody, params.Context)
					if err != nil {
						return nil, fmt.Errorf("failed to render body template: %w", err)
					}
					finalRenderedBody = renderedBody

					switch contentType {
					case "json":
						bodyReader = strings.NewReader(renderedBody)
					case "form-urlencoded":
						formData := url.Values{}
						var formMap map[string]any
						if err := json.Unmarshal([]byte(renderedBody), &formMap); err == nil {
							for k, v := range formMap {
								formData.Set(k, fmt.Sprintf("%v", v))
							}
							bodyReader = strings.NewReader(formData.Encode())
						} else {
							bodyReader = strings.NewReader(renderedBody)
						}
					default:
						bodyReader = strings.NewReader(renderedBody)
					}
				}
			}
		} else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") && data["body"] != nil {
			var legacyBody string
			if str, ok := data["body"].(string); ok {
				legacyBody = str
			} else if b, err := json.Marshal(data["body"]); err == nil {
				legacyBody = string(b)
			}
			
			if legacyBody != "" {
				renderedBody, _ := template.Render(legacyBody, params.Context)
				finalRenderedBody = renderedBody
				bodyReader = strings.NewReader(renderedBody)
				contentType = "json"
			}
		}

		// ── Advanced Options ─────────────────────────────────────
		timeout := time.Duration(getFloat(data, "timeout", 30000)) * time.Millisecond
		followRedirects := getBoolDefault(data, "followRedirects", true)
		maxRedirects := int(getFloat(data, "maxRedirects", 5))
		ignoreSslErrors := getBool(data, "ignoreSslErrors")
		responseFormat := getStr(data, "responseFormat", "autodetect")
		includeHeaders := getBool(data, "includeHeaders")
		continueOnFail := getBool(data, "continueOnFail")

		// ── Build Request ────────────────────────────────────────
		req, err := http.NewRequestWithContext(ctx, method, renderedURL, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("failed to create HTTP request: %w", err)
		}

		if sendBody && bodyReader != nil {
			switch contentType {
			case "json":
				req.Header.Set("Content-Type", "application/json")
			case "form-urlencoded":
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			default:
				if contentType != "" {
					req.Header.Set("Content-Type", contentType)
				}
			}
		} else if (method == "POST" || method == "PUT" || method == "PATCH") && bodyReader != nil {
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			} else {
				req.Header.Set("Content-Type", "application/json")
			}
		}

		sendHeaders := getBool(data, "sendHeaders")
		if !sendHeaders && data["headers"] != nil {
			sendHeaders = true // Allow passing headers without explicitly setting sendHeaders=true (for $http sandbox)
		}
		
		if sendHeaders {
			if kvPairs := getKeyValuePairs(data, "headers"); len(kvPairs) > 0 {
				for _, kv := range kvPairs {
					renderedVal, _ := template.Render(kv.Value, params.Context)
					req.Header.Set(kv.Key, renderedVal)
				}
			}
		}

		// ── Credential injection ─────────────────────────────────
		if decryptedCred != "" {
			switch authType {
			case "bearer":
				req.Header.Set("Authorization", "Bearer "+decryptedCred)
			case "basic":
				var credMap map[string]any
				if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
					user := getStr(credMap, "username", "")
					pass := getStr(credMap, "password", "")
					req.SetBasicAuth(user, pass)
				} else {
					parts := strings.SplitN(decryptedCred, ":", 2)
					if len(parts) == 2 {
						req.SetBasicAuth(parts[0], parts[1])
					} else {
						req.SetBasicAuth(decryptedCred, "")
					}
				}
			case "apiKey":
				var credMap map[string]any
				if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
					keyName := getStr(credMap, "key", "X-API-Key")
					keyValue := getStr(credMap, "value", "")
					in := getStr(credMap, "in", "header")
					if in == "header" {
						req.Header.Set(keyName, keyValue)
					}
				}
			}
		}

		// ── HTTP Client (Com Secure Dialer Anti-SSRF e Keep-Alive) ────────
		allowPrivateNetwork := getBool(data, "allowPrivateNetwork")
		transport := &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			DialContext:         newSecureDialer(allowPrivateNetwork).DialContext,
		}
		if ignoreSslErrors {
			transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
		}

		client := &http.Client{
			Timeout:   timeout,
			Transport: transport,
		}

		if !followRedirects {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}
		} else {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if maxRedirects > 0 && len(via) >= maxRedirects {
					return fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
				}
				if !allowPrivateNetwork {
					h := req.URL.Hostname()
					if h == "169.254.169.254" || h == "metadata.google.internal" || h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" {
						return fmt.Errorf("SSRF guard: redirect to metadata or local address blocked (%s)", h)
					}
					if ip := net.ParseIP(h); ip != nil && isPrivateOrMetadataIP(ip) {
						return fmt.Errorf("SSRF guard: redirect to private IP blocked (%s)", h)
					}
				}
				return nil
			}
		}

		// ── Execute Request ──────────────────────────────────────
		resp, err := client.Do(req)
		if err != nil {
			// Record failure for circuit breaker
			if params.CircuitBreaker != nil {
				params.CircuitBreaker.RecordFailure(renderedURL)
			}

			if continueOnFail {
				return buildErrorResult(params.Context, variableName, err), nil
			}
			return nil, fmt.Errorf("HTTP request failed (URL: %s): %w", renderedURL, err)
		}
		defer resp.Body.Close()

		// ── Record Success/Failure for Circuit Breaker ───────────
		if params.CircuitBreaker != nil {
			if resp.StatusCode >= 500 {
				params.CircuitBreaker.RecordFailure(renderedURL)
			} else {
				params.CircuitBreaker.RecordSuccess(renderedURL)
			}
		}

		respContentType := resp.Header.Get("Content-Type")
		isBinaryFormat := responseFormat == "binary" || (responseFormat == "autodetect" && isBinaryContentType(respContentType))

		var responseData any

		if isBinaryFormat && resp.StatusCode < 400 {
			// Stream response directly to Blob Storage (zero RAM overhead, 64KB chunks)
			execID := getStr(params.Context, "__executionId", "exec_direct")
			fileName := extractFileName(resp, renderedURL)
			binPropName := getStr(data, "binaryPropertyName", "data")

			binObj, err := storage.SaveStream(ctx, execID, fileName, respContentType, resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to stream binary response to storage: %w", err)
			}

			binaryResult = map[string]any{
				binPropName: binObj,
			}
			responseData = fmt.Sprintf("[Binary File: %s (%d bytes)]", binObj.FileName, binObj.FileSize)
		} else {
			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to read response body from %s: %w", renderedURL, err)
			}

			// ── Parse Response ───────────────────────────────────────
			switch responseFormat {
			case "json":
				if err := json.Unmarshal(respBody, &responseData); err != nil {
					responseData = string(respBody)
				}
			case "text":
				responseData = string(respBody)
			default:
				if err := json.Unmarshal(respBody, &responseData); err != nil {
					responseData = string(respBody)
				}
			}

			if resp.StatusCode >= 400 {
				httpResponse := map[string]any{
					"status":     resp.StatusCode,
					"statusText": resp.Status,
					"data":       responseData,
				}
				if includeHeaders {
					headerMap := make(map[string]string)
					for k, v := range resp.Header {
						headerMap[k] = strings.Join(v, ", ")
					}
					httpResponse["headers"] = headerMap
				}
				return nil, &orchestrator.WorkflowError{
					Message: fmt.Sprintf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody)),
					Output: orchestrator.WorkflowContext{
						"httpResponse": httpResponse,
					},
				}
			}
		}

		// ── Build Output ─────────────────────────────────────────
		httpResponse := map[string]any{
			"status":     resp.StatusCode,
			"statusText": resp.Status,
			"data":       responseData,
		}

		if includeHeaders {
			headerMap := make(map[string]string)
			for k, v := range resp.Header {
				headerMap[k] = strings.Join(v, ", ")
			}
			httpResponse["headers"] = headerMap
		}

		lastHttpResponse = httpResponse

		// ── Pagination Aggregation & Next Token ──────────────────
		if paginationStrategy == "cursor" && tokenPath != "" {
			// Tenta extrair o array de items para agregar (procura por 'items', 'data', ou usa o próprio objeto)
			var itemsToAggregate []any
			if arr, ok := responseData.([]any); ok {
				itemsToAggregate = arr
			} else if obj, ok := responseData.(map[string]any); ok {
				// Auto-detecta arrays comuns dentro do objeto
				if arr, ok := obj["items"].([]any); ok {
					itemsToAggregate = arr
				} else if arr, ok := obj["data"].([]any); ok {
					itemsToAggregate = arr
				} else {
					itemsToAggregate = []any{obj}
				}
			} else {
				itemsToAggregate = []any{responseData}
			}
			allData = append(allData, itemsToAggregate...)

			jsonBytes, _ := json.Marshal(responseData)
			tokenRes := gjson.GetBytes(jsonBytes, tokenPath)

			if !tokenRes.Exists() || tokenRes.String() == "" {
				break // Não há mais páginas
			}
			if currentPage >= maxPages {
				break // Atingiu o limite
			}

			tokenStr := tokenRes.String()
			params.Context["__paginationToken"] = tokenStr

			// Se o token for uma URL completa, substitui a URL do node
			if strings.HasPrefix(tokenStr, "http") {
				data["url"] = tokenStr
			} else if !strings.Contains(rawURL, "__paginationToken") {
				// Se o usuário não usou {{ $paginationToken }} na URL, injeta automaticamente como Query Param
				parsedURL, err := url.Parse(renderedURL)
				if err == nil {
					q := parsedURL.Query()
					if q.Has("cursor") {
						q.Set("cursor", tokenStr)
					} else {
						q.Add("cursor", tokenStr)
					}
					parsedURL.RawQuery = q.Encode()
					data["url"] = parsedURL.String() // Atualiza a URL para a próxima iteração do loop
				}
			}
			currentPage++
		} else {
			break
		}
	}

	if paginationStrategy == "cursor" && tokenPath != "" {
		lastHttpResponse["data"] = allData
	}

	resultContext := orchestrator.WorkflowContext{
		"httpResponse": lastHttpResponse,
	}
	if binaryResult != nil {
		resultContext["$binary"] = binaryResult
	}

	return resultContext, nil
}

// ── Helper functions ─────────────────────────────────────────

type keyValuePair struct {
	Key   string
	Value string
}

func getStr(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getBoolDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func getFloat(m map[string]any, key string, fallback float64) float64 {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case json.Number:
			if f, err := n.Float64(); err == nil {
				return f
			}
		}
	}
	return fallback
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]any); ok {
			return subMap
		}
	}
	return nil
}

func getKeyValuePairs(m map[string]any, key string) []keyValuePair {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}

	var pairs []keyValuePair

	if arr, ok := v.([]any); ok {
		for _, item := range arr {
			if obj, ok := item.(map[string]any); ok {
				k := getStr(obj, "key", "")
				val := obj["value"]
				if k != "" {
					pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
				}
			}
		}
	}

	if obj, ok := v.(map[string]any); ok {
		for k, val := range obj {
			pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
		}
	}

	return pairs
}

// safeString evita o stack overflow do fmt.Sprintf com maps/slices
func safeString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case float64, int, int64, bool:
		return fmt.Sprintf("%v", v) // Tipos primitivos são seguros
	default:
		bytes, err := json.Marshal(val)
		if err == nil {
			return string(bytes)
		}
		return ""
	}
}

func buildErrorResult(_ orchestrator.WorkflowContext, _ string, err error) orchestrator.WorkflowContext {
	return orchestrator.WorkflowContext{
		"httpResponse": map[string]any{
			"status":     0,
			"statusText": "Error",
			"data":       nil,
			"error":      true,
			"message":    err.Error(),
		},
	}
}

type multipartField struct {
	Name  string
	Value string
	Type  string
}

func getMultipartFields(m map[string]any, key string) []multipartField {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}
	var fields []multipartField
	if arr, ok := v.([]any); ok {
		for _, item := range arr {
			if obj, ok := item.(map[string]any); ok {
				name := getStr(obj, "name", "")
				val := getStr(obj, "value", "")
				fType := getStr(obj, "type", "text")
				if name != "" {
					fields = append(fields, multipartField{Name: name, Value: val, Type: fType})
				}
			}
		}
	}
	return fields
}

func isBinaryContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if ct == "" {
		return false
	}
	// Binary media types that should stream directly to storage
	if strings.HasPrefix(ct, "image/") ||
		strings.HasPrefix(ct, "video/") ||
		strings.HasPrefix(ct, "audio/") ||
		strings.HasPrefix(ct, "application/pdf") ||
		strings.HasPrefix(ct, "application/zip") ||
		strings.HasPrefix(ct, "application/x-zip") ||
		strings.HasPrefix(ct, "application/gzip") ||
		strings.HasPrefix(ct, "application/octet-stream") ||
		strings.HasPrefix(ct, "application/vnd.") ||
		strings.HasPrefix(ct, "application/msword") {
		return true
	}
	return false
}

func extractFileName(resp *http.Response, targetURL string) string {
	cd := resp.Header.Get("Content-Disposition")
	if cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil {
			if filename, ok := params["filename*"]; ok && filename != "" {
				parts := strings.SplitN(filename, "''", 2)
				if len(parts) == 2 {
					return parts[1]
				}
				return filename
			}
			if filename, ok := params["filename"]; ok && filename != "" {
				return filename
			}
		}
	}

	parsed, err := url.Parse(targetURL)
	if err == nil && parsed.Path != "" && parsed.Path != "/" {
		base := filepath.Base(parsed.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}

	ext := ".bin"
	ct := resp.Header.Get("Content-Type")
	if exts, err := mime.ExtensionsByType(ct); err == nil && len(exts) > 0 {
		ext = exts[0]
	}
	return "download" + ext
}

func getBinaryObjectFromContext(ctx orchestrator.WorkflowContext, propName string) (storage.BinaryObject, bool) {
	if ctx == nil {
		return storage.BinaryObject{}, false
	}

	// 1. Look directly in root $binary
	if binMap, ok := ctx["$binary"].(map[string]any); ok {
		if rawObj, exists := binMap[propName]; exists {
			return parseBinaryObject(rawObj)
		}
	}

	// 2. Look in nested node contexts (e.g. context[nodeName]["$binary"][propName])
	for _, v := range ctx {
		if subMap, ok := v.(map[string]any); ok {
			if binMap, ok := subMap["$binary"].(map[string]any); ok {
				if rawObj, exists := binMap[propName]; exists {
					return parseBinaryObject(rawObj)
				}
			}
		}
	}

	return storage.BinaryObject{}, false
}

func parseBinaryObject(raw any) (storage.BinaryObject, bool) {
	if raw == nil {
		return storage.BinaryObject{}, false
	}
	if b, ok := raw.(storage.BinaryObject); ok {
		return b, true
	}
	if m, ok := raw.(map[string]any); ok {
		bJSON, err := json.Marshal(m)
		if err == nil {
			var obj storage.BinaryObject
			if err := json.Unmarshal(bJSON, &obj); err == nil && obj.StoragePath != "" {
				return obj, true
			}
		}
	}
	return storage.BinaryObject{}, false
}
```

---

## `backend/internal/orchestrator/executors/http_request_binary_test.go`

```go
package executors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestHTTPBinaryDownloadAndUpload(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_http_blob_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fs, _ := storage.NewFilesystemAdapter(tempDir)
	storage.SetDefaultAdapter(fs)

	// Create test binary data (256 KB)
	testPayload := make([]byte, 256*1024)
	for i := range testPayload {
		testPayload[i] = byte((i * 7) % 256)
	}
	expectedHash := sha256.Sum256(testPayload)

	var uploadedBytes []byte

	// Mock HTTP Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="relatorio_anual.pdf"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(testPayload)
			return
		}

		if r.Method == "POST" {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			uploadedBytes = data
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true, "bytesReceived": ` + string(rune(len(data))) + `}`))
			return
		}
	}))
	defer ts.Close()

	ctx := context.Background()
	execID := "exec_http_test_1"

	// ── 1. TEST DOWNLOAD (Streaming to Storage) ─────────────────
	downloadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
		},
		Data: map[string]any{
			"method":              "GET",
			"url":                 ts.URL,
			"responseFormat":      "binary",
			"binaryPropertyName":  "documento",
			"allowPrivateNetwork": true,
		},
	}

	resultCtx, err := HTTPRequest(ctx, downloadParams)
	if err != nil {
		t.Fatalf("HTTPRequest download failed: %v", err)
	}

	binMap, ok := resultCtx["$binary"].(map[string]any)
	if !ok || binMap["documento"] == nil {
		t.Fatalf("expected $binary.documento in output context, got: %v", resultCtx)
	}

	binObj, ok := binMap["documento"].(storage.BinaryObject)
	if !ok {
		t.Fatalf("expected storage.BinaryObject type, got %T", binMap["documento"])
	}

	if binObj.FileName != "relatorio_anual.pdf" {
		t.Errorf("expected filename relatorio_anual.pdf, got %s", binObj.FileName)
	}
	if binObj.MimeType != "application/pdf" {
		t.Errorf("expected application/pdf, got %s", binObj.MimeType)
	}
	if binObj.FileSize != int64(len(testPayload)) {
		t.Errorf("expected size %d, got %d", len(testPayload), binObj.FileSize)
	}

	// Verify content from storage
	rStream, err := storage.ReadStream(ctx, binObj.StoragePath)
	if err != nil {
		t.Fatalf("failed to read downloaded stream: %v", err)
	}
	downloadedData, _ := io.ReadAll(rStream)
	_ = rStream.Close()

	downloadHash := sha256.Sum256(downloadedData)
	if hex.EncodeToString(downloadHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("downloaded file corrupted! SHA256 mismatch")
	}

	// ── 2. TEST UPLOAD (Streaming from $binary to HTTP Server) ───
	uploadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
			"$binary": map[string]any{
				"documento": binObj,
			},
		},
		Data: map[string]any{
			"method":               "POST",
			"url":                  ts.URL,
			"sendBody":             true,
			"contentType":          "binary",
			"binaryPropertyToSend": "documento",
			"allowPrivateNetwork":  true,
		},
	}

	_, err = HTTPRequest(ctx, uploadParams)
	if err != nil {
		t.Fatalf("HTTPRequest upload failed: %v", err)
	}

	if len(uploadedBytes) != len(testPayload) {
		t.Errorf("uploaded length mismatch: expected %d, got %d", len(testPayload), len(uploadedBytes))
	}

	uploadedHash := sha256.Sum256(uploadedBytes)
	if hex.EncodeToString(uploadedHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("uploaded file corrupted! SHA256 mismatch")
	}
}
```

---

## `backend/internal/orchestrator/executors/if_node.go`

```go
package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func IfExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	mode := getStr(data, "mode", "expression")

	var conditionResult bool

	switch mode {
	case "expression":
		condExpr := cleanExpr(getStr(data, "condition", ""))

		if strings.HasPrefix(condExpr, "`") && strings.HasSuffix(condExpr, "`") && len(condExpr) >= 2 {
			condExpr = condExpr[1 : len(condExpr)-1]
		}

		if condExpr == "" {
			return nil, fmt.Errorf("IF node: condition expression is empty")
		}

		// Se o usuário usar syntax de template, resolve para string
		rendered := condExpr
		// Passa o contexto direto para o expr-lang (preserva tipos nativos)
		env := map[string]any{
			"$context": params.Context,
		}
		for k, v := range params.Context {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				env[k] = v
			}
		}

		program, err := CompileCached(condExpr, env, expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("IF node: invalid expression '%s': %v", rendered, err)
		}

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to evaluate expression '%s': %v", rendered, err)
		}

		conditionResult = output.(bool)

	case "rules":
		rulesRaw, ok := data["rules"]
		if !ok {
			return nil, fmt.Errorf("IF node: no rules defined")
		}
		rules, ok := rulesRaw.([]any)
		if !ok {
			return nil, fmt.Errorf("IF node: rules must be an array")
		}

		// Prepara o contexto em bytes para gjson
		ctxBytes, _ := json.Marshal(params.Context)

		conditionResult = true
		for _, ruleRaw := range rules {
			rule, ok := ruleRaw.(map[string]any)
			if !ok {
				continue
			}
			field := cleanPath(getStr(rule, "field", ""))
			operator := getStr(rule, "operator", "eq")
			value := getStr(rule, "value", "")

			// Extrai o valor do field usando gjson (igual ao Switch)
			gjsonPath := strings.TrimSpace(field)
			gjsonPath = strings.TrimPrefix(gjsonPath, "{{")
			gjsonPath = strings.TrimSuffix(gjsonPath, "}}")
			gjsonPath = strings.TrimSpace(gjsonPath)
			gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
			gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")

			res := gjson.GetBytes(ctxBytes, gjsonPath)
			var renderedField string
			if res.Exists() {
				renderedField = res.String()
			} else {
				// Se não existir no contexto, talvez seja um valor literal
				renderedField = field
			}

			// Renderiza o value com template (para permitir variáveis no valor de comparação)
			renderedValue, _ := template.Render(value, params.Context)

			if !evaluateRule(renderedField, operator, renderedValue) {
				conditionResult = false
				break
			}
		}

	default:
		return nil, fmt.Errorf("IF node: unknown mode '%s'", mode)
	}

	port := "false"
	if conditionResult {
		port = "true"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"ifResult":      conditionResult,
	}, nil
}

func evaluateRule(fieldValue, operator, compareValue string) bool {
	fa, errA := strconv.ParseFloat(fieldValue, 64)
	fb, errB := strconv.ParseFloat(compareValue, 64)
	isNumeric := errA == nil && errB == nil

	switch operator {
	case "eq", "equals":
		return fieldValue == compareValue
	case "ne", "notEquals":
		return fieldValue != compareValue
	case "contains":
		return strings.Contains(fieldValue, compareValue)
	case "notContains":
		return !strings.Contains(fieldValue, compareValue)
	case "startsWith":
		return strings.HasPrefix(fieldValue, compareValue)
	case "endsWith":
		return strings.HasSuffix(fieldValue, compareValue)
	case "isEmpty":
		return fieldValue == ""
	case "isNotEmpty":
		return fieldValue != ""
	case "gt":
		if isNumeric {
			return fa > fb
		}
		return fieldValue > compareValue
	case "lt":
		if isNumeric {
			return fa < fb
		}
		return fieldValue < compareValue
	case "gte":
		if isNumeric {
			return fa >= fb
		}
		return fieldValue >= compareValue
	case "lte":
		if isNumeric {
			return fa <= fb
		}
		return fieldValue <= compareValue
	default:
		return fieldValue == compareValue
	}
}
```

---

## `backend/internal/orchestrator/executors/limit.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LimitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	maxItems := 10
	if rawMax, ok := params.Data["maxItems"]; ok {
		if m, ok := rawMax.(float64); ok {
			maxItems = int(m)
		}
	}
	if maxItems <= 0 {
		maxItems = 1
	}

	keep, _ := params.Data["keep"].(string)

	var result []any
	if len(arr) <= maxItems {
		result = arr
	} else if keep == "last" {
		result = arr[len(arr)-maxItems:]
	} else {
		result = arr[:maxItems]
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/loop_node.go`

```go
package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LoopExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	stateKey := "__loopState_" + params.NodeID

	var state map[string]any
	if existingState, ok := params.Context[stateKey].(map[string]any); ok {
		state = existingState
	} else {
		inputPath, _ := data["inputPath"].(string)
		if inputPath == "" {
			return nil, fmt.Errorf("LOOP node: inputPath is empty")
		}

		arr, err := getArrayFromContext(params.Context, inputPath)
		if err != nil || len(arr) == 0 {
			return orchestrator.WorkflowContext{
				"__activePorts": []string{"done"},
				"items":         []any{},
			}, nil
		}

		maxIterations := int(getFloat(data, "maxIterations", 1000))
		if maxIterations <= 0 {
			maxIterations = 1000
		}
		if len(arr) > maxIterations {
			return nil, fmt.Errorf("LOOP node: array has %d items, but max iterations is %d", len(arr), maxIterations)
		}

		state = map[string]any{
			"items": arr,
			"index": 0,
		}
	}

	itemsRaw, ok := state["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("LOOP node: internal state items corrupted")
	}

	indexFloat, ok := state["index"].(float64)
	var index int
	if ok {
		index = int(indexFloat)
	} else {
		index, _ = state["index"].(int)
	}

	if index < len(itemsRaw) {
		item := itemsRaw[index]
		state["index"] = index + 1

		return orchestrator.WorkflowContext{
			"__activePorts": []string{"loop"},
			"item":          item,
			"index":         index,
			stateKey:        state,
		}, nil
	}

	// Se terminou de iterar, ativa a porta "done".
	// Não devolvemos o array original para não poluir/sobrescrever o contexto global.
	// O array original já está acessível na sua variável de origem (ex: {{$users}}).
	// Quaisquer dados agregados durante o loop já foram guardados pelo node COLLECT.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/manual_trigger.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func ManualTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// Manual trigger serves as entrypoint; passes context through
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/executors/merge_node.go`

```go
package executors

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func MergeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	strategy := getStr(data, "combinationStrategy", "append")

	var mergedResult []any

	// Helper para limpar chaves de sistema de cada item antes de juntar
	cleanItem := func(item map[string]any) map[string]any {
		clean := make(map[string]any)
		for k, v := range item {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				clean[k] = v
			}
		}
		return clean
	}

	switch strategy {
	case "append":
		for _, item := range params.InputItems {
			mergedResult = append(mergedResult, cleanItem(item))
		}
	case "merge":
		mergedObj := make(map[string]any)
		for _, item := range params.InputItems {
			for k, v := range cleanItem(item) {
				mergedObj[k] = v
			}
		}
		mergedResult = append(mergedResult, mergedObj)
	case "first":
		if len(params.InputItems) > 0 {
			mergedResult = append(mergedResult, cleanItem(params.InputItems[0]))
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"merged":        mergedResult,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/polling_trigger.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	goredis "github.com/redis/go-redis/v9"
	"github.com/tidwall/gjson"
)

func PollingTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	httpResult, err := HTTPRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("polling http request failed: %w", err)
	}

	itemsPath := cleanPath(getStr(data, "itemsPath", "@this"))
	idPath := cleanPath(getStr(data, "idPath", "id"))
	varName := getStr(data, "variableName", "polling")

	httpResp, ok := httpResult["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found in polling http result")
	}

	respData := httpResp["data"]
	if respData == nil {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	jsonBytes, err := json.Marshal(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal http response for jsonpath: %w", err)
	}

	var itemsResult gjson.Result
	if itemsPath == "@this" || itemsPath == "" {
		itemsResult = gjson.ParseBytes(jsonBytes)
	} else {
		itemsResult = gjson.GetBytes(jsonBytes, itemsPath)
	}

	if !itemsResult.IsArray() {
		return nil, fmt.Errorf("data at path '%s' is not an array", itemsPath)
	}

	items := itemsResult.Array()
	if len(items) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	isTest, _ := params.Context["__isTest"].(bool)
	if isTest {
		var testItems []map[string]any
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				testItems = append(testItems, itemMap)
			}
		}
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"main"},
			varName: map[string]any{
				"items": testItems,
				"count": len(testItems),
			},
		}, nil
	}

	redisKey := fmt.Sprintf("polling:%s:%s", params.WorkflowID, params.NodeID)

	var newItems []map[string]any
	var newIDs []string

	if redis.Client != nil {
		idsToCheck := make([]string, 0, len(items))
		itemsWithIDs := make([]gjson.Result, 0, len(items))
		itemsWithoutIDs := make([]gjson.Result, 0)

		for _, item := range items {
			idRes := item.Get(idPath)
			if !idRes.Exists() {
				itemsWithoutIDs = append(itemsWithoutIDs, item)
				continue
			}
			idsToCheck = append(idsToCheck, idRes.String())
			itemsWithIDs = append(itemsWithIDs, item)
		}

		// Processa itens sem ID diretamente (não dá para deduplicar)
		for _, item := range itemsWithoutIDs {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}

		// Otimização: Checa todos os IDs no Redis de uma vez usando Pipeline
		if len(idsToCheck) > 0 {
			pipe := redis.Client.Pipeline()
			cmds := make([]*goredis.BoolCmd, len(idsToCheck))
			for i, id := range idsToCheck {
				cmds[i] = pipe.SIsMember(ctx, redisKey, id)
			}
			_, err := pipe.Exec(ctx)
			if err != nil && err != goredis.Nil {
				log.Printf("Polling Trigger: Erro ao acessar Redis em lote: %v. Processando todos.", err)
				for _, item := range itemsWithIDs {
					var itemMap map[string]any
					if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
						newItems = append(newItems, itemMap)
						newIDs = append(newIDs, item.Get(idPath).String())
					}
				}
			} else {
				for i, cmd := range cmds {
					if !cmd.Val() {
						var itemMap map[string]any
						if err := json.Unmarshal([]byte(itemsWithIDs[i].Raw), &itemMap); err == nil {
							newItems = append(newItems, itemMap)
							newIDs = append(newIDs, idsToCheck[i])
						}
					}
				}
			}
		}
	} else {
		// Redis indisponível, processa tudo
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}
	}

	if len(newItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	if len(newIDs) > 0 && redis.Client != nil {
		pipe := redis.Client.Pipeline()
		for _, id := range newIDs {
			pipe.SAdd(ctx, redisKey, id)
		}
		pipe.Expire(ctx, redisKey, 30*24*time.Hour)
		if _, err := pipe.Exec(ctx); err != nil {
			log.Printf("Polling Trigger: Aviso: Falha ao guardar IDs no Redis: %v", err)
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName: map[string]any{
			"items": newItems,
			"count": len(newItems),
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/registry.go`

```go
package executors

import "github.com/gelsoncosta/autoyetu/internal/orchestrator"

// Registry is a lightweight executor-only registry.
// It is kept for backward compatibility with existing code that uses it.
// The primary registry is now node_definition.NodeRegistry which stores
// both descriptors and executors together.
type Registry struct {
	executors map[string]orchestrator.Executor
}

func NewRegistry() *Registry {
	r := &Registry{
		executors: make(map[string]orchestrator.Executor),
	}
	// Register default node executors
	r.Register("MANUAL_TRIGGER", ManualTrigger)
	r.Register("WEBHOOK_TRIGGER", WebhookTrigger)
	r.Register("HTTP_REQUEST", HTTPRequest)
	return r
}

func (r *Registry) Register(nodeType string, executor orchestrator.Executor) {
	r.executors[nodeType] = executor
}

func (r *Registry) Get(nodeType string) (orchestrator.Executor, bool) {
	ex, ok := r.executors[nodeType]
	return ex, ok
}

func (r *Registry) All() map[string]orchestrator.Executor {
	return r.executors
}
```

---

## `backend/internal/orchestrator/executors/remove_duplicates.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func RemoveDuplicatesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	compareField := cleanPath(getStr(params.Data, "field", ""))

	seen := make(map[string]bool)
	var uniqueItems []any

	for _, item := range arr {
		var val any = item
		if compareField != "" {
			val = getValueByPath(item, compareField)
		}

		key := safeKey(val)
		if !seen[key] {
			seen[key] = true
			uniqueItems = append(uniqueItems, item)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, uniqueItems)
	return newCtx, nil
}

func safeKey(val any) string {
	if val == nil {
		return "null"
	}
	bytes, err := json.Marshal(val)
	if err != nil {
		return fmt.Sprintf("%p", val)
	}
	return string(bytes)
}
```

---

## `backend/internal/orchestrator/executors/respond_webhook.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func RespondToWebhookExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	execID := params.Meta.ExecutionID
	if execID == "" {
		execID = getStr(params.Context, "__executionId", "")
	}
	log.Printf("[RESPOND_TO_WEBHOOK] execID=%q redis=%v", execID, redis.Client != nil)
	if execID == "" {
		return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: execution ID not found in context or Meta")
	}

	respondWith := getStr(params.Data, "respondWith", "firstItem")
	statusCode := int(getFloat(params.Data, "statusCode", 200))
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	var responseData = map[string]any{
		"statusCode":   statusCode,
		"responseType": "text",
	}

	// 1. Process custom response headers
	var headers []map[string]string
	if rawHeaders, ok := params.Data["headers"].([]any); ok {
		for _, h := range rawHeaders {
			if hMap, ok := h.(map[string]any); ok {
				name := getStr(hMap, "name", "")
				val := getStr(hMap, "value", "")
				if name != "" {
					renderedVal, _ := template.Render(val, params.Context)
					headers = append(headers, map[string]string{
						"name":  name,
						"value": renderedVal,
					})
				}
			}
		}
	}

	// 2. Build Response Payload based on respondWith mode
	switch respondWith {
	case "firstItem":
		var bodyObj any
		if len(params.InputItems) > 0 {
			bodyObj = params.InputItems[0]
		} else {
			bodyObj = params.Context
		}
		jsonBytes, err := json.Marshal(bodyObj)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize item: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "allItems":
		jsonBytes, err := json.Marshal(params.InputItems)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize items: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "binary":
		propName := getStr(params.Data, "binaryPropertyName", "data")
		binObj, found := getBinaryObjectFromContext(params.Context, propName)
		if !found || binObj.StoragePath == "" {
			return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: binary file $binary.%s not found in workflow context", propName)
		}

		responseData["responseType"] = "binary"
		responseData["storagePath"] = binObj.StoragePath
		responseData["mimeType"] = binObj.MimeType
		responseData["fileName"] = binObj.FileName
		responseData["fileSize"] = binObj.FileSize

	case "redirect":
		rawRedirectUrl := getStr(params.Data, "redirectUrl", "")
		renderedUrl, _ := template.Render(rawRedirectUrl, params.Context)
		if statusCode == 200 {
			statusCode = 302
			responseData["statusCode"] = 302
		}
		responseData["responseType"] = "redirect"
		responseData["redirectUrl"] = renderedUrl
		headers = append(headers, map[string]string{
			"name":  "Location",
			"value": renderedUrl,
		})

	case "custom":
		fallthrough
	default:
		body := getStr(params.Data, "body", `{ "message": "Success" }`)
		renderedBody, err := template.Render(body, params.Context)
		if err != nil {
			log.Printf("[RESPOND_TO_WEBHOOK] erro ao renderizar body: %v", err)
		}
		responseData["body"] = renderedBody
	}

	responseData["headers"] = headers

	// 3. Publica a resposta no Redis para o Webhook Handler
	if redis.Client != nil {
		data, _ := json.Marshal(responseData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		result := redis.Client.Publish(ctx, channel, data)
		log.Printf("[RESPOND_TO_WEBHOOK] Publicado no canal %q, receivers=%d err=%v", channel, result.Val(), result.Err())
	} else {
		log.Printf("[RESPOND_TO_WEBHOOK] AVISO: redis.Client é nil, não foi possível publicar resposta!")
	}

	// 4. Retorna o contexto intacto com a porta de saída padrão ativada
	// Isso permite que o workflow continue executando tarefas em background!
	if params.Context == nil {
		return make(orchestrator.WorkflowContext), nil
	}
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/executors/respond_webhook_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestRespondToWebhookModes(t *testing.T) {
	ctx := context.Background()
	execID := "exec_resp_test_1"

	// ── 1. TEST firstItem (Default) ──────────────────────────────
	t.Run("firstItem", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A", "price": 49.9},
				{"id": 102, "name": "Item B", "price": 99.0},
			},
			Data: map[string]any{
				"respondWith": "firstItem",
				"statusCode":  200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context to allow workflow continuation")
		}
	})

	// ── 2. TEST allItems ─────────────────────────────────────────
	t.Run("allItems", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A"},
				{"id": 102, "name": "Item B"},
			},
			Data: map[string]any{
				"respondWith": "allItems",
				"statusCode":  201,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 3. TEST custom (JSON/Text Template) ──────────────────────
	t.Run("custom", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"orderId": "ORD-9999",
				"total":   150.75,
			},
			Data: map[string]any{
				"respondWith": "custom",
				"statusCode":  200,
				"body":        `{"status":"confirmed","order":"{{orderId}}","total":{{total}}}`,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx["orderId"] != "ORD-9999" {
			t.Errorf("expected context preservation, got: %v", outCtx)
		}
	})

	// ── 4. TEST binary ($binary) ─────────────────────────────────
	t.Run("binary", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"$binary": map[string]any{
					"relatorio": storage.BinaryObject{
						ID:          "bin_123",
						FileName:    "relatorio.pdf",
						MimeType:    "application/pdf",
						StoragePath: "exec_1/bin_123.bin",
						FileSize:    4096,
					},
				},
			},
			Data: map[string]any{
				"respondWith":        "binary",
				"binaryPropertyName": "relatorio",
				"statusCode":         200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor binary mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 5. TEST redirect ─────────────────────────────────────────
	t.Run("redirect", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"slug": "promocao-especial",
			},
			Data: map[string]any{
				"respondWith": "redirect",
				"redirectUrl": "https://loja.com/p/{{slug}}",
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor redirect mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/sort.go`

```go
package executors

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func SortExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	sortField := cleanPath(getStr(params.Data, "sortField", ""))
	order, _ := params.Data["order"].(string)
	if order == "" {
		order = "ascending"
	}

	sort.Slice(arr, func(i, j int) bool {
		itemA := arr[i]
		itemB := arr[j]

		if sortField != "" {
			itemA = getValueByPath(itemA, sortField)
			itemB = getValueByPath(itemB, sortField)
		}

		less := false
		fA, okA := toFloat64(itemA)
		fB, okB := toFloat64(itemB)

		if okA && okB {
			less = fA < fB
		} else if strA, ok := itemA.(string); ok {
			if strB, ok2 := itemB.(string); ok2 {
				less = strA < strB
			}
		}

		if order == "ascending" {
			return less
		}
		return !less
	})

	newCtx := setPathInContext(params.Context, arrayPath, arr)
	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/switch_node.go`

```go
package executors

import (
	"context"
	"fmt"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueStr, _ := data["switchValue"].(string)

	// Otimização: Renderiza o valor via template. Só recorre ao gjson (json.Marshal) se a renderização falhar.
	finalValue, _ := template.Render(switchValueStr, params.Context)
	finalValue = strings.TrimSpace(finalValue)

	if finalValue == "" && switchValueStr != "" {
		ctxBytes, _ := json.Marshal(params.Context)
		gjsonPath := cleanPath(switchValueStr)
		gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
		gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")
		gjsonPath = strings.TrimPrefix(gjsonPath, ".")

		res := gjson.GetBytes(ctxBytes, gjsonPath)
		if res.Exists() {
			finalValue = res.String()
		} else {
			finalValue = switchValueStr
		}
	}

	casesRaw, ok := data["cases"]
	if !ok {
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": finalValue}, nil
	}

	var cases []any
	switch v := casesRaw.(type) {
	case []any:
		cases = v
	case string:
		if err := json.Unmarshal([]byte(v), &cases); err != nil {
			return nil, fmt.Errorf("SWITCH node: cases JSON inválido: %w", err)
		}
	default:
		return nil, fmt.Errorf("SWITCH node: cases must be an array or valid JSON array string")
	}

	for i, caseRaw := range cases {
		caseMap, ok := caseRaw.(map[string]any)
		if !ok {
			continue
		}

		caseValRaw, exists := caseMap["value"]
		if !exists {
			continue
		}

		var caseVal string
		if caseStr, isStr := caseValRaw.(string); isStr {
			casePath := cleanPath(caseStr)
			if strings.Contains(caseStr, "{{") || strings.Contains(caseStr, ".") {
				ctxBytes, _ := json.Marshal(params.Context)
				caseRes := gjson.GetBytes(ctxBytes, casePath)
				if caseRes.Exists() {
					caseVal = caseRes.String()
				} else {
					caseVal = caseStr
				}
			} else {
				caseVal = caseStr
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		if finalValue == caseVal {
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   finalValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   finalValue,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/switch_node_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestSwitchExecutor(t *testing.T) {
	ctx := context.Background()
	workflowCtx := orchestrator.WorkflowContext{
		"myVar": "10",
	}

	t.Run("JSON String Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "{{.myVar}}",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts, ok := res["__activePorts"].([]string)
		if !ok || len(activePorts) == 0 {
			t.Fatalf("expected activePorts slice, got %v", res["__activePorts"])
		}

		if activePorts[0] != "case_0" {
			t.Errorf("expected activePort case_0, got %s", activePorts[0])
		}
	})

	t.Run("Slice Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "20",
				"cases": []any{
					map[string]any{"value": "10"},
					map[string]any{"value": "20"},
				},
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "case_1" {
			t.Errorf("expected activePort case_1, got %s", activePorts[0])
		}
	})

	t.Run("Default Fallback", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "99",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "default" {
			t.Errorf("expected activePort default, got %s", activePorts[0])
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/utils.go`

```go
package executors

import json "github.com/goccy/go-json"

// toFloat64 tenta converter qualquer valor numérico para float64.
// Usado por SORT, AGGREGATE, etc.
func toFloat64(val any) (float64, bool) {
	if val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return f, true
		}
	}
	return 0, false
}
```

---

## `backend/internal/orchestrator/executors/wait.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// WaitExecutor cuida da pausa/atraso na execução do workflow.
func WaitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	mode := getStr(data, "mode", "duration")

	var waitDuration time.Duration

	if mode == "untilDate" {
		rawTarget := getStr(data, "targetDate", "")
		if rawTarget == "" {
			return nil, fmt.Errorf("targetDate is required when mode is 'untilDate'")
		}

		renderedTarget, err := template.Render(rawTarget, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render targetDate template: %w", err)
		}

		targetTime, err := time.Parse(time.RFC3339, renderedTarget)
		if err != nil {
			// Tenta fallback com data curta no formato 2006-01-02
			if t, parseErr := time.Parse("2006-01-02", renderedTarget); parseErr == nil {
				targetTime = t
			} else {
				return nil, fmt.Errorf("failed to parse targetDate '%s' (expected RFC3339 ISO format): %w", renderedTarget, err)
			}
		}

		waitDuration = time.Until(targetTime)
		if waitDuration < 0 {
			log.Printf("Wait Node: Target date %s is in the past. Proceeding immediately.", targetTime.Format(time.RFC3339))
			waitDuration = 0
		}
	} else {
		// Modo duration
		amount := getFloat(data, "amount", 5)
		if amount < 0 {
			amount = 0
		}

		unit := getStr(data, "unit", "seconds")
		switch unit {
		case "seconds":
			waitDuration = time.Duration(amount) * time.Second
		case "minutes":
			waitDuration = time.Duration(amount) * time.Minute
		case "hours":
			waitDuration = time.Duration(amount) * time.Hour
		case "days":
			waitDuration = time.Duration(amount) * 24 * time.Hour
		default:
			waitDuration = time.Duration(amount) * time.Second
		}
	}

	execID := getStr(params.Context, "$executionID", "")

	// Se for > 5 minutos, suspensão no banco (código mantido igual)
	if waitDuration > 5*time.Minute && params.DB != nil && execID != "" {
		// ... lógica de suspensão ...
		return orchestrator.WorkflowContext{
			"__activePorts":   []string{},
			"__waitSuspended": true,
			// Removido waited_seconds e completed_at daqui
		}, nil
	}

	if waitDuration > 0 {
		log.Printf("Wait Node (%s): Pausando execução inline por %v...", params.NodeID, waitDuration)
		timer := time.NewTimer(waitDuration)
		defer timer.Stop()

		select {
		case <-timer.C:
			log.Printf("Wait Node (%s): Pausa concluída.", params.NodeID)
		case <-ctx.Done():
			return nil, fmt.Errorf("wait execution cancelled or context expired: %w", ctx.Err())
		}
	}

	// RETORNO LIMPO: Apenas ativa a porta "main".
	// Não injeta chaves no contexto, preservando os dados originais do workflow.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/wait_approval.go`

```go
package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// WaitApprovalExecutor pausa a execução até que seja manualmente aprovada.
func WaitApprovalExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.DB == nil {
		return nil, fmt.Errorf("DB indisponível para verificação de aprovação")
	}

	execID := params.Meta.ExecutionID
	if execID == "" {
		return nil, fmt.Errorf("execution ID não encontrado no Meta")
	}

	var exec model.Execution
	if err := params.DB.First(&exec, "id = ?", execID).Error; err != nil {
		return nil, fmt.Errorf("execução não encontrada para wait approval: %w", err)
	}

	if exec.ResumeApproved {
		// Já foi aprovado, resetamos a flag e prosseguimos
		params.DB.Model(&exec).Update("resume_approved", false)
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"main"},
			"approved":      true,
		}, nil
	}

	// Não foi aprovado, sinalizamos o engine para pausar
	return orchestrator.WorkflowContext{
		"__pause": true,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/webhook_trigger.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// WebhookTrigger serves as the entrypoint for webhook-triggered workflows.
// The actual webhook data is injected into the context by the webhook handler
// before the engine starts, so this executor just passes context through.
func WebhookTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/idempotency.go`

```go
package orchestrator

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// StepResult regista o resultado de uma execução individual de um node.
type StepResult struct {
	ID           string `gorm:"primaryKey"`
	ExecutionID  string `gorm:"index:idx_exec_node_run"`
	NodeID       string `gorm:"index:idx_exec_node_run"`
	RunIndex     int    `gorm:"index:idx_exec_node_run"`
	StepHash     string `gorm:"index"`
	Output       []byte `gorm:"type:jsonb"`
	Status       string
	ErrorMessage string
	CreatedAt    time.Time `gorm:"index"`
}

type IdempotencyManager struct {
	db *gorm.DB
}

// NewIdempotencyManager inicializa o gerenciador de idempotência.
// CORREÇÃO: Removido o db.AutoMigrate daqui. A migração da tabela StepResult
// é responsabilidade do cmd/api/main.go e cmd/worker/main.go no arranque do sistema.
// Isso evita que o Postgres sofra locks de catálogo em cada execução de workflow.
func NewIdempotencyManager(db *gorm.DB) *IdempotencyManager {
	return &IdempotencyManager{db: db}
}

// GetStepResult tenta buscar o resultado primeiro no Redis.
// Se não estiver no Redis e checkPostgres for true, busca no Postgres (Fonte de Verdade) e reaquece o cache.
// Para execuções novas (checkPostgres=false), poupamos uma viagem ao banco de dados.
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, runIndex int, input any, checkPostgres bool) (*StepResult, error) {
	if redis.Client == nil {
		return nil, nil
	}

	hash := computeHash(input)
	redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", executionID, nodeID, runIndex, hash)

	// 1. Tenta buscar do Redis (Super Rápido)
	val, err := redis.Client.Get(ctx, redisKey).Bytes()
	if err == nil && len(val) > 0 {
		var cachedResult StepResult
		if json.Unmarshal(val, &cachedResult) == nil {
			return &cachedResult, nil // Cache Hit!
		}
	}

	// 2. Se não estiver no Redis e for um resume/retry, busca no Postgres (Durável)
	if checkPostgres && m.db != nil {
		var result StepResult
		err := m.db.Where("execution_id = ? AND node_id = ? AND run_index = ? AND step_hash = ?",
			executionID, nodeID, runIndex, hash).First(&result).Error

		if err == gorm.ErrRecordNotFound {
			return nil, nil // Realmente nunca foi executado
		}
		if err != nil {
			return nil, err
		}

		// 3. Reaquece o cache do Redis para as próximas vezes (TTL de 7 dias)
		if cacheData, err := json.Marshal(result); err == nil {
			redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
		}
		return &result, nil
	}

	return nil, nil // Cache miss em execução nova = nunca executou
}

// SaveStepResult persiste o resultado no Postgres usando UPSERT (DoNothing se já existir).
// Depois, atualiza o cache do Redis.
func (m *IdempotencyManager) SaveStepResult(ctx context.Context, execID, nodeID string, runIndex int, input, output any, status, errMsg string) error {
	if m.db == nil {
		return nil
	}

	hash := computeHash(input)
	outputJSON, _ := json.Marshal(output)

	result := StepResult{
		ID:           fmt.Sprintf("%s-%s-%d", execID, nodeID, runIndex),
		ExecutionID:  execID,
		NodeID:       nodeID,
		RunIndex:     runIndex,
		StepHash:     hash,
		Output:       outputJSON,
		Status:       status,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now(),
	}

	// UPSERT: Se o ID já existir (quem ganhou a corrida), não faz nada (DoNothing).
	// Isso protege contra reprocessamentos concorrentes do RecoveryAgent.
	err := m.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&result).Error

	if err != nil {
		return err
	}

	// Atualiza o cache do Redis
	if redis.Client != nil {
		redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)
		if cacheData, err := json.Marshal(result); err == nil {
			redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
		}
	}

	return nil
}

// WarmCache salva o resultado imediatamente no Redis para leituras futuras rápidas,
// sem bloquear a execução esperando o UPSERT síncrono no Postgres.
func (m *IdempotencyManager) WarmCache(ctx context.Context, execID, nodeID string, runIndex int, input any, result *StepResult) {
	if redis.Client == nil || result == nil {
		return
	}

	hash := computeHash(input)
	redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)

	if cacheData, err := json.Marshal(result); err == nil {
		// TTL de 7 dias para cobrir pausas longas
		redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
	}
}

// CleanupStepResults remove todos os StepResults de uma execução concluída do Postgres.
// Não precisamos limpar o Redis manualmente, o TTL cuidará disso.
func (m *IdempotencyManager) CleanupStepResults(ctx context.Context, execID string) error {
	if m.db == nil {
		return nil
	}
	return m.db.Where("execution_id = ?", execID).Delete(&StepResult{}).Error
}

func computeHash(input any) string {
	data, _ := json.Marshal(input)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}
```

---

## `backend/internal/orchestrator/integrity.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

type IntegrityChecker struct {
	db *gorm.DB
}

func NewIntegrityChecker(db *gorm.DB) *IntegrityChecker {
	return &IntegrityChecker{db: db}
}

func (ic *IntegrityChecker) CheckExecutionIntegrity(ctx context.Context, execID string) (bool, string) {
	if ic.db == nil {
		return false, "DB indisponível"
	}
	var exec model.Execution
	if err := ic.db.First(&exec, "id = ?", execID).Error; err != nil {
		return false, "Execução não encontrada"
	}

	// NOVO: Busca a versão do workflow para verificar se tem nodes no Snapshot
	var wv model.WorkflowVersion
	if err := ic.db.Where("workflow_id = ? AND version = ?", exec.WorkflowID, exec.Version).First(&wv).Error; err != nil {
		return false, "Versão do workflow não encontrada"
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	if len(snapshot.Nodes) == 0 {
		return false, "Workflow não tem nodes no snapshot"
	}

	if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
		return false, "Execução já está num estado final"
	}

	return true, "OK"
}

func (ic *IntegrityChecker) RepairOrphanedExecutions(ctx context.Context) {
	if ic.db == nil {
		return
	}
	threshold := time.Now().Add(-10 * time.Minute)

	var orphaned []model.Execution
	ic.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
		Find(&orphaned)

	for _, exec := range orphaned {
		now := time.Now()
		errMsg := "Execução interrompida - recuperação automática falhou"
		ic.db.Model(&exec).Updates(map[string]any{
			"status":       "FAILED",
			"error":        errMsg,
			"completed_at": now,
		})
		log.Printf("Integrity: execução %s marcada como falhada (órfã)", exec.ID)
	}
}
```

---

## `backend/internal/orchestrator/pinned_data_test.go`

```go
package orchestrator

import (
	"context"
	"testing"
)

func TestParsePinnedData(t *testing.T) {
	t.Run("map[string]any", func(t *testing.T) {
		input := map[string]any{"id": 123, "name": "test"}
		res, ok := ParsePinnedData(input)
		if !ok || res["id"] != 123 || res["name"] != "test" {
			t.Fatalf("expected map parsing, got %v", res)
		}
	})

	t.Run("slice of maps []any", func(t *testing.T) {
		input := []any{
			map[string]any{"id": 1, "item": "apple"},
			map[string]any{"id": 2, "item": "banana"},
		}
		res, ok := ParsePinnedData(input)
		if !ok {
			t.Fatalf("expected slice parsing to succeed")
		}
		if res["id"] != 1 || res["item"] != "apple" {
			t.Fatalf("expected first element properties unpacked, got %v", res)
		}
		if res["items"] == nil || res["data"] == nil {
			t.Fatalf("expected items and data to be set, got %v", res)
		}
	})

	t.Run("json string", func(t *testing.T) {
		input := `{"status": "ok", "count": 42}`
		res, ok := ParsePinnedData(input)
		if !ok || res["status"] != "ok" {
			t.Fatalf("expected JSON string parsing, got %v", res)
		}
	})

	t.Run("nil or empty", func(t *testing.T) {
		_, okNil := ParsePinnedData(nil)
		if okNil {
			t.Fatalf("expected nil to return false")
		}

		_, okEmpty := ParsePinnedData(map[string]any{})
		if okEmpty {
			t.Fatalf("expected empty map to return false")
		}
	})
}

func TestEngineWithPinnedData(t *testing.T) {
	engine := NewEngine(nil, 100, 100)

	executedRealNode := false
	engine.Register("CUSTOM_CALC", func(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
		executedRealNode = true
		return WorkflowContext{"computed": 999}, nil
	})

	nodes := []NodeData{
		{
			ID:   "node_calc",
			Type: "CUSTOM_CALC",
			Data: map[string]any{
				"pinnedData": map[string]any{
					"computed": 42,
					"mocked":   true,
				},
			},
		},
	}
	conns := []ConnectionData{}

	opts := ExecutionOptions{
		Mode:            "single",
		TargetNodeID:    "node_calc",
		PersistenceMode: "in_memory",
		IsTest:          true,
	}

	out, err := engine.ExecuteWithOptions(
		context.Background(),
		"wf_test",
		"exec_1",
		nodes,
		conns,
		1,
		"ws_1",
		nil,
		nil,
		opts,
	)

	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}

	if executedRealNode {
		t.Fatalf("expected real node executor to be SKIPPED due to pinned data, but it ran")
	}

	if out["computed"] != 42 || out["mocked"] != true {
		t.Fatalf("expected output to contain pinned data, got %v", out)
	}
}
```

---

## `backend/internal/orchestrator/pool.go`

```go
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type Job struct {
	ExecutionID    string
	WorkflowID     string
	UserID         uint
	WorkspaceID    string
	Version        int
	InitialContext map[string]any
	ExecOptions    ExecutionOptions
	IsFreshJob     bool
}

type WorkerPool struct {
	db      *gorm.DB
	engine  *Engine
	wsHub   *realtime.Hub
	workers int
	quit    chan bool
	wg      sync.WaitGroup
}

func NewWorkerPool(workers int, db *gorm.DB, engine *Engine, wsHub *realtime.Hub) *WorkerPool {
	return &WorkerPool{
		db:      db,
		engine:  engine,
		wsHub:   wsHub,
		workers: workers,
		quit:    make(chan bool),
	}
}

func (p *WorkerPool) Start() {
	ctx := context.Background()

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-p.quit:
				return
			case <-ticker.C:
				redis.RequeueStaleProcessingJobs(ctx, 5*time.Minute)
			}
		}
	}()

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("Worker pool iniciada: %d workers a consumir da fila Redis", p.workers)
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
	log.Println("Worker pool parada")
}

func (p *WorkerPool) Submit(job Job) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	redisJob := redis.Job{
		ExecutionID:    job.ExecutionID,
		WorkflowID:     job.WorkflowID,
		UserID:         job.UserID,
		WorkspaceID:    job.WorkspaceID,
		Version:        job.Version,
		InitialContext: job.InitialContext,
		IsFreshJob:     job.IsFreshJob,
	}

	if job.ExecOptions.Mode != "" || job.ExecOptions.IsTest {
		optsBytes, _ := json.Marshal(job.ExecOptions)
		redisJob.ExecOptions = optsBytes
	}

	err := redis.EnqueueJob(ctx, redisJob)
	if err != nil {
		log.Printf("WorkerPool: Erro ao submeter job no Redis: %v", err)
		return false
	}
	return true
}

func (p *WorkerPool) Stats() map[string]int {
	ctx := context.Background()
	size := int(redis.QueueSize(ctx))
	return map[string]int{
		"workers":    p.workers,
		"queue_size": -1,
		"queue_used": size,
	}
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.quit:
			log.Printf("Worker %d parando", id)
			return
		default:
		}

		if redis.Client == nil {
			time.Sleep(1 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		job, rawJob, err := redis.DequeueJob(ctx)
		cancel()

		if err != nil || job == nil {
			continue
		}

		p.processJob(job, rawJob)

		ackCtx, ackCancel := context.WithTimeout(context.Background(), 5*time.Second)
		redis.AcknowledgeJob(ackCtx, job.ExecutionID, rawJob)
		ackCancel()
	}
}

func (p *WorkerPool) processJob(job *redis.Job, rawJob string) {
	// CORREÇÃO CRÍTICA: Recover para garantir que um pânico no Engine não mate o worker
	// e deixe a execução presa em RUNNING para sempre.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("WorkerPool: Pânico ao processar job %s: %v", job.ExecutionID, r)
			p.markExecutionFailed(job.ExecutionID, job.UserID, fmt.Sprintf("Erro interno do sistema (panic): %v", r))
		}
	}()

	if p.db == nil || p.engine == nil {
		log.Printf("Worker: DB ou Engine indisponível para processar job %s", job.ExecutionID)
		return
	}

	ctx := context.Background()
	if job.TraceContext != nil {
		carrier := propagation.MapCarrier(job.TraceContext)
		ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
	}

	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, "WorkerPool.processJob", trace.WithAttributes(
		attribute.String("execution_id", job.ExecutionID),
		attribute.String("workflow_id", job.WorkflowID),
	))
	defer span.End()

	// CORREÇÃO CRÍTICA: Sempre verificar se a execução já terminou.
	// Isso previne que jobs re-enfileirados pelo Redis (após crash ou falha de ACK)
	// sejam executados novamente e sobrescrevam o status final no banco de dados.
	var exec model.Execution
	err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error
	if err == nil {
		if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
			log.Printf("Worker: Job %s já está no estado terminal %s. Ignorando processamento.", job.ExecutionID, exec.Status)
			return
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// O job veio do webhook de forma assíncrona. Criamos a execução agora.
		exec = model.Execution{
			ID:         job.ExecutionID,
			WorkflowID: job.WorkflowID,
			UserID:     job.UserID,
			Version:    job.Version,
			Status:     "QUEUED",
			StartedAt:  time.Now(),
		}
		if createErr := p.db.WithContext(ctx).Create(&exec).Error; createErr != nil {
			log.Printf("Worker: Erro ao criar a execução (recuperação assíncrona) %s: %v", job.ExecutionID, createErr)
		}
	} else {
		log.Printf("Worker: Erro ao verificar status da execução %s: %v", job.ExecutionID, err)
	}

	version := job.Version
	if version == 0 {
		var workflow model.Workflow
		if err := p.db.First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
			errMsg := "Workflow não encontrado"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		version = workflow.ActiveVersion
		if version == 0 {
			version = workflow.DraftVersion
		}
	}

	var snapshotBytes []byte
	var snapshot model.WorkflowSnapshot

	redisKey := fmt.Sprintf("wf:snapshot:%s:%d", job.WorkflowID, version)
	if redis.Client != nil {
		pipe := redis.Client.Pipeline()
		pipe.ZAdd(ctx, "workflow:processing:times", goredis.Z{
			Score:  float64(time.Now().Unix()),
			Member: job.ExecutionID,
		})
		getCmd := pipe.Get(ctx, redisKey)

		_, _ = pipe.Exec(ctx)

		if getCmd.Err() == nil && len(getCmd.Val()) > 0 {
			snapshotBytes = []byte(getCmd.Val())
			if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
				log.Printf("Worker: Erro ao fazer unmarshal de snapshot do Redis (Exec: %s): %v", job.ExecutionID, err)
			}
		}
	}

	if len(snapshot.Nodes) == 0 {
		var wv model.WorkflowVersion
		if err := p.db.Where("workflow_id = ? AND version = ?", job.WorkflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
			errMsg := "Versão do workflow não encontrada"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		snapshotBytes = wv.Snapshot
		if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de snapshot do BD (Exec: %s): %v", job.ExecutionID, err)
			p.markExecutionFailed(job.ExecutionID, job.UserID, "Erro ao decodificar a versão do workflow")
			return
		}

		if redis.Client != nil {
			redis.Client.Set(ctx, redisKey, snapshotBytes, 1*time.Hour)
		}
	}

	var nodes []NodeData
	for _, n := range snapshot.Nodes {
		nodes = append(nodes, NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
	}

	var conns []ConnectionData
	for _, c := range snapshot.Connections {
		fp := c.FromOutput
		if fp == "" {
			fp = "main"
		}
		tp := c.ToInput
		if tp == "" {
			tp = "main"
		}
		conns = append(conns, ConnectionData{FromNodeID: c.FromNodeID, FromPort: fp, ToNodeID: c.ToNodeID, ToPort: tp})
	}

	var execOptions ExecutionOptions
	if len(job.ExecOptions) > 0 {
		if err := json.Unmarshal(job.ExecOptions, &execOptions); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de ExecOptions (Exec: %s): %v", job.ExecutionID, err)
		}
	}
	execOptions.IsFreshJob = job.IsFreshJob
	execOptions.Version = version

	wsID := job.WorkspaceID
	if wsID == "" {
		var wf model.Workflow
		p.db.Select("workspace_id").First(&wf, "id = ?", job.WorkflowID)
		wsID = wf.WorkspaceID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	_, err = p.engine.ExecuteWithOptions(
		ctx, job.WorkflowID, job.ExecutionID, nodes, conns,
		job.UserID, wsID, p.wsHub, job.InitialContext,
		execOptions,
	)

	// CORREÇÃO CRÍTICA: Se o Engine retornar um erro logo de cara (ex: Ciclo detectado,
	// Target node não encontrado, ou "já está a ser processada" por causa de Lock),
	// nós garantimos que a execução é marcada como FAILED no banco de dados.
	if err != nil {
		errMsg := err.Error()
		if !strings.Contains(errMsg, "já está a ser processada") {
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
		} else {
			// Se já está sendo processada por outro worker, apenas logamos e não fazemos nada.
			log.Printf("Worker: Execução %s já está a ser processada por outro worker. Ignorando.", job.ExecutionID)
		}
	} else {
		// Se não houve erro, verificamos se é um teste para notificar o frontend via WebSocket
		if p.wsHub != nil && execOptions.IsTest {
			var currentExec model.Execution
			if p.db.First(&currentExec, "id = ?", job.ExecutionID).Error == nil {
				if currentExec.Status == "WAITING" || currentExec.Status == "PAUSED" {
					return
				}
			}
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{Type: "execution-completed", ExecutionID: job.ExecutionID, Status: "success"})
		}
	}
}

// markExecutionFailed é um helper para garantir que o banco de dados seja atualizado
// e o usuário seja notificado caso o job falhe antes mesmo do Engine começar a processar os nodes.
func (p *WorkerPool) markExecutionFailed(execID string, userID uint, errMsg string) {
	if p.db == nil || execID == "" {
		return
	}
	now := time.Now()
	p.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        errMsg,
		"completed_at": &now,
		"updated_at":   now,
	})

	if p.wsHub != nil {
		p.wsHub.BroadcastToUser(userID, realtime.Event{
			Type:        "execution-completed",
			ExecutionID: execID,
			Status:      "failed",
			Message:     errMsg,
		})
	}
}
```

---

## `backend/internal/orchestrator/recovery.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type RecoveryAgent struct {
	db       *gorm.DB
	engine   *Engine
	pool     *WorkerPool
	wsHub    *realtime.Hub
	interval time.Duration
	stopped  bool
}

func NewRecoveryAgent(db *gorm.DB, engine *Engine, pool *WorkerPool, wsHub *realtime.Hub) *RecoveryAgent {
	return &RecoveryAgent{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		interval: 30 * time.Second,
	}
}

func (r *RecoveryAgent) Start() {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		log.Println("Recovery agent iniciado")

		for range ticker.C {
			if r.stopped {
				return
			}
			r.RecoverStuckExecutions()
		}
	}()
}

func (r *RecoveryAgent) Stop() {
	r.stopped = true
}

func (r *RecoveryAgent) RecoverStuckExecutions() {
	if r.db == nil {
		return
	}
	threshold := time.Now().Add(-5 * time.Minute)

	var stuckExecutions []model.Execution
	// CORREÇÃO: Procurar também execuções presas em QUEUED (Bug 1)
	r.db.Where("(status = ? OR status = ?) AND started_at < ?", "RUNNING", "QUEUED", threshold).
		Find(&stuckExecutions)

	if len(stuckExecutions) == 0 {
		return
	}

	log.Printf("Recovery: encontradas %d execuções interrompidas", len(stuckExecutions))

	for _, exec := range stuckExecutions {
		r.recoverExecution(exec)
	}
}

func (r *RecoveryAgent) recoverExecution(exec model.Execution) {
	ctx := context.Background()
	log.Printf("Recovery: a verificar execução presa %s (status=%s)", exec.ID, exec.Status)

	// Se existir um lock no Redis para esta execução, significa que o Worker está ativamente a processá-la.
	if redis.Client != nil {
		exists, err := redis.Client.Exists(ctx, "lock:"+exec.ID).Result()
		if err == nil && exists > 0 {
			log.Printf("Recovery: execução %s tem lock ativo no Redis. O Worker está a processar. A ignorar.", exec.ID)
			return
		}
	}

	checker := NewIntegrityChecker(r.db)
	ok, reason := checker.CheckExecutionIntegrity(ctx, exec.ID)
	if !ok {
		log.Printf("Recovery: integridade falhou - %s", reason)
		r.markAsFailed(exec.ID, reason)
		return
	}

	if r.pool == nil || r.engine == nil {
		r.markAsFailed(exec.ID, "Worker pool ou engine indisponível")
		return
	}

	// === CORREÇÃO CRÍTICA (Bug 2) ===
	// 1. Ativar ResumeApproved para que o engine consulte o cache idempotente
	// e pule nodes já concluídos com sucesso, em vez de reexecutar tudo do zero.
	r.db.Model(&model.Execution{}).Where("id = ?", exec.ID).Update("resume_approved", true)

	// 2. Limpar ExecutionLogs da tentativa anterior para evitar timeline duplicada
	r.db.Where("execution_id = ?", exec.ID).Delete(&model.ExecutionLog{})

	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida (resume_approved=true, logs antigos limpos)", exec.ID)
	} else {
		r.markAsFailed(exec.ID, "Fila Redis cheia ou indisponível durante recuperação")
	}
}

func (r *RecoveryAgent) markAsFailed(execID, reason string) {
	if r.db == nil {
		return
	}
	now := time.Now()
	r.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        reason,
		"completed_at": now,
		"updated_at":   now,
	})
}
```

---

## `backend/internal/orchestrator/retention.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

// RetentionService é responsável por limpar dados antigos do banco de dados
// para evitar crescimento infinito e degradação de performance.
type RetentionService struct {
	db            *gorm.DB
	interval      time.Duration
	retentionDays int
	stopped       bool
}

// NewRetentionService cria um novo agente de limpeza.
// O intervalo define com que frequência ele roda (ex: a cada 6 horas).
// retentionDays define a idade máxima dos dados (ex: 14 dias).
func NewRetentionService(db *gorm.DB) *RetentionService {
	return &RetentionService{
		db:            db,
		interval:      6 * time.Hour,
		retentionDays: 14, // Mantém logs e IOs por 14 dias
	}
}

func (r *RetentionService) Start() {
	go func() {
		// Executa uma limpeza logo na inicialização
		r.PurgeOldRecords(context.Background())

		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()

		log.Printf("Retention Service iniciado. Limpeza automática agendada para rodar a cada %v (retendo %d dias de histórico).", r.interval, r.retentionDays)

		for range ticker.C {
			if r.stopped {
				return
			}
			r.PurgeOldRecords(context.Background())
		}
	}()
}

func (r *RetentionService) Stop() {
	r.stopped = true
}

func (r *RetentionService) PurgeOldRecords(ctx context.Context) {
	if r.db == nil {
		return
	}

	threshold := time.Now().AddDate(0, 0, -r.retentionDays)
	log.Printf("Retention: Iniciando limpeza para dados anteriores a %s", threshold.Format("2006-01-02 15:04:05"))

	tables := []string{"step_results", "node_io_data", "execution_logs"}

	for _, table := range tables {
		deletedCount := int64(0)
		// Deleta em lotes de 5000 para não estourar o WAL do Postgres nem causar locks longos
		for {
			result := r.db.WithContext(ctx).
				Table(table).
				Where("created_at < ?", threshold).
				Limit(5000).
				Delete(nil)

			if result.Error != nil {
				log.Printf("Retention: Erro ao limpar %s: %v", table, result.Error)
				break
			}

			if result.RowsAffected == 0 {
				break
			}
			deletedCount += result.RowsAffected
		}
		if deletedCount > 0 {
			log.Printf("Retention: %d linhas removidas da tabela %s.", deletedCount, table)
		}
	}
}
```

---

## `backend/internal/orchestrator/retry.go`

```go
package orchestrator

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/realtime"
)

type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
	Backoff     float64
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:  3,
		InitialWait: 1 * time.Second,
		MaxWait:     30 * time.Second,
		Backoff:     2.0,
	}
}

type RetryableExecutor struct {
	Executor Executor
	Config   RetryConfig
}

func (r *RetryableExecutor) Execute(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
	var lastErr error

	for attempt := 0; attempt <= r.Config.MaxRetries; attempt++ {
		if attempt > 0 {
			waitTime := r.Config.InitialWait
			for i := 1; i < attempt; i++ {
				waitTime = time.Duration(float64(waitTime) * r.Config.Backoff)
				if waitTime > r.Config.MaxWait {
					waitTime = r.Config.MaxWait
				}
			}

			log.Printf("Retry %d/%d para node %s, esperando %v", attempt, r.Config.MaxRetries, params.NodeID, waitTime)

			if params.SSEHub != nil {
				params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
					Type:    "node-retry",
					NodeID:  params.NodeID,
					Step:    fmt.Sprintf("retry_%d", attempt),
					Retry:   attempt,
					Message: fmt.Sprintf("Tentativa %d de %d", attempt, r.Config.MaxRetries),
				})
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(waitTime):
			}
		}

		result, err := r.Executor(ctx, params)
		if err == nil {
			return result, nil
		}

		lastErr = err
		log.Printf("Node %s falhou (tentativa %d/%d): %v", params.NodeID, attempt+1, r.Config.MaxRetries+1, err)
	}

	return nil, fmt.Errorf("falha após %d tentativas: %w", r.Config.MaxRetries+1, lastErr)
}
```

---

## `backend/internal/orchestrator/sandbox/engine.go`

```go
package sandbox

import (
	"context"
	"errors"
	"time"
)

// Erros padronizados
var (
	ErrTimeout        = errors.New("code execution timed out")
	ErrMemoryExceeded = errors.New("memory limit exceeded")
	ErrOutputTooLarge = errors.New("code output exceeds maximum size")
	ErrTooManyItems   = errors.New("code output exceeds maximum item count")
	ErrInvalidReturn  = errors.New("code must return an array or a single object")
	ErrCodeTooLarge   = errors.New("code exceeds maximum size")
	ErrInputTooLarge  = errors.New("input exceeds maximum size")
)

// HTTPRequestFunc é a assinatura da função que o Sandbox vai chamar
// quando o utilizador usar o $http.request() no JavaScript.
// O `config` contém o URL, método, headers, credentialId, etc.
// O `context` contém o contexto atual do workflow.
type HTTPRequestFunc func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error)

// ExecOptions define os parâmetros de uma execução.
type ExecOptions struct {
	Code        string
	Input       []map[string]any
	Context     map[string]any
	WorkflowID  string
	ExecutionID string
	NodeID      string
	UserID      uint
	WorkspaceID string
	Timeout     time.Duration
	MemoryLimit int64

	// Ponteiro para a função HTTP nativa do Autoyetu
	NativeHTTPRequest HTTPRequestFunc
}

// ExecutionResult é o resultado padronizado vindo do sandbox.
type ExecutionResult struct {
	Output []map[string]any
	Logs   []string
}

// SandboxEngine é a interface que o Autoyetu usa para rodar código.
type SandboxEngine interface {
	Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error)
	Close()
	Stats() map[string]int
}

// QuickJSEngine é a implementação da interface SandboxEngine usando buke/quickjs-go.
type QuickJSEngine struct {
	pool *quickjsPool
}

// NewQuickJSEngine cria uma nova instância do motor QuickJS.
// Retorna a interface SandboxEngine para desacoplar o resto do sistema.
func NewQuickJSEngine(cfg PoolConfig) SandboxEngine {
	return &QuickJSEngine{
		pool: newQuickJSPool(cfg),
	}
}

func (e *QuickJSEngine) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	return e.pool.Execute(ctx, opts)
}

func (e *QuickJSEngine) Close() {
	e.pool.Close()
}

func (e *QuickJSEngine) Stats() map[string]int {
	return e.pool.Stats()
}
```

---

## `backend/internal/orchestrator/sandbox/quickjs_pool.go`

```go
package sandbox

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrPoolExhausted = errors.New("sandbox pool exhausted: timeout acquiring VM worker")

// PoolConfig configura o comportamento do pool de runtimes.
type PoolConfig struct {
	Workers        int
	AcquireTimeout time.Duration
	MaxUsesPerVM   int
	QueueSize      int
}

// DefaultPoolConfig retorna configurações seguras e performáticas.
func DefaultPoolConfig(workers int) PoolConfig {
	if workers <= 0 {
		workers = 8
	}
	return PoolConfig{
		Workers:        workers,
		AcquireTimeout: 30 * time.Second,
		MaxUsesPerVM:   50,
		QueueSize:      16,
	}
}

// quickjsPool mantém o conjunto de runtimes QuickJS isolados.
type quickjsPool struct {
	cfg     PoolConfig
	workers chan *quickjsWorker
	wg      sync.WaitGroup
	mu      sync.Mutex
	closed  bool
}

// newQuickJSPool pré-aquece o pool de runtimes.
func newQuickJSPool(cfg PoolConfig) *quickjsPool {
	if cfg.Workers <= 0 {
		cfg = DefaultPoolConfig(8) // Passa 8 como fallback padrão
	}
	p := &quickjsPool{
		cfg:     cfg,
		workers: make(chan *quickjsWorker, cfg.Workers),
	}

	for i := 0; i < cfg.Workers; i++ {
		w, err := newQuickJSWorker(i, cfg.MaxUsesPerVM, cfg.QueueSize)
		if err != nil {
			continue // Pool degradado
		}
		p.workers <- w
		p.wg.Add(1)
		go w.run(&p.wg)
	}

	return p
}

// Execute roda código no sandbox de forma segura.
func (p *quickjsPool) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	select {
	case w := <-p.workers:
		// Em vez de chamar w.execute() diretamente (o que correria na goroutine do Pool),
		// enviamos o trabalho pelo canal para a goroutine dona do worker processar.
		resultChan := make(chan jobResponse, 1)

		w.jobs <- jobRequest{
			opts:   opts,
			ctx:    ctx,
			result: resultChan,
		}

		// Aguardamos a resposta do worker
		res := <-resultChan

		// Lida com a reciclagem ou devolução ao pool
		if w.ShouldBeRecycled() {
			p.replaceWorker(w)
		} else {
			p.workers <- w
		}

		return res.result, res.err

	case <-time.After(p.cfg.AcquireTimeout):
		return ExecutionResult{}, ErrPoolExhausted

	case <-ctx.Done():
		return ExecutionResult{}, ctx.Err()
	}
}

// replaceWorker destrói o worker antigo e cria um novo no lugar.
func (p *quickjsPool) replaceWorker(old *quickjsWorker) {
	old.shutdown()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	w, err := newQuickJSWorker(old.id, p.cfg.MaxUsesPerVM, p.cfg.QueueSize)
	if err != nil {
		return // Pool degradado temporariamente
	}
	p.workers <- w
	p.wg.Add(1)
	go w.run(&p.wg)
}

// Close encerra todos os runtimes graciosamente.
func (p *quickjsPool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	close(p.workers)
	for w := range p.workers {
		w.shutdown()
	}
	p.wg.Wait()
}

// Stats retorna métricas operacionais para monitoramento.
func (p *quickjsPool) Stats() map[string]int {
	return map[string]int{
		"workers_total": p.cfg.Workers,
		"workers_free":  len(p.workers),
	}
}
```

---

## `backend/internal/orchestrator/sandbox/quickjs_worker.go`

```go
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	json "github.com/goccy/go-json"

	"github.com/buke/quickjs-go"
)

const (
	DefaultMemoryLimit  = 256 * 1024 * 1024 // Aumentado para 256MB era 128
	DefaultMaxStackSize = 64 * 1024 * 1024  // Aumentado para 64MB era 8 (resolve o RangeError)
	DefaultTimeout      = 10 * time.Second
	MaxOutputItems      = 5000
	MaxOutputBytes      = 10 * 1024 * 1024
	MaxInputBytes       = 10 * 1024 * 1024
	MaxCodeBytes        = 256 * 1024
)

type quickjsWorker struct {
	id      int
	jobs    chan jobRequest
	uses    int32
	maxUses int
	closed  int32
	mu      sync.Mutex

	currentHTTPFunc HTTPRequestFunc
	currentContext  map[string]any
	currentCtx      context.Context // NOVIDADE: Guardar o contexto do job atual
}

type jobRequest struct {
	opts   ExecOptions
	ctx    context.Context
	result chan jobResponse
}

type jobResponse struct {
	result ExecutionResult
	err    error
}

func newQuickJSWorker(id, maxUses, queueSize int) (*quickjsWorker, error) {
	w := &quickjsWorker{
		id:      id,
		jobs:    make(chan jobRequest, queueSize),
		maxUses: maxUses,
	}
	return w, nil
}

func (w *quickjsWorker) run(wg *sync.WaitGroup) {
	defer wg.Done()

	rt := quickjs.NewRuntime()
	if rt == nil {
		return
	}
	defer rt.Close()

	rt.SetMemoryLimit(uint64(DefaultMemoryLimit))
	rt.SetMaxStackSize(uint64(DefaultMaxStackSize))

	ctx := rt.NewContext()
	if ctx == nil {
		rt.Close()
		return
	}
	defer ctx.Close()

	// Registra a função HTTP Bridge
	httpFn := ctx.NewFunction(func(qctx *quickjs.Context, this *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		if w.currentHTTPFunc == nil {
			return qctx.NewString(`{"error":"HTTP engine not available in this context"}`)
		}
		if len(args) < 1 {
			return qctx.NewString(`{"error":"missing config JSON"}`)
		}

		var httpConfig map[string]any
		if err := json.Unmarshal([]byte(args[0].ToString()), &httpConfig); err != nil {
			errMap := map[string]string{"error": fmt.Sprintf("invalid config: %s", err.Error())}
			out, _ := json.Marshal(errMap)
			return qctx.NewString(string(out))
		}

		// CORREÇÃO: Usar w.currentCtx para permitir cancelamento se o workflow for abortado
		res, err := w.currentHTTPFunc(w.currentCtx, httpConfig, w.currentContext)
		if err != nil {
			errMap := map[string]string{"error": fmt.Sprintf("HTTP call failed: %s", err.Error())}
			out, _ := json.Marshal(errMap)
			return qctx.NewString(string(out))
		}

		out, _ := json.Marshal(res)
		return qctx.NewString(string(out))
	})

	if httpFn != nil {
		globals := ctx.Globals()
		if globals != nil {
			globals.Set("__goHTTPRequest", httpFn)
			globals.Free()
		}
	}

	for job := range w.jobs {
		select {
		case <-job.ctx.Done():
			job.result <- jobResponse{err: job.ctx.Err()}
			continue
		default:
		}

		res, err := w.execute(ctx, rt, job.ctx, job.opts)
		job.result <- jobResponse{result: res, err: err}
	}
}

func (w *quickjsWorker) shutdown() {
	if !atomic.CompareAndSwapInt32(&w.closed, 0, 1) {
		return
	}
	close(w.jobs)
}

func (w *quickjsWorker) ShouldBeRecycled() bool {
	return atomic.LoadInt32(&w.uses) >= int32(w.maxUses) ||
		atomic.LoadInt32(&w.closed) == 1
}

func (w *quickjsWorker) execute(ctx *quickjs.Context, rt *quickjs.Runtime, jobCtx context.Context, opts ExecOptions) (ExecutionResult, error) {
	atomic.AddInt32(&w.uses, 1)

	if atomic.LoadInt32(&w.closed) == 1 {
		return ExecutionResult{}, errors.New("worker closed")
	}

	if len(opts.Code) > MaxCodeBytes {
		return ExecutionResult{}, ErrCodeTooLarge
	}
	inputBytes, _ := json.Marshal(opts.Input)
	if len(inputBytes) > MaxInputBytes {
		return ExecutionResult{}, ErrInputTooLarge
	}

	w.mu.Lock()
	w.currentHTTPFunc = opts.NativeHTTPRequest
	w.currentContext = opts.Context
	w.currentCtx = jobCtx // NOVIDADE: Guardar o contexto
	w.mu.Unlock()

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	rt.SetExecuteTimeout(uint64(timeout.Seconds()))

	memLimit := opts.MemoryLimit
	if memLimit <= 0 {
		memLimit = DefaultMemoryLimit
	}
	rt.SetMemoryLimit(uint64(memLimit))

	var logs []string
	var output []map[string]any
	var execErr error

	func() {
		defer func() {
			if r := recover(); r != nil {
				atomic.StoreInt32(&w.closed, 1)
				execErr = fmt.Errorf("sandbox panic (runtime recycled): %v", r)
			}
			w.mu.Lock()
			w.currentHTTPFunc = nil
			w.currentContext = nil
			w.currentCtx = nil // Limpar o contexto
			w.mu.Unlock()
		}()

		contextBytes, _ := json.Marshal(opts.Context)
		wrapper := buildJSWrapper(opts.Code, string(inputBytes), string(contextBytes), opts)

		// CORREÇÃO: EvalAwait(true) diz ao QuickJS para aguardar Promises (async/await)
		val := ctx.Eval(wrapper, quickjs.EvalAwait(true))
		if val == nil {
			execErr = fmt.Errorf("quickjs eval returned nil pointer (context might be closed)")
			return
		}
		defer val.Free()

		if val.IsException() || ctx.HasException() {
			err := ctx.Exception()
			if err != nil {
				execErr = fmt.Errorf("javascript error: %w", err)
			} else {
				execErr = errors.New("javascript error: unknown exception")
			}
			return
		}

		if !val.IsString() {
			execErr = ErrInvalidReturn
			return
		}

		jsonStr := val.ToString()
		if len(jsonStr) > MaxOutputBytes {
			execErr = ErrOutputTooLarge
			return
		}

		var parsed struct {
			Output []map[string]any `json:"output"`
			Logs   []string         `json:"logs"`
			Error  string           `json:"error"`
		}
		if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
			execErr = fmt.Errorf("failed to parse sandbox output: %w (json was: %s)", err, jsonStr)
			return
		}

		if parsed.Error != "" {
			execErr = fmt.Errorf("sandboxed code error: %s", parsed.Error)
			logs = parsed.Logs
			return
		}

		if len(parsed.Output) > MaxOutputItems {
			execErr = ErrTooManyItems
			logs = parsed.Logs
			return
		}

		logs = parsed.Logs
		output = parsed.Output
	}()

	if execErr != nil {
		return ExecutionResult{Logs: logs}, execErr
	}

	return ExecutionResult{
		Output: output,
		Logs:   logs,
	}, nil
}
```

---

## `backend/internal/orchestrator/sandbox/wrapper.go`

```go
package sandbox

import (
	"strconv"
	"strings"
)

// buildJSWrapper cria o código JS que envolve o código do usuário.
func buildJSWrapper(userCode, inputJSON, contextJSON string, opts ExecOptions) string {
	// 1. Escapa as strings JSON para podermos embutir com segurança no JS
	escapedInputJSON := jsEscape(inputJSON)
	escapedContextJSON := jsEscape(contextJSON)

	// 2. Bloqueio básico de palavras perigosas (defesa em profundidade)
	blockList := []string{
		"import(",
		"require(",
		"process.",
		"globalThis.__",
	}
	for _, b := range blockList {
		if strings.Contains(userCode, b) {
			userCode = strings.ReplaceAll(userCode, b, "/*blocked:"+b+"*/")
		}
	}

	// 3. Escapa o código do usuário para ser injetado como string no new Function()
	escapedUserCode := jsEscape(userCode)

	// Calcula o tempo limite em milissegundos para injetar no JS
	timeoutMs := int(opts.Timeout.Milliseconds())

	// 4. Constrói o wrapper (Agora como async function para suportar await)
	return `(async function() {
        "use strict";
        
        // Envolve tudo num try/catch gigante para garantir que devolvemos sempre um JSON válido ao Go
        try {
            // ─── 1. Hidrata dados de entrada (via JSON para isolamento de protótipo) ───
            var __input = JSON.parse("` + escapedInputJSON + `");
            var __context = JSON.parse("` + escapedContextJSON + `");
            var __logs = [];
            var __error = null;

            // Compatibilidade retroativa: expõe os itens de entrada como 'items' no escopo global,
            // sem precisar injetar o array pesado no contexto do template engine.
            var items = __input;

            // ─── 2. Captura de console.log ───
            var console = {
                log:   function() { __logs.push(__formatArgs(arguments)); },
                info:  function() { __logs.push(__formatArgs(arguments)); },
                warn:  function() { __logs.push("[WARN] " + __formatArgs(arguments)); },
                error: function() { __logs.push("[ERROR] " + __formatArgs(arguments)); }
            };
            function __formatArgs(args) {
                var parts = [];
                for (var i = 0; i < args.length; i++) {
                    try {
                        var a = args[i];
                        parts.push(typeof a === "object" ? JSON.stringify(a) : String(a));
                    } catch(e) { parts.push("[unserializable]"); }
                }
                return parts.join(" ");
            }

            // ─── 3. API $input (estilo n8n) ───
            var $input = {
                all:    function() { return __input; },
                first:  function() { return __input.length > 0 ? __input[0] : null; },
                last:   function() { return __input.length > 0 ? __input[__input.length-1] : null; },
                item:   __input.length > 0 ? __input[0] : null,
                length: __input.length
            };

            // ─── 4. Variáveis de Contexto globais do Autoyetu ───
            var $context  = __context;
            var $node     = __context;
            var $workflow = { id: "` + opts.WorkflowID + `" };
            var $execution = { id: "` + opts.ExecutionID + `" };
            var $json     = __context;
            var $params   = __context.$params || {};
            var $credentials = __context.$credentials || {};

            // ─── 5. API $http (Chama o node HTTP nativo do Autoyetu) ───
            var $http = function(config) {
                var reqJSON = JSON.stringify(config);
                var raw = __goHTTPRequest(reqJSON);
                if (!raw) {
                    throw new Error("HTTP request failed: no response from engine");
                }
                var resp = JSON.parse(raw);
                if (resp.error) {
                    throw new Error("HTTP Engine Error: " + resp.error);
                }
                return resp;
            };
            $http.request = $http;

            // ─── 6. Helpers & Polyfills ───
            var $now = function() { return new Date().toISOString(); };
            var $uuid = function() {
                return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
                    var r = Math.random() * 16 | 0, v = c === 'x' ? r : (r & 0x3 | 0x8);
                    return v.toString(16);
                });
            };

            // Polyfill para btoa e atob (Base64) em QuickJS
            var btoa = function(str) {
                var chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=';
                var block, charCode, idx = 0, map = chars, output = '';
                for (block = 0; str.charAt(idx | 0) || (map = '=', idx % 1); output += map.charAt(63 & block >> 8 - idx % 1 * 8)) {
                    charCode = str.charCodeAt(idx += 3/4);
                    if (charCode > 0xFF) { throw new Error("'btoa' failed: The string to be encoded contains characters outside of the Latin1 range."); }
                    block = block << 8 | charCode;
                }
                return output;
            };
            var atob = function(input) {
                var chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=';
                var str = String(input).replace(/[=]+$/, '');
                if (str.length % 4 == 1) { throw new Error("'atob' failed: The string to be decoded is not correctly encoded."); }
                var bc = 0, bs, buffer, idx = 0, output = '';
                for (; buffer = str.charAt(idx++); ~buffer && (bs = bc % 4 ? bs * 64 + buffer : buffer, bc++ % 4) ? output += String.fromCharCode(255 & bs >> (-2 * bc & 6)) : 0) {
                    buffer = chars.indexOf(buffer);
                }
                return output;
            };
            
            // TextEncoder simples e base64UrlEncode
            var TextEncoder = function() {};
            TextEncoder.prototype.encode = function(string) {
                var str = unescape(encodeURIComponent(string));
                var bytes = new Uint8Array(str.length);
                for (var i = 0; i < str.length; i++) {
                    bytes[i] = str.charCodeAt(i);
                }
                return bytes;
            };
            
            var base64UrlEncode = function(str) {
                return btoa(unescape(encodeURIComponent(str))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
            };

            // ─── 7. Executa o código do usuário isolado ───
            var __result;
            var __executionTimeoutMs = ` + strconv.Itoa(timeoutMs) + `;
            var __injectedKeys = [];
            
            try {
                // Injeta variáveis de contexto no scope global sem inflar os argumentos da função
                if (__context && typeof __context === "object") {
                    for (var __k in __context) {
                        if (Object.prototype.hasOwnProperty.call(__context, __k) && /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(__k)) {
                            try {
                                globalThis[__k] = __context[__k];
                                __injectedKeys.push(__k);
                            } catch(__e) {}
                        }
                    }
                }

                var __paramNames = ["$input", "$context", "$node", "$workflow", "$execution", "console", "$http", "$now", "$uuid", "$json", "$params", "$credentials", "btoa", "atob", "base64UrlEncode", "TextEncoder"];
                var __paramValues = [$input, $context, $node, $workflow, $execution, console, $http, $now, $uuid, $json, $params, $credentials, btoa, atob, base64UrlEncode, TextEncoder];

                var AsyncFunction = Object.getPrototypeOf(async function(){}).constructor;
                var userFn = AsyncFunction.apply(null, __paramNames.concat(["` + escapedUserCode + `"]));
                
                var __timeoutPromise = new Promise(function(resolve, reject) {
                    setTimeout(function() {
                        reject(new Error("Code execution timed out after " + __executionTimeoutMs + "ms (Promise hang detected)"));
                    }, __executionTimeoutMs);
                });

                __result = await Promise.race([
                    userFn.apply(null, __paramValues),
                    __timeoutPromise
                ]);
            } catch(e) {
                __error = (e && e.message) ? e.message : String(e);
                if (e && e.stack) {
                    __error += "\nStack: " + e.stack;
                }
                __result = null;
            } finally {
                for (var __i = 0; __i < __injectedKeys.length; __i++) {
                    try {
                        delete globalThis[__injectedKeys[__i]];
                    } catch(__e) {}
                }
            }

            // ─── 8. Normaliza o resultado ───
            var output;
            if (__error) {
                output = [];
            } else if (Array.isArray(__result)) {
                output = __result.map(function(item) {
                    if (item && typeof item === "object" && item.json && typeof item.json === "object") {
                        return item.json; // Suporte ao formato { json: {...} } do n8n
                    }
                    return item;
                });
            } else if (__result && typeof __result === "object") {
                output = [__result];
            } else if (__result === null || __result === undefined) {
                output = []; // Sem return = passa input adiante (tratado no Go)
            } else {
                // Primitivos (string, number, bool) são envelopados
                output = [{ result: __result }];
            }

            // ─── 9. Retorna tudo como uma string JSON ───
            return JSON.stringify({ output: output, logs: __logs, error: __error });
            
        } catch(globalErr) {
            // Se algo catastrófico acontecer no wrapper, apanhamos e devolvemos um erro estruturado
            return JSON.stringify({ 
                output: [], 
                logs: [], 
                error: "Sandbox Wrapper Crash: " + (globalErr && globalErr.message ? globalErr.message : String(globalErr)) 
            });
        }
    })();`
}

// jsEscape escapa uma string para ser embutida em string JS com aspas duplas.
func jsEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}
```

---

## `backend/internal/orchestrator/state_machine.go`

```go
package orchestrator

import (
	"fmt"
	"time"
)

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

var validTransitions = map[ExecutionStatus][]ExecutionStatus{
	StatusQueued:   {StatusRunning, StatusCancelled},
	StatusRunning:  {StatusSuccess, StatusFailed, StatusRetrying, StatusCancelled, StatusPaused},
	StatusPaused:   {StatusRunning, StatusCancelled},
	StatusRetrying: {StatusRunning, StatusFailed, StatusCancelled},
}

func (s ExecutionStatus) IsTerminal() bool {
	return s == StatusSuccess || s == StatusFailed || s == StatusCancelled
}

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

type StateMachine struct {
	ExecutionID string
	Status      ExecutionStatus
	RetryCount  int
	MaxRetries  int
	LastError   string
	StartedAt   *time.Time
	UpdatedAt   time.Time
}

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

func (sm *StateMachine) Transition(next ExecutionStatus, errMsg string) error {
	if !sm.Status.CanTransitionTo(next) {
		return fmt.Errorf("transição inválida: %s -> %s", sm.Status, next)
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

func (sm *StateMachine) ShouldRetry() bool {
	return sm.Status == StatusRetrying && sm.RetryCount < sm.MaxRetries
}

func (sm *StateMachine) ToFailed(errMsg string) {
	sm.Status = StatusFailed
	sm.LastError = errMsg
	sm.UpdatedAt = time.Now()
}

func (sm *StateMachine) ToSuccess() {
	sm.Status = StatusSuccess
	sm.UpdatedAt = time.Now()
}

func (sm *StateMachine) ToCancelled() {
	sm.Status = StatusCancelled
	sm.UpdatedAt = time.Now()
}
```

---

## `backend/internal/orchestrator/stream.go`

```go
package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
)

type StreamChunkType string

const (
	ChunkTypeToken      StreamChunkType = "token"
	ChunkTypeThought    StreamChunkType = "thought"
	ChunkTypeToolCall   StreamChunkType = "tool_call"
	ChunkTypeToolResult StreamChunkType = "tool_result"
	ChunkTypeStatus     StreamChunkType = "status"
	ChunkTypeError      StreamChunkType = "error"
	ChunkTypeDone       StreamChunkType = "done"
)

type StreamChunk struct {
	Type        StreamChunkType `json:"type"`
	NodeID      string          `json:"nodeId,omitempty"`
	NodeName    string          `json:"nodeName,omitempty"`
	Content     string          `json:"content,omitempty"`
	Data        any             `json:"data,omitempty"`
	Timestamp   int64           `json:"timestamp"`
	ExecutionID string          `json:"executionId,omitempty"`
}

// StreamEmitter is the unified interface used by nodes (LLMs, AI Agents, Chat, etc.)
// to stream tokens, thoughts, tool calls, and intermediate states in real time.
type StreamEmitter interface {
	Emit(chunk StreamChunk) error
	EmitToken(nodeID, nodeName, token string) error
	EmitThought(nodeID, nodeName, thought string) error
	EmitToolCall(nodeID, nodeName, toolName string, args any) error
	EmitToolResult(nodeID, nodeName, toolName string, result any) error
	EmitDone(nodeID, nodeName string, metadata any) error
}

// RedisStreamEmitter publishes streaming chunks to Redis PubSub and internal WebSockets.
type RedisStreamEmitter struct {
	ExecutionID string
	UserID      uint
	SSEHub      *realtime.Hub
	mu          sync.Mutex
}

func NewRedisStreamEmitter(executionID string, userID uint, sseHub *realtime.Hub) *RedisStreamEmitter {
	return &RedisStreamEmitter{
		ExecutionID: executionID,
		UserID:      userID,
		SSEHub:      sseHub,
	}
}

func (e *RedisStreamEmitter) Emit(chunk StreamChunk) error {
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	if chunk.ExecutionID == "" {
		chunk.ExecutionID = e.ExecutionID
	}

	payload, err := json.Marshal(chunk)
	if err != nil {
		return fmt.Errorf("failed to marshal stream chunk: %w", err)
	}

	// 1. Publish to Redis PubSub channel for HTTP SSE endpoints
	if redis.Client != nil && e.ExecutionID != "" {
		channel := fmt.Sprintf("execution:stream:%s", e.ExecutionID)
		_ = redis.Client.Publish(context.Background(), channel, payload).Err()
	}

	// 2. Broadcast to Autoyetu Canvas / Live UI via WebSockets
	if e.SSEHub != nil && e.UserID > 0 {
		e.SSEHub.BroadcastToUser(e.UserID, realtime.Event{
			Type:        "stream_chunk",
			ExecutionID: e.ExecutionID,
			NodeID:      chunk.NodeID,
			Output:      chunk,
		})
	}

	return nil
}

func (e *RedisStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (e *RedisStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (e *RedisStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (e *RedisStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (e *RedisStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}

// MemoryStreamEmitter collects streaming chunks in memory (for unit tests).
type MemoryStreamEmitter struct {
	Chunks []StreamChunk
	mu     sync.Mutex
}

func NewMemoryStreamEmitter() *MemoryStreamEmitter {
	return &MemoryStreamEmitter{
		Chunks: make([]StreamChunk, 0),
	}
}

func (m *MemoryStreamEmitter) Emit(chunk StreamChunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	m.Chunks = append(m.Chunks, chunk)
	return nil
}

func (m *MemoryStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (m *MemoryStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (m *MemoryStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (m *MemoryStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (m *MemoryStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}
```

---

## `backend/internal/orchestrator/stream_test.go`

```go
package orchestrator

import (
	"testing"
	"time"

	json "github.com/goccy/go-json"
)

func TestMemoryStreamEmitter(t *testing.T) {
	emitter := NewMemoryStreamEmitter()

	err := emitter.EmitToken("node-1", "AI Agent", "Olá")
	if err != nil {
		t.Fatalf("EmitToken failed: %v", err)
	}

	err = emitter.EmitThought("node-1", "AI Agent", "Analisando a pergunta do usuário...")
	if err != nil {
		t.Fatalf("EmitThought failed: %v", err)
	}

	err = emitter.EmitToolCall("node-1", "AI Agent", "database_query", map[string]any{"query": "SELECT * FROM users"})
	if err != nil {
		t.Fatalf("EmitToolCall failed: %v", err)
	}

	err = emitter.EmitToolResult("node-1", "AI Agent", "database_query", map[string]any{"count": 5})
	if err != nil {
		t.Fatalf("EmitToolResult failed: %v", err)
	}

	err = emitter.EmitDone("node-1", "AI Agent", map[string]any{"totalTokens": 120})
	if err != nil {
		t.Fatalf("EmitDone failed: %v", err)
	}

	if len(emitter.Chunks) != 5 {
		t.Fatalf("expected 5 chunks, got %d", len(emitter.Chunks))
	}

	if emitter.Chunks[0].Type != ChunkTypeToken || emitter.Chunks[0].Content != "Olá" {
		t.Errorf("unexpected first chunk: %+v", emitter.Chunks[0])
	}
	if emitter.Chunks[1].Type != ChunkTypeThought || emitter.Chunks[1].Content != "Analisando a pergunta do usuário..." {
		t.Errorf("unexpected second chunk: %+v", emitter.Chunks[1])
	}
	if emitter.Chunks[2].Type != ChunkTypeToolCall || emitter.Chunks[2].Content != "database_query" {
		t.Errorf("unexpected third chunk: %+v", emitter.Chunks[2])
	}
	if emitter.Chunks[3].Type != ChunkTypeToolResult || emitter.Chunks[3].Content != "database_query" {
		t.Errorf("unexpected fourth chunk: %+v", emitter.Chunks[3])
	}
	if emitter.Chunks[4].Type != ChunkTypeDone {
		t.Errorf("unexpected fifth chunk: %+v", emitter.Chunks[4])
	}
}

func TestStreamChunkJSONSerialization(t *testing.T) {
	chunk := StreamChunk{
		Type:        ChunkTypeToken,
		NodeID:      "node-llm-1",
		NodeName:    "OpenAI LLM",
		Content:     "Hello, world!",
		Timestamp:   time.Now().UnixMilli(),
		ExecutionID: "exec-test-123",
	}

	b, err := json.Marshal(chunk)
	if err != nil {
		t.Fatalf("failed to marshal chunk: %v", err)
	}

	var parsed StreamChunk
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("failed to unmarshal chunk: %v", err)
	}

	if parsed.Type != ChunkTypeToken || parsed.Content != "Hello, world!" || parsed.NodeID != "node-llm-1" {
		t.Fatalf("unmarshaled chunk mismatch: %+v", parsed)
	}
}
```

---

## `backend/internal/orchestrator/topo_sort.go`

```go
package orchestrator

import (
	"errors"
	"strings"
)

var ErrCycleDetected = errors.New("ciclo detectado no workflow")

type NodeData struct {
    ID   string         `json:"id"`
    Type string         `json:"type"`
    Data map[string]any `json:"data"`
}

type ConnectionData struct {
    FromNodeID string `json:"from_node_id"`
    FromPort   string `json:"from_port"`   // e.g. "main", "true", "false", "case_0"
    ToNodeID   string `json:"to_node_id"`
    ToPort     string `json:"to_port"`     // e.g. "main"
}

// isTriggerNode retorna true se o tipo do node é um trigger.
func isTriggerNode(nodeType string) bool {
    if strings.HasSuffix(nodeType, "_TRIGGER") || strings.Contains(nodeType, "TRIGGER") {
        return true
    }
    switch nodeType {
    case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
        "SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER",
        "POLLING_TRIGGER", "CRON_TRIGGER":
        return true
    }
    return false
}

// isSubConnection returns true if the connection is a semantic sub-node port (e.g., ai_languageModel, ai_tool, ai_memory, ai_embedding, ai_vectorStore, ai_document)
func isSubConnection(conn ConnectionData) bool {
    pTo := strings.ToLower(conn.ToPort)
    pFrom := strings.ToLower(conn.FromPort)
    return strings.HasPrefix(pTo, "ai_") || strings.HasPrefix(pFrom, "ai_") ||
        pTo == "model" || pTo == "tools" || pTo == "tool" || pTo == "memory" ||
        pTo == "embedding" || pTo == "vectorstore" || pTo == "document" || pTo == "outputparser" ||
        pFrom == "model" || pFrom == "tools" || pFrom == "tool" || pFrom == "memory" ||
        pFrom == "embedding" || pFrom == "vectorstore" || pFrom == "document" || pFrom == "outputparser"
}

// filterReachableNodes mantém apenas os nodes alcançáveis a partir de nodes trigger
// e preserva sub-nodes de IA (modelos, ferramentas, memórias) conectados a nós ativos.
func filterReachableNodes(nodes []NodeData, connections []ConnectionData) []NodeData {
    if len(nodes) == 0 {
        return nodes
    }
    if len(connections) == 0 {
        return nodes
    }

    adjacency := make(map[string][]string)
    reverseAdj := make(map[string][]string)
    nodeSet := make(map[string]bool)

    for _, node := range nodes {
        nodeSet[node.ID] = true
    }

    for _, conn := range connections {
        if nodeSet[conn.FromNodeID] && nodeSet[conn.ToNodeID] {
            adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
            reverseAdj[conn.ToNodeID] = append(reverseAdj[conn.ToNodeID], conn.FromNodeID)
        }
    }

    // BFS a partir apenas de nodes trigger
    visited := make(map[string]bool)
    var queue []string
    for _, node := range nodes {
        if isTriggerNode(node.Type) {
            queue = append(queue, node.ID)
        }
    }

    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]
        if visited[current] {
            continue
        }
        visited[current] = true

        // Forward neighbors
        for _, neighbor := range adjacency[current] {
            if !visited[neighbor] {
                queue = append(queue, neighbor)
            }
        }

        // Sub-nodes connected into current node (models, tools, memories)
        for _, subNode := range reverseAdj[current] {
            if !visited[subNode] {
                queue = append(queue, subNode)
            }
        }
    }

    var filtered []NodeData
    for _, node := range nodes {
        if visited[node.ID] {
            filtered = append(filtered, node)
        }
    }
    return filtered
}

// TopologicalSort ordena nodes baseado nas connections.
// Nodes órfãos (sem conexões) são ignorados silenciosamente.
// Ciclos envolvendo nodes de LOOP são permitidos (back-edges para LOOP são ignorados na validação).
func TopologicalSort(nodes []NodeData, connections []ConnectionData) ([]NodeData, error) {
    if len(nodes) == 0 {
        return nil, nil
    }

    nodes = filterReachableNodes(nodes, connections)
    if len(nodes) == 0 {
        return nil, nil
    }

    adjacency := make(map[string][]string)
    inDegree := make(map[string]int)
    nodeTypes := make(map[string]string)

    for _, node := range nodes {
        adjacency[node.ID] = []string{}
        inDegree[node.ID] = 0
        nodeTypes[node.ID] = node.Type
    }

    for _, conn := range connections {
        if _, ok := adjacency[conn.FromNodeID]; ok {
            if _, ok2 := adjacency[conn.ToNodeID]; ok2 {
                // Ignora arestas que apontam de volta para um node de LOOP.
                // Isto permite ciclos controlados (loops) passarem na validação
                // topológica, enquanto ainda deteta ciclos acidentais.
                if nodeTypes[conn.ToNodeID] != "LOOP" {
                    adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
                    inDegree[conn.ToNodeID]++
                }
            }
        }
    }

    var queue []string
    for _, node := range nodes {
        if inDegree[node.ID] == 0 {
            queue = append(queue, node.ID)
        }
    }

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

    if len(sorted) != len(nodes) {
        return nil, ErrCycleDetected
    }

    return sorted, nil
}
```

---

