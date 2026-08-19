package discord

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptors for Member Role Actions
// -----------------------------------------------------------------------------

func GetAddRoleToMemberDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_ADD_ROLE_TO_MEMBER",
		DisplayName:    "Discord: Add a Role to a Member",
		Description:    "Atribui um cargo (role) a um membro em um servidor do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_member_actions",
		Tags:           []string{"discord", "member", "role", "add", "assign"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			{
				DisplayName: "User ID",
				Name:        "userId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 102938475610293847 ou {{ $json.author.id }}",
				Description: "ID do usuário a receber o cargo.",
			},
			{
				DisplayName: "Role ID",
				Name:        "roleId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 987654321098765432",
				Description: "ID do cargo (Role) a atribuir.",
			},
			VariableNameProperty("addRoleToMember"),
		},
	}
}

func GetRemoveRoleFromMemberDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_REMOVE_ROLE_FROM_MEMBER",
		DisplayName:    "Discord: Remove a Role from a Member",
		Description:    "Remove um cargo (role) de um membro em um servidor do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_member_actions",
		Tags:           []string{"discord", "member", "role", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			{
				DisplayName: "User ID",
				Name:        "userId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 102938475610293847 ou {{ $json.author.id }}",
				Description: "ID do usuário a remover o cargo.",
			},
			{
				DisplayName: "Role ID",
				Name:        "roleId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 987654321098765432",
				Description: "ID do cargo (Role) a retirar.",
			},
			VariableNameProperty("removeRoleFromMember"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Member Role Actions
// -----------------------------------------------------------------------------

func ExecuteAddRoleToMember(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	guildID, _ := template.Render(getString(params.Data, "guildId", ""), params.Context)
	userID, _ := template.Render(getString(params.Data, "userId", ""), params.Context)
	roleID, _ := template.Render(getString(params.Data, "roleId", ""), params.Context)
	varName := getString(params.Data, "variableName", "addRoleToMember")

	if guildID == "" || userID == "" || roleID == "" {
		return nil, fmt.Errorf("guildId, userId e roleId são obrigatórios")
	}

	_, err = discordRequest(ctx, token, "PUT", fmt.Sprintf("/guilds/%s/members/%s/roles/%s", guildID, userID, roleID), nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"guild_id": guildID,
			"user_id":  userID,
			"role_id":  roleID,
			"added":    true,
		},
	}, nil
}

func ExecuteRemoveRoleFromMember(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	guildID, _ := template.Render(getString(params.Data, "guildId", ""), params.Context)
	userID, _ := template.Render(getString(params.Data, "userId", ""), params.Context)
	roleID, _ := template.Render(getString(params.Data, "roleId", ""), params.Context)
	varName := getString(params.Data, "variableName", "removeRoleFromMember")

	if guildID == "" || userID == "" || roleID == "" {
		return nil, fmt.Errorf("guildId, userId e roleId são obrigatórios")
	}

	_, err = discordRequest(ctx, token, "DELETE", fmt.Sprintf("/guilds/%s/members/%s/roles/%s", guildID, userID, roleID), nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"guild_id": guildID,
			"user_id":  userID,
			"role_id":  roleID,
			"removed":  true,
		},
	}, nil
}
