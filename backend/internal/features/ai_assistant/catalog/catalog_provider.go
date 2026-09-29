package catalog

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// CatalogProvider implements domain.ICatalogProvider
type CatalogProvider struct {
	mu sync.RWMutex

	// Caches are invalidated automatically through node_definition.RegistryRevision(), which changes
	// whenever the catalog is modified (custom nodes created, updated or removed).
	descriptors map[string]cachedDescriptors
	summaries   map[string]cachedSummary
}

type cachedDescriptors struct {
	revision    uint64
	descriptors []node_definition.NodeDescriptor
}

type cachedSummary struct {
	revision uint64
	summary  string
}

var _ domain.ICatalogProvider = (*CatalogProvider)(nil)

// NewCatalogProvider creates a new CatalogProvider instance
func NewCatalogProvider() *CatalogProvider {
	return &CatalogProvider{
		descriptors: make(map[string]cachedDescriptors),
		summaries:   make(map[string]cachedSummary),
	}
}

// descriptorsForWorkspace returns the workspace catalog, reusing the previous result while the
// registry revision is unchanged.
func (cp *CatalogProvider) descriptorsForWorkspace(workspaceID string) []node_definition.NodeDescriptor {
	revision := node_definition.RegistryRevision()

	cp.mu.RLock()
	entry, ok := cp.descriptors[workspaceID]
	cp.mu.RUnlock()
	if ok && entry.revision == revision {
		return entry.descriptors
	}

	descriptors := node_definition.GetGlobalRegistryDescriptors(workspaceID)

	cp.mu.Lock()
	cp.descriptors[workspaceID] = cachedDescriptors{revision: revision, descriptors: descriptors}
	cp.mu.Unlock()

	return descriptors
}

// IsValidNodeType checks whether a node type is recognized in the global registry
func (cp *CatalogProvider) IsValidNodeType(nodeType string, workspaceID string) bool {
	return node_definition.IsTypeAllowed(nodeType, workspaceID)
}

// GetSummarizedCatalog generates a complete summary of all available nodes
func (cp *CatalogProvider) GetSummarizedCatalog(workspaceID string) (string, error) {
	revision := node_definition.RegistryRevision()

	cp.mu.RLock()
	entry, ok := cp.summaries[workspaceID]
	cp.mu.RUnlock()
	if ok && entry.revision == revision {
		return entry.summary, nil
	}

	summary := formatCatalogOutput(cp.descriptorsForWorkspace(workspaceID))

	cp.mu.Lock()
	cp.summaries[workspaceID] = cachedSummary{revision: revision, summary: summary}
	cp.mu.Unlock()

	return summary, nil
}

// GetRelevantCatalog dynamically retrieves token-optimized nodes matching the user query
func (cp *CatalogProvider) GetRelevantCatalog(
	workspaceID string,
	query string,
) (string, []node_definition.NodeDescriptor, error) {
	descriptors := cp.descriptorsForWorkspace(workspaceID)

	// 1. Core nodes that are always included in the prompt
	alwaysIncluded := map[string]bool{
		"MANUAL_TRIGGER":   true,
		"WEBHOOK_TRIGGER":  true,
		"SCHEDULE_TRIGGER": true,
		"IF":               true,
		"SWITCH":           true,
		"LOOP":             true,
		"LOOP_OVER_ITEMS":  true,
		"MERGE":            true,
		"AGGREGATE":        true,
		"FILTER":           true,
		"HTTP_REQUEST":     true,
		"CUSTOM_CODE":      true,
		"CODE":             true,
		"AI_AGENT":         true,
	}

	// 2. Score candidate nodes based on query semantics & keywords
	type scoredNode struct {
		desc  node_definition.NodeDescriptor
		score float64
	}

	q := strings.ToLower(query)
	words := strings.Fields(q)

	synonyms := map[string][]string{
		"sheets":   {"planilha", "excel", "tabela", "sheets", "linha", "sheet", "csv"},
		"slack":    {"slack", "canal", "notificar", "notificacao", "alerta", "mensagem"},
		"gmail":    {"email", "gmail", "correio", "mensagem", "inbox", "mail"},
		"notion":   {"notion", "pagina", "database", "tabela", "workspace"},
		"telegram": {"telegram", "bot", "chat"},
		"whatsapp": {"whatsapp", "zap", "zapzap", "conversa"},
		"discord":  {"discord", "guild", "servidor"},
		"http":     {"api", "requisicao", "endpoint", "rest", "webhook", "post", "get"},
		"ai":       {"agente", "ia", "inteligencia", "modelo", "deepseek", "gemini", "openai", "memoria", "tool", "ferramenta"},
	}

	var candidates []scoredNode
	for _, d := range descriptors {
		if d.ComingSoon {
			continue
		}
		if alwaysIncluded[d.Type] {
			continue
		}

		score := 0.0
		haystack := strings.ToLower(fmt.Sprintf("%s %s %s %s %s %s",
			d.Type, d.DisplayName, d.Description, d.Category, d.RootCategoryID, strings.Join(d.Tags, " ")))

		// Exact matches in haystack
		if strings.Contains(haystack, q) {
			score += 15.0
		}

		// Word matches
		for _, w := range words {
			if len(w) >= 3 && strings.Contains(haystack, w) {
				score += 3.0
			}
		}

		// Synonym expansions
		for key, terms := range synonyms {
			hasQueryTerm := false
			for _, term := range terms {
				if strings.Contains(q, term) {
					hasQueryTerm = true
					break
				}
			}
			if hasQueryTerm && strings.Contains(haystack, key) {
				score += 8.0
			}
		}

		candidates = append(candidates, scoredNode{desc: d, score: score})
	}

	// Sort candidates by score descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	// Pick top candidates (max 10 to keep prompt lean)
	selectedMap := make(map[string]bool)
	var finalDescriptors []node_definition.NodeDescriptor

	// First, add all always-included nodes
	for _, d := range descriptors {
		if alwaysIncluded[d.Type] && !selectedMap[d.Type] {
			selectedMap[d.Type] = true
			finalDescriptors = append(finalDescriptors, d)
		}
	}

	// Then add highest scoring candidates
	topK := 10
	count := 0
	for _, c := range candidates {
		if count >= topK {
			break
		}
		// If score is > 0, or if we have fewer than 6 nodes, include
		if c.score > 0 || count < 4 {
			if !selectedMap[c.desc.Type] {
				selectedMap[c.desc.Type] = true
				finalDescriptors = append(finalDescriptors, c.desc)
				count++
			}
		}
	}

	summary := formatCatalogOutput(finalDescriptors)
	return summary, finalDescriptors, nil
}

func formatCatalogOutput(descriptors []node_definition.NodeDescriptor) string {
	var b strings.Builder
	b.WriteString("### RELEVANT AUTOYETU NODE CATALOG:\n\n")

	triggers := make([]node_definition.NodeDescriptor, 0)
	actions := make([]node_definition.NodeDescriptor, 0)
	controlFlow := make([]node_definition.NodeDescriptor, 0)
	aiCore := make([]node_definition.NodeDescriptor, 0)
	aiSubNodes := make([]node_definition.NodeDescriptor, 0)

	for _, d := range descriptors {
		if d.ComingSoon {
			continue
		}

		if d.Category == "trigger" || strings.Contains(d.Type, "TRIGGER") {
			triggers = append(triggers, d)
		} else if d.Type == "AI_AGENT" {
			aiCore = append(aiCore, d)
		} else if isAISubNode(d) {
			aiSubNodes = append(aiSubNodes, d)
		} else if d.Type == "IF" || d.Type == "SWITCH" || d.Type == "LOOP" || d.Type == "CODE" || d.Type == "CUSTOM_CODE" || d.Type == "EXPR_TRANSFORM" {
			controlFlow = append(controlFlow, d)
		} else {
			actions = append(actions, d)
		}
	}

	if len(triggers) > 0 {
		b.WriteString("#### 1. TRIGGERS (Every workflow must begin with 1 trigger node):\n")
		for _, t := range triggers {
			formatDescriptorCompact(&b, t)
		}
	}

	if len(controlFlow) > 0 {
		b.WriteString("\n#### 2. FLOW CONTROL & TRANSFORMATION (The IF node branches with 'true' and 'false' outputs):\n")
		for _, cf := range controlFlow {
			formatDescriptorCompact(&b, cf)
		}
	}

	if len(aiCore) > 0 {
		b.WriteString("\n#### 3. AI AGENT & MULTI-AGENT (Core Agents):\n")
		for _, ac := range aiCore {
			formatDescriptorCompact(&b, ac)
		}
	}

	if len(aiSubNodes) > 0 {
		b.WriteString("\n#### 4. AI SUB-NODES (Models, Memory, Tools connected to AI_AGENT):\n")
		for _, asn := range aiSubNodes {
			formatDescriptorCompact(&b, asn)
		}
	}

	if len(actions) > 0 {
		b.WriteString("\n#### 5. ACTIONS & INTEGRATIONS:\n")
		for _, a := range actions {
			formatDescriptorCompact(&b, a)
		}
	}

	return b.String()
}

func isAISubNode(d node_definition.NodeDescriptor) bool {
	t := d.Type
	return strings.HasSuffix(t, "_CHAT_MODEL") ||
		strings.HasPrefix(t, "AI_MODEL_") ||
		strings.HasPrefix(t, "AI_MEMORY_") ||
		strings.HasPrefix(t, "AI_TOOL_MCP_") ||
		strings.HasPrefix(t, "AI_VECTOR_STORE_") ||
		strings.HasPrefix(t, "AI_EMBEDDINGS_") ||
		strings.HasPrefix(t, "AI_DOCUMENT_LOADER_") ||
		d.RootCategoryID == "ai_models" ||
		d.RootCategoryID == "ai_memory" ||
		d.RootCategoryID == "ai_tools" ||
		d.IntegrationID == "ai_models" ||
		d.IntegrationID == "ai_memory"
}

func formatDescriptorCompact(b *strings.Builder, d node_definition.NodeDescriptor) {
	inPorts := make([]string, 0, len(d.Inputs))
	for _, p := range d.Inputs {
		inPorts = append(inPorts, fmt.Sprintf("%s(%s)", p.Name, p.Type))
	}
	outPorts := make([]string, 0, len(d.Outputs))
	for _, p := range d.Outputs {
		outPorts = append(outPorts, fmt.Sprintf("%s(%s)", p.Name, p.Type))
	}

	reqProps := make([]string, 0)
	for _, prop := range d.Properties {
		if prop.Required && prop.Name != "variableName" && prop.Name != "aiDescription" {
			reqProps = append(reqProps, prop.Name)
		}
	}

	credList := make([]string, 0, len(d.Credentials))
	for _, c := range d.Credentials {
		credList = append(credList, c.Name)
	}

	b.WriteString(fmt.Sprintf("- **%s** (`%s`): %s | In: [%s] | Out: [%s]",
		d.DisplayName,
		d.Type,
		d.Description,
		strings.Join(inPorts, ", "),
		strings.Join(outPorts, ", "),
	))

	if len(reqProps) > 0 {
		b.WriteString(fmt.Sprintf(" | Required Props: [%s]", strings.Join(reqProps, ", ")))
	}
	if len(credList) > 0 {
		b.WriteString(fmt.Sprintf(" | Accepted Credentials: [%s]", strings.Join(credList, ", ")))
	}
	b.WriteString("\n")
}
