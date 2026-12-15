package core

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
)

// Register registers all platform core nodes (Triggers, Flow Logic, Code Sandbox, Data Transforms)
func Register(r *node_definition.NodeRegistry) {
	// Triggers
	r.Register(node_definition.ManualTriggerDescriptor, executors.ManualTrigger)
	r.Register(node_definition.WebhookTriggerDescriptor, executors.WebhookTrigger)
	r.Register(node_definition.PollingTriggerDescriptor, executors.PollingTrigger)
	r.Register(node_definition.CronTriggerDescriptor, executors.CronTrigger)
	// These two live next to the other builtins in node_definition.RegisterBuiltinNodes; they were
	// missing from this list, so production never registered them: the editor could not render
	// "Called by Agent" as a trigger and the engine had no executor for it.
	node_definition.RegisterChatTrigger(r)
	node_definition.RegisterCalledByAgentTrigger(r)

	// Core Actions
	r.Register(node_definition.HTTPRequestDescriptor, executors.HTTPRequest)
	r.Register(node_definition.CallWorkflowDescriptor, executors.CallWorkflowExecutor)
	r.Register(node_definition.WaitNodeDescriptor, executors.WaitExecutor)
	node_definition.RegisterRespondToWebhookNode(r)

	// Data Transformations & Flow Control
	r.Register(node_definition.IfNodeDescriptor, executors.IfExecutor)
	r.Register(node_definition.SwitchNodeDescriptor, executors.SwitchExecutor)
	r.Register(node_definition.LoopNodeDescriptor, executors.LoopExecutor)
	r.Register(node_definition.LoopOverItemsNodeDescriptor, executors.LoopItemsExecutor)
	r.Register(node_definition.MergeNodeDescriptor, executors.MergeExecutor)
	r.Register(node_definition.EditFieldsNodeDescriptor, executors.EditFieldsExecutor)
	r.Register(node_definition.FilterNodeDescriptor, executors.FilterExecutor)
	r.Register(node_definition.AggregateNodeDescriptor, executors.AggregateExecutor)
	r.Register(node_definition.SortNodeDescriptor, executors.SortExecutor)
	r.Register(node_definition.LimitNodeDescriptor, executors.LimitExecutor)
	r.Register(node_definition.RemoveDuplicatesNodeDescriptor, executors.RemoveDuplicatesExecutor)
	r.Register(node_definition.DateTimeNodeDescriptor, executors.DateTimeExecutor)

	// Crypto & Signatures
	r.Register(node_definition.CryptoHashDescriptor, executors.CryptoHashExecutor)
	r.Register(node_definition.CryptoHMACDescriptor, executors.CryptoHMACExecutor)
	r.Register(node_definition.CryptoJWTSignDescriptor, executors.CryptoJWTSignExecutor)
	r.Register(node_definition.CryptoJWTVerifyDescriptor, executors.CryptoJWTVerifyExecutor)

	// XML
	r.Register(node_definition.XMLParseDescriptor, executors.XMLParseExecutor)
	r.Register(node_definition.XMLBuildDescriptor, executors.XMLBuildExecutor)

	// CSV
	r.Register(node_definition.CSVParseDescriptor, executors.CSVParseExecutor)
	r.Register(node_definition.CSVBuildDescriptor, executors.CSVBuildExecutor)

	// Excel
	r.Register(node_definition.XLSXReadDescriptor, executors.XLSXReadExecutor)
	r.Register(node_definition.XLSXBuildDescriptor, executors.XLSXBuildExecutor)

	// PDF
	r.Register(node_definition.PDFGenerateDescriptor, executors.PDFGenerateExecutor)

	// RSS
	r.Register(node_definition.RSSReadDescriptor, executors.RSSReadExecutor)
	r.Register(node_definition.RSSTriggerDescriptor, executors.RSSTriggerExecutor)

	// Transferência de ficheiros
	r.Register(node_definition.SFTPListDescriptor, executors.SFTPListExecutor)
	r.Register(node_definition.SFTPDownloadDescriptor, executors.SFTPDownloadExecutor)
	r.Register(node_definition.SFTPUploadDescriptor, executors.SFTPUploadExecutor)
	r.Register(node_definition.FTPListDescriptor, executors.FTPListExecutor)
	r.Register(node_definition.FTPDownloadDescriptor, executors.FTPDownloadExecutor)
	r.Register(node_definition.FTPUploadDescriptor, executors.FTPUploadExecutor)

	// Utilitários de fluxo
	r.Register(node_definition.NoOpDescriptor, executors.NoOpExecutor)
	r.Register(node_definition.StopAndErrorDescriptor, executors.StopAndErrorExecutor)
	r.Register(node_definition.SplitOutDescriptor, executors.SplitOutExecutor)

	// Code Sandbox & Aggregation
	node_definition.RegisterCodeNode(r)
	node_definition.RegisterCollectNode(r)

	// Human Review
	r.Register(node_definition.WaitApprovalDescriptor, executors.WaitApprovalExecutor)

	// Coming Soon
	r.RegisterComingSoon(node_definition.GoogleFormTriggerDescriptor)
}
