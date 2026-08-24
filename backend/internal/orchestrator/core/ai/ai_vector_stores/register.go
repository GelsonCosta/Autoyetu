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
