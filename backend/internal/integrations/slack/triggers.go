package slack

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. TRIGGER: ON MESSAGE ===

func GetOnMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_TRIGGER_ON_MESSAGE",
		DisplayName:    "Slack - Nova Mensagem no Canal",
		Description:    "Dispara quando uma nova mensagem é publicada em um canal selecionado do Slack.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "slack_trigger",
		GroupID:        "slack_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para verificação de novas mensagens no canal.",
			},
			VariableNameProperty("slackNewMessage"),
		},
	}
}

func ExecuteOnMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	queryParams := url.Values{}
	queryParams.Set("channel", channelID)
	queryParams.Set("limit", "10")

	if lastChecked, ok := params.Data["__last_checked_ts"].(string); ok && lastChecked != "" {
		queryParams.Set("oldest", lastChecked)
	}

	respBytes, err := slackRequest(ctx, token, "/conversations.history", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var historyResp struct {
		Messages []map[string]any `json:"messages"`
		HasMore  bool             `json:"has_more"`
	}
	if err := json.Unmarshal(respBytes, &historyResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar histórico do Slack: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackNewMessage"
	}

	var firstMsg map[string]any
	if len(historyResp.Messages) > 0 {
		firstMsg = historyResp.Messages[0]
	} else {
		firstMsg = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"message":     firstMsg,
			"messages":    historyResp.Messages,
			"total_found": len(historyResp.Messages),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON REACTION ===

func GetOnReactionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_TRIGGER_ON_REACTION",
		DisplayName:    "Slack - Nova Reação Emoji",
		Description:    "Dispara quando alguém reage com um emoji a uma mensagem ou item no Slack.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "slack_trigger",
		GroupID:        "slack_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("slackNewReaction"),
		},
	}
}

func ExecuteOnReaction(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	queryParams := url.Values{}
	queryParams.Set("count", "10")

	respBytes, err := slackRequest(ctx, token, "/reactions.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var reactionResp struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(respBytes, &reactionResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar reações do Slack: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackNewReaction"
	}

	var firstItem map[string]any
	if len(reactionResp.Items) > 0 {
		firstItem = reactionResp.Items[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"item":        firstItem,
			"items":       reactionResp.Items,
			"total_found": len(reactionResp.Items),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 3. TRIGGER: ON MEMBER JOINED ===

func GetOnMemberJoinedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SLACK_TRIGGER_ON_MEMBER_JOINED",
		DisplayName:    "Slack - Novo Membro no Workspace",
		Description:    "Dispara quando um novo usuário entra na equipe ou em um canal.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "slack_trigger",
		GroupID:        "slack_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("slackNewMember"),
		},
	}
}

func ExecuteOnMemberJoined(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getSlackToken(params)
	if err != nil {
		return nil, err
	}

	queryParams := url.Values{}
	queryParams.Set("limit", "10")

	respBytes, err := slackRequest(ctx, token, "/users.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var userResp struct {
		Members []map[string]any `json:"members"`
	}
	if err := json.Unmarshal(respBytes, &userResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar membros do Slack: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "slackNewMember"
	}

	var firstMember map[string]any
	if len(userResp.Members) > 0 {
		firstMember = userResp.Members[0]
	} else {
		firstMember = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"member":      firstMember,
			"members":     userResp.Members,
			"total_found": len(userResp.Members),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
