package node_definition

import (
	"context"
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
