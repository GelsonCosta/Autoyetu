package whatsapp

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Media Action
// -----------------------------------------------------------------------------

func GetSendMediaDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_SEND_MEDIA",
		DisplayName:    "WhatsApp: Send Media / Document",
		Description:    "Envia arquivos, documentos, imagens, áudios ou vídeos no WhatsApp consumindo $binary ou URL pública.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_media",
		Tags:           []string{"whatsapp", "media", "document", "photo", "image", "send", "file"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			RecipientProperty,
			{
				DisplayName: "Media Type",
				Name:        "mediaType",
				Type:        "options",
				Required:    false,
				Default:     "document",
				Options: []node_definition.OptionValue{
					{Name: "Document (PDF, DOCX, etc.)", Value: "document"},
					{Name: "Image (JPEG, PNG)", Value: "image"},
					{Name: "Audio (MP3, OGG)", Value: "audio"},
					{Name: "Video (MP4)", Value: "video"},
				},
				Description: "Tipo de mídia a ser enviada. Se omitido, detectado automaticamente a partir da extensão do arquivo.",
			},
			{
				DisplayName: "Binary Property Name ($binary)",
				Name:        "binaryPropertyName",
				Type:        "string",
				Required:    false,
				Default:     "data",
				Placeholder: "data",
				Description: "Nome da propriedade em $binary contendo o arquivo (ex: baixado pelo Google Drive ou HTTP).",
			},
			{
				DisplayName: "Document / File URL (Opcional)",
				Name:        "link",
				Type:        "string",
				Required:    false,
				Placeholder: "https://exemplo.com/documento.pdf",
				Description: "URL pública do arquivo a enviar caso não esteja usando dados binários ($binary).",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
				Required:    false,
				Placeholder: "Segue o documento solicitado.",
				Description: "Texto de legenda que acompanha o arquivo/mídia.",
			},
			{
				DisplayName: "File Name (Opcional)",
				Name:        "fileName",
				Type:        "string",
				Required:    false,
				Placeholder: "contrato.pdf",
				Description: "Nome exibido para o arquivo ao destinatário (se omitido, usa o nome do $binary).",
			},
			VariableNameProperty("sendMedia"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Media Action
// -----------------------------------------------------------------------------

func ExecuteSendMedia(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	phoneID = strings.TrimSpace(phoneID)

	// Fallbacks para phoneID
	if phoneID == "" {
		for _, key := range []string{"phone_number_id", "phoneNumberId"} {
			if v, ok := params.Context[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
					phoneID = s
					break
				}
			}
		}
	}
	if phoneID == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"phone_number_id", "phoneNumberId"} {
					if v, ok := nested[key]; ok && v != nil {
						if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
							phoneID = s
							break
						}
					}
				}
				if phoneID != "" {
					break
				}
			}
		}
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	to = strings.TrimSpace(to)

	// Fallbacks para destinatário (to)
	if to == "" {
		for _, key := range []string{"from", "to", "phone", "sender", "wa_id", "chatId", "chat_id"} {
			if v, ok := params.Context[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); s != "" {
					to = s
					break
				}
			}
		}
	}
	if to == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"from", "to", "phone", "sender", "wa_id", "chatId", "chat_id"} {
					if v, ok := nested[key]; ok && v != nil {
						if s := fmt.Sprintf("%v", v); s != "" {
							to = s
							break
						}
					}
				}
				if to != "" {
					break
				}
			}
		}
	}

	if phoneID == "" {
		return nil, fmt.Errorf("phoneNumberId é obrigatório — configure o Phone Number ID ou conecte a um trigger do WhatsApp")
	}
	if to == "" {
		return nil, fmt.Errorf("recipient (to) é obrigatório — configure o número de destino ou conecte a um trigger do WhatsApp")
	}

	caption, _ := template.Render(getString(params.Data, "caption", ""), params.Context)
	caption = strings.TrimSpace(caption)
	if caption == "" {
		caption, _ = template.Render(getString(params.Data, "message", ""), params.Context)
		caption = strings.TrimSpace(caption)
	}
	if caption != "" {
		caption = MarkdownToWhatsAppFormat(caption)
	}

	mediaType := strings.ToLower(strings.TrimSpace(getString(params.Data, "mediaType", "")))
	link, _ := template.Render(getString(params.Data, "link", ""), params.Context)
	link = strings.TrimSpace(link)
	if link == "" {
		link, _ = template.Render(getString(params.Data, "url", ""), params.Context)
		link = strings.TrimSpace(link)
	}
	if link == "" {
		docField, _ := template.Render(getString(params.Data, "document", ""), params.Context)
		docField = strings.TrimSpace(docField)
		if strings.HasPrefix(docField, "http://") || strings.HasPrefix(docField, "https://") {
			link = docField
		}
	}

	customFileName, _ := template.Render(getString(params.Data, "fileName", ""), params.Context)
	customFileName = strings.TrimSpace(customFileName)

	var uploadedMediaID string
	var finalFileName string

	// 1. Tentar resolver de $binary se não for URL externa
	if link == "" {
		binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", "data"), params.Context)
		binaryProp = strings.TrimSpace(binaryProp)
		if binaryProp == "" {
			binaryProp = "data"
		}

		binMap, ok := params.Context["$binary"].(map[string]any)
		if !ok || binMap == nil {
			return nil, fmt.Errorf("nenhum dado binário ($binary) ou link de arquivo encontrado para envio")
		}

		rawBin, exists := binMap[binaryProp]
		if !exists {
			// Procura pelo primeiro arquivo disponível em $binary
			for _, v := range binMap {
				rawBin = v
				break
			}
		}

		if rawBin == nil {
			return nil, fmt.Errorf("propriedade binária '$binary.%s' não encontrada no contexto", binaryProp)
		}

		binBytes, _ := json.Marshal(rawBin)
		var binObj storage.BinaryObject
		_ = json.Unmarshal(binBytes, &binObj)

		adapter := storage.GetDefaultAdapter()
		if adapter == nil {
			return nil, fmt.Errorf("storage adapter não inicializado no backend")
		}

		fileReader, err := adapter.Read(ctx, binObj.StoragePath)
		if err != nil {
			return nil, fmt.Errorf("falha ao ler ficheiro binário do storage: %w", err)
		}
		defer fileReader.Close()

		finalFileName = customFileName
		if finalFileName == "" {
			finalFileName = binObj.FileName
		}
		if finalFileName == "" {
			finalFileName = "document.pdf"
		}

		mimeType := binObj.MimeType
		if mimeType == "" {
			mimeType = mime.TypeByExtension(filepath.Ext(finalFileName))
		}
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		// Detecta mediaType se omitido
		if mediaType == "" {
			mediaType = detectMediaType(finalFileName, mimeType)
		}

		uploadResp, err := whatsappMultipartUpload(ctx, token, phoneID, mimeType, finalFileName, fileReader)
		if err != nil {
			return nil, fmt.Errorf("falha ao fazer upload da mídia para o WhatsApp: %w", err)
		}

		var uploadParsed struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(uploadResp, &uploadParsed); err == nil && uploadParsed.ID != "" {
			uploadedMediaID = uploadParsed.ID
		} else {
			return nil, fmt.Errorf("Meta API não retornou media_id válido: %s", string(uploadResp))
		}
	}

	if mediaType == "" {
		if link != "" {
			mediaType = detectMediaType(link, "")
		} else {
			mediaType = "document"
		}
	}

	// 2. Construir payload de envio de mensagem de mídia
	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                cleanPhoneNumber(to),
		"type":              mediaType,
	}

	mediaObj := make(map[string]any)
	if uploadedMediaID != "" {
		mediaObj["id"] = uploadedMediaID
	} else if link != "" {
		mediaObj["link"] = link
	}

	if caption != "" && mediaType != "audio" {
		mediaObj["caption"] = caption
	}

	if mediaType == "document" {
		if finalFileName != "" {
			mediaObj["filename"] = finalFileName
		} else if customFileName != "" {
			mediaObj["filename"] = customFileName
		} else if link != "" {
			mediaObj["filename"] = filepath.Base(link)
		}
	}

	body[mediaType] = mediaObj

	respBytes, err := whatsappRequest(ctx, token, "POST", fmt.Sprintf("/%s/messages", phoneID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	varName := getString(params.Data, "variableName", "sendMedia")
	return orchestrator.WorkflowContext{
		varName:   res,
		"to":      to,
		"mediaId": uploadedMediaID,
		"caption": caption,
		"type":    mediaType,
	}, nil
}

func detectMediaType(fileName, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	mimeLower := strings.ToLower(mimeType)

	if strings.HasPrefix(mimeLower, "image/") || ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" || ext == ".gif" {
		return "image"
	}
	if strings.HasPrefix(mimeLower, "audio/") || ext == ".mp3" || ext == ".ogg" || ext == ".wav" || ext == ".m4a" || ext == ".aac" {
		return "audio"
	}
	if strings.HasPrefix(mimeLower, "video/") || ext == ".mp4" || ext == ".mov" || ext == ".avi" || ext == ".mkv" {
		return "video"
	}
	return "document"
}
