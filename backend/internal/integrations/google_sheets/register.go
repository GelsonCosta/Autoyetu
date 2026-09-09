package google_sheets

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Google Sheets triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = sheetsIcon
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (3)
	r.Register(GetOnRowAddedDescriptor(icon), ExecuteOnRowAdded)
	r.Register(GetOnRowUpdatedDescriptor(icon), ExecuteOnRowUpdated)
	r.Register(GetOnRowAddedOrUpdatedDescriptor(icon), ExecuteOnRowAddedOrUpdated)

	// Actions (11)
	r.Register(GetAppendRowDescriptor(icon), ExecuteAppendRow)
	r.Register(GetUpdateRowDescriptor(icon), ExecuteUpdateRow)
	r.Register(GetUpsertRowDescriptor(icon), ExecuteUpsertRow)
	r.Register(GetGetRowsDescriptor(icon), ExecuteGetRows)
	r.Register(GetDeleteRowDescriptor(icon), ExecuteDeleteRow)
	r.Register(GetClearSheetDescriptor(icon), ExecuteClearSheet)
	r.Register(GetCreateSheetDescriptor(icon), ExecuteCreateSheet)
	r.Register(GetDeleteSheetDescriptor(icon), ExecuteDeleteSheet)
	r.Register(GetCreateSpreadsheetDescriptor(icon), ExecuteCreateSpreadsheet)
	r.Register(GetFindRowsDescriptor(icon), ExecuteFindRows)

	// AI Agent Tool (MCP)
	SheetsMCPDescriptor.Icon = icon
	r.Register(SheetsMCPDescriptor, ExecuteSheetsMCPTool)
}
