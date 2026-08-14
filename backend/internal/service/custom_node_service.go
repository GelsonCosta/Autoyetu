package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeService struct {
	db       *gorm.DB
	registry *node_definition.NodeRegistry
	engine   *orchestrator.Engine
}

func NewCustomNodeService(db *gorm.DB, registry *node_definition.NodeRegistry, engine *orchestrator.Engine) *CustomNodeService {
	return &CustomNodeService{
		db:       db,
		registry: registry,
		engine:   engine,
	}
}

// GenerateNodeType generates a clean unique type name for native or custom nodes
func (s *CustomNodeService) GenerateNodeType(name string, isNative bool, isTrigger bool, requestedType string) string {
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
func (s *CustomNodeService) NotifyNodeUpdate(action string, cn model.CustomNode) {
	if redis.Client == nil {
		return
	}
	payload := map[string]any{
		"action":      action,
		"custom_node": cn,
	}
	b, _ := json.Marshal(payload)
	redis.Client.Publish(context.Background(), "custom_nodes:update", b)
}

// InvalidateEngineNode invalidates local memory cache in the current process
func (s *CustomNodeService) InvalidateEngineNode(nodeType string) {
	s.registry.UnregisterCustom(nodeType)
	s.engine.InvalidateCustomNode(nodeType)
}
