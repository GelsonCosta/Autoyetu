package google_gmail

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// ── 10. CREATE DRAFT ───────────────────────────────────────────

var CreateDraftDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_CREATE_DRAFT",
	DisplayName:    "Create Draft",
	Description:    "Creates a new email draft in Gmail without sending it",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_drafts",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDraft"),
		{
			DisplayName: "To",
			Name:        "to",
			Type:        "string",
			Required:    true,
			Placeholder: "recipient@example.com",
		},
		{
			DisplayName: "Subject",
			Name:        "subject",
			Type:        "string",
			Required:    true,
			Placeholder: "Draft Subject",
		},
		{
			DisplayName: "Email Type",
			Name:        "emailType",
			Type:        "options",
			Default:     "html",
			Options: []node_definition.OptionValue{
				{Name: "HTML", Value: "html"},
				{Name: "Plain Text", Value: "text"},
			},
		},
		{
			DisplayName: "Message",
			Name:        "message",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 6},
			Required:    true,
			Placeholder: "<p>Hello, this is a draft created by <b>Autoyetu</b>!</p>",
		},
		{
			DisplayName: "CC",
			Name:        "cc",
			Type:        "string",
			Group:       "setting",
		},
		{
			DisplayName: "BCC",
			Name:        "bcc",
			Type:        "string",
			Group:       "setting",
		},
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Group:       "setting",
		},
		{
			DisplayName: "Attachments ($binary properties)",
			Name:        "attachments",
			Type:        "string",
			Group:       "setting",
		},
	},
}

func CreateDraftExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	subject, _ := template.Render(getString(params.Data, "subject", ""), params.Context)
	msgBody, _ := template.Render(getString(params.Data, "message", ""), params.Context)
	cc, _ := template.Render(getString(params.Data, "cc", ""), params.Context)
	bcc, _ := template.Render(getString(params.Data, "bcc", ""), params.Context)
	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	emailType := getString(params.Data, "emailType", "html")

	var attachments []string
	if rawAtt := getString(params.Data, "attachments", ""); rawAtt != "" {
		for _, part := range strings.Split(rawAtt, ",") {
			p := strings.TrimSpace(part)
			if p != "" {
				attachments = append(attachments, p)
			}
		}
	}

	rawBase64, err := buildMimeMessage(ctx, EmailMessageOptions{
		To:          to,
		Cc:          cc,
		Bcc:         bcc,
		Subject:     subject,
		Body:        msgBody,
		IsHTML:      emailType == "html",
		ThreadID:    threadID,
		Attachments: attachments,
		WfContext:   params.Context,
	})
	if err != nil {
		return nil, err
	}

	msgPayload := map[string]any{"raw": rawBase64}
	if threadID != "" {
		msgPayload["threadId"] = threadID
	}

	draftPayload := map[string]any{
		"message": msgPayload,
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/drafts", nil, draftPayload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailDraft")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 11. GET DRAFT ──────────────────────────────────────────────

var GetDraftDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_DRAFT",
	DisplayName:    "Get Draft",
	Description:    "Retrieves full details of a specific email draft by ID",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_drafts",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDraft"),
		{
			DisplayName: "Draft",
			Name:        "draftId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione o Rascunho",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_drafts",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
		},
		{
			DisplayName: "Format",
			Name:        "format",
			Type:        "options",
			Default:     "full",
			Options: []node_definition.OptionValue{
				{Name: "Full", Value: "full"},
				{Name: "Metadata", Value: "metadata"},
				{Name: "Minimal", Value: "minimal"},
				{Name: "Raw", Value: "raw"},
			},
		},
	},
}

func GetDraftExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	draftID, _ := template.Render(getString(params.Data, "draftId", ""), params.Context)
	if draftID == "" {
		return nil, fmt.Errorf("draftId é obrigatório")
	}

	format := getString(params.Data, "format", "full")
	q := url.Values{"format": []string{format}}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/drafts/"+draftID, q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailDraft")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 12. GET MANY DRAFTS ────────────────────────────────────────

var GetManyDraftsDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_MANY_DRAFTS",
	DisplayName:    "Get Many Drafts",
	Description:    "Lists saved email drafts in the Gmail account",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_drafts",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDrafts"),
		{
			DisplayName: "Limit",
			Name:        "limit",
			Type:        "number",
			Default:     float64(10),
		},
		{
			DisplayName: "Include Spam and Trash",
			Name:        "includeSpamTrash",
			Type:        "boolean",
			Default:     false,
			Group:       "setting",
		},
	},
}

func GetManyDraftsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	limit := int(getFloat(params.Data, "limit", 10))
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	q := url.Values{
		"maxResults": []string{strconv.Itoa(limit)},
	}
	if getBool(params.Data, "includeSpamTrash", false) {
		q.Set("includeSpamTrash", "true")
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/drafts", q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	drafts, _ := result["drafts"].([]any)
	varName := getString(params.Data, "variableName", "gmailDrafts")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"drafts":             drafts,
			"resultSizeEstimate": result["resultSizeEstimate"],
			"nextPageToken":      result["nextPageToken"],
		},
	}, nil
}

// ── 13. DELETE DRAFT ───────────────────────────────────────────

var DeleteDraftDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_DELETE_DRAFT",
	DisplayName:    "Delete Draft",
	Description:    "Permanently deletes an email draft by ID",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_drafts",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDeleteDraft"),
		{
			DisplayName: "Draft",
			Name:        "draftId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione o Rascunho",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_drafts",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
		},
	},
}


func DeleteDraftExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	draftID, _ := template.Render(getString(params.Data, "draftId", ""), params.Context)
	if draftID == "" {
		return nil, fmt.Errorf("draftId é obrigatório")
	}

	_, _, err = gmailRequest(ctx, token, "DELETE", "/drafts/"+draftID, nil, nil)
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "gmailDeleteDraft")
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"deleted": true,
			"draftId": draftID,
		},
	}, nil
}
