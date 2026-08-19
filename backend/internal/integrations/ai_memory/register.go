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
