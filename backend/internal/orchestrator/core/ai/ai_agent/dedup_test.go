package ai_agent_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestResolveConnectedTools_DeduplicationAndNameUniqueness(t *testing.T) {
	// Recreate the exact scenario reported by the user:
	// 1. Google Drive: Search Files and Folders (in params.Context AND params.InputItems[0])
	// 2. Google Drive: Download File (in params.InputItems[1])
	// 3. Google Gmail MCP with 7 tools (in params.InputItems[5])

	sharedTool1 := map[string]any{
		"ai_tool_definition": map[string]any{
			"nodeId":         "03f3828e-55f5-480e-bbb3-50a2951c8e8f",
			"type":           "action",
			"name":           "Google Drive: Search Files and Folders",
			"description":    "Executa a ação 'Google Drive: Search Files and Folders' autonomamente.",
			"targetNodeType": "GOOGLE_DRIVE_SEARCH",
			"nodeData": map[string]any{
				"isTool": true,
				"name":   "Google Drive: Search Files and Folders",
			},
		},
	}

	sharedTool2 := map[string]any{
		"ai_tool_definition": map[string]any{
			"nodeId":         "70c8b77e-004e-4f88-8067-ed88d7e95dff",
			"type":           "action",
			"name":           "Google Drive: Download File",
			"description":    "Executa a ação 'Google Drive: Download File' autonomamente.",
			"targetNodeType": "GOOGLE_DRIVE_DOWNLOAD_FILE",
			"nodeData": map[string]any{
				"isTool": true,
				"name":   "Google Drive: Download File",
			},
		},
	}

	mcpGmailTool := map[string]any{
		"ai_tool_definition": map[string]any{
			"nodeId":   "d7970160-2ba7-4091-a08b-4917582995c2",
			"type":     "mcp",
			"provider": "google_gmail",
			"tools": []any{
				map[string]any{
					"name":        "gmail_search_messages",
					"description": "Pesquisa mensagens de e-mail no Gmail",
					"inputSchema": map[string]any{
						"type":       "object",
						"properties": map[string]any{"query": map[string]any{"type": "string"}},
					},
				},
				map[string]any{
					"name":        "gmail_read_message",
					"description": "Lê uma mensagem específica",
					"inputSchema": map[string]any{
						"type":       "object",
						"properties": map[string]any{"messageId": map[string]any{"type": "string"}},
					},
				},
			},
		},
	}

	params := orchestrator.ExecutorParams{
		NodeID: "agent-1",
		// Context has json = sharedTool1 and ai_tool_definition = sharedTool1 (just like engine_execution does)
		Context: map[string]any{
			"ai_tool_definition": sharedTool1["ai_tool_definition"],
			"json":               sharedTool1,
		},
		InputItems: []map[string]any{
			sharedTool1,
			sharedTool2,
			{"ai_model": map[string]any{"provider": "deepseek"}},
			{"ai_memory_definition": map[string]any{"type": "window"}},
			{"$json": map[string]any{}},
			mcpGmailTool,
		},
	}

	tools := ai_agent.ResolveConnectedTools(params)

	// Should contain:
	// 1: Google Drive: Search Files and Folders
	// 2: Google Drive: Download File
	// 3: gmail_search_messages
	// 4: gmail_read_message
	// Exactly 4 tools, NO duplicate for Google Drive Search!
	if len(tools) != 4 {
		t.Fatalf("expected exactly 4 unique tools, got %d", len(tools))
	}

	// Verify that OpenAI tool schemas have unique function names
	seenNames := make(map[string]bool)
	for _, tool := range tools {
		schema := ai_agent.BuildOpenAIToolSchema(tool)
		fn := schema["function"].(map[string]any)
		name := fn["name"].(string)

		if seenNames[name] {
			t.Errorf("duplicate tool function name found in OpenAI schema: '%s'", name)
		}
		seenNames[name] = true
	}

	// Verify that Gemini tool schemas also have unique function names
	seenGemini := make(map[string]bool)
	for _, tool := range tools {
		schema := ai_agent.BuildGeminiToolSchema(tool)
		name := schema["name"].(string)

		if seenGemini[name] {
			t.Errorf("duplicate tool function name found in Gemini schema: '%s'", name)
		}
		seenGemini[name] = true
	}
}

func TestResolveConnectedTools_NameCollisionDisambiguation(t *testing.T) {
	// Two different nodes having the same name
	toolA := map[string]any{
		"ai_tool_definition": map[string]any{
			"nodeId":         "node-a",
			"type":           "action",
			"name":           "Search Files",
			"targetNodeType": "SEARCH_FILES_A",
		},
	}
	toolB := map[string]any{
		"ai_tool_definition": map[string]any{
			"nodeId":         "node-b",
			"type":           "action",
			"name":           "Search Files",
			"targetNodeType": "SEARCH_FILES_B",
		},
	}

	params := orchestrator.ExecutorParams{
		InputItems: []map[string]any{toolA, toolB},
	}

	tools := ai_agent.ResolveConnectedTools(params)
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}

	if tools[0].Name == tools[1].Name {
		t.Fatalf("expected disambiguated names, but both have '%s'", tools[0].Name)
	}

	if tools[0].Name != "Search_Files" {
		t.Errorf("expected first tool to be Search_Files, got %s", tools[0].Name)
	}
	if tools[1].Name != "Search_Files_2" {
		t.Errorf("expected second tool to be Search_Files_2, got %s", tools[1].Name)
	}
}
