package elevenlabs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

const (
	defaultBaseURL      = "https://api.elevenlabs.io"
	defaultTTSModel     = "eleven_multilingual_v2"
	defaultSTTModel     = "scribe_v1"
	defaultSTSModel     = "eleven_multilingual_sts_v2"
	defaultOutputFormat = "mp3_44100_128"
	defaultVoiceID      = "21m00Tcm4TlvDq8ikWAM" // Rachel (premade default)
	defaultIcon         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/elevenlabs/default.svg"
)

var elevenLabsHTTPClient = &http.Client{
	Timeout: 300 * time.Second, // Long timeout for large audio generation, uploads and cloning
}

// -----------------------------------------------------------------------------
// Models and Structs
// -----------------------------------------------------------------------------

// VoiceSettings controls stability, similarity, style and speaker boost
type VoiceSettings struct {
	Stability       float64 `json:"stability"`
	SimilarityBoost float64 `json:"similarity_boost"`
	Style           float64 `json:"style,omitempty"`
	UseSpeakerBoost bool    `json:"use_speaker_boost,omitempty"`
}

// TextToSpeechRequest is the JSON payload for /v1/text-to-speech/{voice_id}
type TextToSpeechRequest struct {
	Text          string         `json:"text"`
	ModelID       string         `json:"model_id,omitempty"`
	VoiceSettings *VoiceSettings `json:"voice_settings,omitempty"`
	LanguageCode  string         `json:"language_code,omitempty"`
}

// SpeechToTextWord represents a transcribed word with timestamps
type SpeechToTextWord struct {
	Text      string  `json:"text"`
	Start     float64 `json:"start"`
	End       float64 `json:"end"`
	Type      string  `json:"type,omitempty"`
	SpeakerID string  `json:"speaker_id,omitempty"`
}

// SpeechToTextResponse represents the Scribe transcription result
type SpeechToTextResponse struct {
	LanguageCode        string             `json:"language_code"`
	LanguageProbability float64            `json:"language_probability"`
	Text                string             `json:"text"`
	Words               []SpeechToTextWord `json:"words,omitempty"`
}

// VoiceDetailResponse represents a single voice returned by /v1/voices/{voice_id}
type VoiceDetailResponse struct {
	VoiceID     string            `json:"voice_id"`
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	PreviewURL  string            `json:"preview_url,omitempty"`
	Settings    *VoiceSettings    `json:"settings,omitempty"`
}

// GetVoicesResponse is the response for /v1/voices
type GetVoicesResponse struct {
	Voices []VoiceDetailResponse `json:"voices"`
}

// CreateVoiceResponse is the response from /v1/voices/add
type CreateVoiceResponse struct {
	VoiceID string `json:"voice_id"`
}

// DeleteVoiceResponse is the response from /v1/voices/{voice_id}
type DeleteVoiceResponse struct {
	Status string `json:"status"`
}

// ElevenLabsErrorResponse handles API errors
type ElevenLabsErrorResponse struct {
	Detail any `json:"detail"`
}

// -----------------------------------------------------------------------------
// Token and Credential Resolution
// -----------------------------------------------------------------------------

func resolveElevenLabsToken(params orchestrator.ExecutorParams) (string, error) {
	// 1. Direct manual apiKey in node parameters
	if apiKeyRaw, ok := params.Data["apiKey"].(string); ok && apiKeyRaw != "" {
		rendered, _ := template.Render(apiKeyRaw, params.Context)
		if rendered != "" {
			return normalizeToken(rendered), nil
		}
	}

	// 2. Fetch from Database using credentialId
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial ElevenLabs selecionada (credentialId ou apiKey é obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeToken(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "key", "api_key", "token", "xi-api-key", "value"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeToken(val), nil
							}
						}
					}
					return normalizeToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada (%s) não possui uma chave de API válida para a ElevenLabs", credID)
}

func normalizeToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimPrefix(tok, "Bearer ")
	return tok
}

func buildBaseURL(rawBase string) string {
	rawBase = strings.TrimRight(strings.TrimSpace(rawBase), "/")
	if rawBase == "" {
		return defaultBaseURL
	}
	return rawBase
}

// -----------------------------------------------------------------------------
// API Client Calls
// -----------------------------------------------------------------------------

// CallTextToSpeech generates audio from text
func CallTextToSpeech(ctx context.Context, apiKey, baseURL, voiceID string, queryParams map[string]string, req TextToSpeechRequest) ([]byte, string, error) {
	if apiKey == "" {
		return nil, "", fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if voiceID == "" {
		voiceID = defaultVoiceID
	}

	baseURL = buildBaseURL(baseURL)
	u, err := url.Parse(fmt.Sprintf("%s/v1/text-to-speech/%s", baseURL, url.PathEscape(voiceID)))
	if err != nil {
		return nil, "", fmt.Errorf("URL inválida: %w", err)
	}

	q := u.Query()
	for k, v := range queryParams {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao serializar requisição TTS: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, "", fmt.Errorf("falha ao criar requisição HTTP: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, "", fmt.Errorf("erro de conexão com ElevenLabs TTS (%s): %w", u.String(), err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao ler áudio da ElevenLabs: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", parseAPIError(resp.StatusCode, respBytes)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "audio/mpeg"
	}

	return respBytes, contentType, nil
}

// CallSpeechToText transcribes audio into text using ElevenLabs Scribe
func CallSpeechToText(ctx context.Context, apiKey, baseURL string, audioData []byte, fileName, modelID, languageCode string, tagAudioEvents bool, timestampsGranularity string) (*SpeechToTextResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if len(audioData) == 0 {
		return nil, fmt.Errorf("nenhum dado de áudio fornecido para transcrição")
	}
	if fileName == "" {
		fileName = "audio.mp3"
	}
	if modelID == "" {
		modelID = defaultSTTModel
	}

	baseURL = buildBaseURL(baseURL)
	endpoint := fmt.Sprintf("%s/v1/speech-to-text", baseURL)

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	part, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar multipart form file: %w", err)
	}
	if _, err := part.Write(audioData); err != nil {
		return nil, fmt.Errorf("falha ao gravar áudio no multipart form: %w", err)
	}

	_ = w.WriteField("model_id", modelID)
	if languageCode != "" {
		_ = w.WriteField("language_code", languageCode)
	}
	if tagAudioEvents {
		_ = w.WriteField("tag_audio_events", "true")
	} else {
		_ = w.WriteField("tag_audio_events", "false")
	}
	if timestampsGranularity != "" {
		_ = w.WriteField("timestamps_granularity", timestampsGranularity)
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("falha ao fechar multipart writer: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &b)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição STT: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("Content-Type", w.FormDataContentType())
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com ElevenLabs STT: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta STT da ElevenLabs: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBytes)
	}

	var sttResp SpeechToTextResponse
	if err := json.Unmarshal(respBytes, &sttResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar resposta STT: %w | Resposta: %s", err, string(respBytes))
	}

	return &sttResp, nil
}

// CallSpeechToSpeech transforms an input voice into a target voice
func CallSpeechToSpeech(ctx context.Context, apiKey, baseURL, voiceID string, queryParams map[string]string, audioData []byte, fileName, modelID string, voiceSettings *VoiceSettings, removeBackgroundNoise bool) ([]byte, string, error) {
	if apiKey == "" {
		return nil, "", fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if voiceID == "" {
		voiceID = defaultVoiceID
	}
	if len(audioData) == 0 {
		return nil, "", fmt.Errorf("nenhum dado de áudio fornecido para Speech to Speech")
	}
	if fileName == "" {
		fileName = "source.mp3"
	}
	if modelID == "" {
		modelID = defaultSTSModel
	}

	baseURL = buildBaseURL(baseURL)
	u, err := url.Parse(fmt.Sprintf("%s/v1/speech-to-speech/%s", baseURL, url.PathEscape(voiceID)))
	if err != nil {
		return nil, "", fmt.Errorf("URL inválida: %w", err)
	}

	q := u.Query()
	for k, v := range queryParams {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	part, err := w.CreateFormFile("audio", fileName)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao criar multipart form file: %w", err)
	}
	if _, err := part.Write(audioData); err != nil {
		return nil, "", fmt.Errorf("falha ao gravar áudio no multipart form: %w", err)
	}

	_ = w.WriteField("model_id", modelID)
	if voiceSettings != nil {
		if vsBytes, err := json.Marshal(voiceSettings); err == nil {
			_ = w.WriteField("voice_settings", string(vsBytes))
		}
	}
	if removeBackgroundNoise {
		_ = w.WriteField("remove_background_noise", "true")
	}

	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("falha ao fechar multipart writer: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), &b)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao criar requisição STS: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("Content-Type", w.FormDataContentType())
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, "", fmt.Errorf("erro de conexão com ElevenLabs STS: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao ler áudio transformado da ElevenLabs: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", parseAPIError(resp.StatusCode, respBytes)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "audio/mpeg"
	}

	return respBytes, contentType, nil
}

// CallGetVoice retrieves details of a specific voice
func CallGetVoice(ctx context.Context, apiKey, baseURL, voiceID string, withSettings bool) (*VoiceDetailResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if voiceID == "" {
		return nil, fmt.Errorf("voiceId é obrigatório para obter detalhes da voz")
	}

	baseURL = buildBaseURL(baseURL)
	u, err := url.Parse(fmt.Sprintf("%s/v1/voices/%s", baseURL, url.PathEscape(voiceID)))
	if err != nil {
		return nil, fmt.Errorf("URL inválida: %w", err)
	}

	if withSettings {
		q := u.Query()
		q.Set("with_settings", "true")
		u.RawQuery = q.Encode()
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição GET voice: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com ElevenLabs GET voice: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler dados da voz: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBytes)
	}

	var voiceResp VoiceDetailResponse
	if err := json.Unmarshal(respBytes, &voiceResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar dados da voz: %w", err)
	}

	return &voiceResp, nil
}

// CallGetManyVoices lists all available voices with optional filtering
func CallGetManyVoices(ctx context.Context, apiKey, baseURL string, search, category string) (*GetVoicesResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}

	baseURL = buildBaseURL(baseURL)
	endpoint := fmt.Sprintf("%s/v1/voices", baseURL)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de listagem de vozes: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com ElevenLabs list voices: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler lista de vozes: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBytes)
	}

	var voicesResp GetVoicesResponse
	if err := json.Unmarshal(respBytes, &voicesResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar lista de vozes: %w", err)
	}

	// Apply optional client-side filters if requested
	if search != "" || (category != "" && category != "all") {
		filtered := make([]VoiceDetailResponse, 0, len(voicesResp.Voices))
		searchLower := strings.ToLower(strings.TrimSpace(search))

		for _, v := range voicesResp.Voices {
			if category != "" && category != "all" && !strings.EqualFold(v.Category, category) {
				continue
			}
			if searchLower != "" {
				nameMatch := strings.Contains(strings.ToLower(v.Name), searchLower)
				descMatch := strings.Contains(strings.ToLower(v.Description), searchLower)
				if !nameMatch && !descMatch {
					continue
				}
			}
			filtered = append(filtered, v)
		}
		voicesResp.Voices = filtered
	}

	return &voicesResp, nil
}

// CallCreateVoiceClone creates an instant clone voice from audio sample files
func CallCreateVoiceClone(ctx context.Context, apiKey, baseURL, name, description string, labels map[string]string, removeBackgroundNoise bool, files [][]byte, fileNames []string) (*CreateVoiceResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if name == "" {
		return nil, fmt.Errorf("nome da voz ('name') é obrigatório para clonagem de voz")
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("pelo menos uma amostra de áudio ('files') é obrigatória para clonagem de voz")
	}

	baseURL = buildBaseURL(baseURL)
	endpoint := fmt.Sprintf("%s/v1/voices/add", baseURL)

	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	_ = w.WriteField("name", name)
	if description != "" {
		_ = w.WriteField("description", description)
	}
	if len(labels) > 0 {
		if lBytes, err := json.Marshal(labels); err == nil {
			_ = w.WriteField("labels", string(lBytes))
		}
	}
	if removeBackgroundNoise {
		_ = w.WriteField("remove_background_noise", "true")
	}

	for i, fileBytes := range files {
		fn := "sample.mp3"
		if i < len(fileNames) && fileNames[i] != "" {
			fn = fileNames[i]
		} else if i > 0 {
			fn = fmt.Sprintf("sample_%d.mp3", i+1)
		}
		part, err := w.CreateFormFile("files", fn)
		if err != nil {
			return nil, fmt.Errorf("falha ao adicionar amostra %s ao multipart form: %w", fn, err)
		}
		if _, err := part.Write(fileBytes); err != nil {
			return nil, fmt.Errorf("falha ao escrever bytes da amostra %s: %w", fn, err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("falha ao fechar multipart writer: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &b)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de clone de voz: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("Content-Type", w.FormDataContentType())
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com ElevenLabs Voice Clone: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da criação de clone de voz: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBytes)
	}

	var createResp CreateVoiceResponse
	if err := json.Unmarshal(respBytes, &createResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar resposta de criação de voz: %w", err)
	}

	return &createResp, nil
}

// CallDeleteVoice deletes a custom or cloned voice
func CallDeleteVoice(ctx context.Context, apiKey, baseURL, voiceID string) (*DeleteVoiceResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da ElevenLabs é obrigatória")
	}
	if voiceID == "" {
		return nil, fmt.Errorf("voiceId é obrigatório para exclusão de voz")
	}

	baseURL = buildBaseURL(baseURL)
	endpoint := fmt.Sprintf("%s/v1/voices/%s", baseURL, url.PathEscape(voiceID))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de exclusão de voz: %w", err)
	}

	httpReq.Header.Set("xi-api-key", apiKey)
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := elevenLabsHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão ao excluir voz na ElevenLabs: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta de exclusão: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBytes)
	}

	var delResp DeleteVoiceResponse
	if err := json.Unmarshal(respBytes, &delResp); err != nil {
		delResp = DeleteVoiceResponse{Status: "ok"}
	}

	return &delResp, nil
}

func parseAPIError(statusCode int, respBytes []byte) error {
	var errResp ElevenLabsErrorResponse
	if err := json.Unmarshal(respBytes, &errResp); err == nil && errResp.Detail != nil {
		switch d := errResp.Detail.(type) {
		case string:
			return fmt.Errorf("erro da ElevenLabs (HTTP %d): %s", statusCode, d)
		case map[string]any:
			if msg, ok := d["message"].(string); ok && msg != "" {
				return fmt.Errorf("erro da ElevenLabs (HTTP %d, %v): %s", statusCode, d["status"], msg)
			}
		}
	}
	return fmt.Errorf("erro da ElevenLabs (HTTP %d): %s", statusCode, string(respBytes))
}
