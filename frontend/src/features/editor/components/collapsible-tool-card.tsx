import React, { useState } from "react";
import {
  Wrench,
  CheckCircle2,
  AlertCircle,
  Loader2,
  ChevronDown,
  ChevronUp,
  Copy,
  Check,
  Clock,
  Code2,
} from "lucide-react";
import type { ToolCallTrace } from "../store/atoms";

interface CollapsibleToolCardProps {
  toolCall: ToolCallTrace;
  defaultExpanded?: boolean;
}

export function CollapsibleToolCard({
  toolCall,
  defaultExpanded = false,
}: CollapsibleToolCardProps) {
  const [isExpanded, setIsExpanded] = useState(defaultExpanded);
  const [copiedSection, setCopiedSection] = useState<"input" | "output" | null>(null);
  const [activeTab, setActiveTab] = useState<"output" | "input">("output");

  const isCompleted =
    toolCall.status === "success" ||
    toolCall.status === "error" ||
    toolCall.result !== undefined ||
    toolCall.error !== undefined ||
    toolCall.success !== undefined;
  const isSuccess =
    toolCall.status === "success" ||
    (toolCall.success !== false && !toolCall.error && isCompleted);
  const isRunning = toolCall.status === "running" || !isCompleted;

  const copyToClipboard = (text: string, section: "input" | "output") => {
    navigator.clipboard.writeText(text);
    setCopiedSection(section);
    setTimeout(() => setCopiedSection(null), 1800);
  };

  const formatJSON = (data: any): string => {
    if (data === undefined || data === null) return "";
    if (typeof data === "string") {
      try {
        const parsed = JSON.parse(data);
        return JSON.stringify(parsed, null, 2);
      } catch {
        return data;
      }
    }
    try {
      return JSON.stringify(data, null, 2);
    } catch {
      return String(data);
    }
  };

  const inputFormatted = formatJSON(toolCall.args);
  const outputFormatted = formatJSON(toolCall.result);

  return (
    <div
      className={`rounded-xl border transition-all duration-200 text-xs overflow-hidden ${
        isRunning
          ? "border-amber-500/40 bg-amber-500/5 shadow-xs"
          : isSuccess
          ? "border-emerald-500/30 bg-emerald-500/5 hover:border-emerald-500/50"
          : "border-destructive/40 bg-destructive/5 hover:border-destructive/60"
      }`}
    >
      {/* Header Bar */}
      <div
        onClick={() => setIsExpanded(!isExpanded)}
        className="px-3 py-2 flex items-center justify-between gap-2 cursor-pointer select-none hover:bg-foreground/5 transition-colors"
      >
        <div className="flex items-center gap-2 min-w-0">
          <div
            className={`w-6 h-6 rounded-lg flex items-center justify-center shrink-0 ${
              isRunning
                ? "bg-amber-500/20 text-amber-500"
                : isSuccess
                ? "bg-emerald-500/20 text-emerald-500"
                : "bg-destructive/20 text-destructive"
            }`}
          >
            {isRunning ? (
              <Loader2 className="w-3.5 h-3.5 animate-spin" />
            ) : isSuccess ? (
              <CheckCircle2 className="w-3.5 h-3.5" />
            ) : (
              <AlertCircle className="w-3.5 h-3.5" />
            )}
          </div>

          <div className="min-w-0 flex items-center gap-1.5 flex-wrap">
            <span className="font-mono font-semibold text-foreground text-[11px] truncate">
              {toolCall.name || toolCall.tool || "tool_execution"}
            </span>

            {toolCall.iteration && (
              <span className="px-1.5 py-0.2 rounded-md bg-secondary text-[9px] font-mono text-muted-foreground border border-border/40">
                Passo {toolCall.iteration}
              </span>
            )}
          </div>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          {/* Duration Badge */}
          {toolCall.duration ? (
            <span className="flex items-center gap-1 text-[10px] font-mono text-muted-foreground px-1.5 py-0.5 rounded bg-secondary/60">
              <Clock className="w-2.5 h-2.5" />
              {toolCall.duration}
            </span>
          ) : isRunning ? (
            <span className="text-[10px] font-medium text-amber-500 animate-pulse">
              Executando...
            </span>
          ) : null}

          {/* Toggle Chevron */}
          <button
            type="button"
            className="p-1 rounded-md text-muted-foreground hover:text-foreground transition-colors"
            title={isExpanded ? "Recolher detalhes" : "Expandir detalhes"}
          >
            {isExpanded ? (
              <ChevronUp className="w-3.5 h-3.5" />
            ) : (
              <ChevronDown className="w-3.5 h-3.5" />
            )}
          </button>
        </div>
      </div>

      {/* Expanded Accordion Body */}
      {isExpanded && (
        <div className="p-2.5 pt-0 border-t border-border/40 space-y-2 mt-1">
          {/* Error Message Alert */}
          {toolCall.error && (
            <div className="p-2 rounded-lg bg-destructive/10 border border-destructive/20 text-destructive text-[11px] leading-relaxed flex items-start gap-1.5 font-mono">
              <AlertCircle className="w-3.5 h-3.5 shrink-0 mt-0.5" />
              <div className="break-all">{toolCall.error}</div>
            </div>
          )}

          {/* Tab Selector: Entrada vs Saída */}
          <div className="flex items-center justify-between border-b border-border/30 pb-1.5 pt-1">
            <div className="flex items-center gap-1 bg-secondary/50 p-0.5 rounded-lg border border-border/40 text-[10px]">
              <button
                type="button"
                onClick={() => setActiveTab("output")}
                className={`px-2 py-0.5 rounded-md font-medium transition-all ${
                  activeTab === "output"
                    ? "bg-card text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                Saída (Output)
              </button>
              <button
                type="button"
                onClick={() => setActiveTab("input")}
                className={`px-2 py-0.5 rounded-md font-medium transition-all ${
                  activeTab === "input"
                    ? "bg-card text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                Entrada (Input)
              </button>
            </div>

            {/* Quick Copy for current tab */}
            <button
              type="button"
              onClick={() => {
                const targetText = activeTab === "output" ? outputFormatted : inputFormatted;
                copyToClipboard(targetText, activeTab);
              }}
              className="flex items-center gap-1 text-[10px] text-muted-foreground hover:text-foreground px-1.5 py-0.5 rounded hover:bg-secondary/60 transition-colors"
            >
              {copiedSection === activeTab ? (
                <>
                  <Check className="w-3 h-3 text-emerald-500" />
                  <span className="text-emerald-500">Copiado</span>
                </>
              ) : (
                <>
                  <Copy className="w-3 h-3" />
                  <span>Copiar JSON</span>
                </>
              )}
            </button>
          </div>

          {/* JSON Viewer */}
          <div className="relative rounded-lg bg-muted/40 border border-border/50 p-2 max-h-52 overflow-y-auto font-mono text-[10px] text-foreground leading-snug">
            {activeTab === "output" ? (
              outputFormatted ? (
                <pre className="whitespace-pre-wrap break-all">{outputFormatted}</pre>
              ) : isRunning ? (
                <span className="text-muted-foreground italic flex items-center gap-1.5">
                  <Loader2 className="w-3 h-3 animate-spin text-amber-500" />
                  Aguardando resultado da ferramenta...
                </span>
              ) : (
                <span className="text-muted-foreground italic">Nenhuma saída gerada.</span>
              )
            ) : inputFormatted ? (
              <pre className="whitespace-pre-wrap break-all">{inputFormatted}</pre>
            ) : (
              <span className="text-muted-foreground italic">Nenhum parâmetro de entrada informado.</span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
