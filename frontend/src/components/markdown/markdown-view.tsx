"use client";

import { memo, useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { CheckIcon, CopyIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import { useAppTheme } from "@/lib/theme-store";

/**
 * The markdown renderer used everywhere an agent or copilot writes prose.
 *
 * It replaces two hand-written parsers that between them handled headings, lists and inline code —
 * and nothing else. Tables, links, nested lists and task lists came out as raw text, and fenced
 * blocks lost their highlighting entirely. Markdown is a solved problem; the only thing worth
 * writing here is how a code block looks in this application.
 */
export interface MarkdownViewProps {
  content: string;
  isStreaming?: boolean;
  className?: string;
}

export const MarkdownView = memo(function MarkdownView({
  content,
  className,
}: MarkdownViewProps) {
  if (!content) return null;

  return (
    <div
      className={cn(
        "text-sm leading-relaxed text-foreground/90",
        // Tighten the rhythm a little: markdown's default spacing is generous for a chat bubble.
        "[&>*:first-child]:mt-0 [&>*:last-child]:mb-0",
        "[&_p]:my-2 [&_ul]:my-2 [&_ol]:my-2 [&_li]:my-0.5",
        "[&_h1]:mt-4 [&_h1]:mb-2 [&_h1]:text-base [&_h1]:font-semibold",
        "[&_h2]:mt-4 [&_h2]:mb-2 [&_h2]:text-base [&_h2]:font-semibold",
        "[&_h3]:mt-3 [&_h3]:mb-1.5 [&_h3]:text-sm [&_h3]:font-semibold",
        "[&_ul]:list-disc [&_ul]:pl-5 [&_ol]:list-decimal [&_ol]:pl-5",
        "[&_li]:marker:text-muted-foreground",
        "[&_a]:text-primary [&_a]:underline [&_a]:underline-offset-2",
        "[&_strong]:font-semibold [&_strong]:text-foreground",
        "[&_em]:italic",
        "[&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:my-2 [&_blockquote]:text-muted-foreground",
        "[&_hr]:my-4 [&_hr]:border-border",
        "[&_code]:rounded [&_code]:border [&_code]:border-border/50 [&_code]:bg-muted [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-xs [&_code]:text-foreground",
        // Tables scroll on their own rather than widening the panel.
        "[&_table]:my-3 [&_table]:w-full [&_table]:border-collapse [&_table]:text-xs",
        "[&_th]:border [&_th]:border-border [&_th]:bg-muted/50 [&_th]:px-2 [&_th]:py-1 [&_th]:text-left [&_th]:font-semibold",
        "[&_td]:border [&_td]:border-border [&_td]:px-2 [&_td]:py-1",
        className,
      )}
    >
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          // Only fenced blocks reach here as `code` with a language; inline code is styled by the
          // parent's `[&_code]` rules.
          code({ className: codeClassName, children, ...props }) {
            const language = /language-(\w+)/.exec(codeClassName || "")?.[1];
            const value = String(children).replace(/\n$/, "");
            if (!language && !value.includes("\n")) {
              return (
                <code className={codeClassName} {...props}>
                  {children}
                </code>
              );
            }
            return <CodeBlock code={value} language={language} />;
          },
          pre({ children }) {
            // The block owns its own <pre>; a wrapper would add a second scroll container.
            return <>{children}</>;
          },
          a({ children, ...props }) {
            return (
              <a target="_blank" rel="noopener noreferrer" {...props}>
                {children}
              </a>
            );
          },
        }}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
});

/**
 * A fenced block, highlighted with Shiki.
 *
 * Shiki is loaded on demand: it carries the TextMate grammars and themes that make highlighting
 * look like an editor rather than a bag of colours, and none of that belongs in the initial bundle
 * of an editor that may never show a code block. Until it arrives the code is shown unhighlighted,
 * which is readable — just plain.
 */
function CodeBlock({ code, language }: { code: string; language?: string }) {
  const { theme } = useAppTheme();
  const [html, setHtml] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    let cancelled = false;

    void (async () => {
      try {
        const { highlightCode } = await import("@/lib/highlight");
        const rendered = await highlightCode(code, language, theme === "dark" ? "dark" : "light");
        if (!cancelled) setHtml(rendered);
      } catch {
        // Highlighting is decoration; unhighlighted code is still correct.
        if (!cancelled) setHtml(null);
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [code, language, theme]);

  const copy = () => {
    void navigator.clipboard?.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div className="group relative my-2 overflow-hidden rounded-md border border-border bg-muted/40">
      <div className="flex items-center justify-between border-b border-border bg-muted/60 px-2.5 py-1">
        <span className="font-mono text-[10px] uppercase tracking-wide text-muted-foreground">
          {language || "código"}
        </span>
        <button
          type="button"
          onClick={copy}
          title="Copiar"
          className="cursor-pointer text-muted-foreground transition-colors hover:text-foreground"
        >
          {copied ? <CheckIcon className="size-3" /> : <CopyIcon className="size-3" />}
        </button>
      </div>

      {html ? (
        <div
          className="overflow-x-auto p-2.5 text-xs leading-snug [&_pre]:!bg-transparent [&_code]:!border-0 [&_code]:!bg-transparent [&_code]:!p-0"
          dangerouslySetInnerHTML={{ __html: html }}
        />
      ) : (
        <pre className="overflow-x-auto p-2.5 font-mono text-xs leading-snug">{code}</pre>
      )}
    </div>
  );
}
