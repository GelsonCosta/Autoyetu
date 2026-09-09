package telegram

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Telegram triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = telegramIconDefault
	}

	// ── Triggers (12) ──────────────────────────────────────────────────────────
	// Message Triggers (5)
	r.Register(GetOnMessageDescriptor(icon), ExecuteOnMessage)
	r.Register(GetOnMessageWebhookDescriptor(icon), ExecuteOnMessageWebhook)
	r.Register(GetOnEditedMessageDescriptor(icon), ExecuteOnEditedMessage)
	r.Register(GetOnChannelPostDescriptor(icon), ExecuteOnChannelPost)
	r.Register(GetOnEditedChannelPostDescriptor(icon), ExecuteOnEditedChannelPost)

	// Interactive Triggers (3)
	r.Register(GetOnCallbackQueryDescriptor(icon), ExecuteOnCallbackQuery)
	r.Register(GetOnInlineQueryDescriptor(icon), ExecuteOnInlineQuery)
	r.Register(GetOnPollChangeDescriptor(icon), ExecuteOnPollChange)

	// Payment & Member Triggers (4)
	r.Register(GetOnPreCheckoutQueryDescriptor(icon), ExecuteOnPreCheckoutQuery)
	r.Register(GetOnShippingQueryDescriptor(icon), ExecuteOnShippingQuery)
	r.Register(GetOnMyChatMemberDescriptor(icon), ExecuteOnMyChatMember)
	r.Register(GetOnChatJoinRequestDescriptor(icon), ExecuteOnChatJoinRequest)

	// ── Actions (27) ───────────────────────────────────────────────────────────
	// Chat Info Actions (3)
	r.Register(GetGetChatDescriptor(icon), ExecuteGetChat)
	r.Register(GetGetChatMemberDescriptor(icon), ExecuteGetChatMember)
	r.Register(GetGetChatAdministratorsDescriptor(icon), ExecuteGetChatAdministrators)

	// Chat Management Actions (5)
	r.Register(GetLeaveChatDescriptor(icon), ExecuteLeaveChat)
	r.Register(GetSetChatDescriptionDescriptor(icon), ExecuteSetChatDescription)
	r.Register(GetSetChatTitleDescriptor(icon), ExecuteSetChatTitle)
	r.Register(GetSetWebhookDescriptor(icon), ExecuteSetWebhook)
	r.Register(GetDeleteWebhookDescriptor(icon), ExecuteDeleteWebhook)

	// Callback Actions (2)
	r.Register(GetAnswerCallbackQueryDescriptor(icon), ExecuteAnswerCallbackQuery)
	r.Register(GetAnswerInlineQueryDescriptor(icon), ExecuteAnswerInlineQuery)

	// File Actions (1)
	r.Register(GetGetFileDescriptor(icon), ExecuteGetFile)

	// Text Message Actions (4)
	r.Register(GetSendMessageDescriptor(icon), ExecuteSendMessage)
	r.Register(GetStreamAIMessageDescriptor(icon), ExecuteStreamAIMessage)
	r.Register(GetSendAndWaitDescriptor(icon), ExecuteSendAndWait)
	r.Register(GetSendMessageDraftDescriptor(icon), ExecuteSendMessageDraft)

	// Rich Message & Chat Actions (3)
	r.Register(GetSendRichMessageDescriptor(icon), ExecuteSendRichMessage)
	r.Register(GetSendRichMessageDraftDescriptor(icon), ExecuteSendRichMessageDraft)
	r.Register(GetSendChatActionDescriptor(icon), ExecuteSendChatAction)

	// Edit, Delete, Pin Actions (4)
	r.Register(GetEditMessageTextDescriptor(icon), ExecuteEditMessageText)
	r.Register(GetDeleteMessageDescriptor(icon), ExecuteDeleteMessage)
	r.Register(GetPinMessageDescriptor(icon), ExecutePinMessage)
	r.Register(GetUnpinMessageDescriptor(icon), ExecuteUnpinMessage)

	// Media Actions (8)
	r.Register(GetSendPhotoDescriptor(icon), ExecuteSendPhoto)
	r.Register(GetSendAudioDescriptor(icon), ExecuteSendAudio)
	r.Register(GetSendVideoDescriptor(icon), ExecuteSendVideo)
	r.Register(GetSendAnimationDescriptor(icon), ExecuteSendAnimation)
	r.Register(GetSendDocumentDescriptor(icon), ExecuteSendDocument)
	r.Register(GetSendStickerDescriptor(icon), ExecuteSendSticker)
	r.Register(GetSendLocationDescriptor(icon), ExecuteSendLocation)
	r.Register(GetSendMediaGroupDescriptor(icon), ExecuteSendMediaGroup)

	// AI Agent Tool (MCP)
	TelegramMCPDescriptor.Icon = icon
	r.Register(TelegramMCPDescriptor, ExecuteTelegramMCPTool)
}
