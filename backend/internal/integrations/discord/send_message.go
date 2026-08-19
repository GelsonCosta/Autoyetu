package discord

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Message Action
// -----------------------------------------------------------------------------

func GetSendMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_SEND_MESSAGE",
		DisplayName:    "Discord: Send a Message",
		Description:    "Envia uma mensagem de texto, embeds ou anexos de arquivo para um canal do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "message", "send", "text", "embed"},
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
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "Olá! Notificação automática do sistema Autoyetu.",
				Description: "Texto principal da mensagem a enviar.",
			},
			{
				DisplayName: "Embed Title (Opcional)",
				Name:        "embedTitle",
				Type:        "string",
				Placeholder: "Alerta do Sistema",
			},
			{
				DisplayName: "Embed Description (Opcional)",
				Name:        "embedDescription",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "Detalhes do evento ocorrido...",
			},
			{
				DisplayName: "Embed Color (Hex Int)",
				Name:        "embedColor",
				Type:        "number",
				Default:     5814783,
				Description: "Cor decimal da barra lateral do Embed (ex: 5814783 para azul Discord Blurple).",
			},
			{
				DisplayName: "Attachment from $binary (Opcional)",
				Name:        "binaryPropertyName",
				Type:        "string",
				Placeholder: "data",
				Description: "Nome do campo em $binary contendo arquivo a anexar na mensagem.",
			},
			VariableNameProperty("sendMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Message Action
// -----------------------------------------------------------------------------

func ExecuteSendMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	content, _ := template.Render(getString(params.Data, "content", ""), params.Context)
	embedTitle, _ := template.Render(getString(params.Data, "embedTitle", ""), params.Context)
	embedDesc, _ := template.Render(getString(params.Data, "embedDescription", ""), params.Context)
	embedColor := int(getFloat(params.Data, "embedColor", 5814783))
	binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendMessage")

	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}

	payloadObj := make(map[string]any)
	if content != "" {
		payloadObj["content"] = content
	}

	if embedTitle != "" || embedDesc != "" {
		embed := map[string]any{
			"color": embedColor,
		}
		if embedTitle != "" {
			embed["title"] = embedTitle
		}
		if embedDesc != "" {
			embed["description"] = embedDesc
		}
		payloadObj["embeds"] = []map[string]any{embed}
	}

	// If sending binary attachment
	if binaryProp != "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
			if rawBin, exists := binMap[binaryProp]; exists {
				binBytes, _ := json.Marshal(rawBin)
				var binObj storage.BinaryObject
				_ = json.Unmarshal(binBytes, &binObj)

				if adapter := storage.GetDefaultAdapter(); adapter != nil && binObj.StoragePath != "" {
					fileReader, err := adapter.Read(ctx, binObj.StoragePath)
					if err == nil {
						defer fileReader.Close()
						payloadJSON, _ := json.Marshal(payloadObj)
						fileName := binObj.FileName
						if fileName == "" {
							fileName = "attachment.bin"
						}
						respBytes, err := discordMultipartUpload(ctx, token, fmt.Sprintf("/channels/%s/messages", channelID), string(payloadJSON), fileName, fileReader)
						if err != nil {
							return nil, err
						}
						var res map[string]any
						_ = json.Unmarshal(respBytes, &res)
						return orchestrator.WorkflowContext{varName: res}, nil
					}
				}
			}
		}
	}

	respBytes, err := discordRequest(ctx, token, "POST", fmt.Sprintf("/channels/%s/messages", channelID), payloadObj)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
