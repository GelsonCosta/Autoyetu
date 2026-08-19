package ai_vector_stores

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	vectorStoreIconDefault = "database"
	postgresIcon           = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg"
)

// RegisterWithIcon registers all Vector Store nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = vectorStoreIconDefault
	}

	r.Register(GetPGVectorStoreDescriptor(postgresIcon), ExecutePGVectorStore)
	r.Register(GetPineconeStoreDescriptor(icon), ExecutePineconeStore)
	r.Register(GetInMemoryStoreDescriptor(icon), ExecuteInMemoryStore)
}
