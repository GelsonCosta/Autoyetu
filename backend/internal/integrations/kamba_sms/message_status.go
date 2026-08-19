package kamba_sms

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Get Message Delivery Status
// -----------------------------------------------------------------------------

func GetMessageStatusDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "KAMBA_SMS_GET_STATUS",
		DisplayName:    "KambaSMS: Consultar Status de Entrega",
		Description:    "Consulta o status de entrega e o ciclo de vida (lifecycle: queued, sent, delivered) de uma mensagem SMS.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "kamba_sms",
		GroupID:        "kamba_messages",
		Tags:           []string{"kamba", "sms", "status", "entrega", "relatório", "dlr", "lifecycle"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID da Mensagem",
				Name:        "messageId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: msg_123456 ou {{ $json.id }}",
				Description: "Identificador da mensagem retornado no momento do envio.",
			},
			VariableNameProperty("messageStatus"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get Message Delivery Status
// -----------------------------------------------------------------------------

func ExecuteMessageStatus(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da KambaSMS não encontrada na credencial selecionada")
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	varName := getString(params.Data, "variableName", "messageStatus")

	cleanID := strings.TrimSpace(msgID)
	if cleanID == "" {
		return nil, fmt.Errorf("o ID da mensagem é obrigatório")
	}

	path := fmt.Sprintf("/messages/%s", cleanID)
	respBytes, statusCode, err := kambaRequest(ctx, apiKey, "GET", path, nil, nil)
	if err != nil {
		path = fmt.Sprintf("/messages/%s/status", cleanID)
		respBytes, statusCode, err = kambaRequest(ctx, apiKey, "GET", path, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("falha ao consultar status da mensagem: %w", err)
		}
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		respData = map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
		}
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}
