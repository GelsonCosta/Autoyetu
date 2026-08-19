package email

import (
	"context"
	"fmt"

	"github.com/emersion/go-imap"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptors for Managing Emails (Move, Delete)
// -----------------------------------------------------------------------------

func GetMoveEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_MOVE_EMAIL",
		DisplayName:    "Email: Move an Email (IMAP)",
		Description:    "Move um e-mail para outra pasta ou caixa de correio (ex: Arquivo, Lixeira, Spam).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "imap", "move", "archive", "folder"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Source Mailbox / Folder",
				Name:        "sourceMailbox",
				Type:        "string",
				Default:     "INBOX",
				Placeholder: "INBOX",
			},
			{
				DisplayName: "Target Mailbox / Folder",
				Name:        "targetMailbox",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Archive ou Trash ou Processados",
			},
			{
				DisplayName: "Email UID",
				Name:        "uid",
				Type:        "number",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.uid }}",
			},
			VariableNameProperty("moveEmail"),
		},
	}
}

func GetDeleteEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_DELETE_EMAIL",
		DisplayName:    "Email: Delete an Email (IMAP)",
		Description:    "Marca um e-mail com a flag de exclusão (\\Deleted) e opcionalmente remove permanentemente do servidor.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "imap", "delete", "trash", "remove"},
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
				DisplayName: "Email UID",
				Name:        "uid",
				Type:        "number",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.uid }}",
			},
			{
				DisplayName: "Expunge (Remoção Imediata)",
				Name:        "expunge",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, executa o comando EXPUNGE para purgar o e-mail do servidor imediatamente.",
			},
			VariableNameProperty("deleteEmail"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Managing Emails (Move, Delete)
// -----------------------------------------------------------------------------

func ExecuteMoveEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	srcMailbox, _ := template.Render(getString(params.Data, "sourceMailbox", "INBOX"), params.Context)
	targetMailbox, _ := template.Render(getString(params.Data, "targetMailbox", ""), params.Context)
	uid := uint32(getFloat(params.Data, "uid", 0))
	varName := getString(params.Data, "variableName", "moveEmail")

	if targetMailbox == "" || uid == 0 {
		return nil, fmt.Errorf("targetMailbox e uid são obrigatórios")
	}

	imapClient, err := connectIMAP(cfg)
	if err != nil {
		return nil, err
	}
	defer imapClient.Logout()

	_, err = imapClient.Select(srcMailbox, false)
	if err != nil {
		return nil, fmt.Errorf("falha ao selecionar pasta de origem '%s': %w", srcMailbox, err)
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(uid)

	// Copy to target mailbox then mark deleted in source
	if err := imapClient.UidCopy(seqSet, targetMailbox); err != nil {
		return nil, fmt.Errorf("falha ao copiar e-mail para '%s': %w", targetMailbox, err)
	}

	item := imap.FormatFlagsOp(imap.AddFlags, true)
	flags := []any{imap.DeletedFlag}
	if err := imapClient.UidStore(seqSet, item, flags, nil); err != nil {
		return nil, fmt.Errorf("falha ao marcar e-mail de origem como excluído: %w", err)
	}

	_ = imapClient.Expunge(nil)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"uid":            uid,
			"source_mailbox": srcMailbox,
			"target_mailbox": targetMailbox,
			"moved":          true,
		},
	}, nil
}

func ExecuteDeleteEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	mailboxName, _ := template.Render(getString(params.Data, "mailbox", "INBOX"), params.Context)
	uid := uint32(getFloat(params.Data, "uid", 0))
	expunge := getBool(params.Data, "expunge", true)
	varName := getString(params.Data, "variableName", "deleteEmail")

	if uid == 0 {
		return nil, fmt.Errorf("uid é obrigatório")
	}

	imapClient, err := connectIMAP(cfg)
	if err != nil {
		return nil, err
	}
	defer imapClient.Logout()

	_, err = imapClient.Select(mailboxName, false)
	if err != nil {
		return nil, fmt.Errorf("falha ao selecionar pasta '%s': %w", mailboxName, err)
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(uid)

	item := imap.FormatFlagsOp(imap.AddFlags, true)
	flags := []any{imap.DeletedFlag}
	if err := imapClient.UidStore(seqSet, item, flags, nil); err != nil {
		return nil, fmt.Errorf("falha ao marcar e-mail como excluído: %w", err)
	}

	if expunge {
		_ = imapClient.Expunge(nil)
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"uid":     uid,
			"mailbox": mailboxName,
			"deleted": true,
		},
	}, nil
}
