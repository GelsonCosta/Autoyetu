package node_definition

import (
	"context"
	"fmt"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
)

// ResourceFetcher é a função que busca opções dinâmicas na API externa
type ResourceFetcher func(ctx context.Context, db *gorm.DB, credential *model.Credential, params map[string]any) ([]OptionValue, error)

var resourceRegistry = struct {
	mu       sync.RWMutex
	fetchers map[string]ResourceFetcher
}{
	fetchers: make(map[string]ResourceFetcher),
}

// RegisterResourceFetcher registra uma função de busca para um tipo de recurso
func RegisterResourceFetcher(resourceType string, fetcher ResourceFetcher) {
	resourceRegistry.mu.Lock()
	defer resourceRegistry.mu.Unlock()
	resourceRegistry.fetchers[resourceType] = fetcher
}

// GetResourceFetcher obtém a função de busca
func GetResourceFetcher(resourceType string) (ResourceFetcher, bool) {
	resourceRegistry.mu.RLock()
	defer resourceRegistry.mu.RUnlock()
	fetcher, ok := resourceRegistry.fetchers[resourceType]
	return fetcher, ok
}

// ResourceTypes returns the registered resource types, so callers can tell "no options available"
// apart from "this integration does not expose dynamic options".
func ResourceTypes() []string {
	resourceRegistry.mu.RLock()
	defer resourceRegistry.mu.RUnlock()

	types := make([]string, 0, len(resourceRegistry.fetchers))
	for resourceType := range resourceRegistry.fetchers {
		types = append(types, resourceType)
	}
	return types
}

// FetchResourceOptions resolves a dynamic option list for a workspace credential.
//
// It is the single implementation behind both the editor endpoint (/node-types/resources) and the
// copilot's get_field_options tool, so the values the AI sees are exactly the ones the user would
// pick from in the panel.
func FetchResourceOptions(
	ctx context.Context,
	db *gorm.DB,
	workspaceID string,
	resourceType string,
	credentialID string,
	params map[string]any,
) ([]OptionValue, error) {
	if db == nil {
		return nil, fmt.Errorf("base de dados não configurada")
	}
	if credentialID == "" {
		return nil, fmt.Errorf("é preciso indicar a credencial do workspace")
	}

	var credential model.Credential
	if err := db.WithContext(ctx).
		Where("id = ? AND workspace_id = ?", credentialID, workspaceID).
		First(&credential).Error; err != nil {
		return nil, fmt.Errorf("credencial não encontrada neste workspace")
	}

	fetcher, ok := GetResourceFetcher(resourceType)
	if !ok {
		return nil, fmt.Errorf("o recurso dinâmico '%s' não é suportado", resourceType)
	}

	return fetcher(ctx, db, &credential, params)
}
