package elevenlabs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestElevenLabsDescriptor(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	Register(r, "https://example.com/elevenlabs.svg")

	desc, ok := r.GetDescriptor("ELEVENLABS")
	if !ok {
		t.Fatalf("nó ELEVENLABS não encontrado no registro")
	}

	if desc.Type != "ELEVENLABS" {
		t.Errorf("esperado type ELEVENLABS, obtido %s", desc.Type)
	}

	if desc.Category != "action" {
		t.Errorf("esperado category action, obtido %s", desc.Category)
	}

	if desc.IntegrationID != "elevenlabs" {
		t.Errorf("esperado integrationId elevenlabs, obtido %s", desc.IntegrationID)
	}

	// Verificar se resource possui speech e voice
	var resourceProp *node_definition.NodeProperty
	var speechOpProp *node_definition.NodeProperty
	var voiceOpProp *node_definition.NodeProperty

	for _, prop := range desc.Properties {
		if prop.Name == "resource" {
			resourceProp = &prop
		}
		if prop.Name == "operation" {
			speechOpProp = &prop
		}
		if prop.Name == "voiceOperation" {
			voiceOpProp = &prop
		}
	}

	if resourceProp == nil {
		t.Fatalf("propriedade 'resource' não encontrada no descritor")
	}
	if speechOpProp == nil {
		t.Fatalf("propriedade 'operation' não encontrada no descritor")
	}
	if voiceOpProp == nil {
		t.Fatalf("propriedade 'voiceOperation' não encontrada no descritor")
	}

	// Validar operações de Speech
	expectedSpeechOps := map[string]bool{
		"textToSpeech":   false,
		"speechToText":   false,
		"speechToSpeech": false,
	}
	for _, opt := range speechOpProp.Options {
		valStr := opt.Value.(string)
		if _, ok := expectedSpeechOps[valStr]; ok {
			expectedSpeechOps[valStr] = true
		}
	}
	for op, found := range expectedSpeechOps {
		if !found {
			t.Errorf("operação de speech esperada '%s' não encontrada", op)
		}
	}

	// Validar operações de Voice
	expectedVoiceOps := map[string]bool{
		"get":         false,
		"getMany":     false,
		"createClone": false,
		"delete":      false,
	}
	for _, opt := range voiceOpProp.Options {
		valStr := opt.Value.(string)
		if _, ok := expectedVoiceOps[valStr]; ok {
			expectedVoiceOps[valStr] = true
		}
	}
	for op, found := range expectedVoiceOps {
		if !found {
			t.Errorf("operação de voice esperada '%s' não encontrada", op)
		}
	}

	exec, ok := r.GetExecutor("ELEVENLABS")
	if !ok || exec == nil {
		t.Errorf("executor para ELEVENLABS não encontrado ou nulo")
	}
}

func TestElevenLabsTextToSpeech(t *testing.T) {
	mockAudioContent := []byte("FAKE_MP3_AUDIO_STREAM_DATA_12345")

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "xi-test-key-123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"detail": "Invalid API key"}`))
			return
		}
		if !strings.Contains(r.URL.Path, "/v1/text-to-speech/21m00Tcm4TlvDq8ikWAM") {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(http.StatusOK)
		w.Write(mockAudioContent)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "xi-test-key-123",
			"baseUrl":      mockServer.URL,
			"resource":     "speech",
			"operation":    "textToSpeech",
			"voiceId":      "21m00Tcm4TlvDq8ikWAM",
			"text":         "Olá mundo, este é um teste da ElevenLabs!",
			"variableName": "mySpeech",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteElevenLabs(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteElevenLabs TTS falhou: %v", err)
	}

	if success, ok := outCtx["success"].(bool); !ok || !success {
		t.Errorf("esperado success = true, obtido %v", outCtx["success"])
	}

	if b64, ok := outCtx["audioBase64"].(string); !ok || b64 == "" {
		t.Errorf("audioBase64 vazio ou inválido")
	}

	// Verificar ausência de duplicação e que a engine faz o isolamento sem auto-aninhamento
	if _, ok := outCtx["mySpeech"]; ok {
		t.Errorf("saída não deve ser aninhada no executor para evitar dupla recursão no engine")
	}

	// Verificar que a serialização JSON é estritamente acíclica
	if _, err := json.Marshal(outCtx); err != nil {
		t.Fatalf("outCtx possui erro de serialização JSON / ciclo: %v", err)
	}
}

func TestElevenLabsSpeechToText(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "xi-test-key-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		resp := SpeechToTextResponse{
			LanguageCode:        "por",
			LanguageProbability: 0.99,
			Text:                "Transcrevendo fala para texto com precisão.",
			Words: []SpeechToTextWord{
				{Text: "Transcrevendo", Start: 0.0, End: 0.8},
				{Text: "fala", Start: 0.8, End: 1.2},
				{Text: "para", Start: 1.2, End: 1.4},
				{Text: "texto", Start: 1.4, End: 1.9},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	fakeAudioBase64 := base64.StdEncoding.EncodeToString([]byte("AUDIO_DATA_FOR_STT"))

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "xi-test-key-123",
			"baseUrl":      mockServer.URL,
			"resource":     "speech",
			"operation":    "speechToText",
			"audioSource":  "base64",
			"audioBase64":  fakeAudioBase64,
			"variableName": "mySTT",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteElevenLabs(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteElevenLabs STT falhou: %v", err)
	}

	if text, ok := outCtx["text"].(string); !ok || text != "Transcrevendo fala para texto com precisão." {
		t.Errorf("texto inesperado: %v", outCtx["text"])
	}

	if lang, ok := outCtx["languageCode"].(string); !ok || lang != "por" {
		t.Errorf("idioma inesperado: %v", outCtx["languageCode"])
	}

	if _, err := json.Marshal(outCtx); err != nil {
		t.Fatalf("outCtx STT contém erro de serialização: %v", err)
	}
}

func TestElevenLabsSpeechToSpeech(t *testing.T) {
	mockTransformedAudio := []byte("TRANSFORMED_AUDIO_STREAM")

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "xi-test-key-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(http.StatusOK)
		w.Write(mockTransformedAudio)
	}))
	defer mockServer.Close()

	fakeAudioBase64 := base64.StdEncoding.EncodeToString([]byte("INPUT_VOICE_AUDIO"))

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "xi-test-key-123",
			"baseUrl":      mockServer.URL,
			"resource":     "speech",
			"operation":    "speechToSpeech",
			"voiceId":      "21m00Tcm4TlvDq8ikWAM",
			"audioSource":  "base64",
			"audioBase64":  fakeAudioBase64,
			"variableName": "mySTS",
		},
		Context: make(map[string]any),
	}

	outCtx, err := ExecuteElevenLabs(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteElevenLabs STS falhou: %v", err)
	}

	if success, ok := outCtx["success"].(bool); !ok || !success {
		t.Errorf("esperado success = true")
	}

	if _, err := json.Marshal(outCtx); err != nil {
		t.Fatalf("outCtx STS possui ciclo: %v", err)
	}
}

func TestElevenLabsVoiceOperations(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "xi-test-key-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		// 1. GET /v1/voices/{id}
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/voices/voice-123") {
			resp := VoiceDetailResponse{
				VoiceID:     "voice-123",
				Name:        "Narrador Pro",
				Category:    "cloned",
				Description: "Voz profissional para documentários",
				PreviewURL:  "https://example.com/preview.mp3",
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		// 2. GET /v1/voices
		if r.Method == http.MethodGet && r.URL.Path == "/v1/voices" {
			resp := GetVoicesResponse{
				Voices: []VoiceDetailResponse{
					{VoiceID: "v1", Name: "Rachel", Category: "premade"},
					{VoiceID: "v2", Name: "Adam", Category: "premade"},
					{VoiceID: "v3", Name: "Meu Clone", Category: "cloned"},
				},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		// 3. POST /v1/voices/add
		if r.Method == http.MethodPost && r.URL.Path == "/v1/voices/add" {
			resp := CreateVoiceResponse{
				VoiceID: "newly-created-voice-999",
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		// 4. DELETE /v1/voices/{id}
		if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/voices/") {
			resp := DeleteVoiceResponse{Status: "ok"}
			json.NewEncoder(w).Encode(resp)
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	// 1. Test Get Voice
	getParams := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":         "xi-test-key-123",
			"baseUrl":        mockServer.URL,
			"resource":       "voice",
			"voiceOperation": "get",
			"voiceId":        "voice-123",
		},
		Context: make(map[string]any),
	}
	getOut, err := ExecuteElevenLabs(context.Background(), getParams)
	if err != nil {
		t.Fatalf("Get Voice falhou: %v", err)
	}
	if name, ok := getOut["name"].(string); !ok || name != "Narrador Pro" {
		t.Errorf("nome inesperado: %v", getOut["name"])
	}

	// 2. Test Get Many Voices
	listParams := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":         "xi-test-key-123",
			"baseUrl":        mockServer.URL,
			"resource":       "voice",
			"voiceOperation": "getMany",
			"voiceCategory":  "cloned",
		},
		Context: make(map[string]any),
	}
	listOut, err := ExecuteElevenLabs(context.Background(), listParams)
	if err != nil {
		t.Fatalf("Get Many Voices falhou: %v", err)
	}
	if count, ok := listOut["count"].(int); !ok || count != 1 {
		t.Errorf("esperado 1 voz filtrada por 'cloned', obtido: %v", count)
	}

	// 3. Test Create Clone
	cloneSampleB64 := base64.StdEncoding.EncodeToString([]byte("SAMPLE_AUDIO_FOR_CLONE"))
	cloneParams := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":         "xi-test-key-123",
			"baseUrl":        mockServer.URL,
			"resource":       "voice",
			"voiceOperation": "createClone",
			"name":           "Voz Clonada Nova",
			"audioSource":    "base64",
			"audioBase64":    cloneSampleB64,
		},
		Context: make(map[string]any),
	}
	cloneOut, err := ExecuteElevenLabs(context.Background(), cloneParams)
	if err != nil {
		t.Fatalf("Create Clone falhou: %v", err)
	}
	if vid, ok := cloneOut["voiceId"].(string); !ok || vid != "newly-created-voice-999" {
		t.Errorf("voiceId inesperado do clone: %v", cloneOut["voiceId"])
	}

	// 4. Test Delete Voice
	deleteParams := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":         "xi-test-key-123",
			"baseUrl":        mockServer.URL,
			"resource":       "voice",
			"voiceOperation": "delete",
			"voiceId":        "newly-created-voice-999",
		},
		Context: make(map[string]any),
	}
	delOut, err := ExecuteElevenLabs(context.Background(), deleteParams)
	if err != nil {
		t.Fatalf("Delete Voice falhou: %v", err)
	}
	if del, ok := delOut["deleted"].(bool); !ok || !del {
		t.Errorf("esperado deleted = true, obtido: %v", delOut["deleted"])
	}
}
