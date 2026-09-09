package google_gmail

import "github.com/gelsoncosta/autoyetu/internal/node_definition"

// Register registers all 26 Google Gmail actions and 1 trigger in the central NodeRegistry
func Register(r *node_definition.NodeRegistry) {
	// ── Trigger (App Triggers -> Google Gmail) ───────────────────
	r.Register(GmailTriggerDescriptor, GmailTriggerExecutor)

	// ── Message Actions (9) ──────────────────────────────────────
	r.Register(SendEmailDescriptor, SendEmailExecutor)
	r.Register(ReplyEmailDescriptor, ReplyEmailExecutor)
	r.Register(GetMessageDescriptor, GetMessageExecutor)
	r.Register(GetManyMessagesDescriptor, GetManyMessagesExecutor)
	r.Register(DeleteMessageDescriptor, DeleteMessageExecutor)
	r.Register(MarkAsReadDescriptor, MarkAsReadExecutor)
	r.Register(MarkAsUnreadDescriptor, MarkAsUnreadExecutor)
	r.Register(AddLabelMessageDescriptor, AddLabelMessageExecutor)
	r.Register(RemoveLabelMessageDescriptor, RemoveLabelMessageExecutor)

	// ── Draft Actions (4) ────────────────────────────────────────
	r.Register(CreateDraftDescriptor, CreateDraftExecutor)
	r.Register(GetDraftDescriptor, GetDraftExecutor)
	r.Register(GetManyDraftsDescriptor, GetManyDraftsExecutor)
	r.Register(DeleteDraftDescriptor, DeleteDraftExecutor)

	// ── Attachment Actions (1) ───────────────────────────────────
	r.Register(GetAttachmentDescriptor, GetAttachmentExecutor)

	// ── Label Actions (5) ────────────────────────────────────────
	r.Register(CreateLabelDescriptor, CreateLabelExecutor)
	r.Register(GetLabelDescriptor, GetLabelExecutor)
	r.Register(GetManyLabelsDescriptor, GetManyLabelsExecutor)
	r.Register(UpdateLabelDescriptor, UpdateLabelExecutor)
	r.Register(DeleteLabelDescriptor, DeleteLabelExecutor)

	// ── Thread Actions (7) ───────────────────────────────────────
	r.Register(GetThreadDescriptor, GetThreadExecutor)
	r.Register(GetManyThreadsDescriptor, GetManyThreadsExecutor)
	r.Register(DeleteThreadDescriptor, DeleteThreadExecutor)
	r.Register(AddLabelThreadDescriptor, AddLabelThreadExecutor)
	r.Register(RemoveLabelThreadDescriptor, RemoveLabelThreadExecutor)
	r.Register(TrashThreadDescriptor, TrashThreadExecutor)
	r.Register(UntrashThreadDescriptor, UntrashThreadExecutor)

	// ── AI Agent Tool (MCP) ──────────────────────────────────────
	r.Register(GmailMCPDescriptor, ExecuteGmailMCPTool)

	// ── Dynamic Resource Loaders ─────────────────────────────────
	RegisterResources()
}

// SetIcon updates the icon URL for all Gmail node descriptors at runtime
func SetIcon(icon string) {
	if icon == "" {
		return
	}
	GmailMCPDescriptor.Icon = icon
	GmailTriggerDescriptor.Icon = icon
	SendEmailDescriptor.Icon = icon
	ReplyEmailDescriptor.Icon = icon
	GetMessageDescriptor.Icon = icon
	GetManyMessagesDescriptor.Icon = icon
	DeleteMessageDescriptor.Icon = icon
	MarkAsReadDescriptor.Icon = icon
	MarkAsUnreadDescriptor.Icon = icon
	AddLabelMessageDescriptor.Icon = icon
	RemoveLabelMessageDescriptor.Icon = icon
	CreateDraftDescriptor.Icon = icon
	GetDraftDescriptor.Icon = icon
	GetManyDraftsDescriptor.Icon = icon
	DeleteDraftDescriptor.Icon = icon
	GetAttachmentDescriptor.Icon = icon
	CreateLabelDescriptor.Icon = icon
	GetLabelDescriptor.Icon = icon
	GetManyLabelsDescriptor.Icon = icon
	UpdateLabelDescriptor.Icon = icon
	DeleteLabelDescriptor.Icon = icon
	GetThreadDescriptor.Icon = icon
	GetManyThreadsDescriptor.Icon = icon
	DeleteThreadDescriptor.Icon = icon
	AddLabelThreadDescriptor.Icon = icon
	RemoveLabelThreadDescriptor.Icon = icon
	TrashThreadDescriptor.Icon = icon
	UntrashThreadDescriptor.Icon = icon
}

// RegisterWithIcon sets the custom icon and registers all Gmail nodes in NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon != "" {
		SetIcon(icon)
	}
	Register(r)
}
