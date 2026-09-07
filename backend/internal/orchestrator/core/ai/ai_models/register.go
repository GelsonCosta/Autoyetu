package ai_models

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	openaiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg"
	nvidiaIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
	deepseekIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/deepseek/default.svg"
	customAiIconDefault = "cpu"
)

// RegisterWithIcons registers all AI Chat Model nodes (OpenAI, Gemini, DeepSeek, Nvidia, Custom/Local)
func RegisterWithIcons(r *node_definition.NodeRegistry, openaiIcon, geminiIcon string, optionalDeepSeekIcon ...string) {
	if openaiIcon == "" {
		openaiIcon = openaiIconDefault
	}
	if geminiIcon == "" {
		geminiIcon = geminiIconDefault
	}
	deepseekIcon := deepseekIconDefault
	if len(optionalDeepSeekIcon) > 0 && optionalDeepSeekIcon[0] != "" {
		deepseekIcon = optionalDeepSeekIcon[0]
	}

	r.Register(GetOpenAIChatModelDescriptor(openaiIcon), ExecuteOpenAIChatModel)
	r.Register(GetGeminiChatModelDescriptor(geminiIcon), ExecuteGeminiChatModel)
	r.Register(GetDeepSeekChatModelDescriptor(deepseekIcon), ExecuteDeepSeekChatModel)
	r.Register(GetNvidiaChatModelDescriptor(nvidiaIconDefault), ExecuteNvidiaChatModel)
	r.Register(GetCustomOpenAIChatModelDescriptor(customAiIconDefault), ExecuteCustomOpenAIChatModel)
}
