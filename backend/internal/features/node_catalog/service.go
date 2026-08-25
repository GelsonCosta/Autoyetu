package node_catalog

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"gorm.io/gorm"
)

type Service struct {
	registry *node_definition.NodeRegistry
	db       *gorm.DB
}

func NewService(registry *node_definition.NodeRegistry, db *gorm.DB) *Service {
	return &Service{
		registry: registry,
		db:       db,
	}
}

func (s *Service) GetActiveCustomNodeDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	if s.db == nil {
		return nil
	}

	var customNodes []model.CustomNode
	query := s.db.Where("active_version > 0")
	if workspaceID != "" {
		query = query.Where("workspace_id = ? OR is_native = ?", workspaceID, true)
	}
	if err := query.Find(&customNodes).Error; err != nil {
		return nil
	}

	result := make([]node_definition.NodeDescriptor, 0, len(customNodes))
	for _, cn := range customNodes {
		var desc node_definition.NodeDescriptor
		if b, err := json.Marshal(cn.Descriptor); err == nil {
			_ = json.Unmarshal(b, &desc)
		}
		if cn.Name != "" {
			desc.DisplayName = cn.Name
		}
		if cn.ActiveVersion > 0 {
			desc.Version = cn.ActiveVersion
		}
		if desc.Type == "" || s.registry.IsBuiltin(desc.Type) {
			cleanSlug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(cn.Name, "_"))
			if cleanSlug == "" {
				cleanSlug = "NODE"
			}
			shortID := cn.ID
			if len(shortID) >= 8 {
				shortID = shortID[:8]
			}
			if cn.IsNative {
				desc.Type = fmt.Sprintf("NATIVE_%s_%s", cleanSlug, shortID)
			} else {
				desc.Type = fmt.Sprintf("CUSTOM_%s_%s", cleanSlug, shortID)
			}
		}
		if !cn.IsNative {
			if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
				desc.Type = "CUSTOM_" + desc.Type
			}
			desc.IsCustom = true
			desc.WorkspaceID = cn.WorkspaceID
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
		} else {
			if !strings.HasPrefix(desc.Type, "NATIVE_") && desc.Type != "" {
				desc.Type = "NATIVE_" + desc.Type
			}
			desc.IsCustom = false
			desc.WorkspaceID = ""
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "action"
			}
		}
		if cn.IntegrationID != "" {
			desc.IntegrationID = cn.IntegrationID
		}
		if cn.GroupID != "" {
			desc.GroupID = cn.GroupID
		}

		if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			if cn.IsNative {
				desc.IntegrationID = slug
			} else {
				desc.IntegrationID = "custom_" + slug
			}
		}
		if desc.GroupID == "" {
			if cn.IsNative {
				desc.GroupID = desc.IntegrationID + "_actions"
			} else {
				desc.GroupID = desc.IntegrationID + "_custom_actions"
			}
		}
		result = append(result, desc)
	}
	return result
}

func (s *Service) GetAllDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	builtins := s.registry.BuiltinDescriptors()
	customs := s.GetActiveCustomNodeDescriptors(workspaceID)

	seenType := make(map[string]bool)
	seenName := make(map[string]bool)
	combined := make([]node_definition.NodeDescriptor, 0, len(builtins)+len(customs))

	for _, d := range builtins {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	for _, d := range customs {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] && (nameKey == "" || !seenName[nameKey]) {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	return combined
}

func (s *Service) FetchResourceOptions(ctx context.Context, resourceType, credentialID, workspaceID string, params map[string]any) ([]node_definition.OptionValue, error) {
	var cred model.Credential
	if err := s.db.Where("id = ? AND workspace_id = ?", credentialID, workspaceID).First(&cred).Error; err != nil {
		return nil, fmt.Errorf("Credencial não encontrada")
	}

	fetcher, ok := node_definition.GetResourceFetcher(resourceType)
	if !ok {
		return nil, fmt.Errorf("Recurso dinâmico não suportado")
	}

	return fetcher(ctx, s.db, &cred, params)
}

func (s *Service) BuildTemplateSuggestions(workflowID, nodeID string) ([]VariableNode, []FunctionDef) {
	variables := []VariableNode{
		{
			Path: "self",
			Type: "object",
			Children: []VariableNode{
				{Path: "self.name", Type: "string"},
			},
		},
		{
			Path: "webhookData",
			Type: "object",
			Children: []VariableNode{
				{Path: "webhookData.body", Type: "object"},
				{Path: "webhookData.headers", Type: "object"},
				{Path: "webhookData.method", Type: "string"},
				{Path: "webhookData.path", Type: "string"},
			},
		},
	}

	if workflowID != "" && nodeID != "" && s.db != nil {
		var workflow model.Workflow
		if err := s.db.First(&workflow, "id = ?", workflowID).Error; err == nil {
			var wv model.WorkflowVersion
			if err := s.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.DraftVersion).Order("created_at DESC").First(&wv).Error; err == nil {
				var snapshot model.WorkflowSnapshot
				if err := json.Unmarshal(wv.Snapshot, &snapshot); err == nil {
					var conns []orchestrator.ConnectionData
					for _, c := range snapshot.Connections {
						conns = append(conns, orchestrator.ConnectionData{
							FromNodeID: c.FromNodeID,
							ToNodeID:   c.ToNodeID,
						})
					}

					predecessors := getPredecessors(nodeID, conns)

					for _, predID := range predecessors {
						var predNode *model.Node
						for i, n := range snapshot.Nodes {
							if n.ID == predID {
								predNode = &snapshot.Nodes[i]
								break
							}
						}

						if predNode != nil {
							if predNode.Type == "HTTP_REQUEST" {
								varName := "httpRequest"
								if val, exists := predNode.Data["variableName"]; exists && val != "" {
									if strVal, ok := val.(string); ok && strVal != "" {
										varName = strVal
									}
								}
								variables = append(variables, VariableNode{
									Path: varName,
									Type: "object",
									Children: []VariableNode{
										{Path: varName + ".status", Type: "number"},
										{Path: varName + ".data", Type: "object"},
										{Path: varName + ".headers", Type: "object"},
									},
								})
							} else {
								varName := ""
								if val, exists := predNode.Data["variableName"]; exists && val != "" {
									if strVal, ok := val.(string); ok && strVal != "" {
										varName = strVal
									}
								}
								if varName != "" {
									variables = append(variables, VariableNode{
										Path: varName,
										Type: "object",
									})
								}
							}
						}
					}
				}
			}
		}
	}

	functions := []FunctionDef{
		{Name: "toUpperCase", Signature: "toUpperCase(str)", Description: "Converte uma string para maiúsculas"},
		{Name: "toLowerCase", Signature: "toLowerCase(str)", Description: "Converte uma string para minúsculas"},
		{Name: "trim", Signature: "trim(str)", Description: "Remove espaços em branco no início e fim"},
		{Name: "now", Signature: "now()", Description: "Retorna a data e hora atual em ISO 8601"},
		{Name: "formatDate", Signature: "formatDate(date, format)", Description: "Formata uma data conforme o formato especificado"},
		{Name: "uuid", Signature: "uuid()", Description: "Gera um identificador único universal (UUID v4)"},
		{Name: "jsonParse", Signature: "jsonParse(jsonStr)", Description: "Faz parse de uma string JSON para objeto"},
		{Name: "jsonStringify", Signature: "jsonStringify(obj)", Description: "Converte um objeto para string JSON formatada"},
		{Name: "length", Signature: "length(arrOrStr)", Description: "Retorna o tamanho de uma string ou array"},
	}

	return variables, functions
}

func getPredecessors(nodeID string, connections []orchestrator.ConnectionData) []string {
	var predecessors []string
	visited := make(map[string]bool)

	var queue []string
	for _, conn := range connections {
		if conn.ToNodeID == nodeID {
			queue = append(queue, conn.FromNodeID)
			visited[conn.FromNodeID] = true
		}
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		predecessors = append(predecessors, curr)

		for _, conn := range connections {
			if conn.ToNodeID == curr && !visited[conn.FromNodeID] {
				visited[conn.FromNodeID] = true
				queue = append(queue, conn.FromNodeID)
			}
		}
	}

	return predecessors
}
