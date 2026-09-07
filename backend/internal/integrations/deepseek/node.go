package deepseek

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// GetDeepSeekDescriptor returns the complete NodeDescriptor for the native DEEPSEEK action node
func GetDeepSeekDescriptor(icon string) node_definition.NodeDescriptor {
	if icon == "" {
		icon = defaultIcon
	}

	return node_definition.NodeDescriptor{
		Type:           "DEEPSEEK",
		DisplayName:    "DeepSeek",
		Description:    "Executa tarefas de Inteligência Artificial de última geração (Chat, Raciocínio Profundo R1, JSON Estruturado, Visão/OCR, Código, Sumarização, Classificação e Tradução) com modelos DeepSeek.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "deepseek",
		GroupID:        "deepseek_actions",
		Tags:           []string{"ai", "deepseek", "llm", "chat", "reasoning", "r1", "v4", "vision", "code", "json", "summary", "translate"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			// 1. Credencial
			{
				DisplayName: "Credencial DeepSeek",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial DeepSeek (com chave de API sk-...).",
			},

			// 2. Ação Principal
			{
				DisplayName: "Ação a Executar",
				Name:        "action",
				Type:        "options",
				Default:     "chat",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Chat & Geração de Texto", Value: "chat"},
					{Name: "Raciocínio Profundo & Lógica CoT (DeepSeek-R1 / V4 Pro)", Value: "reasoning"},
					{Name: "Extração & JSON Estruturado (Modo Schema)", Value: "structured_json"},
					{Name: "Visão Computacional & OCR (Imagens / Documentos)", Value: "vision"},
					{Name: "Assistente de Código & SQL (Geração, Debug e Refatoração)", Value: "code"},
					{Name: "Sumarização & Síntese de Conteúdo", Value: "summarize"},
					{Name: "Classificação & Análise de Sentimento", Value: "classify"},
					{Name: "Tradução & Localização Inteligente", Value: "translate"},
				},
				Description: "Escolha a habilidade de inteligência artificial a ser executada neste passo do workflow.",
			},

			// -----------------------------------------------------------------
			// MODEL SELECTION (Action-specific or general)
			// -----------------------------------------------------------------
			{
				DisplayName: "Modelo DeepSeek",
				Name:        "model",
				Type:        "options",
				Default:     "deepseek-v4-pro",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "DeepSeek-V4 Pro (Flagship 1.6T, alta precisão, raciocínio e código)", Value: "deepseek-v4-pro"},
					{Name: "DeepSeek-V4 Flash (284B ultra-rápido, 1M contexto, alta eficiência)", Value: "deepseek-v4-flash"},
					{Name: "DeepSeek-R1 / Reasoner (Raciocínio reflexivo profundo Chain-of-Thought)", Value: "deepseek-reasoner"},
					{Name: "DeepSeek-V4 Flash Vision (Multimodal - Imagem, Gráficos e OCR)", Value: "deepseek-v4-flash-vision-exp"},
					{Name: "DeepSeek-V3 / Chat (deepseek-chat, estável e econômico)", Value: "deepseek-chat"},
				},
				Description: "Modelo de Inteligência Artificial da DeepSeek a utilizar.",
			},

			// -----------------------------------------------------------------
			// AÇÃO: CHAT & GERAÇÃO DE TEXTO
			// -----------------------------------------------------------------
			{
				DisplayName: "System Instructions / Persona",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "Ex: Você é um assistente de vendas amigável e focado em converter leads...",
				Description: "Instruções do sistema para direcionar o comportamento e o estilo da IA.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"chat", "reasoning", "structured_json", "code"},
					},
				},
			},
			{
				DisplayName: "Prompt / Mensagem do Usuário",
				Name:        "prompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Ex: Escreva um comunicado formal sobre o lançamento do produto... ou {{$json.text}}",
				Description: "A pergunta, instrução ou conteúdo a ser processado pela IA. Suporta variáveis como {{$json.campo}}.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"chat", "reasoning"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: RACIOCÍNIO PROFUNDO (R1 / V4)
			// -----------------------------------------------------------------
			{
				DisplayName: "Retornar Processo de Raciocínio (Chain-of-Thought)?",
				Name:        "returnReasoningProcess",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, inclui o passo a passo detalhado do pensamento interno da IA no campo '$json.reasoning'.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"reasoning"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: EXTRAÇÃO & JSON ESTRUTURADO
			// -----------------------------------------------------------------
			{
				DisplayName: "Texto / Conteúdo de Entrada",
				Name:        "jsonInputText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Ex: Cole aqui o texto do email, contrato ou fatura: {{$json.body}}",
				Description: "Conteúdo a partir do qual a IA irá extrair os campos estruturados.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"structured_json"},
					},
				},
			},
			{
				DisplayName: "Estrutura JSON Esperada (Exemplo ou Descrição)",
				Name:        "jsonSchemaExample",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Ex: {\n  \"nome_cliente\": \"string\",\n  \"valor_total\": 0.0,\n  \"itens\": [\"string\"]\n}",
				Description: "Exemplo ou schema do formato JSON que você deseja que a IA retorne com fidelidade.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"structured_json"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: VISÃO COMPUTACIONAL & OCR
			// -----------------------------------------------------------------
			{
				DisplayName: "Origem da Imagem",
				Name:        "imageSource",
				Type:        "options",
				Default:     "url",
				Options: []node_definition.OptionValue{
					{Name: "URL Pública da Imagem", Value: "url"},
					{Name: "Base64 / Data URI (ou nó anterior)", Value: "base64"},
				},
				Description: "Escolha se a imagem virá de um link web ou de dados em Base64.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"vision"},
					},
				},
			},
			{
				DisplayName: "URL da Imagem",
				Name:        "imageUrl",
				Type:        "string",
				Placeholder: "https://exemplo.com/fatura.png ou {{$json.fileUrl}}",
				Description: "Link direto da imagem a ser analisada.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action":      {"vision"},
						"imageSource": {"url"},
					},
				},
			},
			{
				DisplayName: "Conteúdo Base64 da Imagem",
				Name:        "imageBase64",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Placeholder: "data:image/jpeg;base64,... ou {{$json.data}}",
				Description: "String Base64 da imagem vinda de um download ou processador anterior.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action":      {"vision"},
						"imageSource": {"base64"},
					},
				},
			},
			{
				DisplayName: "Instrução Visual / Pergunta",
				Name:        "visionPrompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Default:     "Extraia todas as informações relevantes desta imagem e faça OCR de qualquer texto visível.",
				Placeholder: "Ex: Qual é o valor total nesta fatura e qual o número da conta?",
				Description: "O que a IA deve procurar, descrever ou extrair da imagem.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"vision"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: ASSISTENTE DE CÓDIGO & SQL
			// -----------------------------------------------------------------
			{
				DisplayName: "Tipo de Tarefa de Código",
				Name:        "codeTask",
				Type:        "options",
				Default:     "generate",
				Options: []node_definition.OptionValue{
					{Name: "Gerar Novo Código / Script", Value: "generate"},
					{Name: "Gerar Consulta SQL (a partir de pergunta em português)", Value: "sql"},
					{Name: "Explicar Código Existente", Value: "explain"},
					{Name: "Refatorar & Otimizar Código", Value: "refactor"},
					{Name: "Identificar e Corrigir Erros (Debug)", Value: "fix_bugs"},
				},
				Description: "Escolha a finalidade da operação de programação.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"code"},
					},
				},
			},
			{
				DisplayName: "Linguagem de Programação / Dialeto",
				Name:        "codeLanguage",
				Type:        "string",
				Default:     "JavaScript / TypeScript",
				Placeholder: "Ex: Python, Go, PostgreSQL SQL, Bash, Rust...",
				Description: "Linguagem desejada para o código de saída.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"code"},
					},
				},
			},
			{
				DisplayName: "Especificação / Código a Processar",
				Name:        "codeInput",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 5},
				Required:    true,
				Placeholder: "Ex: Cole aqui o código com erro, ou a descrição da função necessária...",
				Description: "O código-fonte ou os requisitos do algoritmo a ser implementado.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"code"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: SUMARIZAÇÃO & SÍNTESE
			// -----------------------------------------------------------------
			{
				DisplayName: "Texto / Documento a Sumarizar",
				Name:        "summarizeContent",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 5},
				Required:    true,
				Placeholder: "{{$json.data}} ou cole o texto longo aqui...",
				Description: "Conteúdo textual a ser condensado pela IA.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"summarize"},
					},
				},
			},
			{
				DisplayName: "Formato do Resumo",
				Name:        "summaryFormat",
				Type:        "options",
				Default:     "bullets",
				Options: []node_definition.OptionValue{
					{Name: "Pontos Principais (Bullet Points)", Value: "bullets"},
					{Name: "Resumo Executivo Estruturado", Value: "executive"},
					{Name: "TL;DR (1 a 2 frases concisas)", Value: "tldr"},
					{Name: "Decisões e Próximos Passos (Action Items)", Value: "action_items"},
				},
				Description: "Formato estrutural do resumo de saída.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"summarize"},
					},
				},
			},
			{
				DisplayName: "Tamanho do Resumo",
				Name:        "summaryLength",
				Type:        "options",
				Default:     "medium",
				Options: []node_definition.OptionValue{
					{Name: "Curto & Objetivo", Value: "short"},
					{Name: "Médio & Balanceado", Value: "medium"},
					{Name: "Detalhado & Completo", Value: "detailed"},
				},
				Description: "Extensão pretendida para o resumo.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"summarize"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: CLASSIFICAÇÃO & SENTIMENTO
			// -----------------------------------------------------------------
			{
				DisplayName: "Mensagem / Texto a Classificar",
				Name:        "classifyContent",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Ex: {{$json.message}} ou texto do cliente...",
				Description: "Conteúdo a ser categorizado e analisado.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"classify"},
					},
				},
			},
			{
				DisplayName: "Categorias Possíveis (separadas por vírgula)",
				Name:        "classifyCategories",
				Type:        "string",
				Default:     "Suporte Técnico, Vendas, Financeiro, Reclamação, Outro",
				Placeholder: "Ex: Dúvida, Bug, Faturamento, Parceria, Cancelamento",
				Description: "Lista de categorias para classificação do texto.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"classify"},
					},
				},
			},
			{
				DisplayName: "Detectar Sentimento?",
				Name:        "detectSentiment",
				Type:        "boolean",
				Default:     true,
				Description: "Identifica se o tom é Positivo, Neutro ou Negativo.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"classify"},
					},
				},
			},
			{
				DisplayName: "Detectar Nível de Urgência?",
				Name:        "detectUrgency",
				Type:        "boolean",
				Default:     true,
				Description: "Identifica se a urgência é Baixa, Média, Alta ou Crítica.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"classify"},
					},
				},
			},

			// -----------------------------------------------------------------
			// AÇÃO: TRADUÇÃO & LOCALIZAÇÃO
			// -----------------------------------------------------------------
			{
				DisplayName: "Texto a Traduzir",
				Name:        "translateText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Ex: {{$json.text}} ou texto a ser traduzido...",
				Description: "Conteúdo de origem.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"translate"},
					},
				},
			},
			{
				DisplayName: "Idioma de Destino",
				Name:        "targetLanguage",
				Type:        "string",
				Default:     "Português",
				Placeholder: "Ex: Inglês, Espanhol, Francês, Mandarim, Alemão...",
				Description: "Idioma para o qual o texto deve ser traduzido.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"translate"},
					},
				},
			},
			{
				DisplayName: "Tom da Tradução",
				Name:        "translationTone",
				Type:        "options",
				Default:     "professional",
				Options: []node_definition.OptionValue{
					{Name: "Profissional & Corporativo", Value: "professional"},
					{Name: "Casual & Natural", Value: "casual"},
					{Name: "Técnico & Preciso", Value: "technical"},
					{Name: "Jurídico & Formal", Value: "legal"},
				},
				Description: "Adaptação de tom e vocabulário na tradução.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"action": {"translate"},
					},
				},
			},

			// -----------------------------------------------------------------
			// PARÂMETROS AVANÇADOS GLOBAIS
			// -----------------------------------------------------------------
			{
				DisplayName: "Temperatura (Criatividade)",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "0.0 = máximo determinismo e precisão lógica; 1.0+ = respostas mais criativas e variadas.",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados na resposta.",
			},
			{
				DisplayName: "Base URL (Opcional)",
				Name:        "baseUrl",
				Type:        "string",
				Placeholder: "https://api.deepseek.com",
				Description: "URL base personalizada da API DeepSeek (padrão: https://api.deepseek.com).",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "deepseek",
				Placeholder: "deepseek",
				Description: "Nome da variável de saída para referenciar em nós seguintes: {{deepseek.text}} ou {{deepseek.data}}",
			},
		},
	}
}
