package node_assistant

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/tools"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/web"
	"github.com/gelsoncosta/autoyetu/internal/features/custom_node"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// Toolset is what the copilot may call while writing a node.
type Toolset struct {
	db          *gorm.DB
	workspaceID string
	userID      uint

	// nodeType is the executor type being authored. It is not in the descriptor — the editor knows
	// whether it is a CODE or an HTTP node, and the generated config only makes sense against it.
	nodeType string

	// allowRun is the user's opt-in. Without it the run tool is not even advertised, so the model
	// cannot call it by accident — a half-written node executed with a real credential is a real
	// side effect, not a dry run.
	allowRun bool
	// credentialID is the credential those runs use. Chosen by the user, never resolved for them.
	credentialID string

	// web is the outbound capability, shared with the workflow copilot so the URL guards and the
	// fencing of fetched pages exist once.
	web *tools.WebSession

	// submitted holds the definition the model handed over. It arrives as a tool call rather than as
	// the assistant's text, so the chat shows prose and the definition never appears as raw JSON.
	submitted *Draft
}

// TakeSubmitted returns the definition the model delivered, if it did, and clears it.
func (t *Toolset) TakeSubmitted() *Draft {
	draft := t.submitted
	t.submitted = nil
	return draft
}

// WithWeb attaches the outbound web client for this conversation.
func (t *Toolset) WithWeb(client *web.Client, allowSearch bool) *Toolset {
	t.web = tools.NewWebSession(client, allowSearch)
	return t
}

func NewToolset(
	db *gorm.DB,
	workspaceID string,
	userID uint,
	nodeType string,
	allowRun bool,
	credentialID string,
) *Toolset {
	if strings.TrimSpace(nodeType) == "" {
		nodeType = "CODE"
	}
	return &Toolset{
		db:           db,
		workspaceID:  workspaceID,
		userID:       userID,
		nodeType:     nodeType,
		allowRun:     allowRun,
		credentialID: credentialID,
	}
}

const (
	toolSubmit       = "submit_node"
	toolValidate     = "validate_node"
	toolRun          = "run_node"
	toolExample      = "get_published_node_example"
	toolFieldOptions = "get_workspace_credentials"
)

// Definitions advertises the tools. Ordering is stable so prompts and logs stay comparable.
func (t *Toolset) Definitions() []domain.ToolDefinition {
	definitions := []domain.ToolDefinition{
		{
			Name: toolSubmit,
			Description: "Entrega a definição final do nó. Chama isto quando o descriptor e o código estiverem " +
				"prontos e validados — é assim que a definição chega ao editor. A tua resposta em texto é a " +
				"explicação para o utilizador; a definição vai por aqui, não escrita na resposta.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"descriptor": map[string]any{
						"type":        "object",
						"description": "O descriptor completo: type, displayName, category, properties, inputs, outputs.",
					},
					"executionConfig": map[string]any{
						"type":        "object",
						"description": "Para nós CODE: {\"code\": \"...\"}.",
					},
				},
				"required": []string{"descriptor", "executionConfig"},
			},
		},
		{
			Name: toolValidate,
			Description: "Verifica se o descriptor e o código concordam — se cada campo lido em $params " +
				"está declarado e se cada campo declarado é lido. Corre isto antes de devolveres a resposta.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"descriptor":      map[string]any{"type": "object"},
					"executionConfig": map[string]any{"type": "object"},
				},
				"required": []string{"descriptor", "executionConfig"},
			},
		},
		{
			Name:        toolExample,
			Description: "Devolve um nó personalizado já publicado neste workspace, como referência de estilo e convenções.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{"type": map[string]any{"type": "string"}},
			},
		},
		{
			Name:        toolFieldOptions,
			Description: "Lista as credenciais disponíveis neste workspace. Usa isto para saberes que provedores o utilizador já ligou.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}

	if t.web != nil {
		definitions = append(definitions, t.web.Definitions()...)
	}

	if t.allowRun {
		definitions = append(definitions, domain.ToolDefinition{
			Name: toolRun,
			Description: "Executa o nó com os valores dados e devolve a saída, os console.log e o erro. " +
				"ATENÇÃO: corre o código a sério, com a credencial escolhida pelo utilizador — se o nó envia ou cria algo, fá-lo mesmo. " +
				"Usa apenas para confirmar que o código funciona, nunca com valores de produção.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"descriptor":      map[string]any{"type": "object"},
					"executionConfig": map[string]any{"type": "object"},
					"params":          map[string]any{"type": "object", "description": "Valores dos campos do formulário."},
					"input":           map[string]any{"description": "O item de entrada, ou uma lista deles."},
				},
				"required": []string{"descriptor", "executionConfig"},
			},
		})
	}

	return definitions
}

// Execute dispatches one tool call and returns something the model can read as JSON.
func (t *Toolset) Execute(ctx context.Context, call domain.ToolCall) (any, error) {
	switch call.Name {
	case toolSubmit:
		draft := Draft{
			Descriptor:      asMap(call.Arguments["descriptor"]),
			ExecutionConfig: asMap(call.Arguments["executionConfig"]),
		}
		if len(draft.Descriptor) == 0 {
			return map[string]any{"error": "o descriptor está vazio"}, nil
		}
		// Refused here rather than shown: handing over a definition whose code reads fields that do
		// not exist is the failure this whole feature exists to prevent, and it is invisible until
		// the node quietly returns undefined.
		if issues := ValidateDraft(draft); HasBlocking(issues) {
			return map[string]any{
				"error":  "a definição ainda não está coerente; corrige e submete de novo",
				"issues": Messages(issues),
			}, nil
		}
		t.submitted = &draft
		return map[string]any{"ok": true, "message": "definição recebida"}, nil

	case toolValidate:
		return t.validate(call.Arguments), nil

	case toolRun:
		if !t.allowRun {
			return map[string]any{
				"error": "a execução de código não está ligada nesta conversa; pede ao utilizador para a ligar",
			}, nil
		}
		return t.run(ctx, call.Arguments), nil

	case toolExample:
		return t.example(), nil

	case toolFieldOptions:
		return t.credentials(), nil

	case tools.NameFetchURL, tools.NameSearchWeb:
		if t.web == nil {
			return map[string]any{"error": "o acesso à web não está disponível nesta conversa"}, nil
		}
		payload, _ := t.web.Execute(ctx, call.Name, call.Arguments)
		return json.RawMessage(payload), nil

	default:
		return map[string]any{"error": "ferramenta desconhecida: " + call.Name}, nil
	}
}

func (t *Toolset) validate(args map[string]any) any {
	draft := Draft{
		Descriptor:      asMap(args["descriptor"]),
		ExecutionConfig: asMap(args["executionConfig"]),
	}
	issues := ValidateDraft(draft)
	if len(issues) == 0 {
		return map[string]any{"ok": true, "issues": []any{}}
	}
	return map[string]any{
		"ok":     !HasBlocking(issues),
		"issues": issues,
		// Spelled out as well as structured: this text is what ends up in the repair prompt.
		"summary": Messages(issues),
	}
}

func (t *Toolset) run(ctx context.Context, args map[string]any) any {
	draft := Draft{
		Descriptor:      asMap(args["descriptor"]),
		ExecutionConfig: asMap(args["executionConfig"]),
	}

	// Refuse to run something already known to be broken: a mismatch means the code reads undefined,
	// so the run would produce a confusing failure rather than a useful signal.
	if issues := ValidateDraft(draft); HasBlocking(issues) {
		return map[string]any{
			"error":  "o nó tem problemas por resolver antes de poder correr",
			"issues": Messages(issues),
		}
	}

	encodedConfig, err := json.Marshal(draft.ExecutionConfig)
	if err != nil {
		return map[string]any{"error": "configuração de execução inválida"}
	}

	result := custom_node.RunNodeDefinition(ctx, t.db, t.workspaceID, t.userID, custom_node.TestNodeInput{
		Type:            model.CustomNodeType(t.nodeType),
		ExecutionConfig: encodedConfig,
		Params:          asMap(args["params"]),
		CredentialID:    t.credentialID,
		Input:           args["input"],
	})

	return result
}

func (t *Toolset) example() any {
	if t.db == nil {
		return map[string]any{"examples": []any{}}
	}

	var nodes []model.CustomNode
	if err := t.db.
		Where("workspace_id = ? AND active_version > 0 AND deleted_at IS NULL", t.workspaceID).
		Order("updated_at DESC").
		Limit(3).
		Find(&nodes).Error; err != nil || len(nodes) == 0 {
		return map[string]any{
			"examples": []any{},
			"note":     "ainda não há nós publicados neste workspace para servir de exemplo",
		}
	}

	examples := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		examples = append(examples, map[string]any{
			"name":            node.Name,
			"type":            node.Type,
			"descriptor":      node.Descriptor,
			"executionConfig": node.ExecutionConfig,
		})
	}
	return map[string]any{"examples": examples}
}

func (t *Toolset) credentials() any {
	if t.db == nil {
		return map[string]any{"credentials": []any{}}
	}

	var credentials []model.Credential
	if err := t.db.
		Where("workspace_id = ?", t.workspaceID).
		Order("name ASC").
		Find(&credentials).Error; err != nil {
		return map[string]any{"credentials": []any{}}
	}

	list := make([]map[string]any, 0, len(credentials))
	for _, cred := range credentials {
		list = append(list, map[string]any{
			"id":       cred.ID,
			"name":     cred.Name,
			"type":     cred.Type,
			"provider": cred.Provider,
		})
	}
	return map[string]any{"credentials": list}
}

func asMap(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}
