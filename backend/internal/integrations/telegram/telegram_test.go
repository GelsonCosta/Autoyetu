package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestTelegramWebhookTriggerDescriptor(t *testing.T) {
	desc := GetOnMessageWebhookDescriptor("icon.svg")
	if desc.Type != "TELEGRAM_ON_MESSAGE_WEBHOOK" {
		t.Errorf("esperado TELEGRAM_ON_MESSAGE_WEBHOOK, obtido %s", desc.Type)
	}
	if desc.TriggerType != "webhook" {
		t.Errorf("esperado triggerType webhook, obtido %s", desc.TriggerType)
	}
	if !desc.IsTrigger {
		t.Errorf("esperado IsTrigger=true")
	}
}

func TestTelegramWebhookTriggerExecution(t *testing.T) {
	payload := map[string]any{
		"update_id": 12345,
		"message": map[string]any{
			"message_id": 999,
			"text":       "Olá Mundo do Telegram!",
			"chat": map[string]any{
				"id":   int64(987654321),
				"type": "private",
			},
			"from": map[string]any{
				"first_name": "Gelson",
			},
		},
	}

	res, err := ExecuteOnMessageWebhook(context.Background(), orchestrator.ExecutorParams{
		Context: payload,
		Data:    map[string]any{"variableName": "onMessage"},
	})

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if res["text"] != "Olá Mundo do Telegram!" {
		t.Errorf("esperado texto 'Olá Mundo do Telegram!', obtido %v", res["text"])
	}

	if res["chat_id"] != int64(987654321) {
		t.Errorf("esperado chat_id 987654321, obtido %v", res["chat_id"])
	}
}

func TestTelegramWebhookTriggerNestedWebhookBody(t *testing.T) {
	// Simula exatamente o que o AutoYetu envia ao disparar um webhook HTTP real:
	// InitialContext: {"webhook": {"body": {"message": {"chat": {"id": 12345}, "text": "Olá"}}}}
	payload := map[string]any{
		"webhook": map[string]any{
			"body": map[string]any{
				"update_id": 99999,
				"message": map[string]any{
					"message_id": 1,
					"text":       "Mensagem Real do Webhook",
					"chat": map[string]any{
						"id":   float64(888777666),
						"type": "private",
					},
					"from": map[string]any{
						"first_name": "Gelson",
					},
				},
			},
		},
	}

	res, err := ExecuteOnMessageWebhook(context.Background(), orchestrator.ExecutorParams{
		Context: payload,
		Data:    map[string]any{"variableName": "onMessage"},
	})

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if res["text"] != "Mensagem Real do Webhook" {
		t.Errorf("esperado 'Mensagem Real do Webhook', obtido %v", res["text"])
	}

	if res["chatId"] != "888777666" {
		t.Errorf("esperado chatId '888777666', obtido %v", res["chatId"])
	}

	if res["chatIdStr"] != "888777666" {
		t.Errorf("esperado chatIdStr '888777666', obtido %v", res["chatIdStr"])
	}
}

func TestStreamAIMessageDescriptor(t *testing.T) {
	desc := GetStreamAIMessageDescriptor("icon.svg")
	if desc.Type != "TELEGRAM_STREAM_AI_MESSAGE" {
		t.Errorf("esperado TELEGRAM_STREAM_AI_MESSAGE, obtido %s", desc.Type)
	}
	if desc.Category != "action" {
		t.Errorf("esperado action, obtido %s", desc.Category)
	}
	if len(desc.Properties) == 0 {
		t.Errorf("esperado properties não vazio")
	}
}

func TestMarkdownToTelegramHTML(t *testing.T) {
	input := "A extensão territorial de Angola é de **1.246.700 km²** (quilômetros quadrados).\n\nCom essa área, Angola é o **sétimo maior país do continente africano**."
	output := MarkdownToTelegramHTML(input)

	expectedSnippet1 := "<b>1.246.700 km²</b>"
	expectedSnippet2 := "<b>sétimo maior país do continente africano</b>"

	if !strings.Contains(output, expectedSnippet1) {
		t.Errorf("esperado conter %q, obtido %q", expectedSnippet1, output)
	}

	if !strings.Contains(output, expectedSnippet2) {
		t.Errorf("esperado conter %q, obtido %q", expectedSnippet2, output)
	}

	// Testa blocos de código e links
	inputWithCode := "Veja o código:\n```python\nprint('olá')\n```\ne o link [Google](https://google.com)"
	outputCode := MarkdownToTelegramHTML(inputWithCode)

	if !strings.Contains(outputCode, `<pre><code class="language-python">print(&#39;olá&#39;)</code></pre>`) && !strings.Contains(outputCode, `<pre><code class="language-python">print('olá')</code></pre>`) {
		t.Errorf("esperado bloco de código convertido, obtido: %s", outputCode)
	}

	if !strings.Contains(outputCode, `<a href="https://google.com">Google</a>`) {
		t.Errorf("esperado link convertido, obtido: %s", outputCode)
	}
}
