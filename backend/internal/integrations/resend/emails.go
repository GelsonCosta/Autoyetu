package resend

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. RESEND SEND EMAIL ===

func GetSendEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "RESEND_SEND_EMAIL",
		DisplayName:    "Resend - Enviar E-mail Transacional",
		Description:    "Envia um e-mail moderno de alta entregabilidade via Resend com suporte a HTML, texto e anexos binários.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "resend",
		GroupID:        "resend_emails",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Remetente (From)",
				Name:        "from",
				Type:        "string",
				Required:    true,
				Placeholder: "Acme <onboarding@resend.dev> ou suporte@sua-empresa.com",
				Description: "Endereço de e-mail do remetente (com domínio verificado no Resend).",
			},
			{
				DisplayName: "Destinatários (To - separados por vírgula)",
				Name:        "to",
				Type:        "string",
				Required:    true,
				Placeholder: "cliente@exemplo.com, gestor@exemplo.com",
				Description: "Lista de e-mails para envio.",
			},
			{
				DisplayName: "Assunto (Subject)",
				Name:        "subject",
				Type:        "string",
				Required:    true,
				Placeholder: "Seu relatório mensal chegou 📊",
				Description: "Título/assunto do e-mail.",
			},
			{
				DisplayName: "Conteúdo HTML",
				Name:        "html",
				Type:        "string",
				Required:    false,
				Placeholder: "<h1>Olá {{ $json.name }}!</h1><p>Obrigado por usar o Autoyetu.</p>",
				Description: "Corpo do e-mail formatado em HTML.",
			},
			{
				DisplayName: "Conteúdo Texto Puro (Text)",
				Name:        "text",
				Type:        "string",
				Required:    false,
				Placeholder: "Olá! Obrigado por usar o Autoyetu.",
				Description: "Versão em texto puro (fallback para clientes de email sem suporte a HTML).",
			},
			{
				DisplayName: "Responder Para (Reply-To)",
				Name:        "replyTo",
				Type:        "string",
				Required:    false,
				Placeholder: "ajuda@sua-empresa.com",
				Description: "E-mail de resposta para o destinatário.",
			},
			{
				DisplayName: "Cópia (CC - separados por vírgula)",
				Name:        "cc",
				Type:        "string",
				Required:    false,
				Placeholder: "financeiro@sua-empresa.com",
				Description: "E-mails em cópia visível.",
			},
			{
				DisplayName: "Cópia Oculta (BCC - separados por vírgula)",
				Name:        "bcc",
				Type:        "string",
				Required:    false,
				Placeholder: "auditoria@sua-empresa.com",
				Description: "E-mails em cópia oculta.",
			},
			{
				DisplayName: "Propriedade de Anexo Binário ($binary)",
				Name:        "binaryPropertyName",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: data ou file",
				Description: "Nome do anexo salvo no contexto binário ($binary) para anexar ao e-mail.",
			},
			VariableNameProperty("resendSendEmail"),
		},
	}
}

func ExecuteSendEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getResendToken(params)
	if err != nil {
		return nil, err
	}

	fromRaw, _ := params.Data["from"].(string)
	from, _ := template.Render(fromRaw, params.Context)
	from = strings.TrimSpace(from)

	toRaw, _ := params.Data["to"].(string)
	toRendered, _ := template.Render(toRaw, params.Context)
	var toList []string
	for _, t := range strings.Split(toRendered, ",") {
		trimmed := strings.TrimSpace(t)
		if trimmed != "" {
			toList = append(toList, trimmed)
		}
	}

	subjectRaw, _ := params.Data["subject"].(string)
	subject, _ := template.Render(subjectRaw, params.Context)
	subject = strings.TrimSpace(subject)

	if from == "" || len(toList) == 0 || subject == "" {
		return nil, fmt.Errorf("from, to e subject são obrigatórios")
	}

	bodyMap := map[string]any{
		"from":    from,
		"to":      toList,
		"subject": subject,
	}

	if htmlRaw, ok := params.Data["html"].(string); ok && strings.TrimSpace(htmlRaw) != "" {
		htmlRendered, _ := template.Render(htmlRaw, params.Context)
		if htmlRendered != "" {
			bodyMap["html"] = htmlRendered
		}
	}

	if textRaw, ok := params.Data["text"].(string); ok && strings.TrimSpace(textRaw) != "" {
		textRendered, _ := template.Render(textRaw, params.Context)
		if textRendered != "" {
			bodyMap["text"] = textRendered
		}
	}

	if replyRaw, ok := params.Data["replyTo"].(string); ok && strings.TrimSpace(replyRaw) != "" {
		reply, _ := template.Render(replyRaw, params.Context)
		if reply != "" {
			bodyMap["reply_to"] = strings.TrimSpace(reply)
		}
	}

	if ccRaw, ok := params.Data["cc"].(string); ok && strings.TrimSpace(ccRaw) != "" {
		ccRendered, _ := template.Render(ccRaw, params.Context)
		var ccList []string
		for _, c := range strings.Split(ccRendered, ",") {
			trimmed := strings.TrimSpace(c)
			if trimmed != "" {
				ccList = append(ccList, trimmed)
			}
		}
		if len(ccList) > 0 {
			bodyMap["cc"] = ccList
		}
	}

	if bccRaw, ok := params.Data["bcc"].(string); ok && strings.TrimSpace(bccRaw) != "" {
		bccRendered, _ := template.Render(bccRaw, params.Context)
		var bccList []string
		for _, b := range strings.Split(bccRendered, ",") {
			trimmed := strings.TrimSpace(b)
			if trimmed != "" {
				bccList = append(bccList, trimmed)
			}
		}
		if len(bccList) > 0 {
			bodyMap["bcc"] = bccList
		}
	}

	// Handle binary attachments from $binary
	if binPropRaw, ok := params.Data["binaryPropertyName"].(string); ok && strings.TrimSpace(binPropRaw) != "" {
		binProp := strings.TrimSpace(binPropRaw)
		if binCtx, ok := params.Context["$binary"].(map[string]any); ok {
			if targetBin, ok := binCtx[binProp]; ok {
				var binObj *storage.BinaryObject
				switch b := targetBin.(type) {
				case *storage.BinaryObject:
					binObj = b
				case storage.BinaryObject:
					binObj = &b
				case map[string]any:
					bBytes, _ := json.Marshal(b)
					var obj storage.BinaryObject
					if err := json.Unmarshal(bBytes, &obj); err == nil {
						binObj = &obj
					}
				}

				if binObj != nil && binObj.StoragePath != "" {
					adapter := storage.GetDefaultAdapter()
					readCloser, err := adapter.Read(ctx, binObj.StoragePath)
					if err == nil {
						defer readCloser.Close()
						fileBytes, err := io.ReadAll(readCloser)
						if err == nil && len(fileBytes) > 0 {
							b64Content := base64.StdEncoding.EncodeToString(fileBytes)
							fileName := binObj.FileName
							if fileName == "" {
								fileName = "attachment"
								if binObj.FileExtension != "" {
									fileName += "." + binObj.FileExtension
								}
							}
							bodyMap["attachments"] = []map[string]any{
								{
									"filename": fileName,
									"content":  b64Content,
								},
							}
						}
					}
				}
			}
		}
	}

	respBytes, statusCode, err := resendRequest(ctx, token, "POST", "/emails", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "resendSendEmail"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. RESEND SEND BATCH EMAIL ===

func GetSendBatchEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "RESEND_SEND_BATCH_EMAIL",
		DisplayName:    "Resend - Enviar E-mails em Lote",
		Description:    "Dispara até 100 e-mails de uma única vez em lote através da Resend Batch API.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "resend",
		GroupID:        "resend_emails",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Array de E-mails (JSON)",
				Name:        "emailsJson",
				Type:        "json",
				Required:    true,
				Placeholder: `[{"from": "onboarding@resend.dev", "to": ["cliente1@teste.com"], "subject": "Bem-vindo", "html": "<p>Olá!</p>"}]`,
				Description: "Lista de objetos de e-mail a serem despachados.",
			},
			VariableNameProperty("resendBatchEmail"),
		},
	}
}

func ExecuteSendBatchEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getResendToken(params)
	if err != nil {
		return nil, err
	}

	var emailsList []any
	if emailsRaw, ok := params.Data["emailsJson"]; ok && emailsRaw != nil {
		switch e := emailsRaw.(type) {
		case string:
			if strings.TrimSpace(e) != "" {
				renderedJSON, _ := template.Render(e, params.Context)
				var parsed []any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					emailsList = parsed
				}
			}
		case []any:
			emailsList = e
		}
	}

	if len(emailsList) == 0 {
		return nil, fmt.Errorf("emailsJson deve conter ao menos 1 e-mail válido")
	}

	respBytes, statusCode, err := resendRequest(ctx, token, "POST", "/emails/batch", nil, emailsList)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "resendBatchEmail"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. RESEND GET EMAIL ===

func GetGetEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "RESEND_GET_EMAIL",
		DisplayName:    "Resend - Obter Status do E-mail",
		Description:    "Consulta os detalhes e o status de entrega de um e-mail enviado pelo Resend.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "resend",
		GroupID:        "resend_emails",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do E-mail (Email ID)",
				Name:        "emailId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 49a3999c-0ce1-4ea6-ab68-afcd6dc2e794 ou {{ $json.id }}",
				Description: "Identificador retornado pelo envio do e-mail.",
			},
			VariableNameProperty("resendGetEmail"),
		},
	}
}

func ExecuteGetEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getResendToken(params)
	if err != nil {
		return nil, err
	}

	emailIDRaw, _ := params.Data["emailId"].(string)
	emailID, _ := template.Render(emailIDRaw, params.Context)
	emailID = strings.TrimSpace(emailID)
	if emailID == "" {
		return nil, fmt.Errorf("emailId é obrigatório")
	}

	endpoint := fmt.Sprintf("/emails/%s", emailID)
	respBytes, statusCode, err := resendRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "resendGetEmail"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
