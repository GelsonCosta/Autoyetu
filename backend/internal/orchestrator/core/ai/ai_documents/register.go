package ai_documents

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	docIconDefault      = "file-text"
	splitterIconDefault = "scissors"
)

// RegisterWithIcon registers all AI Document nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = docIconDefault
	}

	r.Register(GetDocumentLoaderDescriptor(icon), ExecuteDocumentLoader)
	r.Register(GetTextSplitterDescriptor(splitterIconDefault), ExecuteTextSplitter)
}
