package discord

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Get Many Members Action
// -----------------------------------------------------------------------------

func GetGetManyMembersDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_GET_MANY_MEMBERS",
		DisplayName:    "Discord: Get Many Members",
		Description:    "Lista os membros de um servidor (Guild) do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_member_actions",
		Tags:           []string{"discord", "members", "users", "guild", "list"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Número máximo de membros a retornar (máx: 1000).",
			},
			VariableNameProperty("getManyMembers"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get Many Members Action
// -----------------------------------------------------------------------------

func ExecuteGetManyMembers(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	guildID, _ := template.Render(getString(params.Data, "guildId", ""), params.Context)
	limit := int(getFloat(params.Data, "limit", 50))
	varName := getString(params.Data, "variableName", "getManyMembers")

	if guildID == "" {
		return nil, fmt.Errorf("guildId é obrigatório")
	}
	if limit <= 0 || limit > 1000 {
		limit = 50
	}

	respBytes, err := discordRequest(ctx, token, "GET", fmt.Sprintf("/guilds/%s/members?limit=%d", guildID, limit), nil)
	if err != nil {
		return nil, err
	}

	var members []map[string]any
	_ = json.Unmarshal(respBytes, &members)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": members,
			"count": len(members),
		},
	}, nil
}
