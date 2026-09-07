package elevenlabs

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// ExecuteElevenLabs is the central router and executor for the ELEVENLABS Action node
func ExecuteElevenLabs(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey, err := resolveElevenLabsToken(params)
	if err != nil {
		return nil, err
	}

	baseURL := parseParamString(params.Data, "baseUrl", params.Context, defaultBaseURL)
	varName := parseParamString(params.Data, "variableName", params.Context, "elevenlabs")
	if varName == "" {
		varName = "elevenlabs"
	}

	resource := parseParamString(params.Data, "resource", params.Context, "speech")

	var outputResult map[string]any

	if resource == "voice" {
		operation := parseParamString(params.Data, "voiceOperation", params.Context, "getMany")
		if op := parseParamString(params.Data, "operation", params.Context, ""); op == "get" || op == "getMany" || op == "createClone" || op == "delete" {
			operation = op
		}

		switch operation {
		case "get":
			outputResult, err = executeGetVoice(ctx, apiKey, baseURL, params)
		case "getMany":
			outputResult, err = executeGetManyVoices(ctx, apiKey, baseURL, params)
		case "createClone":
			outputResult, err = executeCreateVoiceClone(ctx, apiKey, baseURL, params)
		case "delete":
			outputResult, err = executeDeleteVoice(ctx, apiKey, baseURL, params)
		default:
			outputResult, err = executeGetManyVoices(ctx, apiKey, baseURL, params)
		}
	} else {
		// resource == "speech"
		operation := parseParamString(params.Data, "operation", params.Context, "textToSpeech")

		switch operation {
		case "textToSpeech":
			outputResult, err = executeTextToSpeech(ctx, apiKey, baseURL, params)
		case "speechToText":
			outputResult, err = executeSpeechToText(ctx, apiKey, baseURL, params)
		case "speechToSpeech":
			outputResult, err = executeSpeechToSpeech(ctx, apiKey, baseURL, params)
		default:
			outputResult, err = executeTextToSpeech(ctx, apiKey, baseURL, params)
		}
	}

	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext(outputResult), nil
}

// -----------------------------------------------------------------------------
// 1. SPEECH: TEXT TO SPEECH
// -----------------------------------------------------------------------------

func executeTextToSpeech(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	text := parseParamString(params.Data, "text", params.Context, "")
	if text == "" {
		return nil, fmt.Errorf("o campo 'text' (texto a sintetizar) é obrigatório")
	}

	voiceID := parseParamString(params.Data, "voiceId", params.Context, defaultVoiceID)
	modelID := parseParamString(params.Data, "ttsModelId", params.Context, defaultTTSModel)
	outputFormat := parseParamString(params.Data, "outputFormat", params.Context, defaultOutputFormat)
	langCode := parseParamString(params.Data, "languageCode", params.Context, "")
	binaryPropName := parseParamString(params.Data, "outputBinaryPropertyName", params.Context, "data")
	if binaryPropName == "" {
		binaryPropName = "data"
	}

	stability := parseParamFloat(params.Data, "stability", params.Context, 0.5)
	similarityBoost := parseParamFloat(params.Data, "similarityBoost", params.Context, 0.75)
	style := parseParamFloat(params.Data, "style", params.Context, 0.0)
	useSpeakerBoost := parseParamBool(params.Data, "useSpeakerBoost", params.Context, true)

	queryParams := map[string]string{
		"output_format": outputFormat,
	}

	req := TextToSpeechRequest{
		Text:    text,
		ModelID: modelID,
		VoiceSettings: &VoiceSettings{
			Stability:       stability,
			SimilarityBoost: similarityBoost,
			Style:           style,
			UseSpeakerBoost: useSpeakerBoost,
		},
	}
	if langCode != "" {
		req.LanguageCode = langCode
	}

	audioBytes, contentType, err := CallTextToSpeech(ctx, apiKey, baseURL, voiceID, queryParams, req)
	if err != nil {
		return nil, err
	}

	// Persist audio into Autoyetu binary storage ($binary)
	ext := "mp3"
	if strings.Contains(outputFormat, "pcm") {
		ext = "wav"
	} else if strings.Contains(outputFormat, "ulaw") {
		ext = "ulaw"
	}
	fileName := fmt.Sprintf("speech_%d.%s", time.Now().Unix(), ext)

	binObj, err := saveAudioToBinary(ctx, params, binaryPropName, fileName, contentType, audioBytes)
	if err != nil {
		// Non-fatal warning if storage adapter is not initialized in lightweight tests
		binObj = storage.BinaryObject{
			FileName: fileName,
			MimeType: contentType,
			FileSize: int64(len(audioBytes)),
		}
	}

	base64Audio := base64.StdEncoding.EncodeToString(audioBytes)

	return map[string]any{
		"voiceId":         voiceID,
		"modelId":         modelID,
		"outputFormat":    outputFormat,
		"charactersCount": len([]rune(text)),
		"fileSize":        len(audioBytes),
		"mimeType":        contentType,
		"fileName":        fileName,
		"audioBase64":     base64Audio,
		"binaryProperty":  binaryPropName,
		"binary":          binObj,
		"success":         true,
	}, nil
}

// -----------------------------------------------------------------------------
// 2. SPEECH: SPEECH TO TEXT (SCRIBE)
// -----------------------------------------------------------------------------

func executeSpeechToText(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	audioData, fileName, err := resolveAudioBytes(ctx, params)
	if err != nil {
		return nil, err
	}

	modelID := parseParamString(params.Data, "sttModelId", params.Context, defaultSTTModel)
	langCode := parseParamString(params.Data, "languageCode", params.Context, "")
	tagEvents := parseParamBool(params.Data, "tagAudioEvents", params.Context, true)
	granularity := parseParamString(params.Data, "timestampsGranularity", params.Context, "word")

	resp, err := CallSpeechToText(ctx, apiKey, baseURL, audioData, fileName, modelID, langCode, tagEvents, granularity)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"text":                resp.Text,
		"output":              resp.Text,
		"languageCode":        resp.LanguageCode,
		"languageProbability": resp.LanguageProbability,
		"words":               resp.Words,
		"wordsCount":          len(resp.Words),
		"modelId":             modelID,
		"success":             true,
	}, nil
}

// -----------------------------------------------------------------------------
// 3. SPEECH: SPEECH TO SPEECH
// -----------------------------------------------------------------------------

func executeSpeechToSpeech(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	voiceID := parseParamString(params.Data, "voiceId", params.Context, defaultVoiceID)
	modelID := parseParamString(params.Data, "stsModelId", params.Context, defaultSTSModel)
	outputFormat := parseParamString(params.Data, "outputFormat", params.Context, defaultOutputFormat)
	removeNoise := parseParamBool(params.Data, "removeBackgroundNoise", params.Context, false)
	binaryPropName := parseParamString(params.Data, "outputBinaryPropertyName", params.Context, "data")
	if binaryPropName == "" {
		binaryPropName = "data"
	}

	stability := parseParamFloat(params.Data, "stability", params.Context, 0.5)
	similarityBoost := parseParamFloat(params.Data, "similarityBoost", params.Context, 0.8)
	style := parseParamFloat(params.Data, "style", params.Context, 0.0)
	useSpeakerBoost := parseParamBool(params.Data, "useSpeakerBoost", params.Context, true)

	audioData, fileName, err := resolveAudioBytes(ctx, params)
	if err != nil {
		return nil, err
	}

	queryParams := map[string]string{
		"output_format": outputFormat,
	}

	voiceSettings := &VoiceSettings{
		Stability:       stability,
		SimilarityBoost: similarityBoost,
		Style:           style,
		UseSpeakerBoost: useSpeakerBoost,
	}

	audioBytes, contentType, err := CallSpeechToSpeech(ctx, apiKey, baseURL, voiceID, queryParams, audioData, fileName, modelID, voiceSettings, removeNoise)
	if err != nil {
		return nil, err
	}

	ext := "mp3"
	if strings.Contains(outputFormat, "pcm") {
		ext = "wav"
	}
	outFileName := fmt.Sprintf("sts_%d.%s", time.Now().Unix(), ext)

	binObj, err := saveAudioToBinary(ctx, params, binaryPropName, outFileName, contentType, audioBytes)
	if err != nil {
		binObj = storage.BinaryObject{
			FileName: outFileName,
			MimeType: contentType,
			FileSize: int64(len(audioBytes)),
		}
	}

	base64Audio := base64.StdEncoding.EncodeToString(audioBytes)

	return map[string]any{
		"voiceId":        voiceID,
		"modelId":        modelID,
		"outputFormat":   outputFormat,
		"fileSize":       len(audioBytes),
		"mimeType":       contentType,
		"fileName":       outFileName,
		"audioBase64":    base64Audio,
		"binaryProperty": binaryPropName,
		"binary":         binObj,
		"success":        true,
	}, nil
}

// -----------------------------------------------------------------------------
// 4. VOICE: GET
// -----------------------------------------------------------------------------

func executeGetVoice(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	voiceID := parseParamString(params.Data, "voiceId", params.Context, "")
	if voiceID == "" {
		return nil, fmt.Errorf("o campo 'voiceId' é obrigatório para a operação Get Voice")
	}
	withSettings := parseParamBool(params.Data, "withSettings", params.Context, true)

	voice, err := CallGetVoice(ctx, apiKey, baseURL, voiceID, withSettings)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"voiceId":     voice.VoiceID,
		"name":        voice.Name,
		"category":    voice.Category,
		"description": voice.Description,
		"labels":      voice.Labels,
		"previewUrl":  voice.PreviewURL,
		"settings":    voice.Settings,
		"success":     true,
	}, nil
}

// -----------------------------------------------------------------------------
// 5. VOICE: GET MANY (LIST VOICES)
// -----------------------------------------------------------------------------

func executeGetManyVoices(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	search := parseParamString(params.Data, "search", params.Context, "")
	category := parseParamString(params.Data, "voiceCategory", params.Context, "all")

	resp, err := CallGetManyVoices(ctx, apiKey, baseURL, search, category)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"voices":   resp.Voices,
		"count":    len(resp.Voices),
		"search":   search,
		"category": category,
		"success":  true,
	}, nil
}

// -----------------------------------------------------------------------------
// 6. VOICE: CREATE CLONE
// -----------------------------------------------------------------------------

func executeCreateVoiceClone(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	name := parseParamString(params.Data, "name", params.Context, "")
	if name == "" {
		return nil, fmt.Errorf("o campo 'name' (nome da voz) é obrigatório para Create Clone")
	}

	description := parseParamString(params.Data, "description", params.Context, "")
	labelsRaw := parseParamString(params.Data, "labels", params.Context, "")
	removeNoise := parseParamBool(params.Data, "removeBackgroundNoise", params.Context, false)

	var labels map[string]string
	if labelsRaw != "" && strings.HasPrefix(strings.TrimSpace(labelsRaw), "{") {
		_ = json.Unmarshal([]byte(labelsRaw), &labels)
	}

	audioBytes, fileName, err := resolveAudioBytes(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar amostra de áudio para clone: %w", err)
	}

	files := [][]byte{audioBytes}
	fileNames := []string{fileName}

	createResp, err := CallCreateVoiceClone(ctx, apiKey, baseURL, name, description, labels, removeNoise, files, fileNames)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"voiceId":     createResp.VoiceID,
		"name":        name,
		"description": description,
		"labels":      labels,
		"samples":     len(files),
		"success":     true,
	}, nil
}

// -----------------------------------------------------------------------------
// 7. VOICE: DELETE
// -----------------------------------------------------------------------------

func executeDeleteVoice(ctx context.Context, apiKey, baseURL string, params orchestrator.ExecutorParams) (map[string]any, error) {
	voiceID := parseParamString(params.Data, "voiceId", params.Context, "")
	if voiceID == "" {
		return nil, fmt.Errorf("o campo 'voiceId' é obrigatório para a operação Delete Voice")
	}

	delResp, err := CallDeleteVoice(ctx, apiKey, baseURL, voiceID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"voiceId": voiceID,
		"status":  delResp.Status,
		"deleted": true,
		"success": true,
	}, nil
}

// -----------------------------------------------------------------------------
// Storage and Audio Helpers
// -----------------------------------------------------------------------------

// resolveAudioBytes retrieves audio data from $binary, URL or Base64
func resolveAudioBytes(ctx context.Context, params orchestrator.ExecutorParams) ([]byte, string, error) {
	audioSource := parseParamString(params.Data, "audioSource", params.Context, "binary")

	switch audioSource {
	case "url":
		audioURL := parseParamString(params.Data, "audioUrl", params.Context, "")
		if audioURL == "" {
			return nil, "", fmt.Errorf("o campo 'audioUrl' é obrigatório quando a origem é 'url'")
		}
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, audioURL, nil)
		if err != nil {
			return nil, "", fmt.Errorf("URL de áudio inválida: %w", err)
		}
		resp, err := elevenLabsHTTPClient.Do(httpReq)
		if err != nil {
			return nil, "", fmt.Errorf("falha ao descarregar áudio de '%s': %w", audioURL, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, "", fmt.Errorf("servidor retornou HTTP %d ao baixar áudio de '%s'", resp.StatusCode, audioURL)
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", fmt.Errorf("falha ao ler bytes do áudio: %w", err)
		}
		return data, "audio_url.mp3", nil

	case "base64":
		rawB64 := parseParamString(params.Data, "audioBase64", params.Context, "")
		if rawB64 == "" {
			return nil, "", fmt.Errorf("o campo 'audioBase64' é obrigatório quando a origem é 'base64'")
		}
		// Strip data URI prefix if present (e.g. data:audio/mp3;base64,...)
		if idx := strings.Index(rawB64, ","); idx != -1 && strings.Contains(rawB64[:idx], "base64") {
			rawB64 = rawB64[idx+1:]
		}
		rawB64 = strings.TrimSpace(rawB64)
		decoded, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			return nil, "", fmt.Errorf("falha ao decodificar Base64 de áudio: %w", err)
		}
		return decoded, "audio_base64.mp3", nil

	default: // "binary"
		binPropName := parseParamString(params.Data, "binaryPropertyName", params.Context, "data")
		if binPropName == "" {
			binPropName = "data"
		}

		// Look inside $binary map in context
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
			if rawObj, exists := binMap[binPropName]; exists {
				return readBytesFromBinaryObject(ctx, rawObj)
			}
			// Fallback: search for first available key in $binary
			for _, v := range binMap {
				return readBytesFromBinaryObject(ctx, v)
			}
		}

		// Look inside input items
		for _, item := range params.InputItems {
			if binMap, ok := item["$binary"].(map[string]any); ok && binMap != nil {
				if rawObj, exists := binMap[binPropName]; exists {
					return readBytesFromBinaryObject(ctx, rawObj)
				}
				for _, v := range binMap {
					return readBytesFromBinaryObject(ctx, v)
				}
			}
		}

		return nil, "", fmt.Errorf("nenhum dado binário encontrado em $binary.%s. Verifique se o nó anterior gerou um arquivo binário", binPropName)
	}
}

func readBytesFromBinaryObject(ctx context.Context, rawObj any) ([]byte, string, error) {
	if binObj, ok := rawObj.(storage.BinaryObject); ok {
		if binObj.StoragePath != "" {
			stream, err := storage.ReadStream(ctx, binObj.StoragePath)
			if err == nil && stream != nil {
				defer stream.Close()
				data, readErr := io.ReadAll(stream)
				if readErr == nil && len(data) > 0 {
					return data, binObj.FileName, nil
				}
			}
		}
	}

	// If rawObj is a map (deserialized JSON)
	if m, ok := rawObj.(map[string]any); ok {
		storagePath := fmt.Sprint(m["storagePath"])
		fileName := fmt.Sprint(m["fileName"])
		if fileName == "" || fileName == "<nil>" {
			fileName = "audio.mp3"
		}
		if storagePath != "" && storagePath != "<nil>" {
			stream, err := storage.ReadStream(ctx, storagePath)
			if err == nil && stream != nil {
				defer stream.Close()
				data, readErr := io.ReadAll(stream)
				if readErr == nil && len(data) > 0 {
					return data, fileName, nil
				}
			}
		}
		// In-memory base64 or raw data fallback
		if b64, ok := m["base64"].(string); ok && b64 != "" {
			if decoded, err := base64.StdEncoding.DecodeString(b64); err == nil {
				return decoded, fileName, nil
			}
		}
		if dataStr, ok := m["data"].(string); ok && dataStr != "" {
			if decoded, err := base64.StdEncoding.DecodeString(dataStr); err == nil {
				return decoded, fileName, nil
			}
		}
	}

	// If already []byte
	if b, ok := rawObj.([]byte); ok {
		return b, "audio.mp3", nil
	}

	return nil, "", fmt.Errorf("formato de objeto binário inválido ou inacessível no storage")
}

func saveAudioToBinary(ctx context.Context, params orchestrator.ExecutorParams, propName, fileName, mimeType string, data []byte) (storage.BinaryObject, error) {
	execID := params.WorkflowID
	if eID, ok := params.Context["$executionID"].(string); ok && eID != "" {
		execID = eID
	}

	binObj, err := storage.SaveStream(ctx, execID, fileName, mimeType, bytes.NewReader(data))
	if err != nil {
		return storage.BinaryObject{}, err
	}

	if params.Context == nil {
		params.Context = make(orchestrator.WorkflowContext)
	}

	var binMap map[string]any
	if curr, ok := params.Context["$binary"].(map[string]any); ok && curr != nil {
		binMap = curr
	} else {
		binMap = make(map[string]any)
		params.Context["$binary"] = binMap
	}

	binMap[propName] = binObj

	return binObj, nil
}

// -----------------------------------------------------------------------------
// Param Parsing Utilities
// -----------------------------------------------------------------------------

func parseParamString(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal string) string {
	if val, ok := data[key]; ok && val != nil {
		str := fmt.Sprintf("%v", val)
		if strings.Contains(str, "{{") {
			rendered, err := template.Render(str, ctx)
			if err == nil && rendered != "" {
				return strings.TrimSpace(rendered)
			}
		}
		if str != "" {
			return strings.TrimSpace(str)
		}
	}
	return defaultVal
}

func parseParamFloat(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal float64) float64 {
	if val, ok := data[key]; ok && val != nil {
		switch v := val.(type) {
		case float64:
			return v
		case float32:
			return float64(v)
		case int:
			return float64(v)
		case int64:
			return float64(v)
		case string:
			if strings.Contains(v, "{{") {
				rendered, err := template.Render(v, ctx)
				if err == nil && rendered != "" {
					var f float64
					if _, err := fmt.Sscanf(rendered, "%f", &f); err == nil {
						return f
					}
				}
			}
			var f float64
			if _, err := fmt.Sscanf(v, "%f", &f); err == nil {
				return f
			}
		}
	}
	return defaultVal
}

func parseParamBool(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal bool) bool {
	if val, ok := data[key]; ok && val != nil {
		switch v := val.(type) {
		case bool:
			return v
		case string:
			vLower := strings.ToLower(strings.TrimSpace(v))
			if vLower == "true" || vLower == "1" {
				return true
			}
			if vLower == "false" || vLower == "0" {
				return false
			}
		}
	}
	return defaultVal
}
