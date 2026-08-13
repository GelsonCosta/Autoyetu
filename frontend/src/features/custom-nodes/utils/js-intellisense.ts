import type { Monaco } from "@monaco-editor/react";

let jsCompletionRegistered = false;

export function registerJsTemplateIntellisense(monaco: Monaco) {
  if (jsCompletionRegistered) return;
  jsCompletionRegistered = true;

  monaco.languages.registerCompletionItemProvider("javascript", {
    triggerCharacters: ["$", "."],
    provideCompletionItems: (model: any, position: any) => {
      const word = model.getWordUntilPosition(position);
      const range = {
        startLineNumber: position.lineNumber,
        startColumn: word.startColumn,
        endLineNumber: position.lineNumber,
        endColumn: word.endColumn,
      };

      const suggestions = [
        {
          label: "$json",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: "$json.${1:property}",
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Dados de Entrada do Nó",
          documentation: "Objeto com os dados retornados pelo nó anterior no fluxo.",
          range,
        },
        {
          label: "$params",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: "$params",
          documentation: {
            value:
              "**Parâmetros do Nó (UI)**\n\nContém os valores dos campos preenchidos na interface gráfica deste Custom Node.\n\nExemplo:\n```javascript\nconst to = $params.to;\nconst subject = $params.subject;\n```",
          },
        },
        {
          label: "$credentials",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: "$credentials.${1:access_token}",
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Credencial Autenticada",
          documentation: "Objeto com os tokens de acesso ou chaves de API da credencial selecionada.",
          range,
        },
        {
          label: "$http",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'await $http({\n  url: "${1:https://api.example.com}",\n  method: "${2:POST}",\n  headers: {\n    "Authorization": "Bearer " + $credentials.access_token,\n    "Content-Type": "application/json"\n  },\n  body: {\n    data: $json.input\n  }\n});',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Requisição HTTP Nativa",
          documentation: "Executa uma requisição HTTP dentro do script JS e retorna a resposta da API.",
          range,
        },
        {
          label: "$input",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: "$input",
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Lista Completa de Itens de Entrada",
          documentation: "Array com todos os itens passados para este nó.",
          range,
        },
        {
          label: "$context",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: "$context",
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Contexto Global da Execução",
          documentation: "Acede a metadados globais da execução ($runIndex, $executionID).",
          range,
        },
        {
          label: "return output",
          kind: monaco.languages.CompletionItemKind.Snippet,
          insertText: "return {\n  result: ${1:$json.input},\n  status: \"success\"\n};",
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Autoyetu: Retornar Resultado do Nó",
          documentation: "Retorna o objeto de resultado que será passado para os próximos nós no fluxo.",
          range,
        },
      ];

      return { suggestions };
    },
  });
}

export function setupJsMonacoCompiler(monaco: Monaco) {
  const ts = (monaco.languages as any).typescript;
  if (!ts) return;

  ts.javascriptDefaults.setDiagnosticsOptions({
    noSemanticValidation: false,
    noSyntaxValidation: false,
  });

  ts.javascriptDefaults.setCompilerOptions({
    target: ts.ScriptTarget?.ES2020 || 7,
    allowNonTsExtensions: true,
    allowJs: true,
    lib: ["es2020"],
  });

  const dts = `
    /**
     * Faz uma requisição HTTP a partir do backend e retorna a resposta.
     * @param config Configuração da requisição HTTP.
     * @returns Um objeto contendo a resposta e os dados (JSON, text, etc).
     */
    declare function $http(config: {
      url: string;
      method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
      headers?: Record<string, string>;
      body?: any;
    }): Promise<{ data: any; headers: any; status: number }>;

    /**
     * Codifica uma string em formato Base64 URL-Safe (exigido por algumas APIs como o Gmail).
     * @param str A string a codificar.
     */
    declare function base64UrlEncode(str: string): string;

    /**
     * Codifica uma string num formato seguro para inclusão em URLs.
     */
    declare function urlEncode(str: string): string;

    /**
     * Dados retornados pelo nó anterior na execução.
     */
    declare const $json: any;

    /**
     * Parâmetros e propriedades preenchidos na interface do nó.
     */
    declare const $params: Record<string, any>;

    /**
     * Credenciais autenticadas e selecionadas na interface gráfica.
     * Podes usar $credentials.access_token se for OAuth2.
     */
    declare const $credentials: any;

    /**
     * Objeto que contém informações sobre a execução atual.
     */
    declare const $execution: { id: string };

    /**
     * Utilitário para gerar UUIDs versão 4.
     */
    declare function $uuid(): string;
  `;

  // Evitar múltiplos registos se for chamado várias vezes (o que pode causar conflitos no browser)
  if (!(window as any).__autoyetu_dts_injected) {
    ts.javascriptDefaults.addExtraLib(dts, "ts:filename/autoyetu-globals.d.ts");
    (window as any).__autoyetu_dts_injected = true;
  }
}

export const JS_EXECUTION_PRESETS = [
  {
    id: "js_http_fetch",
    name: "JS HTTP Fetch & Transform (API Call)",
    description: "Faz chamada HTTP via $http e processa a resposta em código JS",
    type: "CODE",
    config: {
      code: `// Fazer requisição HTTP e transformar os dados
const res = await $http({
  url: "https://api.example.com/data",
  method: "GET",
  headers: {
    "Authorization": "Bearer " + ($credentials.access_token || ""),
    "Content-Type": "application/json"
  }
});

return {
  status: "success",
  items: res.data || res,
  processed_at: new Date().toISOString()
};`,
    },
  },
  {
    id: "js_data_transform",
    name: "JS Data Mapping & Filter",
    description: "Mapeamento, agregação ou filtragem de dados em memória",
    type: "CODE",
    config: {
      code: `// Manipular ou filtrar dados de entrada ($json)
const inputData = $json.items || [$json];

const filtered = inputData.filter(item => item.active !== false);
const mapped = filtered.map(item => ({
  id: item.id,
  full_name: (item.first_name || "") + " " + (item.last_name || ""),
  created_at: item.created_at
}));

return {
  total: mapped.length,
  items: mapped
};`,
    },
  },
  {
    id: "js_hmac_signature",
    name: "JS Auth Signature & Webhook Payload",
    description: "Montagem de assinaturas personalizadas e payloads de API",
    type: "CODE",
    config: {
      code: `// Exemplo de pré-processamento de requisição com chave de credencial
const apiKey = $credentials.api_key || "";
const timestamp = Math.floor(Date.now() / 1000);

return {
  headers: {
    "X-Api-Key": apiKey,
    "X-Timestamp": timestamp
  },
  payload: {
    message: $json.message,
    sent_by: "Autoyetu Workflow"
  }
};`,
    },
  },
];
