package slack

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. SLACK SEND MESSAGE ===

func GetSendMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_SEND_MESSAGE",
		DisplayName:    "Slack - Enviar Mensagem",
		Description:    "Envia uma mensagem em um canal com suporte a formatação, blocks e respostas em thread.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Texto da Mensagem",
				Name:        "text",
				Type:        "string",
				Required:    true,
				Placeholder: "Olá equipe! 🚀 ou {{ $json.message }}",
				Description: "Texto principal da mensagem (suporta formatação Markdown do Slack).",
			},
			{
				DisplayName: "Thread Timestamp (Opcional)",
				Name:        "threadTs",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: 1600000000.123456 ou {{ $json.ts }}",
				Description: "Timestamp da mensagem mãe caso deseje responder em thread.",
			},
			{
				DisplayName: "Block Kit JSON (Opcional)",
				Name:        "blocksJson",
				Type:        "json",
				Required:    false,
				Placeholder: `[{"type": "section", "text": {"type": "mrkdwn", "text": "Alerta!"}}]`,
				Description: "Blocos visuais ricos da Slack Block Kit UI.",
			},
			VariableNameProperty("slackSendMessage"),
		},
	}
}

func ExecuteSendMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)
	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}

	textRaw, _ := params.Data["text"].(string)
	// A blank variable would reach the channel unnoticed; the reporter leaves a trace of what came out
	// empty without changing the message.
	messageReporter := template.NewReporter()
	text := messageReporter.Render(textRaw, params.Context)
	messageReporter.LogMissing("Slack Send Message", params.NodeID)

	bodyMap := map[string]any{
		"channel": channelID,
		"text":    text,
	}

	if threadTsRaw, ok := params.Data["threadTs"].(string); ok && strings.TrimSpace(threadTsRaw) != "" {
		renderedTs, _ := template.Render(threadTsRaw, params.Context)
		if renderedTs != "" {
			bodyMap["thread_ts"] = strings.TrimSpace(renderedTs)
		}
	}

	if blocksRaw, ok := params.Data["blocksJson"]; ok && blocksRaw != nil {
		switch b := blocksRaw.(type) {
		case string:
			if strings.TrimSpace(b) != "" {
				renderedJSON, _ := template.Render(b, params.Context)
				var parsed any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					bodyMap["blocks"] = parsed
				}
			}
		case []any:
			bodyMap["blocks"] = b
		}
	}

	respBytes, err := slackRequest(ctx, token, "/chat.postMessage", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackSendMessage"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 2. SLACK SEND DIRECT MESSAGE (DM) ===

func GetSendDirectMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_SEND_DIRECT_MESSAGE",
		DisplayName:    "Slack - Enviar Mensagem Direta (DM)",
		Description:    "Envia uma mensagem privada para um usuário específico no Slack.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Usuário de Destino",
				Name:        "userId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do usuário (ex: U1234567890)",
				Description: "O usuário do Slack que receberá a mensagem privada.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "slack_users",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Texto da Mensagem",
				Name:        "text",
				Type:        "string",
				Required:    true,
				Placeholder: "Mensagem privada...",
				Description: "Conteúdo da mensagem direta.",
			},
			VariableNameProperty("slackSendDM"),
		},
	}
}

func ExecuteSendDirectMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	userIDRaw, _ := params.Data["userId"].(string)
	userID, _ := template.Render(userIDRaw, params.Context)
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("userId é obrigatório")
	}

	textRaw, _ := params.Data["text"].(string)
	text, _ := template.Render(textRaw, params.Context)

	// 1. Open conversation / DM channel with user
	openRespBytes, err := slackRequest(ctx, token, "/conversations.open", false, nil, map[string]any{
		"users": userID,
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir conversa direta com o usuário: %w", err)
	}

	var openResp struct {
		Channel struct {
			ID string `json:"id"`
		} `json:"channel"`
	}
	_ = json.Unmarshal(openRespBytes, &openResp)
	dmChannelID := openResp.Channel.ID
	if dmChannelID == "" {
		dmChannelID = userID
	}

	// 2. Post message into DM channel
	respBytes, err := slackRequest(ctx, token, "/chat.postMessage", false, nil, map[string]any{
		"channel": dmChannelID,
		"text":    text,
	})
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackSendDM"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 3. SLACK SEND EPHEMERAL MESSAGE ===

func GetSendEphemeralMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_SEND_EPHEMERAL_MESSAGE",
		DisplayName:    "Slack - Enviar Mensagem Temporária",
		Description:    "Envia uma mensagem visível apenas para o usuário selecionado dentro do canal.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Usuário de Destino",
				Name:        "userId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do usuário (ex: U1234567890)",
				Description: "O usuário que visualizará a mensagem efêmera.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "slack_users",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Texto da Mensagem",
				Name:        "text",
				Type:        "string",
				Required:    true,
				Placeholder: "Apenas você pode ver isso...",
				Description: "Conteúdo da mensagem efêmera.",
			},
			VariableNameProperty("slackSendEphemeral"),
		},
	}
}

func ExecuteSendEphemeralMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	userIDRaw, _ := params.Data["userId"].(string)
	userID, _ := template.Render(userIDRaw, params.Context)
	userID = strings.TrimSpace(userID)

	if channelID == "" || userID == "" {
		return nil, fmt.Errorf("channelId e userId são obrigatórios")
	}

	textRaw, _ := params.Data["text"].(string)
	text, _ := template.Render(textRaw, params.Context)

	bodyMap := map[string]any{
		"channel": channelID,
		"user":    userID,
		"text":    text,
	}

	respBytes, err := slackRequest(ctx, token, "/chat.postEphemeral", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackSendEphemeral"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 4. SLACK UPDATE MESSAGE ===

func GetUpdateMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_UPDATE_MESSAGE",
		DisplayName:    "Slack - Atualizar Mensagem",
		Description:    "Edita o conteúdo de uma mensagem já enviada anteriormente.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Timestamp da Mensagem (ts)",
				Name:        "ts",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 1600000000.123456 ou {{ $json.ts }}",
				Description: "Timestamp exato da mensagem que será atualizada.",
			},
			{
				DisplayName: "Novo Texto da Mensagem",
				Name:        "text",
				Type:        "string",
				Required:    true,
				Placeholder: "Texto atualizado...",
				Description: "Novo conteúdo da mensagem.",
			},
			VariableNameProperty("slackUpdateMessage"),
		},
	}
}

func ExecuteUpdateMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	tsRaw, _ := params.Data["ts"].(string)
	ts, _ := template.Render(tsRaw, params.Context)
	ts = strings.TrimSpace(ts)

	if channelID == "" || ts == "" {
		return nil, fmt.Errorf("channelId e ts são obrigatórios")
	}

	textRaw, _ := params.Data["text"].(string)
	text, _ := template.Render(textRaw, params.Context)

	bodyMap := map[string]any{
		"channel": channelID,
		"ts":      ts,
		"text":    text,
	}

	respBytes, err := slackRequest(ctx, token, "/chat.update", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackUpdateMessage"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 5. SLACK DELETE MESSAGE ===

func GetDeleteMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_DELETE_MESSAGE",
		DisplayName:    "Slack - Apagar Mensagem",
		Description:    "Remove uma mensagem enviada em um canal do Slack.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Timestamp da Mensagem (ts)",
				Name:        "ts",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 1600000000.123456 ou {{ $json.ts }}",
				Description: "Timestamp da mensagem a ser excluída.",
			},
			VariableNameProperty("slackDeleteMessage"),
		},
	}
}

func ExecuteDeleteMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	tsRaw, _ := params.Data["ts"].(string)
	ts, _ := template.Render(tsRaw, params.Context)
	ts = strings.TrimSpace(ts)

	if channelID == "" || ts == "" {
		return nil, fmt.Errorf("channelId e ts são obrigatórios")
	}

	bodyMap := map[string]any{
		"channel": channelID,
		"ts":      ts,
	}

	respBytes, err := slackRequest(ctx, token, "/chat.delete", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackDeleteMessage"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 6. SLACK ADD REACTION ===

func GetAddReactionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_ADD_REACTION",
		DisplayName:    "Slack - Adicionar Reação",
		Description:    "Adiciona um emoji de reação a uma mensagem específica.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Timestamp da Mensagem (ts)",
				Name:        "timestamp",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 1600000000.123456 ou {{ $json.ts }}",
				Description: "Timestamp da mensagem que receberá a reação.",
			},
			{
				DisplayName: "Nome do Emoji",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "thumbsup ou white_check_mark (sem os dois pontos)",
				Description: "Nome do emoji do Slack para reagir.",
			},
			VariableNameProperty("slackAddReaction"),
		},
	}
}

func ExecuteAddReaction(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	timestampRaw, _ := params.Data["timestamp"].(string)
	timestamp, _ := template.Render(timestampRaw, params.Context)
	timestamp = strings.TrimSpace(timestamp)

	nameRaw, _ := params.Data["name"].(string)
	emojiName, _ := template.Render(nameRaw, params.Context)
	emojiName = strings.TrimSpace(strings.Trim(emojiName, ":"))

	if channelID == "" || timestamp == "" || emojiName == "" {
		return nil, fmt.Errorf("channelId, timestamp e name são obrigatórios")
	}

	bodyMap := map[string]any{
		"channel":   channelID,
		"timestamp": timestamp,
		"name":      emojiName,
	}

	respBytes, err := slackRequest(ctx, token, "/reactions.add", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackAddReaction"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 7. SLACK GET MESSAGE / THREAD ===

func GetGetMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_GET_MESSAGE",
		DisplayName:    "Slack - Obter Mensagem / Thread",
		Description:    "Obtém os detalhes de uma mensagem e respostas de sua conversa em thread.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_messages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Timestamp da Mensagem (ts)",
				Name:        "ts",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 1600000000.123456 ou {{ $json.ts }}",
				Description: "Timestamp da mensagem mãe ou individual.",
			},
			VariableNameProperty("slackGetMessage"),
		},
	}
}

func ExecuteGetMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	tsRaw, _ := params.Data["ts"].(string)
	ts, _ := template.Render(tsRaw, params.Context)
	ts = strings.TrimSpace(ts)

	if channelID == "" || ts == "" {
		return nil, fmt.Errorf("channelId e ts são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("channel", channelID)
	queryParams.Set("ts", ts)

	respBytes, err := slackRequest(ctx, token, "/conversations.replies", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackGetMessage"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
