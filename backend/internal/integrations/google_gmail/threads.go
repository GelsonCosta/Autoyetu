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

// ── 20. GET THREAD ─────────────────────────────────────────────

var GetThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_THREAD",
	DisplayName:    "Get Thread",
	Description:    "Retrieves full conversation thread with all its messages by ID",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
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
			},
		},
	},
}

func GetThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	if threadID == "" {
		return nil, fmt.Errorf("threadId é obrigatório")
	}

	format := getString(params.Data, "format", "full")
	q := url.Values{"format": []string{format}}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/threads/"+threadID, q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailThread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 21. GET MANY THREADS ───────────────────────────────────────

var GetManyThreadsDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_MANY_THREADS",
	DisplayName:    "Get Many Threads",
	Description:    "Searches and lists email conversation threads",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailThreads"),
		{
			DisplayName: "Search Query",
			Name:        "searchQuery",
			Type:        "string",
			Placeholder: "is:unread from:support",
			Description: "Gmail search query (e.g. from:user@test.com).",
		},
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
		{
			DisplayName: "Label IDs",
			Name:        "labelIds",
			Type:        "string",
			Placeholder: "INBOX, IMPORTANT",
			Group:       "setting",
		},
	},
}

func GetManyThreadsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	searchQuery, _ := template.Render(getString(params.Data, "searchQuery", ""), params.Context)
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
	if searchQuery != "" {
		q.Set("q", searchQuery)
	}
	if getBool(params.Data, "includeSpamTrash", false) {
		q.Set("includeSpamTrash", "true")
	}
	if labelIds := getString(params.Data, "labelIds", ""); labelIds != "" {
		for _, lid := range strings.Split(labelIds, ",") {
			lid = strings.TrimSpace(lid)
			if lid != "" {
				q.Add("labelIds", lid)
			}
		}
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/threads", q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	threads, _ := result["threads"].([]any)
	varName := getString(params.Data, "variableName", "gmailThreads")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"threads":            threads,
			"resultSizeEstimate": result["resultSizeEstimate"],
			"nextPageToken":      result["nextPageToken"],
		},
	}, nil
}

// ── 22. DELETE THREAD ──────────────────────────────────────────

var DeleteThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_DELETE_THREAD",
	DisplayName:    "Delete Thread",
	Description:    "Permanently deletes an entire conversation thread from Gmail",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDeleteThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
		},
	},
}

func DeleteThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	if threadID == "" {
		return nil, fmt.Errorf("threadId é obrigatório")
	}

	_, _, err = gmailRequest(ctx, token, "DELETE", "/threads/"+threadID, nil, nil)
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "gmailDeleteThread")
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"deleted":  true,
			"threadId": threadID,
		},
	}, nil
}

// ── 23. ADD LABEL TO THREAD ────────────────────────────────────

var AddLabelThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_ADD_LABEL_THREAD",
	DisplayName:    "Add Label to Thread",
	Description:    "Adds one or more labels to all messages in a thread",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailAddLabelThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
		},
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

func AddLabelThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	labelRaw := getString(params.Data, "labelId", "")
	if labelRaw == "" {
		labelRaw = getString(params.Data, "labelIds", "")
	}
	labelIdsRendered, _ := template.Render(labelRaw, params.Context)
	if threadID == "" || labelIdsRendered == "" {
		return nil, fmt.Errorf("threadId e labelId são obrigatórios")
	}

	var labelList []string
	for _, l := range strings.Split(labelIdsRendered, ",") {
		l = strings.TrimSpace(l)
		if l != "" {
			labelList = append(labelList, l)
		}
	}

	payload := map[string]any{
		"addLabelIds": labelList,
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/threads/"+threadID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailAddLabelThread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 24. REMOVE LABEL FROM THREAD ───────────────────────────────

var RemoveLabelThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_REMOVE_LABEL_THREAD",
	DisplayName:    "Remove Label from Thread",
	Description:    "Removes one or more labels from all messages in a thread",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailRemoveLabelThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
		},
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

func RemoveLabelThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	labelRaw := getString(params.Data, "labelId", "")
	if labelRaw == "" {
		labelRaw = getString(params.Data, "labelIds", "")
	}
	labelIdsRendered, _ := template.Render(labelRaw, params.Context)
	if threadID == "" || labelIdsRendered == "" {
		return nil, fmt.Errorf("threadId e labelId são obrigatórios")
	}

	var labelList []string
	for _, l := range strings.Split(labelIdsRendered, ",") {
		l = strings.TrimSpace(l)
		if l != "" {
			labelList = append(labelList, l)
		}
	}

	payload := map[string]any{
		"removeLabelIds": labelList,
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/threads/"+threadID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailRemoveLabelThread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}


// ── 25. TRASH THREAD ───────────────────────────────────────────

var TrashThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_TRASH_THREAD",
	DisplayName:    "Trash Thread",
	Description:    "Moves an entire conversation thread to the Trash",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailTrashThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
		},
	},
}

func TrashThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	if threadID == "" {
		return nil, fmt.Errorf("threadId é obrigatório")
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/threads/"+threadID+"/trash", nil, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailTrashThread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 26. UNTRASH THREAD ─────────────────────────────────────────

var UntrashThreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_UNTRASH_THREAD",
	DisplayName:    "Restore Thread from Trash",
	Description:    "Restores a conversation thread from the Trash",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_threads",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailUntrashThread"),
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.threadId}}",
		},
	},
}

func UntrashThreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	threadID, _ := template.Render(getString(params.Data, "threadId", ""), params.Context)
	if threadID == "" {
		return nil, fmt.Errorf("threadId é obrigatório")
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/threads/"+threadID+"/untrash", nil, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailUntrashThread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
