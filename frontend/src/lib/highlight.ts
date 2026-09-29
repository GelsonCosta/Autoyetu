import { createHighlighterCore, type HighlighterCore } from "shiki/core";
import { createOnigurumaEngine } from "shiki/engine/oniguruma";

/**
 * Shiki, with its grammars imported one by one.
 *
 * The convenience entry point (`createHighlighter` from `shiki`) pulls in every language the
 * package ships — the build emitted chunks for Wolfram and Emacs Lisp — and only then filters them
 * at runtime. Importing the grammars explicitly is what actually keeps the weight down, and it
 * makes the supported list visible in one place.
 *
 * The highlighter is built once on the first code block and reused: parsing grammars is not cheap,
 * and a chat can render several blocks.
 */
import javascript from "shiki/langs/javascript.mjs";
import typescript from "shiki/langs/typescript.mjs";
import json from "shiki/langs/json.mjs";
import bash from "shiki/langs/bash.mjs";
import python from "shiki/langs/python.mjs";
import sql from "shiki/langs/sql.mjs";
import yaml from "shiki/langs/yaml.mjs";
import html from "shiki/langs/html.mjs";
import css from "shiki/langs/css.mjs";
import go from "shiki/langs/go.mjs";
import markdown from "shiki/langs/markdown.mjs";
import diff from "shiki/langs/diff.mjs";

import nord from "shiki/themes/nord.mjs";
import nightOwlLight from "shiki/themes/night-owl-light.mjs";

const LANGUAGES = [
  javascript,
  typescript,
  json,
  bash,
  python,
  sql,
  yaml,
  html,
  css,
  go,
  markdown,
  diff,
];

const THEMES = { dark: "nord", light: "night-owl-light" } as const;

let highlighterPromise: Promise<HighlighterCore> | null = null;

function getHighlighter(): Promise<HighlighterCore> {
  if (!highlighterPromise) {
    highlighterPromise = createHighlighterCore({
      themes: [nord, nightOwlLight],
      langs: LANGUAGES,
      engine: createOnigurumaEngine(() => import("shiki/wasm")),
    });
  }
  return highlighterPromise;
}

/**
 * Highlights one block and returns HTML.
 *
 * An unknown language falls back to plain text rather than throwing: the model writes whatever it
 * likes inside the fence, and a reply that fails to render because of an odd tag would be worse
 * than an unhighlighted block.
 */
export async function highlightCode(
  code: string,
  language: string | undefined,
  mode: keyof typeof THEMES,
): Promise<string> {
  const highlighter = await getHighlighter();
  const theme = THEMES[mode];

  const lang = language && highlighter.getLoadedLanguages().includes(language) ? language : "text";

  return highlighter.codeToHtml(code, { lang, theme });
}
