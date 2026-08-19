package discord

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
// Descriptor for Send Message and Wait Action
// -----------------------------------------------------------------------------

func GetSendMessageAndWaitDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_SEND_AND_WAIT",
		DisplayName:    "Discord: Send Message and Wait for Response",
		Description:    "Envia uma mensagem com botões interativos (Action Row) para o Discord e aguarda interação do usuário.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "message", "buttons", "interactive", "wait"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			{
				DisplayName: "Message Content",
				Name:        "content",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Por favor confirme a execução da ação abaixo:",
			},
			{
				DisplayName: "Buttons (Comma separated, max 5)",
				Name:        "buttons",
				Type:        "string",
				Default:     "Aprovar, Recusar",
				Placeholder: "Aprovar, Recusar",
				Description: "Lista de botões a exibir na linha de ação.",
			},
			VariableNameProperty("sendAndWait"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Message and Wait Action
// -----------------------------------------------------------------------------

func ExecuteSendMessageAndWait(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	content, _ := template.Render(getString(params.Data, "content", ""), params.Context)
	buttonsStr, _ := template.Render(getString(params.Data, "buttons", "Aprovar, Recusar"), params.Context)
	varName := getString(params.Data, "variableName", "sendAndWait")

	if channelID == "" || content == "" {
		return nil, fmt.Errorf("channelId e content são obrigatórios")
	}

	buttons := make([]map[string]any, 0)
	rawParts := strings.Split(buttonsStr, ",")
	for i, p := range rawParts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" && len(buttons) < 5 {
			buttons = append(buttons, map[string]any{
				"type":      2, // Button component
				"style":     1, // Primary Blurple
				"label":     trimmed,
				"custom_id": fmt.Sprintf("btn_%d_%s", i+1, strings.ToLower(trimmed)),
			})
		}
	}

	components := []map[string]any{
		{
			"type":       1, // Action Row
			"components": buttons,
		},
	}

	body := map[string]any{
		"content":    content,
		"components": components,
	}

	respBytes, err := discordRequest(ctx, token, "POST", fmt.Sprintf("/channels/%s/messages", channelID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
