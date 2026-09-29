"use client";

import { MarkdownView } from "@/components/markdown/markdown-view";
import { useRef, useEffect, useState } from "react";
import { Copy, Check, BrainCircuit, ArrowDown, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";

interface ThoughtMarkdownViewProps {
  thought: string;
  isStreaming?: boolean;
}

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
        <BrainCircuit className="w-7 h-7 opacity-30 text-muted-foreground" />
        <p className="font-medium text-foreground">Aguardando raciocínio do modelo...</p>
        <p className="text-xs text-muted-foreground/80 max-w-xs text-center">
          Os passos de reflexão e tomada de decisão cognitiva (Chain of Thought) serão exibidos aqui em tempo real.
        </p>
        {isStreaming && (
          <div className="flex items-center gap-1.5 text-[11px] font-mono text-amber-600 dark:text-amber-400 mt-2">
            <Loader2 className="w-3 h-3 animate-spin" />
            <span>Processando raciocínio em tempo real...</span>
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="relative flex flex-col h-full overflow-hidden">
      {/* Barra de utilitários superior */}
      <div className="flex items-center justify-between px-3 py-1.5 border-b border-border bg-muted/20 text-[11px]">
        <div className="flex items-center gap-2">
          <span className="font-semibold text-xs text-foreground flex items-center gap-1.5">
            <BrainCircuit className="w-3.5 h-3.5 text-primary" />
            Raciocínio Cognitivo (Chain of Thought)
          </span>
          {isStreaming && (
            <span className="flex items-center gap-1 text-[10px] font-mono font-medium text-amber-600 dark:text-amber-400 bg-amber-500/10 px-1.5 py-0.5 rounded border border-amber-500/20">
              <span className="relative flex h-1.5 w-1.5">
                <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-amber-400 opacity-75" />
                <span className="relative inline-flex rounded-full h-1.5 w-1.5 bg-amber-500" />
              </span>
              Pensando...
            </span>
          )}
        </div>

        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={handleCopy}
          className="h-6 px-2 text-[10px] font-mono text-muted-foreground hover:text-foreground gap-1"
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

      {/* Conteúdo formatado com scroll */}
      <div
        ref={containerRef}
        onScroll={handleScroll}
        className="flex-1 overflow-y-auto p-4 select-text"
      >
        <div className="max-w-4xl mx-auto">
          <MarkdownView content={thought} isStreaming={isStreaming} />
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
          className="absolute bottom-3 right-4 z-20 flex items-center gap-1.5 px-3 py-1 rounded-md bg-foreground text-background shadow-md text-[11px] font-mono font-medium hover:opacity-90 transition-opacity"
        >
          <ArrowDown className="w-3 h-3" />
          <span>Acompanhar Raciocínio</span>
        </button>
      )}
    </div>
  );
}
