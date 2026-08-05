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
      "editor.background": "#ffffff",
      "editor.foreground": "#403f53",
      "editorLineNumber.foreground": "#90a4ae",
      "editorLineNumber.activeForeground": "#4876bc",
      "editor.lineHighlightBackground": "#f3f4f6",
      "editor.selectionBackground": "#d6deeb",
      "editorCursor.foreground": "#7e57c2",
      "editorWidget.background": "#ffffff",
      "editorWidget.foreground": "#403f53",
      "editorWidget.border": "#cbd5e1",
      "editorSuggestWidget.background": "#ffffff",
      "editorSuggestWidget.foreground": "#403f53",
      "editorSuggestWidget.border": "#cbd5e1",
      "editorSuggestWidget.selectedBackground": "#d6deeb",
      "editorSuggestWidget.selectedForeground": "#1e1b4b",
      "editorSuggestWidget.highlightForeground": "#0284c7",
      "editorSuggestWidget.focusHighlightForeground": "#0369a1",
      "editorHoverWidget.background": "#ffffff",
      "editorHoverWidget.foreground": "#403f53",
      "editorHoverWidget.border": "#cbd5e1",
      "list.hoverBackground": "#f1f5f9",
      "list.hoverForeground": "#403f53",
      "list.activeSelectionBackground": "#d6deeb",
      "list.activeSelectionForeground": "#1e1b4b",
      "list.highlightForeground": "#0284c7",
    },
  });

  // 2. Define Nord Dark theme for Monaco in dark mode
  monaco.editor.defineTheme(AUTOYETU_DARK_THEME_NAME, {
    base: "vs-dark",
    inherit: true,
    rules: [
      { token: "", foreground: "d8dee9", background: "2e3440" },
      { token: "string", foreground: "a3be8c" },
      { token: "string.key.json", foreground: "88c0d0" },
      { token: "string.value.json", foreground: "a3be8c" },
      { token: "number", foreground: "b48ead" },
      { token: "keyword", foreground: "81a1c1" },
      { token: "identifier", foreground: "d8dee9" },
      { token: "variable", foreground: "88c0d0" },
      { token: "function", foreground: "88c0d0" },
      { token: "operator", foreground: "81a1c1" },
      { token: "comment", foreground: "616e88", fontStyle: "italic" },
    ],
    colors: {
      "editor.background": "#2e3440",
      "editor.foreground": "#d8dee9",
      "editorLineNumber.foreground": "#4c566a",
      "editorLineNumber.activeForeground": "#88c0d0",
      "editor.lineHighlightBackground": "#3b4252",
      "editor.selectionBackground": "#434c5e",
      "editorCursor.foreground": "#d8dee9",
      "editorWidget.background": "#2e3440",
      "editorWidget.foreground": "#d8dee9",
      "editorWidget.border": "#4c566a",
      "editorSuggestWidget.background": "#3b4252",
      "editorSuggestWidget.foreground": "#d8dee9",
      "editorSuggestWidget.border": "#4c566a",
      "editorSuggestWidget.selectedBackground": "#434c5e",
      "editorSuggestWidget.selectedForeground": "#eceff4",
      "editorSuggestWidget.highlightForeground": "#88c0d0",
      "editorSuggestWidget.focusHighlightForeground": "#8fbcbb",
      "editorHoverWidget.background": "#3b4252",
      "editorHoverWidget.foreground": "#d8dee9",
      "editorHoverWidget.border": "#4c566a",
      "list.hoverBackground": "#3b4252",
      "list.hoverForeground": "#d8dee9",
      "list.activeSelectionBackground": "#434c5e",
      "list.activeSelectionForeground": "#eceff4",
      "list.highlightForeground": "#88c0d0",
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
