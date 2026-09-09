package notion

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Notion triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = notionIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (2)
	r.Register(GetOnDatabaseItemCreatedDescriptor(icon), ExecuteOnDatabaseItemCreated)
	r.Register(GetOnDatabaseItemUpdatedDescriptor(icon), ExecuteOnDatabaseItemUpdated)

	// Database Actions (4)
	r.Register(GetQueryDatabaseDescriptor(icon), ExecuteQueryDatabase)
	r.Register(GetGetDatabaseDescriptor(icon), ExecuteGetDatabase)
	r.Register(GetCreateDatabaseItemDescriptor(icon), ExecuteCreateDatabaseItem)
	r.Register(GetUpdateDatabaseItemDescriptor(icon), ExecuteUpdateDatabaseItem)

	// Page Actions (4)
	r.Register(GetCreatePageDescriptor(icon), ExecuteCreatePage)
	r.Register(GetGetPageDescriptor(icon), ExecuteGetPage)
	r.Register(GetArchivePageDescriptor(icon), ExecuteArchivePage)
	r.Register(GetSearchDescriptor(icon), ExecuteSearch)

	// Block Actions (2)
	r.Register(GetAppendBlockChildrenDescriptor(icon), ExecuteAppendBlockChildren)
	r.Register(GetGetBlockChildrenDescriptor(icon), ExecuteGetBlockChildren)

	// AI Agent Tool (MCP)
	NotionMCPDescriptor.Icon = icon
	r.Register(NotionMCPDescriptor, ExecuteNotionMCPTool)
}
