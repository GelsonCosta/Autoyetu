package deepseek

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestDeepSeekDescriptor(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	Register(r, "https://example.com/deepseek.svg")

	desc, ok := r.GetDescriptor("DEEPSEEK")
	if !ok {
		t.Fatalf("nó DEEPSEEK não encontrado no registro")
	}

	if desc.Type != "DEEPSEEK" {
		t.Errorf("esperado type DEEPSEEK, obtido %s", desc.Type)
	}

	if desc.Category != "action" {
		t.Errorf("esperado category action, obtido %s", desc.Category)
	}

	if desc.IntegrationID != "deepseek" {
		t.Errorf("esperado integrationId deepseek, obtido %s", desc.IntegrationID)
	}

	// Verificar se a propriedade action contém as 8 ações planejadas
	var actionProp *node_definition.NodeProperty
	for _, prop := range desc.Properties {
		if prop.Name == "action" {
			actionProp = &prop
			break
		}
	}

	if actionProp == nil {
		t.Fatalf("propriedade 'action' não encontrada no descritor")
	}

	expectedActions := map[string]bool{
		"chat":            false,
		"reasoning":       false,
		"structured_json": false,
		"vision":          false,
		"code":            false,
		"summarize":       false,
		"classify":        false,
		"translate":       false,
	}

	for _, opt := range actionProp.Options {
		valStr := opt.Value.(string)
		if _, ok := expectedActions[valStr]; ok {
			expectedActions[valStr] = true
		}
	}

	for act, found := range expectedActions {
		if !found {
			t.Errorf("ação esperada '%s' não encontrada nas opções do nó", act)
		}
	}

	exec, ok := r.GetExecutor("DEEPSEEK")
	if !ok || exec == nil {
		t.Errorf("executor para DEEPSEEK não encontrado ou nulo")
	}
}

func TestDeepSeekChatExecution(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-test-deepseek" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": {"message": "Invalid API key", "code": "invalid_api_key"}}`))
			return
		}

		resp := ChatCompletionResponse{
			ID:    "chatcmpl-test",
			Model: "deepseek-v4-pro",
			Choices: []ChatChoice{
				{
					Index: 0,
					Message: ChatMessage{
						Role:    "assistant",
						Content: "Olá! Como posso ajudar você hoje?",
					},
					FinishReason: "stop",
				},
			},
			Usage: UsageDetails{
				PromptTokens:     10,
				CompletionTokens: 15,
				TotalTokens:      25,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "sk-test-deepseek",
			"action":       "chat",
			"baseUrl":      mockServer.URL,
			"prompt":       "Diga olá",
			"variableName": "myDeepSeek",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteDeepSeek(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteDeepSeek falhou: %v", err)
	}

	if text, ok := outCtx["text"].(string); !ok || text != "Olá! Como posso ajudar você hoje?" {
		t.Errorf("esperado 'Olá! Como posso ajudar você hoje?', obtido: %v", outCtx["text"])
	}

	// Verificar ausência de duplicação e que a engine faz o isolamento sem auto-aninhamento
	if _, ok := outCtx["myDeepSeek"]; ok {
		t.Errorf("saída não deve ser aninhada no executor para evitar dupla recursão no engine")
	}

	// Verificar ausência de referências circulares (deve serializar em JSON perfeitamente)
	if _, jsonErr := json.Marshal(outCtx); jsonErr != nil {
		t.Fatalf("outCtx possui referência circular ou erro de serialização: %v", jsonErr)
	}
}

func TestDeepSeekReasoningExecution(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ChatCompletionResponse{
			ID:    "chatcmpl-reasoning",
			Model: "deepseek-reasoner",
			Choices: []ChatChoice{
				{
					Index: 0,
					Message: ChatMessage{
						Role:             "assistant",
						Content:          "A resposta final é 42.",
						ReasoningContent: "1. Analisando a pergunta sobre o sentido da vida.\n2. Computando a resposta clássica: 42.",
					},
					FinishReason: "stop",
				},
			},
			Usage: UsageDetails{
				PromptTokens:     20,
				CompletionTokens: 50,
				TotalTokens:      70,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":                 "sk-test-deepseek",
			"action":                 "reasoning",
			"baseUrl":                mockServer.URL,
			"prompt":                 "Qual a resposta definitiva?",
			"returnReasoningProcess": true,
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteDeepSeek(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteDeepSeek (reasoning) falhou: %v", err)
	}

	if text, ok := outCtx["text"].(string); !ok || text != "A resposta final é 42." {
		t.Errorf("esperado 'A resposta final é 42.', obtido: %v", outCtx["text"])
	}

	reasoning, ok := outCtx["reasoning"].(string)
	if !ok || reasoning == "" {
		t.Errorf("esperado reasoning preenchido, obtido: %v", outCtx["reasoning"])
	}
}

func TestDeepSeekStructuredJSONExecution(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ChatCompletionResponse{
			ID:    "chatcmpl-json",
			Model: "deepseek-v4-flash",
			Choices: []ChatChoice{
				{
					Index: 0,
					Message: ChatMessage{
						Role:    "assistant",
						Content: "```json\n{\n  \"cliente\": \"Empresa XYZ\",\n  \"total\": 1500.50\n}\n```",
					},
					FinishReason: "stop",
				},
			},
			Usage: UsageDetails{TotalTokens: 40},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":            "sk-test-deepseek",
			"action":            "structured_json",
			"baseUrl":           mockServer.URL,
			"jsonInputText":     "Fatura para Empresa XYZ no valor de 1500.50",
			"jsonSchemaExample": "{\"cliente\": \"string\", \"total\": 0.0}",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteDeepSeek(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteDeepSeek (structured_json) falhou: %v", err)
	}

	// Verificar se extraiu o campo 'cliente' diretamente para o contexto
	if cliente, ok := outCtx["cliente"].(string); !ok || cliente != "Empresa XYZ" {
		t.Errorf("esperado cliente 'Empresa XYZ', obtido: %v", outCtx["cliente"])
	}

	dataMap, ok := outCtx["data"].(map[string]any)
	if !ok || dataMap["total"] != 1500.50 {
		t.Errorf("esperado total 1500.50 em data, obtido: %v", outCtx["data"])
	}
}

func TestDeepSeekCodeExecution(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ChatCompletionResponse{
			ID:    "chatcmpl-code",
			Model: "deepseek-v4-pro",
			Choices: []ChatChoice{
				{
					Index: 0,
					Message: ChatMessage{
						Role:    "assistant",
						Content: "Aqui está o código solicitado:\n\n```python\ndef calcular_total(itens):\n    return sum(i['preco'] for i in itens)\n```",
					},
					FinishReason: "stop",
				},
			},
			Usage: UsageDetails{TotalTokens: 55},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "sk-test-deepseek",
			"action":       "code",
			"baseUrl":      mockServer.URL,
			"codeTask":     "generate",
			"codeLanguage": "Python",
			"codeInput":    "Função para somar preços de uma lista de itens",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteDeepSeek(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteDeepSeek (code) falhou: %v", err)
	}

	code, ok := outCtx["code"].(string)
	if !ok || code == "" {
		t.Errorf("esperado bloco de código extraído, obtido: %v", outCtx["code"])
	}

	if outCtx["language"] != "Python" {
		t.Errorf("esperado linguagem Python, obtido: %v", outCtx["language"])
	}
}

