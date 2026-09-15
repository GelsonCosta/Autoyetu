"use client";

import React from "react";

interface MarkdownMessageProps {
  content: string;
}

export const MarkdownMessage: React.FC<MarkdownMessageProps> = ({ content }) => {
  if (!content) return null;

  // Split content by code blocks or lines
  const lines = content.split("\n");

  return (
    // This is the answer the user reads, so it is body text — the same size as their own message
    // in the thread, not one step below it.
    <div className="text-sm leading-relaxed space-y-2 text-foreground/90 select-text">
      {lines.map((line, idx) => {
        const trimmed = line.trim();

        // Empty line
        if (!trimmed) {
          return <div key={idx} className="h-1" />;
        }

        // Heading 3 / Section
        if (trimmed.startsWith("### ")) {
          return (
            <h4 key={idx} className="font-semibold text-sm text-foreground pt-1 tracking-tight">
              {trimmed.replace(/^###\s+/, "")}
            </h4>
          );
        }

        // Heading 2
        if (trimmed.startsWith("## ")) {
          return (
            <h3 key={idx} className="font-semibold text-base text-primary pt-1.5 tracking-tight">
              {trimmed.replace(/^##\s+/, "")}
            </h3>
          );
        }

        // Bullet point
        if (trimmed.startsWith("- ") || trimmed.startsWith("* ")) {
          const bulletText = trimmed.replace(/^[-*]\s+/, "");
          return (
            <div key={idx} className="flex items-start gap-2 pl-1.5 py-0.5 text-muted-foreground">
              <span className="mt-2 size-1.5 shrink-0 rounded-full bg-primary/60" />
              <div className="flex-1 text-foreground/90">
                {renderInlineMarkdown(bulletText)}
              </div>
            </div>
          );
        }

        // Numbered list
        const numMatch = trimmed.match(/^(\d+)\.\s+(.*)/);
        if (numMatch) {
          return (
            <div key={idx} className="flex items-start gap-2 pl-1 py-0.5">
              <span className="mt-0.5 shrink-0 text-xs font-medium text-muted-foreground tabular-nums">
                {numMatch[1]}.
              </span>
              <div className="flex-1 text-foreground/90">
                {renderInlineMarkdown(numMatch[2])}
              </div>
            </div>
          );
        }

        // Standard line
        return (
          <p key={idx} className="text-foreground/90">
            {renderInlineMarkdown(line)}
          </p>
        );
      })}
    </div>
  );
};

function renderInlineMarkdown(text: string): React.ReactNode {
  // Parse inline `code` and **bold**
  const parts: React.ReactNode[] = [];
  let remaining = text;
  let key = 0;

  while (remaining.length > 0) {
    // Check for bold **...**
    const boldMatch = remaining.match(/\*\*(.*?)\*\*/);
    // Check for code `...`
    const codeMatch = remaining.match(/`(.*?)`/);

    let nextMatch: { index: number; length: number; type: "bold" | "code"; content: string } | null = null;

    if (boldMatch && boldMatch.index !== undefined) {
      nextMatch = {
        index: boldMatch.index,
        length: boldMatch[0].length,
        type: "bold",
        content: boldMatch[1],
      };
    }

    if (codeMatch && codeMatch.index !== undefined) {
      if (!nextMatch || codeMatch.index < nextMatch.index) {
        nextMatch = {
          index: codeMatch.index,
          length: codeMatch[0].length,
          type: "code",
          content: codeMatch[1],
        };
      }
    }

    if (!nextMatch) {
      parts.push(remaining);
      break;
    }

    // Push preceding text
    if (nextMatch.index > 0) {
      parts.push(remaining.substring(0, nextMatch.index));
    }

    // Push matched formatted node
    if (nextMatch.type === "bold") {
      parts.push(
        <strong key={key++} className="font-semibold text-foreground">
          {nextMatch.content}
        </strong>
      );
    } else if (nextMatch.type === "code") {
      parts.push(
        <code
          key={key++}
          className="px-1.5 py-0.5 rounded border border-border/50 bg-muted font-mono text-xs text-primary"
        >
          {nextMatch.content}
        </code>
      );
    }

    remaining = remaining.substring(nextMatch.index + nextMatch.length);
  }

  return <>{parts}</>;
}
