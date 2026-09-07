package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)


// -----------------------------------------------------------------------------
// Descriptors for Sending Media
// -----------------------------------------------------------------------------

func GetSendPhotoDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_PHOTO",
		DisplayName:    "Telegram: Send a Photo Message",
		Description:    "Envia uma foto para o chat a partir de uma URL ou ficheiro binário ($binary).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "photo", "image", "media", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Photo (URL ou $binary field)",
				Name:        "photo",
				Type:        "string",
				Required:    true,
				Placeholder: "https://example.com/foto.jpg ou data ou {{ $binary.data }}",
				Description: "URL da imagem, file_id do Telegram ou nome do campo em $binary.",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Placeholder: "Legenda opcional...",
			},
			VariableNameProperty("sendPhoto"),
		},
	}
}

func GetSendAudioDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_AUDIO",
		DisplayName:    "Telegram: Send an Audio File",
		Description:    "Envia um arquivo de áudio (MP3/M4A) para o chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "audio", "voice", "mp3", "music", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Audio (URL ou $binary field)",
				Name:        "audio",
				Type:        "string",
				Required:    true,
				Placeholder: "https://example.com/audio.mp3 ou data",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
			},
			VariableNameProperty("sendAudio"),
		},
	}
}

func GetSendVideoDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_VIDEO",
		DisplayName:    "Telegram: Send a Video",
		Description:    "Envia um arquivo de vídeo (MP4) para o chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "video", "mp4", "media", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Video (URL ou $binary field)",
				Name:        "video",
				Type:        "string",
				Required:    true,
				Placeholder: "https://example.com/video.mp4 ou data",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
			},
			VariableNameProperty("sendVideo"),
		},
	}
}

func GetSendAnimationDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_ANIMATION",
		DisplayName:    "Telegram: Send an Animated File",
		Description:    "Envia uma animação/GIF ou vídeo curto em loop sem som.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "animation", "gif", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Animation (URL ou $binary field)",
				Name:        "animation",
				Type:        "string",
				Required:    true,
				Placeholder: "https://example.com/anim.gif ou data",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
			},
			VariableNameProperty("sendAnimation"),
		},
	}
}

func GetSendDocumentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_DOCUMENT",
		DisplayName:    "Telegram: Send a Document",
		Description:    "Envia um documento/arquivo geral (PDF, ZIP, DOCX, etc.) para o chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "document", "file", "pdf", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Document (URL ou $binary field)",
				Name:        "document",
				Type:        "string",
				Required:    true,
				Placeholder: "data ou https://example.com/arquivo.pdf",
				Description: "Nome do campo em $binary ou URL pública do arquivo.",
			},
			{
				DisplayName: "Caption (Legenda)",
				Name:        "caption",
				Type:        "string",
			},
			VariableNameProperty("sendDocument"),
		},
	}
}

func GetSendStickerDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_STICKER",
		DisplayName:    "Telegram: Send a Sticker",
		Description:    "Envia uma figurinha/sticker (WEBP, TGS, WEBM) para o chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "sticker", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Sticker (File ID ou URL)",
				Name:        "sticker",
				Type:        "string",
				Required:    true,
				Placeholder: "CAACAgIAAxkBAAE... ou https://example.com/sticker.webp",
			},
			VariableNameProperty("sendSticker"),
		},
	}
}

func GetSendLocationDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_LOCATION",
		DisplayName:    "Telegram: Send a Location",
		Description:    "Envia coordenadas geográficas (latitude e longitude) com mapa interativo no chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "location", "geo", "map", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Latitude",
				Name:        "latitude",
				Type:        "number",
				Required:    true,
				Placeholder: "-8.8383",
			},
			{
				DisplayName: "Longitude",
				Name:        "longitude",
				Type:        "number",
				Required:    true,
				Placeholder: "13.2344",
			},
			VariableNameProperty("sendLocation"),
		},
	}
}

func GetSendMediaGroupDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_MEDIA_GROUP",
		DisplayName:    "Telegram: Send a Media Group Message",
		Description:    "Envia um álbum agrupado de fotos e vídeos no chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "media", "album", "group", "photos", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Media Items (JSON Array)",
				Name:        "media",
				Type:        "json",
				Required:    true,
				Placeholder: `[{"type":"photo","media":"https://site.com/f1.jpg"},{"type":"photo","media":"https://site.com/f2.jpg"}]`,
				Description: "Array em formato JSON de InputMediaPhoto / InputMediaVideo.",
			},
			VariableNameProperty("sendMediaGroup"),
		},
	}
}

// -----------------------------------------------------------------------------
// Media Dispatch Helper & Executors
// -----------------------------------------------------------------------------

func dispatchMedia(ctx context.Context, params orchestrator.ExecutorParams, method, fieldName, mediaValue, caption string) ([]byte, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	if chatID == "" {
		for _, k := range []string{"to", "chat_id", "chatId", "recipient"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				chatID = v
				break
			}
		}
	}
	if chatID == "" {
		for _, k := range []string{"chat_id", "chatId", "from"} {
			if v, ok := params.Context[k]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
					chatID = s
					break
				}
			}
		}
	}
	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	renderedMedia, _ := template.Render(mediaValue, params.Context)
	renderedCaption, _ := template.Render(caption, params.Context)

	var realChatID string
	for _, k := range []string{"chat_id", "chatId", "chatIdStr"} {
		if v, ok := params.Context[k]; ok && v != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" {
				realChatID = s
				break
			}
		}
	}
	if realChatID == "" && len(params.InputItems) > 0 && params.InputItems[0] != nil {
		for _, k := range []string{"chat_id", "chatId", "chatIdStr"} {
			if v, ok := params.InputItems[0][k]; ok && v != nil {
				if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" {
					realChatID = s
					break
				}
			}
		}
	}

	// Check if mediaValue refers to a binary property in $binary
	if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
		if rawBin, exists := binMap[renderedMedia]; exists {
			binBytes, _ := json.Marshal(rawBin)
			var binObj storage.BinaryObject
			_ = json.Unmarshal(binBytes, &binObj)

			if adapter := storage.GetDefaultAdapter(); adapter != nil && binObj.StoragePath != "" {
				fileReader, err := adapter.Read(ctx, binObj.StoragePath)
				if err == nil {
					defer fileReader.Close()
					formFields := map[string]string{
						"chat_id": chatID,
					}
					if renderedCaption != "" {
						formFields["caption"] = renderedCaption
					}
					fileName := binObj.FileName
					if fileName == "" {
						fileName = "file.bin"
					}
					respBytes, err := telegramMultipartRequest(ctx, token, method, fieldName, fileName, fileReader, formFields)
					if err != nil && realChatID != "" && realChatID != chatID && strings.Contains(strings.ToLower(err.Error()), "chat not found") {
						// Retry with actual conversation chat_id
						if r2, err2 := adapter.Read(ctx, binObj.StoragePath); err2 == nil {
							defer r2.Close()
							formFields["chat_id"] = realChatID
							return telegramMultipartRequest(ctx, token, method, fieldName, fileName, r2, formFields)
						}
					}
					return respBytes, err
				}
			}
		}
	}

	// Fallback to sending as URL / file_id string
	body := map[string]any{
		"chat_id": chatID,
		fieldName: renderedMedia,
	}
	if renderedCaption != "" {
		body["caption"] = renderedCaption
	}

	respBytes, err := telegramRequest(ctx, token, method, body)
	if err != nil && realChatID != "" && realChatID != chatID && strings.Contains(strings.ToLower(err.Error()), "chat not found") {
		body["chat_id"] = realChatID
		return telegramRequest(ctx, token, method, body)
	}
	return respBytes, err
}

func ExecuteSendPhoto(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	photo := getString(params.Data, "photo", "")
	caption := getString(params.Data, "caption", "")
	if caption == "" {
		caption = getString(params.Data, "message", "")
	}
	varName := getString(params.Data, "variableName", "sendPhoto")

	if photo == "" {
		for _, k := range []string{"photo", "image", "file", "url", "document"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				photo = v
				break
			}
		}
	}
	if photo == "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && len(binMap) > 0 {
			for binKey := range binMap {
				photo = binKey
				break
			}
		}
	}

	if photo == "" {
		return nil, fmt.Errorf("photo é obrigatório")
	}

	respBytes, err := dispatchMedia(ctx, params, "sendPhoto", "photo", photo, caption)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendAudio(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	audio := getString(params.Data, "audio", "")
	caption := getString(params.Data, "caption", "")
	if caption == "" {
		caption = getString(params.Data, "message", "")
	}
	varName := getString(params.Data, "variableName", "sendAudio")

	if audio == "" {
		for _, k := range []string{"audio", "voice", "file", "url"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				audio = v
				break
			}
		}
	}
	if audio == "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && len(binMap) > 0 {
			for binKey := range binMap {
				audio = binKey
				break
			}
		}
	}

	if audio == "" {
		return nil, fmt.Errorf("audio é obrigatório")
	}

	respBytes, err := dispatchMedia(ctx, params, "sendAudio", "audio", audio, caption)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendVideo(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	video := getString(params.Data, "video", "")
	caption := getString(params.Data, "caption", "")
	if caption == "" {
		caption = getString(params.Data, "message", "")
	}
	varName := getString(params.Data, "variableName", "sendVideo")

	if video == "" {
		for _, k := range []string{"video", "file", "url"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				video = v
				break
			}
		}
	}
	if video == "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && len(binMap) > 0 {
			for binKey := range binMap {
				video = binKey
				break
			}
		}
	}

	if video == "" {
		return nil, fmt.Errorf("video é obrigatório")
	}

	respBytes, err := dispatchMedia(ctx, params, "sendVideo", "video", video, caption)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendAnimation(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	anim := getString(params.Data, "animation", "")
	caption := getString(params.Data, "caption", "")
	if caption == "" {
		caption = getString(params.Data, "message", "")
	}
	varName := getString(params.Data, "variableName", "sendAnimation")

	if anim == "" {
		for _, k := range []string{"anim", "animation", "gif", "file", "url"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				anim = v
				break
			}
		}
	}
	if anim == "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && len(binMap) > 0 {
			for binKey := range binMap {
				anim = binKey
				break
			}
		}
	}

	if anim == "" {
		return nil, fmt.Errorf("animation é obrigatório")
	}

	respBytes, err := dispatchMedia(ctx, params, "sendAnimation", "animation", anim, caption)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendDocument(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	doc := getString(params.Data, "document", "")
	caption := getString(params.Data, "caption", "")
	if caption == "" {
		caption = getString(params.Data, "message", "")
	}
	varName := getString(params.Data, "variableName", "sendDocument")

	if doc == "" {
		for _, k := range []string{"doc", "file", "document", "url", "filePath", "attachment"} {
			if v, ok := params.Data[k].(string); ok && v != "" {
				doc = v
				break
			}
		}
	}
	if doc == "" {
		// Auto-detect from $binary context if available (e.g. file downloaded by Google Drive or HTTP)
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && len(binMap) > 0 {
			for binKey := range binMap {
				doc = binKey
				break
			}
		}
	}

	if doc == "" {
		return nil, fmt.Errorf("document é obrigatório")
	}

	respBytes, err := dispatchMedia(ctx, params, "sendDocument", "document", doc, caption)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendSticker(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	sticker, _ := template.Render(getString(params.Data, "sticker", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendSticker")

	if chatID == "" || sticker == "" {
		return nil, fmt.Errorf("chatId e sticker são obrigatórios")
	}

	body := map[string]any{
		"chat_id": chatID,
		"sticker": sticker,
	}

	respBytes, err := telegramRequest(ctx, token, "sendSticker", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendLocation(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	lat := getFloat(params.Data, "latitude", 0)
	long := getFloat(params.Data, "longitude", 0)
	varName := getString(params.Data, "variableName", "sendLocation")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{
		"chat_id":   chatID,
		"latitude":  lat,
		"longitude": long,
	}

	respBytes, err := telegramRequest(ctx, token, "sendLocation", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}

func ExecuteSendMediaGroup(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	mediaRaw := params.Data["media"]
	varName := getString(params.Data, "variableName", "sendMediaGroup")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	var media any
	if str, ok := mediaRaw.(string); ok && str != "" {
		rendered, _ := template.Render(str, params.Context)
		var parsed any
		if err := json.Unmarshal([]byte(rendered), &parsed); err == nil {
			media = parsed
		} else {
			media = []any{}
		}
	} else {
		media = mediaRaw
	}

	body := map[string]any{
		"chat_id": chatID,
		"media":   media,
	}

	respBytes, err := telegramRequest(ctx, token, "sendMediaGroup", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{varName: res}, nil
}
