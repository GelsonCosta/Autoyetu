package telegram

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Callback Actions
// -----------------------------------------------------------------------------

func GetAnswerCallbackQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ANSWER_CALLBACK_QUERY",
		DisplayName:    "Telegram: Answer Callback Query",
		Description:    "Envia uma resposta/alerta ao usuário que clicou em um botão inline.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_callback_actions",
		Tags:           []string{"telegram", "callback", "button", "answer", "inline"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Callback Query ID",
				Name:        "callbackQueryId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 ou {{ $json.callback_query.id }}",
				Description: "ID da query de callback recebida no trigger.",
			},
			{
				DisplayName: "Text / Notification",
				Name:        "text",
				Type:        "string",
				Placeholder: "e.g. Opção confirmada com sucesso!",
				Description: "Texto exibido como toast ou alerta para o usuário.",
			},
			{
				DisplayName: "Show Alert",
				Name:        "showAlert",
				Type:        "boolean",
				Default:     false,
				Description: "Se ativado, exibe um modal/alerta em vez de uma notificação simples.",
			},
			VariableNameProperty("answerCallbackQuery"),
		},
	}
}

func GetAnswerInlineQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ANSWER_INLINE_QUERY",
		DisplayName:    "Telegram: Answer Inline Query",
		Description:    "Responde a uma busca/consulta inline enviada por um usuário no Telegram com uma lista de resultados.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_callback_actions",
		Tags:           []string{"telegram", "inline", "query", "answer"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Inline Query ID",
				Name:        "inlineQueryId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. {{ $json.inline_query.id }}",
			},
			{
				DisplayName: "Results (JSON Array)",
				Name:        "results",
				Type:        "json",
				Required:    true,
				Placeholder: `[{"type":"article","id":"1","title":"Resultado","input_message_content":{"message_text":"Conteudo"}}]`,
				Description: "Array em formato JSON contendo os InlineQueryResult a exibir.",
			},
			VariableNameProperty("answerInlineQuery"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Callback Actions
// -----------------------------------------------------------------------------

func ExecuteAnswerCallbackQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	cbID, _ := template.Render(getString(params.Data, "callbackQueryId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	showAlert := getBool(params.Data, "showAlert", false)
	varName := getString(params.Data, "variableName", "answerCallbackQuery")

	if cbID == "" {
		return nil, fmt.Errorf("callbackQueryId é obrigatório")
	}

	body := map[string]any{
		"callback_query_id": cbID,
		"text":              text,
		"show_alert":        showAlert,
	}

	respBytes, err := telegramRequest(ctx, token, "answerCallbackQuery", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteAnswerInlineQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	iqID, _ := template.Render(getString(params.Data, "inlineQueryId", ""), params.Context)
	resultsRaw := params.Data["results"]
	varName := getString(params.Data, "variableName", "answerInlineQuery")

	if iqID == "" {
		return nil, fmt.Errorf("inlineQueryId é obrigatório")
	}

	var results any
	if str, ok := resultsRaw.(string); ok {
		rendered, _ := template.Render(str, params.Context)
		var parsed any
		if err := json.Unmarshal([]byte(rendered), &parsed); err == nil {
			results = parsed
		} else {
			results = []any{}
		}
	} else {
		results = resultsRaw
	}

	body := map[string]any{
		"inline_query_id": iqID,
		"results":         results,
	}

	respBytes, err := telegramRequest(ctx, token, "answerInlineQuery", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
