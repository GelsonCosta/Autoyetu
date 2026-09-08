"use client";

import React, { useRef, useEffect, useState, useMemo } from "react";
import { Sparkles, Copy, Check, Terminal, BrainCircuit, ArrowDown } from "lucide-react";
import { Button } from "@/components/ui/button";

interface ThoughtMarkdownViewProps {
  thought: string;
  isStreaming?: boolean;
}

export interface AgentMarkdownContentProps {
  content: string;
  isStreaming?: boolean;
  accentColor?: "purple" | "emerald";
  className?: string;
}

/**
 * Normaliza quebras de linha e transições de steps da IA que vieram coladas por ponto ou ..
 */
function normalizeMarkdownSteps(raw: string): string {
  if (!raw) return "";
  let text = raw;

  // Converte ".." ou "..." em quebra de parágrafo limpa
  text = text.replace(/\.{2,}/g, ".\n\n");

  // Se houver frases de transição de passos ou ações coladas na mesma linha após ponto (ex: "...Google Drive. Encontrei o arquivo..."), quebra em parágrafos separados
  text = text.replace(
    /([.!?])\s*(Primeiro,|Segundo,|Terceiro,|Agora vou|Agora,|Em seguida,|Depois,|Encontrei|PDF baixado|Arquivo baixado|Tudo concluído|Resumo das|Para:|Assunto:|Anexo:|Status:)/g,
    "$1\n\n$2"
  );

  return text;
}

/**
 * Renderiza tokens inline (Negrito **...**, Código `...`, Itálico *...*)
 */
export function renderInlineMarkdown(text: string): React.ReactNode {
  if (!text) return null;

  // Regex para isolar negrito (**...**), código (`...`) e itálico (*...*)
  const parts = text.split(/(\*\*[\s\S]+?\*\*|`[^`]+`|\*[^*\n]+?\*)/g);

  return parts.map((part, index) => {
    if (part.startsWith("**") && part.endsWith("**") && part.length >= 4) {
      const inner = part.slice(2, -2);
      return (
        <strong key={index} className="font-bold text-foreground">
          {renderInlineMarkdown(inner)}
        </strong>
      );
    }
    if (part.startsWith("`") && part.endsWith("`") && part.length >= 2) {
      return (
        <code
          key={index}
          className="px-1.5 py-0.5 rounded bg-muted font-mono text-[11px] text-foreground font-medium border border-border/60"
        >
          {part.slice(1, -1)}
        </code>
      );
    }
    if (part.startsWith("*") && part.endsWith("*") && part.length >= 2) {
      return (
        <em key={index} className="italic text-foreground/90">
          {part.slice(1, -1)}
        </em>
      );
    }
    return <span key={index}>{part}</span>;
  });
}

/**
 * Componente reutilizável para renderizar Markdown tanto no Raciocínio (thought) quanto na Saída Final (output)
 */
export function AgentMarkdownContent({
  content,
  isStreaming = false,
  accentColor = "purple",
  className = "",
}: AgentMarkdownContentProps) {
  const isPurple = accentColor === "purple";
  const accentText = isPurple ? "text-purple-400" : "text-emerald-500";
  const accentBorder = isPurple ? "border-purple-500/40" : "border-emerald-500/40";
  const accentPulse = isPurple ? "bg-purple-500" : "bg-emerald-500";

  const parsedSections = useMemo(() => {
    if (!content) return [];

    const normalized = normalizeMarkdownSteps(content);
    const lines = normalized.split("\n");
    const blocks: {
      type: "code" | "header" | "list" | "quote" | "paragraph";
      content: string;
      lang?: string;
      ordered?: boolean;
      number?: string;
      indent?: boolean;
    }[] = [];

    let inCodeBlock = false;
    let codeBuffer: string[] = [];
    let codeLang = "";
    let paragraphBuffer: string[] = [];

    const flushParagraph = () => {
      if (paragraphBuffer.length > 0) {
        blocks.push({
          type: "paragraph",
          content: paragraphBuffer.join(" "),
        });
        paragraphBuffer = [];
      }
    };

    for (let i = 0; i < lines.length; i++) {
      const line = lines[i];
      const trimmed = line.trim();

      // Bloco de código
      if (trimmed.startsWith("```")) {
        if (inCodeBlock) {
          blocks.push({
            type: "code",
            content: codeBuffer.join("\n"),
            lang: codeLang,
          });
          codeBuffer = [];
          codeLang = "";
          inCodeBlock = false;
        } else {
          flushParagraph();
          inCodeBlock = true;
          codeLang = trimmed.slice(3).trim();
        }
        continue;
      }

      if (inCodeBlock) {
        codeBuffer.push(line);
        continue;
      }

      // Linha vazia -> finaliza parágrafo
      if (trimmed === "") {
        flushParagraph();
        continue;
      }

      // Títulos (### ou ## ou #)
      if (trimmed.startsWith("### ")) {
        flushParagraph();
        blocks.push({ type: "header", content: trimmed.slice(4) });
        continue;
      }
      if (trimmed.startsWith("## ")) {
        flushParagraph();
        blocks.push({ type: "header", content: trimmed.slice(3) });
        continue;
      }
      if (trimmed.startsWith("# ")) {
        flushParagraph();
        blocks.push({ type: "header", content: trimmed.slice(2) });
        continue;
      }

      // Lista numerada (ex: "1. ", "2. ")
      const orderedMatch = trimmed.match(/^(\d+)\.\s+(.*)/);
      if (orderedMatch) {
        flushParagraph();
        const indent = line.search(/\S/) >= 2;
        blocks.push({
          type: "list",
          ordered: true,
          number: orderedMatch[1],
          content: orderedMatch[2],
          indent,
        });
        continue;
      }

      // Lista com marcadores (- ou *)
      if (trimmed.startsWith("- ") || trimmed.startsWith("* ")) {
        flushParagraph();
        const indent = line.search(/\S/) >= 2;
        blocks.push({
          type: "list",
          ordered: false,
          content: trimmed.slice(2),
          indent,
        });
        continue;
      }

      // Citação
      if (trimmed.startsWith("> ")) {
        flushParagraph();
        blocks.push({ type: "quote", content: trimmed.slice(2) });
        continue;
      }

      // Linha de texto comum
      paragraphBuffer.push(trimmed);
    }

    flushParagraph();
    if (inCodeBlock && codeBuffer.length > 0) {
      blocks.push({
        type: "code",
        content: codeBuffer.join("\n"),
        lang: codeLang,
      });
    }

    return blocks;
  }, [content]);

  return (
    <div className={`space-y-3 font-sans text-xs text-foreground/90 leading-relaxed ${className}`}>
      {parsedSections.map((block, idx) => {
        if (block.type === "header") {
          return (
            <h4
              key={idx}
              className={`font-semibold text-foreground text-xs pt-1.5 flex items-center gap-1.5 ${accentText}`}
            >
              <span className="font-mono text-[10px] opacity-70">#</span>
              {renderInlineMarkdown(block.content)}
            </h4>
          );
        }

        if (block.type === "quote") {
          return (
            <div
              key={idx}
              className={`border-l-2 ${accentBorder} bg-secondary/30 rounded-r-md px-2.5 py-1.5 text-muted-foreground italic text-[11px]`}
            >
              {renderInlineMarkdown(block.content)}
            </div>
          );
        }

        if (block.type === "list") {
          return (
            <div
              key={idx}
              className={`flex items-start gap-2 text-foreground/90 ${
                block.indent ? "pl-5" : "pl-1"
              }`}
            >
              {block.ordered ? (
                <span className={`font-bold font-mono text-[11px] min-w-[16px] select-none ${accentText}`}>
                  {block.number}.
                </span>
              ) : (
                <span className={`font-bold select-none text-[11px] mt-0.5 ${accentText}`}>•</span>
              )}
              <div className="flex-1">{renderInlineMarkdown(block.content)}</div>
            </div>
          );
        }

        if (block.type === "code") {
          return (
            <div
              key={idx}
              className="rounded-lg bg-muted/60 border border-border/60 overflow-hidden font-mono text-[11px] my-1"
            >
              {block.lang && (
                <div className="px-2.5 py-0.5 bg-muted/80 border-b border-border/40 text-[10px] text-muted-foreground flex items-center gap-1">
                  <Terminal className="w-3 h-3" />
                  <span>{block.lang}</span>
                </div>
              )}
              <pre className="p-2.5 overflow-x-auto whitespace-pre leading-snug text-foreground">
                {block.content}
              </pre>
            </div>
          );
        }

        // Parágrafo
        return (
          <p key={idx} className="leading-relaxed">
            {renderInlineMarkdown(block.content)}
          </p>
        );
      })}

      {isStreaming && (
        <span className={`inline-block w-1.5 h-3.5 ml-1 ${accentPulse} animate-pulse align-middle`} />
      )}
    </div>
  );
}

/**
 * Formatador elegante de texto de pensamento/raciocínio (Chain of Thought).
 */
export function ThoughtMarkdownView({
  thought,
  isStreaming = false,
}: ThoughtMarkdownViewProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [autoScroll, setAutoScroll] = useState(true);
  const [copied, setCopied] = useState(false);

  // Auto-scroll durante streaming se o usuário estiver próximo ao fundo
  useEffect(() => {
    if (autoScroll && containerRef.current && isStreaming) {
      containerRef.current.scrollTop = containerRef.current.scrollHeight;
    }
  }, [thought, autoScroll, isStreaming]);

  const handleScroll = () => {
    if (!containerRef.current) return;
    const { scrollTop, scrollHeight, clientHeight } = containerRef.current;
    const isAtBottom = scrollHeight - scrollTop - clientHeight < 60;
    setAutoScroll(isAtBottom);
  };

  const handleCopy = () => {
    if (!thought) return;
    navigator.clipboard.writeText(thought);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  if (!thought) {
    return (
      <div className="h-full flex flex-col items-center justify-center text-muted-foreground p-6 text-xs gap-2">
        <BrainCircuit className="w-8 h-8 opacity-30 text-purple-400" />
        <p>Aguardando raciocínio do modelo de inteligência artificial...</p>
        {isStreaming && (
          <div className="flex items-center gap-1.5 text-purple-400 font-medium">
            <span className="w-2 h-2 rounded-full bg-purple-500 animate-ping" />
            <span>Processando raciocínio em tempo real...</span>
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="relative flex flex-col h-full overflow-hidden">
      {/* Barra de utilitários superior */}
      <div className="flex items-center justify-between px-3 py-1.5 border-b border-border/40 bg-muted/20 text-[11px]">
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1 text-purple-500 font-medium">
            <Sparkles className="w-3.5 h-3.5" />
            <span>Processo de Raciocínio (Chain of Thought)</span>
          </div>
          {isStreaming && (
            <span className="flex items-center gap-1 text-[10px] text-emerald-500 bg-emerald-500/10 px-1.5 py-0.2 rounded border border-emerald-500/20 font-medium animate-pulse">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
              Pensando...
            </span>
          )}
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={handleCopy}
            className="h-6 px-2 text-[10px] text-muted-foreground hover:text-foreground gap-1"
            title="Copiar raciocínio completo"
          >
            {copied ? (
              <>
                <Check className="w-3 h-3 text-emerald-500" />
                <span className="text-emerald-500">Copiado</span>
              </>
            ) : (
              <>
                <Copy className="w-3 h-3" />
                <span>Copiar</span>
              </>
            )}
          </Button>
        </div>
      </div>

      {/* Conteúdo formatado com scroll */}
      <div
        ref={containerRef}
        onScroll={handleScroll}
        className="flex-1 overflow-y-auto p-4 select-text"
      >
        <div className="border-l-2 border-purple-500/40 pl-3.5">
          <AgentMarkdownContent
            content={thought}
            isStreaming={isStreaming}
            accentColor="purple"
          />
        </div>
      </div>

      {/* Botão flutuante para descer ao fundo caso tenha rolado pra cima durante streaming */}
      {!autoScroll && isStreaming && (
        <button
          type="button"
          onClick={() => {
            setAutoScroll(true);
            if (containerRef.current) {
              containerRef.current.scrollTop = containerRef.current.scrollHeight;
            }
          }}
          className="absolute bottom-3 right-4 z-20 flex items-center gap-1 px-2.5 py-1 rounded-full bg-purple-600 text-white shadow-lg text-[10px] font-medium hover:bg-purple-700 transition-all animate-bounce"
        >
          <ArrowDown className="w-3 h-3" />
          <span>Acompanhar Raciocínio</span>
        </button>
      )}
    </div>
  );
}

