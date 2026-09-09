"use client";

import React, { useState, useMemo } from "react";
import { useAtom, useAtomValue } from "jotai";
import {
  agentConsoleStateAtom,
  nodeStreamingStateAtom,
  nodesAtom,
} from "../store/atoms";
import {
  Bot,
  BrainCircuit,
  Wrench,
  MessageSquare,
  ChevronDown,
  ChevronUp,
  X,
  PanelBottom,
  PanelRight,
  Maximize2,
  Minimize2,
  Copy,
  Check,
  Loader2,
  CheckCircle2,
  AlertCircle,
  Coins,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { ThoughtMarkdownView, AgentMarkdownContent } from "./thought-markdown-view";
import { CollapsibleToolCard } from "./collapsible-tool-card";

export function AgentExecutionConsole() {
  const [consoleState, setConsoleState] = useAtom(agentConsoleStateAtom);
  const streamingMap = useAtomValue(nodeStreamingStateAtom);
  const nodes = useAtomValue(nodesAtom);

  const [isMaximized, setIsMaximized] = useState(false);
  const [copiedOutput, setCopiedOutput] = useState(false);

  // Identifica os nós do tipo AI_AGENT no canvas
  const agentNodes = useMemo(() => {
    return nodes.filter(
      (n) => n.type === "AI_AGENT" || (n.data as any)?.name === "AI Agent"
    );
  }, [nodes]);

  // Se nenhum nó estiver explicitamente selecionado, usa o primeiro com streaming ativo ou o primeiro AI_AGENT
  const activeNodeId = useMemo(() => {
    if (consoleState.activeNodeId && streamingMap[consoleState.activeNodeId]) {
      return consoleState.activeNodeId;
    }
    const streamingNodeId = Object.keys(streamingMap).find((id) => {
      const data = streamingMap[id];
      return data?.isStreaming || data?.text || data?.thought || (data?.toolCalls && data.toolCalls.length > 0);
    });
    if (streamingNodeId) return streamingNodeId;
    return consoleState.activeNodeId || agentNodes[0]?.id || null;
  }, [consoleState.activeNodeId, streamingMap, agentNodes]);

  const streamingData = activeNodeId ? streamingMap[activeNodeId] : null;

  const activeNode = useMemo(() => {
    if (!activeNodeId) return null;
    return nodes.find((n) => n.id === activeNodeId);
  }, [nodes, activeNodeId]);

  const nodeName = (activeNode?.data as any)?.name || "AI Agent";

  if (!consoleState.open || !activeNodeId) {
    return null;
  }

  const toolCalls = streamingData?.toolCalls || [];
  const completedToolsCount = toolCalls.filter((t) => t.status === "success" || t.result !== undefined).length;
  const isStreaming = streamingData?.isStreaming || false;

  const handleCopyOutput = () => {
    if (!streamingData?.text) return;
    navigator.clipboard.writeText(streamingData.text);
    setCopiedOutput(true);
    setTimeout(() => setCopiedOutput(false), 2000);
  };

  const toggleMode = () => {
    setConsoleState((prev) => ({
      ...prev,
      mode: prev.mode === "bottom" ? "side" : "bottom",
    }));
  };

  const toggleMinimized = () => {
    setConsoleState((prev) => ({
      ...prev,
      minimized: !prev.minimized,
    }));
  };

  const handleClose = () => {
    setConsoleState((prev) => ({ ...prev, open: false }));
  };

  // Se estiver minimizado, renderiza apenas uma barra/dock de status compacta
  if (consoleState.minimized) {
    return (
      <div
        onClick={toggleMinimized}
        className={`fixed z-40 bg-card/95 backdrop-blur-md border border-border shadow-xl flex items-center justify-between cursor-pointer hover:bg-card transition-all ${
          consoleState.mode === "bottom"
            ? "bottom-0 left-0 right-0 h-9 px-4 border-t"
            : "bottom-4 right-4 rounded-lg px-3 py-2 border shadow-lg"
        }`}
      >
        <div className="flex items-center gap-2.5 text-xs">
          <div className="w-5 h-5 rounded-md bg-primary/10 text-primary flex items-center justify-center">
            <Bot className="w-3.5 h-3.5" />
          </div>
          <span className="font-semibold text-foreground">{nodeName} Console</span>

          {isStreaming ? (
            <span className="flex items-center gap-1.5 px-2 py-0.5 rounded bg-amber-500/10 text-amber-600 dark:text-amber-400 text-[10px] font-mono font-medium animate-pulse border border-amber-500/20">
              <Loader2 className="w-2.5 h-2.5 animate-spin" />
              Executando...
            </span>
          ) : (
            <span className="flex items-center gap-1 text-[10px] font-mono font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
              <CheckCircle2 className="w-3 h-3" />
              Pronto
            </span>
          )}

          {toolCalls.length > 0 && (
            <span className="text-muted-foreground text-[11px]">
              • {toolCalls.length} ferramenta{toolCalls.length > 1 ? "s" : ""}
            </span>
          )}

          {streamingData?.totalTokens ? (
            <span className="text-muted-foreground text-[11px] font-mono">
              • {streamingData.totalTokens.toLocaleString()} tokens
            </span>
          ) : null}
        </div>

        <div className="flex items-center gap-1 text-muted-foreground">
          <span className="text-[11px] font-medium mr-1">Expandir</span>
          <ChevronUp className="w-4 h-4" />
        </div>
      </div>
    );
  }

  return (
    <aside
      className={`fixed z-40 bg-card/95 backdrop-blur-md border border-border shadow-2xl flex flex-col transition-all duration-200 ${
        consoleState.mode === "bottom"
          ? `bottom-0 left-0 right-0 border-t ${
              isMaximized ? "h-[460px]" : "h-72"
            }`
          : `top-14 bottom-0 right-0 w-[440px] border-l ${
              isMaximized ? "w-[680px]" : "w-[440px]"
            }`
      }`}
    >
      {/* Header Bar no Estilo IDE (VS Code / Cursor / JetBrains) */}
      <div className="flex items-center justify-between px-3 py-1.5 border-b border-border/60 bg-muted/40 shrink-0 select-none">
        {/* Lado Esquerdo: Identificador & Abas */}
        <div className="flex items-center gap-3 min-w-0">
          <div className="flex items-center gap-1.5 text-foreground font-semibold text-xs shrink-0">
            <div className="w-5 h-5 rounded-md bg-primary/10 border border-primary/20 flex items-center justify-center text-primary shadow-2xs">
              <Bot className="w-3 h-3" />
            </div>
            <span className="truncate">{nodeName}</span>
          </div>

          <div className="h-4 w-px bg-border/80 shrink-0" />

          {/* Abas IDE */}
          <div className="flex items-center gap-1">
            <button
              type="button"
              onClick={() => setConsoleState((prev) => ({ ...prev, activeTab: "thought" }))}
              className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-medium transition-all ${
                consoleState.activeTab === "thought"
                  ? "bg-card text-foreground shadow-xs border border-border"
                  : "text-muted-foreground hover:text-foreground hover:bg-muted/50"
              }`}
            >
              <BrainCircuit className={`w-3.5 h-3.5 text-primary ${isStreaming && streamingData?.thought ? "animate-pulse" : ""}`} />
              <span>Raciocínio</span>
              {streamingData?.thought && (
                <span className="w-1.5 h-1.5 rounded-full bg-primary" />
              )}
            </button>

            <button
              type="button"
              onClick={() => setConsoleState((prev) => ({ ...prev, activeTab: "tools" }))}
              className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-medium transition-all ${
                consoleState.activeTab === "tools"
                  ? "bg-card text-foreground shadow-xs border border-border"
                  : "text-muted-foreground hover:text-foreground hover:bg-muted/50"
              }`}
            >
              <Wrench className="w-3.5 h-3.5 text-muted-foreground" />
              <span>Ferramentas</span>
              {toolCalls.length > 0 && (
                <span className="px-1.5 py-0.2 rounded bg-muted text-muted-foreground text-[10px] font-mono font-medium border border-border">
                  {completedToolsCount}/{toolCalls.length}
                </span>
              )}
            </button>

            <button
              type="button"
              onClick={() => setConsoleState((prev) => ({ ...prev, activeTab: "output" }))}
              className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-medium transition-all ${
                consoleState.activeTab === "output"
                  ? "bg-card text-foreground shadow-xs border border-border"
                  : "text-muted-foreground hover:text-foreground hover:bg-muted/50"
              }`}
            >
              <MessageSquare className="w-3.5 h-3.5 text-muted-foreground" />
              <span>Resposta</span>
              {streamingData?.text && (
                <span className="w-1.5 h-1.5 rounded-full bg-primary" />
              )}
            </button>
          </div>
        </div>

        {/* Lado Direito: Status & Ações de Layout */}
        <div className="flex items-center gap-2 shrink-0">
          {/* Status Badge */}
          {isStreaming ? (
            <span className="flex items-center gap-1.5 px-2 py-0.5 rounded bg-amber-500/10 text-amber-600 dark:text-amber-400 text-[10px] font-mono font-medium border border-amber-500/20">
              <span className="relative flex h-1.5 w-1.5">
                <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-amber-400 opacity-75" />
                <span className="relative inline-flex rounded-full h-1.5 w-1.5 bg-amber-500" />
              </span>
              Em Execução...
            </span>
          ) : (
            <span className="flex items-center gap-1 text-[10px] font-mono font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
              <CheckCircle2 className="w-3 h-3" />
              Concluído
            </span>
          )}

          {/* Tokens Count */}
          {streamingData?.totalTokens ? (
            <span className="flex items-center gap-1 text-[10px] font-mono text-muted-foreground px-2 py-0.5 rounded bg-muted/60">
              <Coins className="w-3 h-3 text-amber-400" />
              {streamingData.totalTokens.toLocaleString()} tokens
            </span>
          ) : null}

          <div className="h-4 w-px bg-border/60" />

          {/* Alternar entre Barra Inferior e Painel Lateral (Side-Nav) */}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={toggleMode}
            className="h-6 w-6 text-muted-foreground hover:text-foreground"
            title={consoleState.mode === "bottom" ? "Mover para Painel Lateral (Side-Nav)" : "Mover para Barra Inferior"}
          >
            {consoleState.mode === "bottom" ? (
              <PanelRight className="w-3.5 h-3.5" />
            ) : (
              <PanelBottom className="w-3.5 h-3.5" />
            )}
          </Button>

          {/* Maximizar / Restaurar Altura */}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={() => setIsMaximized(!isMaximized)}
            className="h-6 w-6 text-muted-foreground hover:text-foreground"
            title={isMaximized ? "Restaurar tamanho normal" : "Maximizar painel"}
          >
            {isMaximized ? (
              <Minimize2 className="w-3.5 h-3.5" />
            ) : (
              <Maximize2 className="w-3.5 h-3.5" />
            )}
          </Button>

          {/* Minimizar */}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={toggleMinimized}
            className="h-6 w-6 text-muted-foreground hover:text-foreground"
            title="Minimizar Console"
          >
            <ChevronDown className="w-3.5 h-3.5" />
          </Button>

          {/* Fechar */}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={handleClose}
            className="h-6 w-6 text-muted-foreground hover:text-foreground hover:bg-destructive/10 hover:text-destructive"
            title="Fechar Console"
          >
            <X className="w-3.5 h-3.5" />
          </Button>
        </div>
      </div>

      {/* Conteúdo Dinâmico por Aba */}
      <div className="flex-1 overflow-hidden relative">
        {/* ABA 1: RACIOCÍNIO (Chain of Thought) */}
        {consoleState.activeTab === "thought" && (
          <ThoughtMarkdownView
            thought={streamingData?.thought || ""}
            isStreaming={isStreaming && !streamingData?.text}
          />
        )}

        {/* ABA 2: FERRAMENTAS (Tool Calls atualizadas in-place) */}
        {consoleState.activeTab === "tools" && (
          <div className="h-full flex flex-col p-4 overflow-y-auto space-y-3">
            {toolCalls.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-muted-foreground text-xs gap-2 p-6">
                <Wrench className="w-8 h-8 opacity-30 text-amber-500" />
                <p>Nenhuma ferramenta executada pelo agente neste ciclo.</p>
                {isStreaming && (
                  <span className="text-amber-500 text-[11px] flex items-center gap-1.5 animate-pulse">
                    <Loader2 className="w-3 h-3 animate-spin" />
                    Aguardando decisão do modelo para chamada de ferramentas...
                  </span>
                )}
              </div>
            ) : (
              <div className="space-y-2 max-w-4xl mx-auto w-full">
                <div className="flex items-center justify-between pb-1 border-b border-border/40 text-[11px] text-muted-foreground font-medium">
                  <span>Ferramentas Executadas ({toolCalls.length})</span>
                  <span>{completedToolsCount} de {toolCalls.length} concluídas</span>
                </div>

                {toolCalls.map((tc, idx) => (
                  <CollapsibleToolCard
                    key={tc.id || `${tc.name}_${tc.iteration || idx}`}
                    toolCall={tc}
                    defaultExpanded={isStreaming && idx === toolCalls.length - 1}
                  />
                ))}
              </div>
            )}
          </div>
        )}

        {/* ABA 3: RESPOSTA FINAL DO AGENTE */}
        {consoleState.activeTab === "output" && (
          <div className="h-full flex flex-col overflow-hidden">
            {/* Barra de utilitário superior da resposta */}
            <div className="flex items-center justify-between px-4 py-1.5 border-b border-border/40 bg-muted/20 text-[11px]">
              <span className="text-emerald-500 font-medium flex items-center gap-1.5">
                <MessageSquare className="w-3.5 h-3.5" />
                Saída Final do Agente
              </span>
              {streamingData?.text && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={handleCopyOutput}
                  className="h-6 px-2 text-[10px] text-muted-foreground hover:text-foreground gap-1"
                >
                  {copiedOutput ? (
                    <>
                      <Check className="w-3 h-3 text-emerald-500" />
                      <span className="text-emerald-500">Copiado</span>
                    </>
                  ) : (
                    <>
                      <Copy className="w-3 h-3" />
                      <span>Copiar Resposta</span>
                    </>
                  )}
                </Button>
              )}
            </div>

            {/* Corpo do texto com scroll e cursor */}
            <div className="flex-1 overflow-y-auto p-4 select-text">
              {streamingData?.text ? (
                <div className="max-w-4xl mx-auto">
                  <AgentMarkdownContent
                    content={streamingData.text}
                    isStreaming={isStreaming}
                    accentColor="emerald"
                  />
                </div>
              ) : (
                <div className="h-full flex flex-col items-center justify-center text-muted-foreground text-xs gap-2 p-6">
                  <MessageSquare className="w-8 h-8 opacity-30 text-emerald-500" />
                  <p>Aguardando conclusão do raciocínio para gerar a resposta final...</p>
                  {isStreaming && (
                    <span className="text-emerald-500 text-[11px] flex items-center gap-1.5 animate-pulse">
                      <Loader2 className="w-3 h-3 animate-spin" />
                      Gerando tokens em tempo real...
                    </span>
                  )}
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}
