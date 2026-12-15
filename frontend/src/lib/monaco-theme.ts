import type { Monaco } from "@monaco-editor/react";

export const AUTOYETU_LIGHT_THEME_NAME = "autoyetu-light";
export const AUTOYETU_DARK_THEME_NAME = "autoyetu-dark";

export const DEFAULT_FONT_FAMILY = "'Fira Code', 'JetBrains Mono', 'Geist Mono', 'Source Code Pro', Menlo, Monaco, Consolas, monospace";

export const COMMON_MONACO_OPTIONS = {
  fontFamily: DEFAULT_FONT_FAMILY,
  fontWeight: "400",
  fontLigatures: true,
  fontSize: 12.5,
  lineHeight: 19,
  renderLineHighlight: "line" as const,
  cursorBlinking: "smooth" as const,
  smoothScrolling: true,
};

export function setupAutoyetuMonaco(monaco: Monaco) {
  // 1. Define Night Owl Light theme with light font weights and high-contrast suggest widget
  monaco.editor.defineTheme(AUTOYETU_LIGHT_THEME_NAME, {
    base: "vs",
    inherit: true,
    rules: [
      { token: "", foreground: "403f53", background: "ffffff" },
      { token: "string", foreground: "0c969b" },
      { token: "string.key.json", foreground: "994085" },
      { token: "string.value.json", foreground: "0c969b" },
      { token: "number", foreground: "aa0982" },
      { token: "keyword", foreground: "994085" },
      { token: "identifier", foreground: "403f53" },
      { token: "variable", foreground: "4876bc" },
      { token: "function", foreground: "4876bc" },
      { token: "operator", foreground: "994085" },
      { token: "comment", foreground: "989fb1", fontStyle: "italic" },
    ],
    colors: {
      // Moldura neutra, como no escuro: a tela era branca mas a goteira, a
      // selecao e o cursor vinham azulados e arroxeados da Night Owl, o que
      // destoava do resto da interface monocromatica.
      "editor.background": "#ffffff",
      "editor.foreground": "#403f53",
      "editorLineNumber.foreground": "#a1a1a1",
      "editorLineNumber.activeForeground": "#000000",
      "editor.lineHighlightBackground": "#f4f4f5",
      "editor.selectionBackground": "#d4d4d8",
      "editorCursor.foreground": "#000000",
      "editorWidget.background": "#ffffff",
      "editorWidget.foreground": "#403f53",
      "editorWidget.border": "#e4e4e7",
      "editorSuggestWidget.background": "#ffffff",
      "editorSuggestWidget.foreground": "#403f53",
      "editorSuggestWidget.border": "#e4e4e7",
      "editorSuggestWidget.selectedBackground": "#e4e4e7",
      "editorSuggestWidget.selectedForeground": "#09090b",
      "editorSuggestWidget.highlightForeground": "#000000",
      "editorSuggestWidget.focusHighlightForeground": "#000000",
      "editorHoverWidget.background": "#ffffff",
      "editorHoverWidget.foreground": "#403f53",
      "editorHoverWidget.border": "#e4e4e7",
      "list.hoverBackground": "#f4f4f5",
      "list.hoverForeground": "#403f53",
      "list.activeSelectionBackground": "#e4e4e7",
      "list.activeSelectionForeground": "#09090b",
      "list.highlightForeground": "#000000",
    },
  });

  // 2. Preto puro para o Monaco, alinhado com as variaveis de tema em globals.css.
  //
  // A moldura e monocromatica como o resto da interface, mas a sintaxe MANTEM cor.
  // Um editor de codigo sem destacar sintaxe perde legibilidade a serio, e um
  // realce a cores dentro de uma moldura neutra e o que qualquer editor faz por
  // omissao. Se quiseres o Monaco tambem a cinza, e so trocar as seis linhas de
  // "rules" por tons da escala.
  monaco.editor.defineTheme(AUTOYETU_DARK_THEME_NAME, {
    base: "vs-dark",
    inherit: true,
    rules: [
      { token: "", foreground: "FFFFFF", background: "000000" },
      { token: "string", foreground: "6AAB73" },
      { token: "string.key.json", foreground: "C77DBB" },
      { token: "string.value.json", foreground: "6AAB73" },
      { token: "number", foreground: "2AACB8" },
      { token: "keyword", foreground: "CF8E6D" },
      { token: "identifier", foreground: "FFFFFF" },
      { token: "variable", foreground: "FFFFFF" },
      { token: "function", foreground: "FFFFFF" },
      { token: "operator", foreground: "FFFFFF" },
      { token: "comment", foreground: "6B6B6B", fontStyle: "italic" },
    ],
    colors: {
      "editor.background": "#000000",
      "editor.foreground": "#FFFFFF",
      "editorLineNumber.foreground": "#4D4D4D",
      "editorLineNumber.activeForeground": "#A1A1A1",
      "editor.lineHighlightBackground": "#0F0F0F",
      "editor.selectionBackground": "#2A2A2A",
      "editorCursor.foreground": "#FFFFFF",
      "editorWidget.background": "#0F0F0F",
      "editorWidget.foreground": "#FFFFFF",
      "editorWidget.border": "#262626",
      "editorSuggestWidget.background": "#0F0F0F",
      "editorSuggestWidget.foreground": "#FFFFFF",
      "editorSuggestWidget.border": "#262626",
      "editorSuggestWidget.selectedBackground": "#1F1F1F",
      "editorSuggestWidget.selectedForeground": "#FFFFFF",
      "editorSuggestWidget.highlightForeground": "#FFFFFF",
      "editorSuggestWidget.focusHighlightForeground": "#FFFFFF",
      "editorHoverWidget.background": "#0F0F0F",
      "editorHoverWidget.foreground": "#FFFFFF",
      "editorHoverWidget.border": "#262626",
      "list.hoverBackground": "#1F1F1F",
      "list.hoverForeground": "#FFFFFF",
      "list.activeSelectionBackground": "#2A2A2A",
      "list.activeSelectionForeground": "#FFFFFF",
      "list.highlightForeground": "#FFFFFF",
    },
  });

  // 2. Register custom 'expr' language for Go Expr / Autoyetu expressions
  const languages = monaco.languages.getLanguages();
  if (!languages.some((lang: any) => lang.id === "expr")) {
    monaco.languages.register({ id: "expr" });
    monaco.languages.setLanguageConfiguration("expr", {
      brackets: [
        ["{", "}"],
        ["[", "]"],
        ["(", ")"],
      ],
      autoClosingPairs: [
        { open: "{", close: "}" },
        { open: "[", close: "]" },
        { open: "(", close: ")" },
        { open: '"', close: '"' },
        { open: "'", close: "'" },
        { open: "`", close: "`" },
      ],
      surroundingPairs: [
        { open: "{", close: "}" },
        { open: "[", close: "]" },
        { open: "(", close: ")" },
        { open: '"', close: '"' },
        { open: "'", close: "'" },
        { open: "`", close: "`" },
      ],
      comments: {
        lineComment: "//",
        blockComment: ["/*", "*/"],
      },
    });
    monaco.languages.setMonarchTokensProvider("expr", {
      tokenizer: {
        root: [
          [/\$(json|inputItems|prev|node|item|now|env)/, "variable"],
          [
            /\b(contains|startsWith|endsWith|join|split|trim|upper|lower|len|get|first|last|map|filter|find|sum|avg|max|min|ceil|floor|round|add|sub|mul|div)\b/,
            "function",
          ],
          [/\b(true|false|null|nil|if|else|in|and|or|not)\b/, "keyword"],
          [/[a-zA-Z_]\w*/, "identifier"],
          [/\d+(\.\d+)?/, "number"],
          [/"([^"\\]|\\.)*"/, "string"],
          [/'([^'\\]|\\.)*'/, "string"],
          [/`([^`\\]|\\.)*`/, "string"],
          [/[{}()\[\]]/, "@brackets"],
          [/[=><!&|+*/-]+/, "operator"],
          [/\/\/.*/, "comment"],
        ],
      },
    });
  }
}
