package ai_embeddings

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	embeddingsIconDefault = "sparkles"
	openaiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-gemini/default.svg"
	nvidiaIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
)

// RegisterWithIcon registers all Embeddings Model nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = embeddingsIconDefault
	}

	r.Register(GetOpenAIEmbeddingsDescriptor(openaiIconDefault), ExecuteOpenAIEmbeddings)
	r.Register(GetGeminiEmbeddingsDescriptor(geminiIconDefault), ExecuteGeminiEmbeddings)
	r.Register(GetNvidiaEmbeddingsDescriptor(nvidiaIconDefault), ExecuteNvidiaEmbeddings)
	r.Register(GetCustomOpenAIEmbeddingsDescriptor(icon), ExecuteCustomOpenAIEmbeddings)
}
