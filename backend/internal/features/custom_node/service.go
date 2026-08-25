package custom_node

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db       *gorm.DB
	registry *node_definition.NodeRegistry
	engine   *orchestrator.Engine
}

func NewService(db *gorm.DB, registry *node_definition.NodeRegistry, engine *orchestrator.Engine) *Service {
	s := &Service{
		db:       db,
		registry: registry,
		engine:   engine,
	}
	s.LoadAllCustomNodes()
	return s
}

func (s *Service) LoadAllCustomNodes() {
	var customNodes []model.CustomNode
	if err := s.db.Unscoped().Find(&customNodes).Error; err == nil {
		for _, cn := range customNodes {
			if cn.DeletedAt.Valid {
				s.RegisterCustomNodeExecutorOnly(cn)
			} else {
				s.RegisterCustomNode(cn)
			}
		}
	}
}

// GenerateNodeType generates a clean unique type name for native or custom nodes
func (s *Service) GenerateNodeType(name string, isNative bool, isTrigger bool, requestedType string) string {
	slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(name, "_"))
	if slug == "" {
		slug = "NODE"
	}
	shortID := strings.ToUpper(uuid.New().String()[:8])

	if isNative {
		targetType := requestedType
		if isTrigger && !strings.Contains(targetType, "TRIGGER") {
			targetType += "_TRIGGER"
		}
		if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || s.registry.IsBuiltin(targetType) {
			return fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
		}
		if !strings.HasPrefix(targetType, "NATIVE_") {
			return "NATIVE_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
		}
		return targetType
	}

	targetType := requestedType
	if isTrigger && !strings.Contains(targetType, "TRIGGER") {
		targetType += "_TRIGGER"
	}
	if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || s.registry.IsBuiltin(targetType) {
		return fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
	}
	if !strings.HasPrefix(targetType, "CUSTOM_") {
		return "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
	}
	return targetType
}

// NotifyNodeUpdate broadcasts a hot-reload event to all workers via Redis PubSub
func (s *Service) NotifyNodeUpdate(action string, cn model.CustomNode) {
	if redis.Client == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"action":      action,
		"custom_node": cn,
	})
	redis.PublishCustomNodeUpdate(context.Background(), payload)
}

// InvalidateEngineNode invalidates local memory cache in the current process
func (s *Service) InvalidateEngineNode(nodeType string) {
	s.registry.UnregisterCustom(nodeType)
	if s.engine != nil {
		s.engine.InvalidateCustomNode(nodeType)
	}
}

func (s *Service) RegisterCustomNodeExecutorOnly(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	targetType := desc.Type
	if targetType == "" {
		targetType = string(cn.Type)
	}
	if !cn.IsNative && !strings.HasPrefix(targetType, "CUSTOM_") && targetType != "" {
		targetType = "CUSTOM_" + targetType
	}

	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	var exec orchestrator.Executor
	switch cn.Type {
	case model.CustomNodeExpr:
		exec = executors.NewExprTransformExecutor(bConfig)
	case model.CustomNodeCode:
		exec = executors.NewCustomCodeExecutor(bConfig)
	default:
		exec = executors.NewCustomHTTPExecutor(bConfig)
	}
	if s.engine != nil && targetType != "" {
		s.engine.Register(targetType, exec)
	}
}

func (s *Service) RegisterCustomNode(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	if cn.Name != "" {
		desc.DisplayName = cn.Name
	}
	if cn.ActiveVersion > 0 {
		desc.Version = cn.ActiveVersion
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
		desc.IsCustom = false
		desc.WorkspaceID = ""
		if desc.RootCategoryID == "" {
			desc.RootCategoryID = "action"
		}
	}

	if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
		desc.IntegrationID = cn.IntegrationID
		if desc.IntegrationID == "" || desc.IntegrationID == "custom_integration" || desc.IntegrationID == "custom" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			if cn.IsNative {
				desc.IntegrationID = slug
			} else {
				desc.IntegrationID = "custom_" + slug
			}
		}
	}
	if desc.GroupID == "" {
		desc.GroupID = cn.GroupID
		if desc.GroupID == "" {
			if cn.IsNative {
				desc.GroupID = desc.IntegrationID + "_actions"
			} else {
				desc.GroupID = desc.IntegrationID + "_custom_actions"
			}
		}
	}
	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	exec := BuildExecutor(cn.Type, bConfig)
	if cn.ActiveVersion > 0 {
		s.registry.RegisterCustom(desc, exec)
	} else {
		s.registry.UnregisterCustom(desc.Type)
	}
	if s.engine != nil {
		s.engine.InvalidateCustomNode(desc.Type)
	}

	var pubVersions []model.CustomNodeVersion
	s.db.Where("custom_node_id = ? AND status = ?", cn.ID, model.CustomNodeVersionPublished).Find(&pubVersions)
	for _, pv := range pubVersions {
		var pDesc node_definition.NodeDescriptor
		pb, _ := json.Marshal(pv.Descriptor)
		_ = json.Unmarshal(pb, &pDesc)
		pDesc.Version = pv.Version

		pDesc.Type = desc.Type
		pDesc.IsCustom = !cn.IsNative
		pDesc.WorkspaceID = cn.WorkspaceID

		pvConfig, _ := json.Marshal(pv.ExecutionConfig)
		pvExec := BuildExecutor(cn.Type, pvConfig)

		s.registry.RegisterCustom(pDesc, pvExec)
		if s.engine != nil && pDesc.Type != "" {
			versionKey := fmt.Sprintf("%s:v%d", pDesc.Type, pv.Version)
			s.engine.Register(versionKey, pvExec)
		}
	}
}

func BuildExecutor(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
	sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
	switch sType {
	case "CODE":
		return executors.NewCustomCodeExecutor(config)
	case "EXPR":
		return executors.NewExprTransformExecutor(config)
	case "WEBHOOK":
		return executors.NewCustomWebhookTriggerExecutor(config)
	case "POLLING":
		return executors.NewCustomPollingTriggerExecutor(config)
	default:
		return executors.NewCustomHTTPExecutor(config)
	}
}

func EnsureCustomNodeProperties(desc *node_definition.NodeDescriptor, nodeName string) {
	if desc == nil {
		return
	}
	hasVarName := false
	for _, p := range desc.Properties {
		if p.Name == "variableName" {
			hasVarName = true
			break
		}
	}
	if !hasVarName {
		varNameDefault := ToCamelCase(nodeName)
		if varNameDefault == "" {
			varNameDefault = "customNode"
		}
		varNameProp := node_definition.NodeProperty{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     varNameDefault,
			Placeholder: "e.g. " + varNameDefault,
			Description: fmt.Sprintf("Reference output in context: {{%s.property}}", varNameDefault),
		}
		desc.Properties = append([]node_definition.NodeProperty{varNameProp}, desc.Properties...)
	}
}

func ToCamelCase(str string) string {
	if str == "" {
		return ""
	}
	words := regexp.MustCompile(`[^a-zA-Z0-9]+`).Split(str, -1)
	var res strings.Builder
	for _, w := range words {
		if w == "" {
			continue
		}
		wLower := strings.ToLower(w)
		if res.Len() == 0 {
			res.WriteString(wLower)
		} else {
			res.WriteString(strings.ToUpper(wLower[:1]))
			res.WriteString(wLower[1:])
		}
	}
	return res.String()
}
