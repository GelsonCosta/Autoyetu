package google_gmail

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// ── 15. CREATE LABEL ───────────────────────────────────────────

var CreateLabelDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_CREATE_LABEL",
	DisplayName:    "Create Label",
	Description:    "Creates a new label / folder in the Gmail account",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_labels",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailLabel"),
		{
			DisplayName: "Name",
			Name:        "name",
			Type:        "string",
			Required:    true,
			Placeholder: "Invoices 2026",
		},
		{
			DisplayName: "Label List Visibility",
			Name:        "labelListVisibility",
			Type:        "options",
			Default:     "labelShow",
			Options: []node_definition.OptionValue{
				{Name: "Show", Value: "labelShow"},
				{Name: "Show if Unread", Value: "labelShowIfUnread"},
				{Name: "Hide", Value: "labelHide"},
			},
			Group: "setting",
		},
		{
			DisplayName: "Message List Visibility",
			Name:        "messageListVisibility",
			Type:        "options",
			Default:     "show",
			Options: []node_definition.OptionValue{
				{Name: "Show", Value: "show"},
				{Name: "Hide", Value: "hide"},
			},
			Group: "setting",
		},
		{
			DisplayName: "Background Color (Hex)",
			Name:        "backgroundColor",
			Type:        "string",
			Placeholder: "#16a765",
			Group:       "setting",
		},
		{
			DisplayName: "Text Color (Hex)",
			Name:        "textColor",
			Type:        "string",
			Placeholder: "#ffffff",
			Group:       "setting",
		},
	},
}

func CreateLabelExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	if name == "" {
		return nil, fmt.Errorf("name do label é obrigatório")
	}

	payload := map[string]any{
		"name":                  name,
		"labelListVisibility":   getString(params.Data, "labelListVisibility", "labelShow"),
		"messageListVisibility": getString(params.Data, "messageListVisibility", "show"),
	}

	bgColor := getString(params.Data, "backgroundColor", "")
	textColor := getString(params.Data, "textColor", "")
	if bgColor != "" || textColor != "" {
		payload["color"] = map[string]string{
			"backgroundColor": bgColor,
			"textColor":       textColor,
		}
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/labels", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailLabel")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 16. GET LABEL ──────────────────────────────────────────────

var GetLabelDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_LABEL",
	DisplayName:    "Get Label",
	Description:    "Retrieves details of a specific Gmail label by ID",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_labels",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailLabel"),
		{
			DisplayName: "Label",
			Name:        "labelId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione o Label",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_labels",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
		},
	},
}

func GetLabelExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	labelID, _ := template.Render(getString(params.Data, "labelId", ""), params.Context)
	if labelID == "" {
		return nil, fmt.Errorf("labelId é obrigatório")
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/labels/"+labelID, nil, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailLabel")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 17. GET MANY LABELS ────────────────────────────────────────

var GetManyLabelsDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_MANY_LABELS",
	DisplayName:    "Get Many Labels",
	Description:    "Lists all system and user labels in the Gmail account",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_labels",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailLabels"),
	},
}

func GetManyLabelsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/labels", nil, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	labels, _ := result["labels"].([]any)
	varName := getString(params.Data, "variableName", "gmailLabels")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"labels": labels,
			"count":  len(labels),
		},
	}, nil
}

// ── 18. UPDATE LABEL ───────────────────────────────────────────

var UpdateLabelDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_UPDATE_LABEL",
	DisplayName:    "Update Label",
	Description:    "Updates the name, visibility, or colors of an existing label",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_labels",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailLabel"),
		{
			DisplayName: "Label",
			Name:        "labelId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione o Label",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_labels",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
		},
		{
			DisplayName: "New Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "New Label Name",
		},
		{
			DisplayName: "Label List Visibility",
			Name:        "labelListVisibility",
			Type:        "options",
			Default:     "labelShow",
			Options: []node_definition.OptionValue{
				{Name: "Show", Value: "labelShow"},
				{Name: "Show if Unread", Value: "labelShowIfUnread"},
				{Name: "Hide", Value: "labelHide"},
			},
			Group: "setting",
		},
		{
			DisplayName: "Message List Visibility",
			Name:        "messageListVisibility",
			Type:        "options",
			Default:     "show",
			Options: []node_definition.OptionValue{
				{Name: "Show", Value: "show"},
				{Name: "Hide", Value: "hide"},
			},
			Group: "setting",
		},
	},
}

func UpdateLabelExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	labelID, _ := template.Render(getString(params.Data, "labelId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	if labelID == "" {
		return nil, fmt.Errorf("labelId é obrigatório")
	}

	payload := map[string]any{
		"id":                    labelID,
		"labelListVisibility":   getString(params.Data, "labelListVisibility", "labelShow"),
		"messageListVisibility": getString(params.Data, "messageListVisibility", "show"),
	}
	if name != "" {
		payload["name"] = name
	}

	respBytes, _, err := gmailRequest(ctx, token, "PATCH", "/labels/"+labelID, nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailLabel")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 19. DELETE LABEL ───────────────────────────────────────────

var DeleteLabelDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_DELETE_LABEL",
	DisplayName:    "Delete Label",
	Description:    "Permanently deletes a user label from Gmail",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_labels",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDeleteLabel"),
		{
			DisplayName: "Label",
			Name:        "labelId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione o Label",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_labels",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
		},
	},
}


func DeleteLabelExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	labelID, _ := template.Render(getString(params.Data, "labelId", ""), params.Context)
	if labelID == "" {
		return nil, fmt.Errorf("labelId é obrigatório")
	}

	_, _, err = gmailRequest(ctx, token, "DELETE", "/labels/"+labelID, nil, nil)
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "gmailDeleteLabel")
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"deleted": true,
			"labelId": labelID,
		},
	}, nil
}
