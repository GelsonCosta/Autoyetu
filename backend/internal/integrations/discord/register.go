package discord

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Discord triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = discordIconDefault
	}

	// ── Triggers (3) ───────────────────────────────────────────────────────────
	r.Register(GetOnMessageDescriptor(icon), ExecuteOnMessage)
	r.Register(GetOnMessageReactionDescriptor(icon), ExecuteOnMessageReaction)
	r.Register(GetOnMemberAddedDescriptor(icon), ExecuteOnMemberAdded)

	// ── Channel Actions (5) ────────────────────────────────────────────────────
	r.Register(GetCreateChannelDescriptor(icon), ExecuteCreateChannel)
	r.Register(GetDeleteChannelDescriptor(icon), ExecuteDeleteChannel)
	r.Register(GetGetChannelDescriptor(icon), ExecuteGetChannel)
	r.Register(GetGetManyChannelsDescriptor(icon), ExecuteGetManyChannels)
	r.Register(GetUpdateChannelDescriptor(icon), ExecuteUpdateChannel)

	// ── Message Actions (6) ────────────────────────────────────────────────────
	r.Register(GetSendMessageDescriptor(icon), ExecuteSendMessage)
	r.Register(GetSendMessageAndWaitDescriptor(icon), ExecuteSendMessageAndWait)
	r.Register(GetGetMessageDescriptor(icon), ExecuteGetMessage)
	r.Register(GetGetManyMessagesDescriptor(icon), ExecuteGetManyMessages)
	r.Register(GetDeleteMessageDescriptor(icon), ExecuteDeleteMessage)
	r.Register(GetReactMessageDescriptor(icon), ExecuteReactMessage)

	// ── Member Actions (3) ─────────────────────────────────────────────────────
	r.Register(GetGetManyMembersDescriptor(icon), ExecuteGetManyMembers)
	r.Register(GetAddRoleToMemberDescriptor(icon), ExecuteAddRoleToMember)
	r.Register(GetRemoveRoleFromMemberDescriptor(icon), ExecuteRemoveRoleFromMember)

	// ── AI Agent Tool (MCP) ───────────────────────────────────────────────────
	DiscordMCPDescriptor.Icon = icon
	r.Register(DiscordMCPDescriptor, ExecuteDiscordMCPTool)
}
