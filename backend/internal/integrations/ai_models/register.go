package ai_models

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	openaiIconDefault    = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault    = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-gemini/default.svg"
	anthropicIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/anthropic/default.svg"
	nvidiaIconDefault    = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
	customAiIconDefault  = "cpu"
)

// RegisterWithIcons registers all AI Chat Model nodes
func RegisterWithIcons(r *node_definition.NodeRegistry, openaiIcon, geminiIcon, anthropicIcon string) {
	if openaiIcon == "" {
		openaiIcon = openaiIconDefault
	}
	if geminiIcon == "" {
		geminiIcon = geminiIconDefault
	}
	if anthropicIcon == "" {
		anthropicIcon = anthropicIconDefault
	}

	r.Register(GetOpenAIChatModelDescriptor(openaiIcon), ExecuteOpenAIChatModel)
	r.Register(GetGeminiChatModelDescriptor(geminiIcon), ExecuteGeminiChatModel)
	r.Register(GetAnthropicChatModelDescriptor(anthropicIcon), ExecuteAnthropicChatModel)
	r.Register(GetNvidiaChatModelDescriptor(nvidiaIconDefault), ExecuteNvidiaChatModel)
	r.Register(GetCustomOpenAIChatModelDescriptor(customAiIconDefault), ExecuteCustomOpenAIChatModel)
}
