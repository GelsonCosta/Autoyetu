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

// === 1. SLACK CREATE CHANNEL ===

func GetCreateChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_CREATE_CHANNEL",
		DisplayName:    "Slack - Criar Canal",
		Description:    "Cria um novo canal público ou privado no workspace do Slack.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_channels",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Nome do Canal",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: proj-autoyetu ou {{ $json.slug }}",
				Description: "Nome do novo canal (apenas minúsculas, números e hífens).",
			},
			{
				DisplayName: "Canal Privado?",
				Name:        "isPrivate",
				Type:        "boolean",
				Default:     false,
				Required:    false,
				Description: "Se verdadeiro, cria um canal restrito aos convidados.",
			},
			VariableNameProperty("slackCreateChannel"),
		},
	}
}

func ExecuteCreateChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	nameRaw, _ := params.Data["name"].(string)
	name, _ := template.Render(nameRaw, params.Context)
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return nil, fmt.Errorf("name do canal é obrigatório")
	}

	isPrivate := false
	if p, ok := params.Data["isPrivate"].(bool); ok {
		isPrivate = p
	}

	bodyMap := map[string]any{
		"name":       name,
		"is_private": isPrivate,
	}

	respBytes, err := slackRequest(ctx, token, "/conversations.create", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackCreateChannel"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 2. SLACK ARCHIVE CHANNEL ===

func GetArchiveChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_ARCHIVE_CHANNEL",
		DisplayName:    "Slack - Arquivar Canal",
		Description:    "Arquiva um canal existente no workspace do Slack.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_channels",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			VariableNameProperty("slackArchiveChannel"),
		},
	}
}

func ExecuteArchiveChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	bodyMap := map[string]any{
		"channel": channelID,
	}

	respBytes, err := slackRequest(ctx, token, "/conversations.archive", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackArchiveChannel"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 3. SLACK LIST CHANNELS ===

func GetListChannelsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_LIST_CHANNELS",
		DisplayName:    "Slack - Listar Canais",
		Description:    "Retorna a lista de canais públicos e privados do workspace.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_channels",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Tipos de Canal",
				Name:        "types",
				Type:        "string",
				Default:     "public_channel,private_channel",
				Description: "Tipos separados por vírgula (public_channel, private_channel, mpim, im).",
			},
			{
				DisplayName: "Limite (Max 200)",
				Name:        "limit",
				Type:        "number",
				Default:     100,
				Required:    false,
				Description: "Quantidade máxima de canais por requisição.",
			},
			VariableNameProperty("slackListChannels"),
		},
	}
}

func ExecuteListChannels(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	types, _ := params.Data["types"].(string)
	if types == "" {
		types = "public_channel,private_channel"
	}

	queryParams := url.Values{}
	queryParams.Set("types", types)
	queryParams.Set("exclude_archived", "true")

	if limitRaw, ok := params.Data["limit"].(float64); ok && limitRaw > 0 {
		queryParams.Set("limit", strconv.Itoa(int(limitRaw)))
	} else if limitInt, ok := params.Data["limit"].(int); ok && limitInt > 0 {
		queryParams.Set("limit", strconv.Itoa(limitInt))
	} else {
		queryParams.Set("limit", "100")
	}

	respBytes, err := slackRequest(ctx, token, "/conversations.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackListChannels"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// === 4. SLACK INVITE TO CHANNEL ===

func GetInviteToChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_INVITE_TO_CHANNEL",
		DisplayName:    "Slack - Convidar para Canal",
		Description:    "Adiciona um ou mais usuários a um canal no Slack.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "slack",
		GroupID:        "slack_channels",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "IDs dos Usuários",
				Name:        "users",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: U12345678,U87654321 ou {{ $json.userId }}",
				Description: "IDs de um ou mais usuários separados por vírgula.",
			},
			VariableNameProperty("slackInviteChannel"),
		},
	}
}

func ExecuteInviteToChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	channelIDRaw, _ := params.Data["channelId"].(string)
	channelID, _ := template.Render(channelIDRaw, params.Context)
	channelID = strings.TrimSpace(channelID)

	usersRaw, _ := params.Data["users"].(string)
	users, _ := template.Render(usersRaw, params.Context)
	users = strings.TrimSpace(users)

	if channelID == "" || users == "" {
		return nil, fmt.Errorf("channelId e users são obrigatórios")
	}

	bodyMap := map[string]any{
		"channel": channelID,
		"users":   users,
	}

	respBytes, err := slackRequest(ctx, token, "/conversations.invite", false, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackInviteChannel"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
