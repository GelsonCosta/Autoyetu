import type { Monaco } from "@monaco-editor/react";

export const EXECUTION_CONFIG_SCHEMA = {
  $id: "https://autoyetu.com/schemas/execution-config.json",
  type: "object",
  properties: {
    url: {
      type: "string",
      description: "URL do endpoint HTTP a ser chamado.",
    },
    method: {
      type: "string",
      enum: ["GET", "POST", "PUT", "DELETE", "PATCH"],
      description: "Método HTTP para a requisição.",
    },
    headers: {
      type: "object",
      description: "Cabeçalhos HTTP (ex: Authorization, Content-Type).",
    },
    body: {
      description: "Corpo da requisição HTTP (objeto JSON ou template de string).",
    },
    script: {
      type: "string",
      description: "Script de expressão Go em memória para nós do tipo EXPR.",
    },
    timeout: {
      type: "number",
      description: "Tempo limite em segundos (padrão: 30).",
    },
    retry: {
      type: "object",
      properties: {
        max_attempts: { type: "number" },
        backoff_ms: { type: "number" },
      },
    },
  },
};

let completionRegistered = false;

export function registerTemplateIntellisense(monaco: Monaco) {
  if (completionRegistered) return;
  completionRegistered = true;

  // Registrar Schema do execution_config
  monaco.languages.json.jsonDefaults.setDiagnosticsOptions({
    validate: true,
    schemas: [
      {
        uri: EXECUTION_CONFIG_SCHEMA.$id,
        fileMatch: ["*"],
        schema: EXECUTION_CONFIG_SCHEMA,
      },
    ],
  });

  // Completion Provider para sub-expressões de template
  monaco.languages.registerCompletionItemProvider("json", {
    triggerCharacters: ["{", "$", "b", "s", "u", "p"],
    provideCompletionItems: (model: any, position: any) => {
      const textUntilPosition = model.getValueInRange({
        startLineNumber: 1,
        startColumn: 1,
        endLineNumber: position.lineNumber,
        endColumn: position.column,
      });

      // Verificar se estamos dentro de aspas (string JSON)
      const isInsideString = (textUntilPosition.match(/"/g) || []).length % 2 === 1;
      if (!isInsideString) {
        return { suggestions: [] };
      }

      const word = model.getWordUntilPosition(position);
      const range = {
        startLineNumber: position.lineNumber,
        startColumn: word.startColumn,
        endLineNumber: position.lineNumber,
        endColumn: word.endColumn,
      };

      const suggestions = [
        {
          label: "base64UrlEncode",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'base64UrlEncode(${1:text})',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Helper: Encode Base64 URL-Safe",
          documentation: "Codifica uma string no formato Base64 URL-Safe sem padding (ideal para Gmail Raw API).",
          range,
        },
        {
          label: "base64UrlDecode",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'base64UrlDecode(${1:encoded_str})',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Helper: Decode Base64 URL-Safe",
          documentation: "Decodifica uma string formatada em Base64 URL-Safe.",
          range,
        },
        {
          label: "sprintf",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'sprintf("${1:To: %s\\r\\nSubject: %s\\r\\n\\r\\n%s}", ${2:$json.to}, ${3:$json.subject}, ${4:$json.body})',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Helper: Format string (Go sprintf)",
          documentation: "Formata textos com placeholders %s, %d, %v e aceita quebras de linha \\r\\n.",
          range,
        },
        {
          label: "urlEncode",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'urlEncode(${1:text})',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Helper: URL Encode",
          documentation: "Escapa caracteres especiais para uso seguro em parâmetros URL.",
          range,
        },
        {
          label: "urlDecode",
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: 'urlDecode(${1:text})',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Helper: URL Decode",
          documentation: "Decodifica caracteres codificados numa URL.",
          range,
        },
        {
          label: "$json",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: '{{$json.${1:property}}}',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Variável: Dados do Nó Anterior",
          documentation: "Acede aos dados passados pelo nó anterior no fluxo (ex: $json.email, $json.input).",
          range,
        },
        {
          label: "$credentials",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: '{{$credentials.${1:access_token}}}',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Variável: Credencial do Nó",
          documentation: "Acede aos tokens ou chaves de API da credencial selecionada (ex: access_token, api_key).",
          range,
        },
        {
          label: "$env",
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: '{{$env.${1:VAR_NAME}}}',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Variável: Ambiente do Sistema",
          documentation: "Acede a variáveis de ambiente configuradas no servidor.",
          range,
        },
        {
          label: "Gmail Raw Email Template",
          kind: monaco.languages.CompletionItemKind.Snippet,
          insertText: '{{base64UrlEncode (sprintf "To: %s\\r\\nSubject: %s\\r\\n\\r\\n%s" $json.${1:to} $json.${2:subject} $json.${3:body})}}',
          insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
          detail: "Snippet: E-mail RFC 2822 para Gmail",
          documentation: "Gera uma mensagem em formato RFC 2822 codificada em Base64 URL-Safe pronta para a API do Gmail.",
          range,
        },
      ];

      return { suggestions };
    },
  });
}

export const EXECUTION_PRESETS = [
  {
    id: "gmail_raw",
    name: "Gmail Send Email (Raw RFC 2822)",
    description: "API oficial do Gmail para envio de e-mails codificados em Base64 URL-Safe",
    type: "HTTP",
    config: {
      url: "https://gmail.googleapis.com/gmail/v1/users/me/messages/send",
      method: "POST",
      headers: {
        Authorization: "Bearer {{$credentials.access_token}}",
        "Content-Type": "application/json",
      },
      body: {
        raw: "{{base64UrlEncode (sprintf \"To: %s\\r\\nSubject: %s\\r\\n\\r\\n%s\" $json.to $json.subject $json.body)}}",
      },
    },
  },
  {
    id: "http_get",
    name: "HTTP GET Request (JSON API)",
    description: "Requisição GET padrão com autenticação por Token Bearer",
    type: "HTTP",
    config: {
      url: "https://api.example.com/v1/resource",
      method: "GET",
      headers: {
        Authorization: "Bearer {{$credentials.access_token}}",
        "Content-Type": "application/json",
      },
    },
  },
  {
    id: "http_post_json",
    name: "HTTP POST JSON Body",
    description: "Enviar payload JSON para um endpoint externo",
    type: "HTTP",
    config: {
      url: "https://api.example.com/v1/resource",
      method: "POST",
      headers: {
        Authorization: "Bearer {{$credentials.access_token}}",
        "Content-Type": "application/json",
      },
      body: {
        data: "{{$json.input}}",
        status: "active",
      },
    },
  },
  {
    id: "expr_transform",
    name: "Go Expression Data Transform",
    description: "Script Go em memória para manipular ou transformar dados do fluxo",
    type: "EXPR",
    config: {
      script: 'output := {"result": $json.input * 2, "processed_at": now()}',
    },
  },
];
