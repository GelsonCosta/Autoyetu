package slack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. SLACK GET USER ===

func GetGetUserDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_GET_USER",
		DisplayName:    "Slack - Obter Perfil de Usuário",
		Description:    "Obtém informações e perfil detalhado de um usuário do Slack (email, nome, timezone, avatar).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_users",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Usuário do Slack",
				Name:        "userId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do usuário (ex: U1234567890)",
				Description: "O ID do usuário a ser consultado.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "slack_users",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("slackGetUser"),
		},
	}
}

func ExecuteGetUser(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	queryParams := url.Values{}
	queryParams.Set("user", userID)

	respBytes, err := slackRequest(ctx, token, "/users.info", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackGetUser"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 2. SLACK LIST USERS ===

func GetListUsersDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_LIST_USERS",
		DisplayName:    "Slack - Listar Membros",
		Description:    "Retorna todos os usuários e membros ativos do workspace.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_users",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Limite (Max 200)",
				Name:        "limit",
				Type:        "number",
				Default:     100,
				Required:    false,
				Description: "Quantidade máxima de membros retornados.",
			},
			VariableNameProperty("slackListUsers"),
		},
	}
}

func ExecuteListUsers(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	queryParams := url.Values{}
	if limitRaw, ok := params.Data["limit"].(float64); ok && limitRaw > 0 {
		queryParams.Set("limit", strconv.Itoa(int(limitRaw)))
	} else if limitInt, ok := params.Data["limit"].(int); ok && limitInt > 0 {
		queryParams.Set("limit", strconv.Itoa(limitInt))
	} else {
		queryParams.Set("limit", "100")
	}

	respBytes, err := slackRequest(ctx, token, "/users.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackListUsers"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 3. SLACK SET USER STATUS ===

func GetSetUserStatusDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_SET_USER_STATUS",
		DisplayName:    "Slack - Definir Status de Usuário",
		Description:    "Atualiza o texto de status, emoji e expiração no perfil do usuário.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_users",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Texto de Status",
				Name:        "statusText",
				Type:        "string",
				Required:    true,
				Placeholder: "Em reunião ou Em foco 🎯",
				Description: "Texto exibido no status do perfil.",
			},
			{
				DisplayName: "Emoji de Status",
				Name:        "statusEmoji",
				Type:        "string",
				Default:     ":speech_balloon:",
				Placeholder: ":calendar: ou :dart:",
				Description: "Emoji associado ao status.",
			},
			VariableNameProperty("slackSetStatus"),
		},
	}
}

func ExecuteSetUserStatus(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	statusTextRaw, _ := params.Data["statusText"].(string)
	statusText, _ := template.Render(statusTextRaw, params.Context)

	statusEmojiRaw, _ := params.Data["statusEmoji"].(string)
	statusEmoji, _ := template.Render(statusEmojiRaw, params.Context)
	if statusEmoji == "" {
		statusEmoji = ":speech_balloon:"
	}
	if !strings.HasPrefix(statusEmoji, ":") {
		statusEmoji = ":" + statusEmoji + ":"
	}

	profileMap := map[string]any{
		"status_text":  statusText,
		"status_emoji": statusEmoji,
	}

	bodyMap := map[string]any{
		"profile": profileMap,
	}

	respBytes, err := slackRequest(ctx, token, "/users.profile.set", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackSetStatus"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
