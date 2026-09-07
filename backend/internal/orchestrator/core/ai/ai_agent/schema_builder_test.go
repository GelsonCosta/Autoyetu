package ai_agent_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestBuildOpenAIToolSchema_Code(t *testing.T) {
	tool := ai_agent.ToolDefinition{
		Name: "run_javascript",
		Type: "code",
	}

	schema := ai_agent.BuildOpenAIToolSchema(tool)

	if schema["type"] != "function" {
		t.Fatalf("expected type 'function', got %v", schema["type"])
	}

	fn, ok := schema["function"].(map[string]any)
	if !ok {
		t.Fatalf("expected function object")
	}

	if fn["name"] != "run_javascript" {
		t.Errorf("expected name 'run_javascript', got %v", fn["name"])
	}

	params, ok := fn["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("expected parameters object")
	}

	props, ok := params["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected properties in parameters")
	}

	if _, ok := props["code"]; !ok {
		t.Errorf("expected 'code' property in schema")
	}
	if _, ok := props["args"]; !ok {
		t.Errorf("expected 'args' property in schema")
	}

	req, _ := params["required"].([]string)
	foundCode := false
	for _, r := range req {
		if r == "code" {
			foundCode = true
		}
	}
	if !foundCode {
		t.Errorf("expected 'code' to be required")
	}
}

func TestBuildOpenAIToolSchema_Reflection(t *testing.T) {
	// Register a test descriptor
	reg := node_definition.NewNodeRegistry()
	testNodeType := "TEST_SHEETS_APPEND"
	reg.Register(node_definition.NodeDescriptor{
		Type:        testNodeType,
		DisplayName: "Test Sheets Append",
		Description: "Adiciona linha na planilha",
		Properties: []node_definition.NodeProperty{
			{Name: "credentialId", Type: "credential", Required: true},
			{Name: "spreadsheetId", Type: "string", Required: true, Description: "ID da planilha"},
			{Name: "sheetName", Type: "string", Required: true, Description: "Nome da aba"},
			{Name: "values", Type: "json", Required: true, Description: "Dados da linha"},
			{Name: "variableName", Type: "string", Required: false},
		},
	}, nil)

	// Scenario 1: No properties pre-configured
	tool1 := ai_agent.ToolDefinition{
		Name:       "append_sheet_row",
		TargetNode: testNodeType,
		Type:       "action",
	}

	schema1 := ai_agent.BuildOpenAIToolSchema(tool1)
	fn1 := schema1["function"].(map[string]any)
	params1 := fn1["parameters"].(map[string]any)
	props1 := params1["properties"].(map[string]any)
	req1 := params1["required"].([]string)

	// System properties should be excluded
	if _, ok := props1["credentialId"]; ok {
		t.Errorf("credentialId should not be exposed in tool schema")
	}
	if _, ok := props1["variableName"]; ok {
		t.Errorf("variableName should not be exposed in tool schema")
	}

	// Real properties must exist
	if _, ok := props1["spreadsheetId"]; !ok {
		t.Errorf("expected 'spreadsheetId' in schema")
	}
	if _, ok := props1["sheetName"]; !ok {
		t.Errorf("expected 'sheetName' in schema")
	}
	if _, ok := props1["values"]; !ok {
		t.Errorf("expected 'values' in schema")
	}

	// In Scenario 1, all 3 are required
	if len(req1) != 3 {
		t.Errorf("expected 3 required fields, got %d: %v", len(req1), req1)
	}

	// Scenario 2: spreadsheetId is already configured in canvas
	tool2 := ai_agent.ToolDefinition{
		Name:       "append_sheet_row",
		TargetNode: testNodeType,
		Type:       "action",
		NodeData: map[string]any{
			"spreadsheetId": "1AbCdEf_Planilha_Fixa",
		},
	}

	schema2 := ai_agent.BuildOpenAIToolSchema(tool2)
	fn2 := schema2["function"].(map[string]any)
	params2 := fn2["parameters"].(map[string]any)
	req2 := params2["required"].([]string)

	// spreadsheetId should NOT be in required anymore!
	for _, r := range req2 {
		if r == "spreadsheetId" {
			t.Errorf("spreadsheetId should NOT be required because it is already configured on the canvas")
		}
	}
	// sheetName and values should still be required
	if len(req2) != 2 {
		t.Errorf("expected 2 required fields, got %d: %v", len(req2), req2)
	}
}

func TestBuildGeminiToolSchema(t *testing.T) {
	tool := ai_agent.ToolDefinition{
		Name: "fetch_api",
		Type: "http",
	}

	geminiSchema := ai_agent.BuildGeminiToolSchema(tool)

	if geminiSchema["name"] != "fetch_api" {
		t.Errorf("expected name 'fetch_api', got %v", geminiSchema["name"])
	}

	params, ok := geminiSchema["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("expected parameters object")
	}

	if params["type"] != "OBJECT" {
		t.Errorf("expected uppercase OBJECT type for Gemini, got %v", params["type"])
	}

	props, ok := params["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected properties object")
	}

	urlProp, ok := props["url"].(map[string]any)
	if !ok {
		t.Fatalf("expected url property")
	}

	if urlProp["type"] != "STRING" {
		t.Errorf("expected uppercase STRING type for Gemini url, got %v", urlProp["type"])
	}
}
