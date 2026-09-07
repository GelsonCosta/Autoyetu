package elevenlabs

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// GetElevenLabsDescriptor returns the complete NodeDescriptor for the native ELEVENLABS action node
func GetElevenLabsDescriptor(icon string) node_definition.NodeDescriptor {
	if icon == "" {
		icon = defaultIcon
	}

	return node_definition.NodeDescriptor{
		Type:           "ELEVENLABS",
		DisplayName:    "ElevenLabs",
		Description:    "Gera áudio realista, clona vozes, converte fala em texto e transforma vozes com modelos de IA de alta fidelidade da ElevenLabs.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "elevenlabs",
		GroupID:        "elevenlabs_actions",
		Tags:           []string{"ai", "voice", "audio", "speech", "tts", "stt", "sts", "elevenlabs", "clone"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			// 1. Credencial ElevenLabs
			{
				DisplayName: "Credencial ElevenLabs",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial ElevenLabs (com API Key xi-api-key).",
			},

			// 2. Recurso Principal (Speech vs Voice)
			{
				DisplayName: "Recurso",
				Name:        "resource",
				Type:        "options",
				Default:     "speech",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Speech (Síntese, Transcrição e Modulação)", Value: "speech"},
					{Name: "Voice (Gerenciamento e Clonagem de Voz)", Value: "voice"},
				},
				Description: "Selecione a categoria de serviço da ElevenLabs.",
			},

			// 3. Operação de Speech
			{
				DisplayName: "Operação",
				Name:        "operation",
				Type:        "options",
				Default:     "textToSpeech",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Text to Speech (Texto para Fala)", Value: "textToSpeech"},
					{Name: "Speech to Text (Áudio para Texto - Scribe)", Value: "speechToText"},
					{Name: "Speech to Speech (Modulação e Transformação de Voz)", Value: "speechToSpeech"},
				},
				Description: "Operação de áudio e fala a executar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource": {"speech"},
					},
				},
			},

			// 4. Operação de Voice
			{
				DisplayName: "Operação de Voz",
				Name:        "voiceOperation",
				Type:        "options",
				Default:     "getMany",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Get (Obter Detalhes da Voz)", Value: "get"},
					{Name: "Get Many (Listar Vozes Disponíveis)", Value: "getMany"},
					{Name: "Create Clone (Clonar Voz Instantaneamente)", Value: "createClone"},
					{Name: "Delete (Excluir Voz)", Value: "delete"},
				},
				Description: "Operação de gerenciamento de vozes da ElevenLabs.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource": {"voice"},
					},
				},
			},

			// -----------------------------------------------------------------
			// SPEECH: TEXT TO SPEECH
			// -----------------------------------------------------------------
			{
				DisplayName: "ID da Voz (Voice ID)",
				Name:        "voiceId",
				Type:        "string",
				Default:     "21m00Tcm4TlvDq8ikWAM",
				Required:    true,
				Placeholder: "Ex: 21m00Tcm4TlvDq8ikWAM (Rachel)",
				Description: "Identificador único da voz na ElevenLabs.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"speech", "voice"},
						"operation":      {"textToSpeech", "speechToSpeech"},
						"voiceOperation": {"get", "delete"},
					},
				},
			},
			{
				DisplayName: "Texto a Sintetizar",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Digite ou mapeie o texto aqui... (ex: Olá {{ $json.name }}, seu pedido foi despachado!)",
				Description: "Texto que será transformado em fala natural.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech"},
					},
				},
			},
			{
				DisplayName: "Modelo de Síntese",
				Name:        "ttsModelId",
				Type:        "options",
				Default:     "eleven_multilingual_v2",
				Options: []node_definition.OptionValue{
					{Name: "Multilingual v2 (29 idiomas, qualidade máxima)", Value: "eleven_multilingual_v2"},
					{Name: "Turbo v2.5 (32 idiomas, ultra-rápido, baixa latência)", Value: "eleven_turbo_v2_5"},
					{Name: "Flash v2.5 (Super econômico, latência ~75ms)", Value: "eleven_flash_v2_5"},
					{Name: "English Monolingual v1 (Inglês nativo)", Value: "eleven_monolingual_v1"},
				},
				Description: "Modelo de inteligência artificial gerativa de fala.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech"},
					},
				},
			},
			{
				DisplayName: "Formato de Áudio de Saída",
				Name:        "outputFormat",
				Type:        "options",
				Default:     "mp3_44100_128",
				Options: []node_definition.OptionValue{
					{Name: "MP3 44.1kHz 128kbps (Padrão web/streaming)", Value: "mp3_44100_128"},
					{Name: "MP3 44.1kHz 192kbps (Alta fidelidade)", Value: "mp3_44100_192"},
					{Name: "PCM 16kHz (WAV sem compressão)", Value: "pcm_16000"},
					{Name: "PCM 24kHz (WAV estúdio)", Value: "pcm_24000"},
					{Name: "PCM 44.1kHz (WAV CD quality)", Value: "pcm_44100"},
					{Name: "µ-law 8kHz (Telefonia / Twilio)", Value: "ulaw_8000"},
				},
				Description: "Formato de compressão e taxa de amostragem do áudio gerado.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Estabilidade da Voz (Stability 0.0 - 1.0)",
				Name:        "stability",
				Type:        "number",
				Default:     0.5,
				Description: "Valores menores criam maior expressividade emocional; valores maiores tornam a voz consistente e calma.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Aumento de Similaridade (Similarity Boost 0.0 - 1.0)",
				Name:        "similarityBoost",
				Type:        "number",
				Default:     0.75,
				Description: "Nível de fidelidade e clareza da voz em relação à voz original.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Exagero de Estilo (Style 0.0 - 1.0)",
				Name:        "style",
				Type:        "number",
				Default:     0.0,
				Description: "Intensidade estilística da performance vocal.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Speaker Boost (Reforçar Claridade)",
				Name:        "useSpeakerBoost",
				Type:        "boolean",
				Default:     true,
				Description: "Amplifica a semelhança e presença vocal do locutor original.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Código do Idioma (Opcional)",
				Name:        "languageCode",
				Type:        "string",
				Placeholder: "pt, en, es, fr, de...",
				Description: "Código ISO de 2 letras para forçar o idioma específico no modelo de síntese.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToText"},
					},
				},
			},

			// -----------------------------------------------------------------
			// SPEECH: SPEECH TO TEXT (SCRIBE) & SPEECH TO SPEECH
			// -----------------------------------------------------------------
			{
				DisplayName: "Origem do Áudio de Entrada",
				Name:        "audioSource",
				Type:        "options",
				Default:     "binary",
				Options: []node_definition.OptionValue{
					{Name: "Armazenamento Binário ($binary do Workflow)", Value: "binary"},
					{Name: "URL Pública do Áudio", Value: "url"},
					{Name: "String Base64", Value: "base64"},
				},
				Description: "Como o áudio de entrada será fornecido.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"speech", "voice"},
						"operation":      {"speechToText", "speechToSpeech"},
						"voiceOperation": {"createClone"},
					},
				},
			},
			{
				DisplayName: "Nome da Propriedade em $binary",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary onde o arquivo de áudio está armazenado (ex: data).",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"audioSource": {"binary"},
					},
				},
			},
			{
				DisplayName: "URL do Áudio",
				Name:        "audioUrl",
				Type:        "string",
				Placeholder: "https://example.com/audio.mp3 ou {{ $json.audio_url }}",
				Description: "URL direta para download do arquivo de áudio.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"audioSource": {"url"},
					},
				},
			},
			{
				DisplayName: "Conteúdo Base64 do Áudio",
				Name:        "audioBase64",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "data:audio/mp3;base64,...",
				Description: "String codificada em Base64 contendo os dados binários do áudio.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"audioSource": {"base64"},
					},
				},
			},
			{
				DisplayName: "Modelo Scribe (STT)",
				Name:        "sttModelId",
				Type:        "options",
				Default:     "scribe_v1",
				Options: []node_definition.OptionValue{
					{Name: "ElevenLabs Scribe v1 (99+ idiomas, alta fidelidade)", Value: "scribe_v1"},
				},
				Description: "Modelo de transcrição de áudio.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"speechToText"},
					},
				},
			},
			{
				DisplayName: "Marcar Eventos de Áudio (Risos, Suspiros, Aplausos)",
				Name:        "tagAudioEvents",
				Type:        "boolean",
				Default:     true,
				Description: "Identifica e inclui anotações de áudio como [laughter], [sighs], etc.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"speechToText"},
					},
				},
			},
			{
				DisplayName: "Granularidade de Timestamps",
				Name:        "timestampsGranularity",
				Type:        "options",
				Default:     "word",
				Options: []node_definition.OptionValue{
					{Name: "Por Palavra (Word-level timestamps)", Value: "word"},
					{Name: "Por Caractere (Character-level timestamps)", Value: "character"},
					{Name: "Nenhum (Apenas texto corrido)", Value: "none"},
				},
				Description: "Nível de detalhe temporal retornado junto com a transcrição.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"speechToText"},
					},
				},
			},

			// SPEECH TO SPEECH
			{
				DisplayName: "Modelo Speech to Speech",
				Name:        "stsModelId",
				Type:        "options",
				Default:     "eleven_multilingual_sts_v2",
				Options: []node_definition.OptionValue{
					{Name: "Multilingual STS v2 (Preserva emoção e entonação em múltiplos idiomas)", Value: "eleven_multilingual_sts_v2"},
					{Name: "English STS v2 (Otimizado para inglês)", Value: "eleven_english_sts_v2"},
				},
				Description: "Modelo de modulação de voz.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Remover Ruído de Fundo",
				Name:        "removeBackgroundNoise",
				Type:        "boolean",
				Default:     false,
				Description: "Aplica filtro de cancelamento de ruído antes do processamento.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"speech", "voice"},
						"operation":      {"speechToSpeech"},
						"voiceOperation": {"createClone"},
					},
				},
			},

			// -----------------------------------------------------------------
			// VOICE: GET, GET MANY, CREATE CLONE, DELETE
			// -----------------------------------------------------------------
			{
				DisplayName: "Incluir Configurações de Estabilidade (with_settings)",
				Name:        "withSettings",
				Type:        "boolean",
				Default:     true,
				Description: "Retorna também os parâmetros atuais de estabilidade e similaridade configurados para a voz.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"get"},
					},
				},
			},
			{
				DisplayName: "Filtrar por Categoria",
				Name:        "voiceCategory",
				Type:        "options",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "Todas as Vozes", Value: "all"},
					{Name: "Vozes Clonadas / Personalizadas (cloned)", Value: "cloned"},
					{Name: "Vozes Padrão / Pré-fabricadas (premade)", Value: "premade"},
					{Name: "Vozes Geradas por IA (generated)", Value: "generated"},
				},
				Description: "Filtra as vozes retornadas por tipo ou procedência.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"getMany"},
					},
				},
			},
			{
				DisplayName: "Buscar por Nome / Palavra-chave",
				Name:        "search",
				Type:        "string",
				Placeholder: "Ex: Rachel, Adam, Português...",
				Description: "Filtra vozes cujo nome ou descrição contenham o termo digitado.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"getMany"},
					},
				},
			},
			{
				DisplayName: "Nome da Nova Voz Clonada",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "Ex: Minha Voz Clonada",
				Description: "Nome identificador da voz clonada.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"createClone"},
					},
				},
			},
			{
				DisplayName: "Descrição da Voz (Opcional)",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Placeholder: "Voz masculina suave gravada em estúdio para narração de vídeos...",
				Description: "Breve resumo sobre o estilo e aplicação da voz.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"createClone"},
					},
				},
			},
			{
				DisplayName: "Labels Semânticos em JSON (Opcional)",
				Name:        "labels",
				Type:        "string",
				Placeholder: `{"accent": "angolan", "gender": "male", "age": "middle_aged"}`,
				Description: "Metadados adicionais em formato de objeto JSON para categorização.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":       {"voice"},
						"voiceOperation": {"createClone"},
					},
				},
			},

			// -----------------------------------------------------------------
			// OUTPUT & SETTINGS
			// -----------------------------------------------------------------
			{
				DisplayName: "Propriedade de Saída em $binary",
				Name:        "outputBinaryPropertyName",
				Type:        "string",
				Default:     "data",
				Group:       "setting",
				Description: "Nome do campo sob $binary onde o arquivo de áudio gerado será armazenado no contexto do workflow.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"resource":  {"speech"},
						"operation": {"textToSpeech", "speechToSpeech"},
					},
				},
			},
			{
				DisplayName: "Nome da Variável de Saída",
				Name:        "variableName",
				Type:        "string",
				Default:     "elevenlabs",
				Group:       "setting",
				Description: "Nome da variável no contexto do workflow para acessar os metadados (ex: {{ elevenlabs.text }}).",
			},
			{
				DisplayName: "URL Base da API ElevenLabs",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://api.elevenlabs.io",
				Group:       "setting",
				Description: "URL base para chamadas da API ElevenLabs (padrão: https://api.elevenlabs.io).",
			},
		},
	}
}
