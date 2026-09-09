package slack

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Slack triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = slackIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (3)
	r.Register(GetOnMessageDescriptor(icon), ExecuteOnMessage)
	r.Register(GetOnReactionDescriptor(icon), ExecuteOnReaction)
	r.Register(GetOnMemberJoinedDescriptor(icon), ExecuteOnMemberJoined)

	// Message Actions (7)
	r.Register(GetSendMessageDescriptor(icon), ExecuteSendMessage)
	r.Register(GetSendDirectMessageDescriptor(icon), ExecuteSendDirectMessage)
	r.Register(GetSendEphemeralMessageDescriptor(icon), ExecuteSendEphemeralMessage)
	r.Register(GetUpdateMessageDescriptor(icon), ExecuteUpdateMessage)
	r.Register(GetDeleteMessageDescriptor(icon), ExecuteDeleteMessage)
	r.Register(GetAddReactionDescriptor(icon), ExecuteAddReaction)
	r.Register(GetGetMessageDescriptor(icon), ExecuteGetMessage)

	// Channel Actions (4)
	r.Register(GetCreateChannelDescriptor(icon), ExecuteCreateChannel)
	r.Register(GetArchiveChannelDescriptor(icon), ExecuteArchiveChannel)
	r.Register(GetListChannelsDescriptor(icon), ExecuteListChannels)
	r.Register(GetInviteToChannelDescriptor(icon), ExecuteInviteToChannel)

	// User Actions (3)
	r.Register(GetGetUserDescriptor(icon), ExecuteGetUser)
	r.Register(GetListUsersDescriptor(icon), ExecuteListUsers)
	r.Register(GetSetUserStatusDescriptor(icon), ExecuteSetUserStatus)

	// AI Agent Tool (MCP)
	SlackMCPDescriptor.Icon = icon
	r.Register(SlackMCPDescriptor, ExecuteSlackMCPTool)
}
