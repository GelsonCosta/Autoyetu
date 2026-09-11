package google_gmail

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

// ── 1. SEND EMAIL ──────────────────────────────────────────────

var SendEmailDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_SEND_EMAIL",
	DisplayName:    "Send Email",
	Description:    "Sends a new email message via Google Gmail API",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailSend"),
		{
			DisplayName: "To",
			Name:        "to",
			Type:        "string",
			Required:    true,
			Placeholder: "recipient@example.com",
			Description: "Email address of the recipient. Accepts comma-separated emails or {{expressions}}.",
		},
		{
			DisplayName: "Subject",
			Name:        "subject",
			Type:        "string",
			Required:    true,
			Placeholder: "Important notification",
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
			Placeholder: "<p>Hello, this is an automated message from <b>Autoyetu</b>!</p>",
		},
		{
			DisplayName: "CC",
			Name:        "cc",
			Type:        "string",
			Placeholder: "colleague@example.com",
			Group:       "setting",
		},
		{
			DisplayName: "BCC",
			Name:        "bcc",
			Type:        "string",
			Placeholder: "archive@example.com",
			Group:       "setting",
		},
		{
			DisplayName: "Send As (Alias)",
			Name:        "sendAs",
			Type:        "string",
			Placeholder: "support@mycompany.com",
			Group:       "setting",
		},
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Placeholder: "18a123...",
			Description: "Associate the message with an existing conversation thread.",
			Group:       "setting",
		},
		{
			DisplayName: "Attachments ($binary properties)",
			Name:        "attachments",
			Type:        "string",
			Placeholder: "data, invoice, attachment_1",
			Description: "Comma-separated names of binary items in $binary to attach to the email.",
			Group:       "setting",
		},
	},
}

func SendEmailExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	// The body is where a missing variable hurts most: it is delivered to a human and nobody sees it
	// until the email is already sent. The reporter keeps the rendering identical but leaves a trace
	// of every expression that produced nothing.
	reporter := template.NewReporter()

	subject := reporter.Render(getString(params.Data, "subject", ""), params.Context)
	msgBody := reporter.Render(getString(params.Data, "message", ""), params.Context)
	if msgBody == "" {
		msgBody = reporter.Render(getString(params.Data, "body", ""), params.Context)
	}
	cc := reporter.Render(getString(params.Data, "cc", ""), params.Context)
	bcc := reporter.Render(getString(params.Data, "bcc", ""), params.Context)
	sendAs := reporter.Render(getString(params.Data, "sendAs", ""), params.Context)
	threadID := reporter.Render(getString(params.Data, "threadId", ""), params.Context)
	reporter.LogMissing("Gmail Send", params.NodeID)
	emailType := getString(params.Data, "emailType", "html")

	var attachments []string
	if rawAtt, ok := params.Data["attachments"].(string); ok && rawAtt != "" {
		for _, part := range strings.Split(rawAtt, ",") {
			p := strings.TrimSpace(part)
			if p != "" {
				attachments = append(attachments, p)
			}
		}
	} else if rawList, ok := params.Data["attachments"].([]any); ok {
		for _, item := range rawList {
			if s, ok := item.(string); ok && s != "" {
				attachments = append(attachments, strings.TrimSpace(s))
			}
		}
	} else if rawStrList, ok := params.Data["attachments"].([]string); ok {
		attachments = append(attachments, rawStrList...)
	}

	rawBase64, err := buildMimeMessage(ctx, EmailMessageOptions{
		From:        sendAs,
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
		return nil, fmt.Errorf("falha ao formatar mensagem de email: %w", err)
	}

	payload := map[string]any{"raw": rawBase64}
	if threadID != "" {
		payload["threadId"] = threadID
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/send", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailSend")
	output := orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":   "sent",
			"id":       result["id"],
			"threadId": result["threadId"],
			"to":       to,
			"subject":  subject,
			"raw":      result,
		},
	}
	// Surfaced in the node's output so the blanks are visible in the IO panel, not only in the logs.
	if missing := reporter.Missing(); len(missing) > 0 {
		output[varName].(map[string]any)["warnings"] = missing
	}

	return output, nil
}

// ── 2. REPLY TO EMAIL ──────────────────────────────────────────

var ReplyEmailDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_REPLY_EMAIL",
	DisplayName:    "Reply to Email",
	Description:    "Replies to an existing email message while maintaining the conversation thread",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailReply"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
			Description: "The ID of the email message to reply to.",
		},
		{
			DisplayName: "Thread ID",
			Name:        "threadId",
			Type:        "string",
			Placeholder: "{{$json.threadId}}",
			Description: "Optional conversation Thread ID.",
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
			Placeholder: "<p>Thank you for your email! Here is our reply...</p>",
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
			DisplayName: "Attachments ($binary properties)",
			Name:        "attachments",
			Type:        "string",
			Group:       "setting",
		},
	},
}

func ReplyEmailExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	if msgID == "" {
		return nil, fmt.Errorf("messageId é obrigatório para responder ao e-mail")
	}

	// Fetch original message to get subject, sender, and thread
	origBytes, _, err := gmailRequest(ctx, token, "GET", "/messages/"+msgID+"?format=metadata", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter mensagem original: %w", err)
	}

	var origMsg map[string]any
	_ = json.Unmarshal(origBytes, &origMsg)

	origThreadID, _ := origMsg["threadId"].(string)
	origTo := ""
	origSubject := ""
	origMsgIDHeader := ""

	if payload, ok := origMsg["payload"].(map[string]any); ok {
		if headers, ok := payload["headers"].([]any); ok {
			for _, h := range headers {
				if hm, ok := h.(map[string]any); ok {
					name, _ := hm["name"].(string)
					val, _ := hm["value"].(string)
					if strings.EqualFold(name, "From") {
						origTo = val
					} else if strings.EqualFold(name, "Subject") {
						origSubject = val
					} else if strings.EqualFold(name, "Message-ID") {
						origMsgIDHeader = val
					}
				}
			}
		}
	}

	replySubject := origSubject
	if !strings.HasPrefix(strings.ToLower(replySubject), "re:") {
		replySubject = "Re: " + replySubject
	}

	replyBody, _ := template.Render(getString(params.Data, "message", ""), params.Context)
	cc, _ := template.Render(getString(params.Data, "cc", ""), params.Context)
	bcc, _ := template.Render(getString(params.Data, "bcc", ""), params.Context)
	emailType := getString(params.Data, "emailType", "html")

	rawBase64, err := buildMimeMessage(ctx, EmailMessageOptions{
		To:         origTo,
		Cc:         cc,
		Bcc:        bcc,
		Subject:    replySubject,
		Body:       replyBody,
		IsHTML:     emailType == "html",
		InReplyTo:  origMsgIDHeader,
		References: origMsgIDHeader,
		WfContext:  params.Context,
	})
	if err != nil {
		return nil, err
	}

	sendPayload := map[string]any{
		"raw":      rawBase64,
		"threadId": origThreadID,
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/send", nil, sendPayload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailReply")
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":   "replied",
			"id":       result["id"],
			"threadId": result["threadId"],
			"to":       origTo,
			"subject":  replySubject,
		},
	}, nil
}

// ── 3. GET MESSAGE ─────────────────────────────────────────────

var GetMessageDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_MESSAGE",
	DisplayName:    "Get Message",
	Description:    "Retrieves full details of a specific email message by ID",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailMessage"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
		{
			DisplayName: "Format",
			Name:        "format",
			Type:        "options",
			Default:     "full",
			Options: []node_definition.OptionValue{
				{Name: "Full (All data)", Value: "full"},
				{Name: "Metadata (Headers only)", Value: "metadata"},
				{Name: "Minimal (IDs and labels)", Value: "minimal"},
				{Name: "Raw (RFC 2822 base64)", Value: "raw"},
			},
		},
	},
}

func GetMessageExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	if msgID == "" {
		return nil, fmt.Errorf("messageId é obrigatório")
	}

	format := getString(params.Data, "format", "full")
	q := url.Values{"format": []string{format}}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/messages/"+msgID, q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailMessage")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 4. GET MANY MESSAGES ───────────────────────────────────────

var GetManyMessagesDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_MANY_MESSAGES",
	DisplayName:    "Get Many Messages",
	Description:    "Searches and lists email messages matching specific criteria",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailMessages"),
		{
			DisplayName: "Search Query",
			Name:        "searchQuery",
			Type:        "string",
			Placeholder: "is:unread from:orders@store.com",
			Description: "Standard Gmail search query (e.g. from:user@test.com subject:invoice).",
		},
		{
			DisplayName: "Limit",
			Name:        "limit",
			Type:        "number",
			Default:     float64(10),
			Description: "Max number of messages to return.",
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
			Placeholder: "INBOX, UNREAD",
			Group:       "setting",
		},
	},
}

func GetManyMessagesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/messages", q, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	messages, _ := result["messages"].([]any)
	varName := getString(params.Data, "variableName", "gmailMessages")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"messages":           messages,
			"resultSizeEstimate": result["resultSizeEstimate"],
			"nextPageToken":      result["nextPageToken"],
		},
	}, nil
}

// ── 5. DELETE MESSAGE ──────────────────────────────────────────

var DeleteMessageDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_DELETE_MESSAGE",
	DisplayName:    "Delete Message",
	Description:    "Permanently deletes an email message from Gmail",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailDelete"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
	},
}

func DeleteMessageExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	if msgID == "" {
		return nil, fmt.Errorf("messageId é obrigatório")
	}

	_, _, err = gmailRequest(ctx, token, "DELETE", "/messages/"+msgID, nil, nil)
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "gmailDelete")
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"deleted":   true,
			"messageId": msgID,
		},
	}, nil
}

// ── 6. MARK AS READ ────────────────────────────────────────────

var MarkAsReadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_MARK_AS_READ",
	DisplayName:    "Mark as Read",
	Description:    "Marks an unread email message as read",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailMarkRead"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
	},
}

func MarkAsReadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	if msgID == "" {
		return nil, fmt.Errorf("messageId é obrigatório")
	}

	payload := map[string]any{
		"removeLabelIds": []string{"UNREAD"},
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/"+msgID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailMarkRead")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 7. MARK AS UNREAD ──────────────────────────────────────────

var MarkAsUnreadDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_MARK_AS_UNREAD",
	DisplayName:    "Mark as Unread",
	Description:    "Marks a read email message as unread",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailMarkUnread"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
	},
}

func MarkAsUnreadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	if msgID == "" {
		return nil, fmt.Errorf("messageId é obrigatório")
	}

	payload := map[string]any{
		"addLabelIds": []string{"UNREAD"},
	}

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/"+msgID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailMarkUnread")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 8. ADD LABEL TO MESSAGE ────────────────────────────────────

var AddLabelMessageDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_ADD_LABEL_MESSAGE",
	DisplayName:    "Add Label to Message",
	Description:    "Adds one or more labels/tags to a Gmail message",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailAddLabel"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
		{
			DisplayName: "Label",
			Name:        "labelId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione a label",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_labels",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
			Description: "Selecione a label a ser aplicada.",
		},
	},
}

func AddLabelMessageExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	labelRaw := getString(params.Data, "labelId", "")
	if labelRaw == "" {
		labelRaw = getString(params.Data, "labelIds", "")
	}
	labelIdsRendered, _ := template.Render(labelRaw, params.Context)
	if msgID == "" || labelIdsRendered == "" {
		return nil, fmt.Errorf("messageId e labelId são obrigatórios")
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

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/"+msgID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailAddLabel")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── 9. REMOVE LABEL FROM MESSAGE ───────────────────────────────

var RemoveLabelMessageDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_REMOVE_LABEL_MESSAGE",
	DisplayName:    "Remove Label from Message",
	Description:    "Removes one or more labels/tags from a Gmail message",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_messages",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailRemoveLabel"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.id}}",
		},
		{
			DisplayName: "Label",
			Name:        "labelId",
			Type:        "resourceLocator",
			Required:    true,
			Placeholder: "Selecione a label",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "gmail_labels",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
			Description: "Selecione a label a ser removida.",
		},
	},
}

func RemoveLabelMessageExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	labelRaw := getString(params.Data, "labelId", "")
	if labelRaw == "" {
		labelRaw = getString(params.Data, "labelIds", "")
	}
	labelIdsRendered, _ := template.Render(labelRaw, params.Context)
	if msgID == "" || labelIdsRendered == "" {
		return nil, fmt.Errorf("messageId e labelId são obrigatórios")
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

	respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/"+msgID+"/modify", nil, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	varName := getString(params.Data, "variableName", "gmailRemoveLabel")
	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

// ── Helpers ────────────────────────────────────────────────────

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}
