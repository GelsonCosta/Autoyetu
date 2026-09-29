package workflow

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// withoutWebhookSecret devolve o workflow sem o segredo HMAC do webhook.
//
// O segredo é a chave que valida as chamadas que chegam de fora, e tem endpoint próprio
// (GetWebhookSecret) para quando alguém precisa mesmo dele. Devolvê-lo em cada leitura, criação,
// gravação ou publicação espalhava-o por respostas onde ninguém o vai usar — listagens, respostas
// intermédias, painéis de erro — e cada uma dessas cópias é mais uma oportunidade de o perder.
func withoutWebhookSecret(workflow *model.Workflow) *model.Workflow {
	if workflow == nil {
		return nil
	}
	workflow.WebhookSecret = ""
	return workflow
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.service.Create(CreateWorkflowInput{
		Name:        req.Name,
		FolderID:    req.FolderID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, withoutWebhookSecret(workflow))
}

func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	folderID := c.Query("folder_id")
	all := c.Query("all") == "true" || folderID == "all" || folderID == "*"
	triggerType := strings.TrimSpace(c.Query("trigger_type"))

	workflows, total, folderPaths, err := h.service.List(workspaceID, roleStr, page, limit, search, folderID, all, triggerType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar workflows"})
		return
	}

	// O segredo do webhook sai por GET /workflows/:id/webhook-secret, a pedido. Numa listagem não
	// serve para nada e viaja por sítios onde ninguém o vai ler.
	for i := range workflows {
		withoutWebhookSecret(&workflows[i])
	}

	c.JSON(http.StatusOK, gin.H{
		"workflows":    workflows,
		"page":         page,
		"limit":        limit,
		"total":        total,
		"totalPages":   (total + int64(limit) - 1) / int64(limit),
		"folder_paths": folderPaths,
	})
}

func (h *Handler) Get(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	id := c.Param("id")

	workflow, err := h.service.Get(id, workspaceID, roleStr, c.Query("version"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Mesma razão da listagem: quem precisa do segredo pede-o ao endpoint próprio.
	c.JSON(http.StatusOK, withoutWebhookSecret(workflow))
}

// GetWebhookSecret serve o segredo HMAC do webhook, a pedido.
func (h *Handler) GetWebhookSecret(c *gin.Context) {
	secret, err := h.service.GetWebhookSecret(c.Param("id"), c.GetString("workspaceID"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"webhook_secret": secret})
}

func (h *Handler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, warnings, err := h.service.Update(id, workspaceID, userID, req.Name, req.WebhookSecret, req.FolderID, req.Nodes, req.Connections)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "prefixo reservado") || strings.Contains(err.Error(), "palavra reservada") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow": withoutWebhookSecret(workflow),
		"warnings": warnings,
	})
}

func (h *Handler) Publish(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req PublishWorkflowRequest
	_ = c.ShouldBindJSON(&req)

	workflow, err := h.service.Publish(id, workspaceID, req.Version)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") || strings.Contains(err.Error(), "não encontrada") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "workflow publicado com sucesso",
		"workflow": withoutWebhookSecret(workflow),
	})
}

func (h *Handler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.service.Delete(id, workspaceID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}

func (h *Handler) ListVersions(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	versions, err := h.service.ListVersions(id, workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}

func (h *Handler) RestoreVersion(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")
	versionId := c.Param("versionId")

	workflow, err := h.service.RestoreVersion(id, workspaceID, versionId, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "versão restaurada com sucesso",
		"workflow": withoutWebhookSecret(workflow),
	})
}

func (h *Handler) EvalExpression(c *gin.Context) {
	var req EvalExpressionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, EvalExpressionResponse{
			Success: false,
			Error:   "Requisição inválida: " + err.Error(),
		})
		return
	}

	result, valType, err := evaluateExpression(c.Request.Context(), req.Expression, req.Context)
	if err != nil {
		c.JSON(http.StatusOK, EvalExpressionResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, EvalExpressionResponse{
		Success: true,
		Result:  result,
		Type:    valType,
	})
}

func evaluateExpression(ctx context.Context, exprStr string, rawCtx map[string]any) (any, string, error) {
	trimmed := strings.TrimSpace(exprStr)
	if trimmed == "" {
		return "", "string", nil
	}

	if rawCtx == nil {
		rawCtx = make(map[string]any)
	}

	// Prepara ambiente com variáveis de conveniência
	env := make(map[string]any)
	for k, v := range rawCtx {
		env[k] = v
	}

	if j, ok := rawCtx["json"]; ok {
		env["$json"] = j
	} else if j, ok := rawCtx["$json"]; ok {
		env["json"] = j
	} else {
		env["$json"] = rawCtx
		env["json"] = rawCtx
	}
	env["$context"] = rawCtx
	env["$node"] = rawCtx

	if items, ok := rawCtx["items"]; ok {
		env["$items"] = items
		env["items"] = items
	}

	// Caso 1: Bloco único {{ ... }}
	hasSingleBlock := strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") && strings.Count(trimmed, "{{") == 1
	if hasSingleBlock {
		inner := strings.TrimSpace(trimmed[2 : len(trimmed)-2])

		// 1. Tenta expr-lang primeiro para expressões matemáticas / lógicas (ex: $json.total * 1.14)
		if prog, err := expr.Compile(inner, expr.Env(env)); err == nil {
			if out, err := expr.Run(prog, env); err == nil {
				return out, determineType(out), nil
			}
		}

		// 2. Tenta QuickJS se pool estiver inicializado
		if sb := executors.GetCodeSandboxPool(); sb != nil {
			jsCode := "return (" + inner + ");"
			jsCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
			defer cancel()
			execRes, err := sb.Execute(jsCtx, sandbox.ExecOptions{
				Code:    jsCode,
				Context: env,
				Timeout: 200 * time.Millisecond,
			})
			if err == nil && len(execRes.Output) > 0 {
				first := execRes.Output[0]
				if resVal, ok := first["result"]; ok {
					return resVal, determineType(resVal), nil
				}
				return first, determineType(first), nil
			}
		}

		// 3. Fallback para Go template rendering (ex: {{ .name }} ou {{ add .total 10 }})
		rendered, err := template.Render(trimmed, env)
		if err == nil {
			val, vType := smartCastString(rendered)
			return val, vType, nil
		}
		return nil, "", err
	}

	// Caso 2: Interpolação de texto com múltiplas tags (ex: "Pedido {{ $json.id }} total é {{ $json.val }}")
	if strings.Contains(trimmed, "{{") {
		rendered, err := template.Render(trimmed, env)
		if err != nil {
			return nil, "", err
		}
		val, vType := smartCastString(rendered)
		return val, vType, nil
	}

	// Caso 3: Expressão pura sem tags {{ }} (ex: $json.total * 1.14 ou total > 50)
	if prog, err := expr.Compile(trimmed, expr.Env(env)); err == nil {
		out, err := expr.Run(prog, env)
		if err == nil {
			return out, determineType(out), nil
		}
		return nil, "", err
	}

	// Fallback para QuickJS para sintaxe JS (ex: items.map(x => x.name))
	if sb := executors.GetCodeSandboxPool(); sb != nil {
		jsCode := "return (" + trimmed + ");"
		jsCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancel()
		execRes, err := sb.Execute(jsCtx, sandbox.ExecOptions{
			Code:    jsCode,
			Context: env,
			Timeout: 200 * time.Millisecond,
		})
		if err == nil && len(execRes.Output) > 0 {
			first := execRes.Output[0]
			if resVal, ok := first["result"]; ok {
				return resVal, determineType(resVal), nil
			}
			return first, determineType(first), nil
		} else if err != nil {
			return nil, "", err
		}
	}

	// Se falhou tudo, compila com expr para retornar mensagem de erro amigável de sintaxe
	_, err := expr.Compile(trimmed, expr.Env(env))
	if err != nil {
		return nil, "", err
	}
	return nil, "", fmt.Errorf("não foi possível avaliar a expressão")
}

func smartCastString(s string) (any, string) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "true" {
		return true, "boolean"
	}
	if trimmed == "false" {
		return false, "boolean"
	}
	if trimmed == "null" || trimmed == "nil" {
		return nil, "null"
	}
	if i, err := strconv.ParseInt(trimmed, 10, 64); err == nil && (trimmed == "0" || !strings.HasPrefix(trimmed, "0")) {
		return i, "number"
	}
	if f, err := strconv.ParseFloat(trimmed, 64); err == nil && (trimmed == "0" || !strings.HasPrefix(trimmed, "0") || strings.HasPrefix(trimmed, "0.")) {
		return f, "number"
	}
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		var parsed any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
			return parsed, determineType(parsed)
		}
	}
	return s, "string"
}

func determineType(val any) string {
	if val == nil {
		return "null"
	}
	switch val.(type) {
	case bool:
		return "boolean"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return "number"
	case string:
		return "string"
	case []any, []map[string]any, []string, []int:
		return "array"
	case map[string]any, map[any]any:
		return "object"
	default:
		rt := reflect.TypeOf(val)
		if rt != nil {
			switch rt.Kind() {
			case reflect.Slice, reflect.Array:
				return "array"
			case reflect.Map, reflect.Struct:
				return "object"
			case reflect.Bool:
				return "boolean"
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
				reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
				reflect.Float32, reflect.Float64:
				return "number"
			}
		}
		return "string"
	}
}
