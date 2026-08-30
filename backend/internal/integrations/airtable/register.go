package airtable

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Airtable triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = airtableIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (2)
	r.Register(GetOnRecordCreatedDescriptor(icon), ExecuteOnRecordCreated)
	r.Register(GetOnRecordUpdatedDescriptor(icon), ExecuteOnRecordUpdated)

	// Record Actions (6)
	r.Register(GetCreateRecordDescriptor(icon), ExecuteCreateRecord)
	r.Register(GetUpdateRecordDescriptor(icon), ExecuteUpdateRecord)
	r.Register(GetGetRecordDescriptor(icon), ExecuteGetRecord)
	r.Register(GetSearchRecordsDescriptor(icon), ExecuteSearchRecords)
	r.Register(GetDeleteRecordDescriptor(icon), ExecuteDeleteRecord)
	r.Register(GetBatchCreateRecordsDescriptor(icon), ExecuteBatchCreateRecords)
}
