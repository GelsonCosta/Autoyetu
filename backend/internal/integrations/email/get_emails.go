package email

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-message/mail"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// Descriptors for Fetching Emails (IMAP)
// -----------------------------------------------------------------------------

func GetGetEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_GET_EMAIL",
		DisplayName:    "Email: Get an Email (IMAP)",
		Description:    "Obtém o conteúdo completo, corpo HTML/texto e extrai anexos para $binary de um e-mail específico.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "imap", "get", "read", "fetch"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Mailbox / Folder",
				Name:        "mailbox",
				Type:        "string",
				Default:     "INBOX",
				Placeholder: "INBOX",
				Description: "Caixa de correio onde o e-mail está localizado (ex: INBOX, Sent, Archive).",
			},
			{
				DisplayName: "Email UID",
				Name:        "uid",
				Type:        "number",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.uid }}",
				Description: "Identificador numérico único (UID) do e-mail no servidor IMAP.",
			},
			{
				DisplayName: "Download Attachments to $binary",
				Name:        "downloadAttachments",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, extrai os ficheiros anexos e disponibiliza em $binary.",
			},
			VariableNameProperty("getEmail"),
		},
	}
}

func GetGetManyEmailsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_GET_MANY_EMAILS",
		DisplayName:    "Email: Get Many Emails (IMAP)",
		Description:    "Busca e lista múltiplos e-mails de uma caixa de correio com suporte a filtros.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "imap", "search", "list", "inbox"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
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
				DisplayName: "Filter",
				Name:        "filter",
				Type:        "options",
				Default:     "UNSEEN",
				Options: []node_definition.OptionValue{
					{Name: "Unseen (Apenas não lidos)", Value: "UNSEEN"},
					{Name: "All (Todos os e-mails)", Value: "ALL"},
					{Name: "Flagged (Marcados com estrela)", Value: "FLAGGED"},
				},
			},
			{
				DisplayName: "Sender Contains (From)",
				Name:        "from",
				Type:        "string",
				Placeholder: "e.g. faturas@fornecedor.com",
			},
			{
				DisplayName: "Subject Contains",
				Name:        "subject",
				Type:        "string",
				Placeholder: "e.g. Relatório Semanal",
			},
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de e-mails a retornar.",
			},
			VariableNameProperty("getManyEmails"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Fetching Emails (IMAP)
// -----------------------------------------------------------------------------

func ExecuteGetEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	mailboxName, _ := template.Render(getString(params.Data, "mailbox", "INBOX"), params.Context)
	uid := uint32(getFloat(params.Data, "uid", 0))
	downloadAtts := getBool(params.Data, "downloadAttachments", true)
	varName := getString(params.Data, "variableName", "getEmail")

	if uid == 0 {
		return nil, fmt.Errorf("uid do e-mail é obrigatório")
	}

	imapClient, err := connectIMAP(cfg)
	if err != nil {
		return nil, err
	}
	defer imapClient.Logout()

	_, err = imapClient.Select(mailboxName, false)
	if err != nil {
		return nil, fmt.Errorf("falha ao selecionar pasta IMAP '%s': %w", mailboxName, err)
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(uid)

	var section imap.BodySectionName
	items := []imap.FetchItem{imap.FetchEnvelope, imap.FetchUid, section.FetchItem()}

	messages := make(chan *imap.Message, 1)
	done := make(chan error, 1)
	go func() {
		done <- imapClient.UidFetch(seqSet, items, messages)
	}()

	msg := <-messages
	if err := <-done; err != nil {
		return nil, fmt.Errorf("falha ao buscar e-mail UID %d: %w", uid, err)
	}
	if msg == nil {
		return nil, fmt.Errorf("nenhum e-mail encontrado com UID %d", uid)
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

func ExecuteGetManyEmails(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	mailboxName, _ := template.Render(getString(params.Data, "mailbox", "INBOX"), params.Context)
	filter := getString(params.Data, "filter", "UNSEEN")
	fromFilter, _ := template.Render(getString(params.Data, "from", ""), params.Context)
	subjectFilter, _ := template.Render(getString(params.Data, "subject", ""), params.Context)
	limit := int(getFloat(params.Data, "limit", 20))
	varName := getString(params.Data, "variableName", "getManyEmails")

	if limit <= 0 {
		limit = 20
	}

	imapClient, err := connectIMAP(cfg)
	if err != nil {
		return nil, err
	}
	defer imapClient.Logout()

	_, err = imapClient.Select(mailboxName, false)
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir caixa de correio '%s': %w", mailboxName, err)
	}

	criteria := imap.NewSearchCriteria()
	if filter == "UNSEEN" {
		criteria.WithoutFlags = []string{imap.SeenFlag}
	} else if filter == "FLAGGED" {
		criteria.WithFlags = []string{imap.FlaggedFlag}
	}
	if fromFilter != "" {
		criteria.Header.Add("From", fromFilter)
	}
	if subjectFilter != "" {
		criteria.Header.Add("Subject", subjectFilter)
	}

	uids, err := imapClient.UidSearch(criteria)
	if err != nil {
		return nil, fmt.Errorf("falha na busca de e-mails: %w", err)
	}

	if len(uids) == 0 {
		return orchestrator.WorkflowContext{
			varName: map[string]any{"items": []any{}, "count": 0},
		}, nil
	}

	// Fetch up to limit most recent
	if len(uids) > limit {
		uids = uids[len(uids)-limit:]
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(uids...)

	items := []imap.FetchItem{imap.FetchEnvelope, imap.FetchUid, imap.FetchFlags}
	messages := make(chan *imap.Message, len(uids))
	done := make(chan error, 1)
	go func() {
		done <- imapClient.UidFetch(seqSet, items, messages)
	}()

	results := make([]map[string]any, 0, len(uids))
	for msg := range messages {
		if msg == nil || msg.Envelope == nil {
			continue
		}
		fromList := make([]string, 0)
		for _, addr := range msg.Envelope.From {
			fromList = append(fromList, addr.Address())
		}
		toList := make([]string, 0)
		for _, addr := range msg.Envelope.To {
			toList = append(toList, addr.Address())
		}

		results = append(results, map[string]any{
			"uid":        msg.Uid,
			"subject":    msg.Envelope.Subject,
			"from":       fromList,
			"to":         toList,
			"date":       msg.Envelope.Date,
			"message_id": msg.Envelope.MessageId,
			"flags":      msg.Flags,
		})
	}

	if err := <-done; err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": results,
			"count": len(results),
		},
	}, nil
}

// parseIMAPMessage helper to read MIME parts and attachments
func parseIMAPMessage(ctx context.Context, msg *imap.Message, section imap.BodySectionName, downloadAtts bool, execID string) (map[string]any, map[string]any, error) {
	body := msg.GetBody(&section)
	if body == nil {
		return map[string]any{"uid": msg.Uid}, nil, nil
	}

	mr, err := mail.CreateReader(body)
	if err != nil {
		return map[string]any{
			"uid":     msg.Uid,
			"subject": msg.Envelope.Subject,
		}, nil, nil
	}

	var textBody, htmlBody string
	binMap := make(map[string]any)
	adapter := storage.GetDefaultAdapter()

	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		} else if err != nil {
			break
		}

		switch h := p.Header.(type) {
		case *mail.InlineHeader:
			contentType, _, _ := h.ContentType()
			b, _ := io.ReadAll(p.Body)
			if strings.HasPrefix(contentType, "text/plain") && textBody == "" {
				textBody = string(b)
			} else if strings.HasPrefix(contentType, "text/html") && htmlBody == "" {
				htmlBody = string(b)
			}
		case *mail.AttachmentHeader:
			if downloadAtts && adapter != nil {
				filename, _ := h.Filename()
				if filename == "" {
					filename = "attachment.bin"
				}
				contentType, _, _ := h.ContentType()
				if contentType == "" {
					contentType = mime.TypeByExtension(filepath.Ext(filename))
				}
				data, err := io.ReadAll(p.Body)
				if err == nil {
					storageFileID := uuid.New().String()
					storagePath, size, err := adapter.Write(ctx, execID, storageFileID, bytes.NewReader(data))
					if err == nil {
						binObj := storage.NewBinaryObject(filename, contentType, size, adapter.Name(), storagePath, execID)
						keyName := fmt.Sprintf("attachment_%d", len(binMap)+1)
						binMap[keyName] = binObj
					}
				}
			}
		}
	}

	fromList := make([]string, 0)
	for _, addr := range msg.Envelope.From {
		fromList = append(fromList, addr.Address())
	}
	toList := make([]string, 0)
	for _, addr := range msg.Envelope.To {
		toList = append(toList, addr.Address())
	}

	res := map[string]any{
		"uid":         msg.Uid,
		"subject":     msg.Envelope.Subject,
		"from":        fromList,
		"to":          toList,
		"date":        msg.Envelope.Date,
		"message_id":  msg.Envelope.MessageId,
		"text":        textBody,
		"html":        htmlBody,
		"attachments": len(binMap),
	}

	return res, binMap, nil
}
