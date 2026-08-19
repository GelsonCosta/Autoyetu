package email

import (
	"context"

	"github.com/emersion/go-imap"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for On Email Received Trigger (IMAP)
// -----------------------------------------------------------------------------

func GetOnEmailReceivedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_ON_EMAIL_RECEIVED",
		DisplayName:    "Email: On Email Received (IMAP)",
		Description:    "Dispara quando um novo e-mail não lido é recebido em uma caixa de correio (IMAP).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "email",
		GroupID:        "email_triggers",
		Tags:           []string{"email", "imap", "received", "incoming", "trigger", "inbox"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Mailbox / Folder",
				Name:        "mailbox",
				Type:        "string",
				Default:     "INBOX",
				Placeholder: "INBOX",
			},
			{
				DisplayName: "Sender Filter (From)",
				Name:        "from",
				Type:        "string",
				Placeholder: "e.g. alertas@empresa.com",
				Description: "Filtra apenas e-mails recebidos de um remetente específico.",
			},
			{
				DisplayName: "Subject Filter",
				Name:        "subject",
				Type:        "string",
				Placeholder: "e.g. Fatura ou Urgente",
			},
			{
				DisplayName: "Download Attachments to $binary",
				Name:        "downloadAttachments",
				Type:        "boolean",
				Default:     true,
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     60,
			},
			VariableNameProperty("onEmailReceived"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for On Email Received Trigger
// -----------------------------------------------------------------------------

func ExecuteOnEmailReceived(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	mailboxName, _ := template.Render(getString(params.Data, "mailbox", "INBOX"), params.Context)
	fromFilter, _ := template.Render(getString(params.Data, "from", ""), params.Context)
	subjectFilter, _ := template.Render(getString(params.Data, "subject", ""), params.Context)
	downloadAtts := getBool(params.Data, "downloadAttachments", true)
	varName := getString(params.Data, "variableName", "onEmailReceived")

	imapClient, err := connectIMAP(cfg)
	if err != nil {
		return nil, err
	}
	defer imapClient.Logout()

	_, err = imapClient.Select(mailboxName, false)
	if err != nil {
		return nil, err
	}

	criteria := imap.NewSearchCriteria()
	criteria.WithoutFlags = []string{imap.SeenFlag}
	if fromFilter != "" {
		criteria.Header.Add("From", fromFilter)
	}
	if subjectFilter != "" {
		criteria.Header.Add("Subject", subjectFilter)
	}

	uids, err := imapClient.UidSearch(criteria)
	if err != nil {
		return nil, err
	}

	if len(uids) == 0 {
		return orchestrator.WorkflowContext{
			varName: map[string]any{"items": []any{}, "count": 0},
		}, nil
	}

	// Fetch the most recent unseen email
	targetUID := uids[len(uids)-1]
	seqSet := new(imap.SeqSet)
	seqSet.AddNum(targetUID)

	var section imap.BodySectionName
	items := []imap.FetchItem{imap.FetchEnvelope, imap.FetchUid, section.FetchItem()}

	messages := make(chan *imap.Message, 1)
	done := make(chan error, 1)
	go func() {
		done <- imapClient.UidFetch(seqSet, items, messages)
	}()

	msg := <-messages
	if err := <-done; err != nil {
		return nil, err
	}
	if msg == nil {
		return orchestrator.WorkflowContext{
			varName: map[string]any{"items": []any{}, "count": 0},
		}, nil
	}

	emailData, binMap, err := parseIMAPMessage(ctx, msg, section, downloadAtts, params.Meta.ExecutionID)
	if err != nil {
		return nil, err
	}

	wfCtx := orchestrator.WorkflowContext{
		varName: emailData,
	}
	if len(binMap) > 0 {
		existingBin := make(map[string]any)
		if eb, ok := params.Context["$binary"].(map[string]any); ok {
			for k, v := range eb {
				existingBin[k] = v
			}
		}
		for k, v := range binMap {
			existingBin[k] = v
		}
		wfCtx["$binary"] = existingBin
	}

	return wfCtx, nil
}
