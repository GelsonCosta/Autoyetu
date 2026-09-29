package google_gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// ── GMAIL TRIGGER ──────────────────────────────────────────────

var GmailTriggerDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_TRIGGER",
	DisplayName:    "Gmail Trigger",
	Description:    "Triggers the workflow when new matching emails are received in Gmail",
	Icon:           gmailIcon,
	Category:       "trigger",
	RootCategoryID: "app_trigger",
	IntegrationID:  "google_gmail_trigger",
	GroupID:        "gmail_triggers",
	Version:        1,
	IsTrigger:      true,
	TriggerType:    "polling",
	Inputs:         []node_definition.PortDef{},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailTrigger"),
		{
			DisplayName: "Poll Interval",
			Name:        "pollInterval",
			Type:        "options",
			Default:     "1m",
			Description: "How often Autoyetu checks for new incoming emails.",
			Options: []node_definition.OptionValue{
				{Name: "Every minute", Value: "1m"},
				{Name: "Every 5 minutes", Value: "5m"},
				{Name: "Every 15 minutes", Value: "15m"},
				{Name: "Every hour", Value: "1h"},
			},
		},
		{
			DisplayName: "Search Query",
			Name:        "searchQuery",
			Type:        "string",
			Placeholder: "from:boss@example.com subject:urgent",
			Description: "Standard Gmail search query to filter incoming messages.",
		},
		{
			DisplayName: "Read Status",
			Name:        "readStatus",
			Type:        "options",
			Default:     "unread",
			Options: []node_definition.OptionValue{
				{Name: "Unread Only", Value: "unread"},
				{Name: "Read Only", Value: "read"},
				{Name: "Both (All Messages)", Value: "both"},
			},
		},
		{
			DisplayName: "Label IDs",
			Name:        "labelIds",
			Type:        "string",
			Placeholder: "INBOX",
			Description: "Comma-separated list of label IDs to filter messages.",
			Group:       "setting",
		},
		{
			DisplayName: "Include Spam and Trash",
			Name:        "includeSpamTrash",
			Type:        "boolean",
			Default:     false,
			Group:       "setting",
		},
		{
			DisplayName: "Download Attachments",
			Name:        "downloadAttachments",
			Type:        "boolean",
			Default:     false,
			Description: "Automatically download and store attachments in $binary.",
			Group:       "setting",
		},
		{
			DisplayName: "Attachment Prefix",
			Name:        "attachmentPrefix",
			Type:        "string",
			Default:     "attachment_",
			Description: "Prefix for binary property names under $binary.",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"downloadAttachments": {true}},
			},
			Group: "setting",
		},
	},
}

func GmailTriggerExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	searchQuery, _ := template.Render(getString(params.Data, "searchQuery", ""), params.Context)
	readStatus := getString(params.Data, "readStatus", "unread")
	includeSpamTrash := getBool(params.Data, "includeSpamTrash", false)
	labelIdsRaw := getString(params.Data, "labelIds", "")
	downloadAttachments := getBool(params.Data, "downloadAttachments", false)
	attachmentPrefix := getString(params.Data, "attachmentPrefix", "attachment_")
	varName := getString(params.Data, "variableName", "gmailTrigger")

	qTerms := []string{}
	if searchQuery != "" {
		qTerms = append(qTerms, searchQuery)
	}
	if readStatus == "unread" {
		qTerms = append(qTerms, "is:unread")
	} else if readStatus == "read" {
		qTerms = append(qTerms, "is:read")
	}

	q := url.Values{
		"maxResults": []string{"20"},
	}
	if len(qTerms) > 0 {
		q.Set("q", strings.Join(qTerms, " "))
	}
	if includeSpamTrash {
		q.Set("includeSpamTrash", "true")
	}
	if labelIdsRaw != "" {
		for _, lid := range strings.Split(labelIdsRaw, ",") {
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

	var listResult struct {
		Messages []struct {
			ID       string `json:"id"`
			ThreadID string `json:"threadId"`
		} `json:"messages"`
		ResultSizeEstimate int `json:"resultSizeEstimate"`
	}
	_ = json.Unmarshal(respBytes, &listResult)

	// Is this a manual "Test Node" execution in the editor UI?
	isTestExecution := params.Meta.IsTest || params.WorkflowID == ""

	// Redis deduplication state key for this workflow trigger node
	pollStateKey := fmt.Sprintf("wf:poll_gmail:%s:%s", params.WorkflowID, params.NodeID)

	var seenMap map[string]bool
	if redis.Client != nil && !isTestExecution {
		seenList, err := redis.Client.SMembers(ctx, pollStateKey).Result()
		if err == nil && len(seenList) > 0 {
			seenMap = make(map[string]bool, len(seenList))
			for _, sid := range seenList {
				seenMap[sid] = true
			}
		}
	}

	// Filter only unseen / new messages
	var newMessages []struct {
		ID       string `json:"id"`
		ThreadID string `json:"threadId"`
	}

	for _, msg := range listResult.Messages {
		if seenMap == nil || !seenMap[msg.ID] {
			newMessages = append(newMessages, msg)
		}
	}

	// If no new messages were received:
	// In production polling mode, return empty activePorts to prevent downstream node activation!
	if len(newMessages) == 0 {
		if !isTestExecution {
			return orchestrator.WorkflowContext{
				"__activePorts": []string{}, // Do not activate downstream nodes!
				"__no_items":    true,
				varName: map[string]any{
					"count":    0,
					"messages": []any{},
				},
			}, nil
		}

		// In test mode with 0 emails, return sample empty payload
		if len(listResult.Messages) == 0 {
			return orchestrator.WorkflowContext{
				varName: map[string]any{
					"count":    0,
					"messages": []any{},
				},
			}, nil
		}
		// If test mode and no new unseen messages, pick the latest available message for preview
		newMessages = listResult.Messages[:1]
	}

	// Fetch detail of the newest message
	targetMsgID := newMessages[0].ID
	detailBytes, _, err := gmailRequest(ctx, token, "GET", "/messages/"+targetMsgID+"?format=full", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter detalhes da mensagem %s: %w", targetMsgID, err)
	}

	var msgDetail map[string]any
	_ = json.Unmarshal(detailBytes, &msgDetail)

	parsedEmail := parseGmailMessageDetail(msgDetail)

	// Download attachments if requested
	binMap := make(map[string]any)
	if downloadAttachments {
		adapter := storage.GetDefaultAdapter()
		if adapter != nil {
			downloadGmailAttachments(ctx, token, targetMsgID, msgDetail, adapter, params.Meta.ExecutionID, attachmentPrefix, binMap)
		}
	}

	// Mark newly processed message IDs as seen in Redis
	if redis.Client != nil && !isTestExecution && len(newMessages) > 0 {
		var idsToAdd []any
		for _, nm := range newMessages {
			idsToAdd = append(idsToAdd, nm.ID)
		}
		_ = redis.Client.SAdd(ctx, pollStateKey, idsToAdd...).Err()
		_ = redis.Client.Expire(ctx, pollStateKey, 14*24*time.Hour).Err()
	}

	resultContext := orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName: map[string]any{
			"id":            targetMsgID,
			"threadId":      parsedEmail.ThreadID,
			"subject":       parsedEmail.Subject,
			"from":          parsedEmail.From,
			"to":            parsedEmail.To,
			"cc":            parsedEmail.Cc,
			"date":          parsedEmail.Date,
			"snippet":       parsedEmail.Snippet,
			"bodyText":      parsedEmail.BodyText,
			"bodyHtml":      parsedEmail.BodyHTML,
			"labels":        parsedEmail.Labels,
			"newCount":      len(newMessages),
			"messages":      newMessages,
			"latestMessage": msgDetail,
		},
	}

	if len(binMap) > 0 {
		resultContext["$binary"] = binMap
	}

	return resultContext, nil
}

type parsedGmailData struct {
	ThreadID string
	Subject  string
	From     string
	To       string
	Cc       string
	Date     string
	Snippet  string
	BodyText string
	BodyHTML string
	Labels   []string
}

func parseGmailMessageDetail(msg map[string]any) parsedGmailData {
	data := parsedGmailData{}

	if tid, ok := msg["threadId"].(string); ok {
		data.ThreadID = tid
	}
	if snip, ok := msg["snippet"].(string); ok {
		data.Snippet = snip
	}
	if lbls, ok := msg["labelIds"].([]any); ok {
		for _, l := range lbls {
			if s, ok := l.(string); ok {
				data.Labels = append(data.Labels, s)
			}
		}
	}

	payload, _ := msg["payload"].(map[string]any)
	if payload == nil {
		return data
	}

	if headers, ok := payload["headers"].([]any); ok {
		for _, hAny := range headers {
			h, ok := hAny.(map[string]any)
			if !ok {
				continue
			}
			name := strings.ToLower(fmt.Sprintf("%v", h["name"]))
			val := fmt.Sprintf("%v", h["value"])
			switch name {
			case "subject":
				data.Subject = val
			case "from":
				data.From = val
			case "to":
				data.To = val
			case "cc":
				data.Cc = val
			case "date":
				data.Date = val
			}
		}
	}

	extractGmailBody(payload, &data)
	return data
}

func extractGmailBody(payload map[string]any, out *parsedGmailData) {
	mimeType, _ := payload["mimeType"].(string)

	if body, ok := payload["body"].(map[string]any); ok {
		if rawData, ok := body["data"].(string); ok && rawData != "" {
			decoded, err := base64.URLEncoding.DecodeString(rawData)
			if err == nil {
				if strings.HasPrefix(mimeType, "text/html") {
					out.BodyHTML = string(decoded)
				} else if strings.HasPrefix(mimeType, "text/plain") {
					out.BodyText = string(decoded)
				}
			}
		}
	}

	if parts, ok := payload["parts"].([]any); ok {
		for _, partAny := range parts {
			if part, ok := partAny.(map[string]any); ok {
				extractGmailBody(part, out)
			}
		}
	}
}

func downloadGmailAttachments(ctx context.Context, token, msgID string, msgDetail map[string]any, adapter storage.StorageAdapter, execID, prefix string, binMap map[string]any) {
	payload, _ := msgDetail["payload"].(map[string]any)
	if payload == nil {
		return
	}

	parts, _ := payload["parts"].([]any)
	attachIdx := 0

	for _, partAny := range parts {
		part, ok := partAny.(map[string]any)
		if !ok {
			continue
		}

		fileName, _ := part["filename"].(string)
		if fileName == "" {
			continue
		}

		body, _ := part["body"].(map[string]any)
		if body == nil {
			continue
		}

		attachmentID, _ := body["attachmentId"].(string)
		if attachmentID == "" {
			continue
		}

		// Fetch attachment data from Gmail API
		respBytes, _, err := gmailRequest(ctx, token, "GET", fmt.Sprintf("/messages/%s/attachments/%s", msgID, attachmentID), nil, nil)
		if err != nil {
			continue
		}

		var attachResp struct {
			Data string `json:"data"`
			Size int    `json:"size"`
		}
		_ = json.Unmarshal(respBytes, &attachResp)

		decodedBytes, err := base64.URLEncoding.DecodeString(attachResp.Data)
		if err != nil {
			continue
		}

		fileID := uuid.New().String()
		storagePath, size, err := adapter.Write(ctx, execID, fileID, bytes.NewReader(decodedBytes))
		if err != nil {
			continue
		}

		mimeType := mime.TypeByExtension(filepath.Ext(fileName))
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		binObj := storage.NewBinaryObject(fileName, mimeType, size, adapter.Name(), storagePath, execID)
		propKey := fmt.Sprintf("%s%d", prefix, attachIdx)
		if attachIdx == 0 {
			propKey = "attachment_0"
		}
		binMap[propKey] = binObj
		attachIdx++
	}
}
