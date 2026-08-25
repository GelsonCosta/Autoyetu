package google_drive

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

// -----------------------------------------------------------------------------
// Descriptor for Manage Permissions
// -----------------------------------------------------------------------------

func GetManagePermissionsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_MANAGE_PERMISSIONS",
		DisplayName:    "Google Drive: Manage Permissions",
		Description:    "Concede, altera ou revoga permissões de acesso (Reader, Commenter, Writer) em um arquivo ou pasta.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_permissions",
		Tags:           []string{"google", "drive", "permissions", "share", "access", "acl"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File or Folder",
				Name:        "fileId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o arquivo ou pasta.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Operation",
				Name:        "operation",
				Type:        "options",
				Default:     "create",
				Options: []node_definition.OptionValue{
					{Name: "Conceder Acesso / Criar Permissão", Value: "create"},
					{Name: "Revogar Acesso / Deletar Permissão", Value: "delete"},
				},
				Description: "Operação a ser executada na permissão.",
			},
			{
				DisplayName: "Role (Papel de Acesso)",
				Name:        "role",
				Type:        "options",
				Default:     "reader",
				Options: []node_definition.OptionValue{
					{Name: "Leitor (reader)", Value: "reader"},
					{Name: "Comentador (commenter)", Value: "commenter"},
					{Name: "Editor (writer)", Value: "writer"},
					{Name: "Organizador (organizer)", Value: "organizer"},
				},
				Description: "Nível de acesso concedido.",
			},
			{
				DisplayName: "Type of Grantee",
				Name:        "granteeType",
				Type:        "options",
				Default:     "user",
				Options: []node_definition.OptionValue{
					{Name: "Usuário Individual (user)", Value: "user"},
					{Name: "Grupo do Google (group)", Value: "group"},
					{Name: "Domínio Inteiro (domain)", Value: "domain"},
					{Name: "Qualquer pessoa com o link (anyone)", Value: "anyone"},
				},
				Description: "Tipo de entidade que receberá a permissão.",
			},
			{
				DisplayName: "Email Address / Domain",
				Name:        "emailAddress",
				Type:        "string",
				Placeholder: "ex: colega@empresa.com ou empresa.com",
				Description: "Endereço de email ou domínio (não necessário para anyone).",
			},
			{
				DisplayName: "Permission ID (Para Deletar)",
				Name:        "permissionId",
				Type:        "string",
				Placeholder: "ID da permissão a ser revogada (usado apenas em 'delete')",
				Description: "ID da permissão que será excluída.",
			},
			{
				DisplayName: "Send Notification Email",
				Name:        "sendNotificationEmail",
				Type:        "boolean",
				Default:     true,
				Description: "Se verdadeiro, envia um e-mail do Google notificando sobre o compartilhamento.",
			},
			VariableNameProperty("managePermissions"),
		},
	}
}

func ExecuteManagePermissions(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileIDRaw := getString(params.Data, "fileId", "")
	fileID, _ := template.Render(fileIDRaw, params.Context)
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	operation := getString(params.Data, "operation", "create")
	varName := getString(params.Data, "variableName", "managePermissions")
	if varName == "" {
		varName = "managePermissions"
	}

	if operation == "delete" {
		permIDRaw := getString(params.Data, "permissionId", "")
		permID, _ := template.Render(permIDRaw, params.Context)
		permID = strings.TrimSpace(permID)
		if permID == "" {
			return nil, fmt.Errorf("permissionId é obrigatório para revogar acesso")
		}

		endpoint := fmt.Sprintf("/files/%s/permissions/%s", fileID, permID)
		respBytes, statusCode, err := driveRequest(ctx, token, "DELETE", endpoint, nil, nil)
		if err != nil {
			return nil, err
		}

		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"success":      statusCode == 204 || statusCode == 200,
				"fileId":       fileID,
				"permissionId": permID,
				"raw":          string(respBytes),
			},
		}, nil
	}

	// Create Permission
	role := getString(params.Data, "role", "reader")
	granteeType := getString(params.Data, "granteeType", "user")
	emailRaw := getString(params.Data, "emailAddress", "")
	emailAddress, _ := template.Render(emailRaw, params.Context)
	emailAddress = strings.TrimSpace(emailAddress)

	sendNotification := true
	if sn, ok := params.Data["sendNotificationEmail"].(bool); ok {
		sendNotification = sn
	}

	bodyMap := map[string]any{
		"role": role,
		"type": granteeType,
	}
	if emailAddress != "" && granteeType != "anyone" {
		if granteeType == "domain" {
			bodyMap["domain"] = emailAddress
		} else {
			bodyMap["emailAddress"] = emailAddress
		}
	}

	queryParams := url.Values{}
	queryParams.Set("sendNotificationEmail", fmt.Sprintf("%t", sendNotification))
	queryParams.Set("fields", "id,type,role,emailAddress,displayName")

	respBytes, _, err := driveRequest(ctx, token, "POST", fmt.Sprintf("/files/%s/permissions", fileID), queryParams, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}

// -----------------------------------------------------------------------------
// Descriptor for List Permissions
// -----------------------------------------------------------------------------

func GetListPermissionsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_LIST_PERMISSIONS",
		DisplayName:    "Google Drive: List Permissions",
		Description:    "Lista todos os usuários, grupos e permissões com acesso ao arquivo ou pasta.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_permissions",
		Tags:           []string{"google", "drive", "permissions", "list", "acl", "access"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File or Folder",
				Name:        "fileId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o arquivo ou pasta.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("listPermissions"),
		},
	}
}

func ExecuteListPermissions(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileIDRaw := getString(params.Data, "fileId", "")
	fileID, _ := template.Render(fileIDRaw, params.Context)
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	queryParams := url.Values{}
	queryParams.Set("fields", "permissions(id,type,role,emailAddress,displayName,photoLink)")

	respBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s/permissions", fileID), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName := getString(params.Data, "variableName", "listPermissions")
	if varName == "" {
		varName = "listPermissions"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
