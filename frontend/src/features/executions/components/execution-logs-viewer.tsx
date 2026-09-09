"use client";

import { Execution, ExecutionLog } from "../types/execution.types";
import {
  CheckCircle2,
  XCircle,
  Clock,
  Terminal,
  FileCode,
  Loader2,
  SkipForward,
  ChevronDown,
  ChevronUp,
  Play,
  AlertTriangle,
  Database,
  Wrench,
  Timer,
  Cpu,
  Bot,
  Coins,
  RotateCcw,
} from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { resumeExecutionAction, retryFromNodeAction } from "../actions/execution.actions";

interface ExecutionLogsViewerProps {
  execution: Execution | null;
  logs: ExecutionLog[];
}

export function isAISubNode(nodeType?: string): boolean {
  if (!nodeType) return false;
  const upper = nodeType.toUpperCase();
  return (
    upper.endsWith("_CHAT_MODEL") ||
    upper.startsWith("AI_MODEL_") ||
    upper.startsWith("AI_TOOL_") ||
    upper.startsWith("AI_MEMORY_") ||
    upper.startsWith("AI_EMBEDDINGS_") ||
    upper.startsWith("AI_VECTOR_STORE_") ||
    upper.startsWith("AI_DOCUMENT_LOADER_") ||
    upper === "AI_TEXT_SPLITTER"
  );
}

function isAIAgentNode(nodeType?: string): boolean {
  if (!nodeType) return false;
  const upper = nodeType.toUpperCase();
  return upper === "AI_AGENT" || upper.includes("AGENT");
}

function getIntermediateSteps(logItem: ExecutionLog, executionOutput: any): any[] {
  // STRICT: Apenas o AI Agent pode exibir sub-execuções de ferramentas!
  if (!isAIAgentNode(logItem.node_type)) {
    return [];
  }

  // 1. Procurar dentro de logItem.details
  if (logItem.details) {
    if (Array.isArray(logItem.details.intermediateSteps)) {
      return logItem.details.intermediateSteps;
    }
    for (const key of Object.keys(logItem.details)) {
      const val = logItem.details[key];
      if (val && typeof val === "object" && Array.isArray(val.intermediateSteps)) {
        return val.intermediateSteps;
      }
    }
  }

  // 2. Procurar dentro de executionOutput
  if (executionOutput && typeof executionOutput === "object") {
    if (logItem.node_name && executionOutput[logItem.node_name]?.intermediateSteps) {
      return executionOutput[logItem.node_name].intermediateSteps;
    }
    for (const key of Object.keys(executionOutput)) {
      if (key.toLowerCase().includes("agent")) {
        const val = executionOutput[key];
        if (val && typeof val === "object" && Array.isArray(val.intermediateSteps)) {
          return val.intermediateSteps;
        }
      }
    }
  }

  return [];
}

function getAgentAuxiliaryInfo(
  logItem: ExecutionLog,
  allLogs: ExecutionLog[],
  executionOutput: any
) {
  // Encontrar o nó do modelo conectado
  const modelLog = allLogs.find((l) =>
    l.node_type?.toUpperCase().endsWith("_CHAT_MODEL") ||
    l.node_type?.toUpperCase().startsWith("AI_MODEL_")
  );

  // Outros nós auxiliares (memória, ferramentas estáticas, embeddings)
  const otherSubNodeLogs = allLogs.filter((l) =>
    isAISubNode(l.node_type) && l.id !== modelLog?.id
  );

  // Procurar dados na saída do agent
  let agentOutput: any = null;
  if (executionOutput && typeof executionOutput === "object") {
    if (logItem.node_name && executionOutput[logItem.node_name]) {
      agentOutput = executionOutput[logItem.node_name];
    } else {
      for (const k of Object.keys(executionOutput)) {
        if (k.toLowerCase().includes("agent")) {
          agentOutput = executionOutput[k];
          break;
        }
      }
    }
  }

  const modelName =
    agentOutput?.model ||
    logItem.details?.model ||
    modelLog?.details?.ai_model?.model ||
    modelLog?.details?.model;

  const provider =
    agentOutput?.provider ||
    logItem.details?.provider ||
    modelLog?.details?.ai_model?.provider ||
    modelLog?.details?.provider;

  const usage = agentOutput?.usage || logItem.details?.usage;
  const iterations = agentOutput?.iterations || logItem.details?.iterations;

  return {
    modelLog,
    otherSubNodeLogs,
    modelName,
    provider,
    usage,
    iterations,
  };
}

export function ExecutionLogsViewer({
  execution,
  logs,
}: ExecutionLogsViewerProps) {
  const router = useRouter();
  const [expandedErrors, setExpandedErrors] = useState<Set<string>>(new Set());
  const [expandedTools, setExpandedTools] = useState<Set<string>>(new Set());
  const [expandedModelDetails, setExpandedModelDetails] = useState<Set<string>>(new Set());
  const [expandedStepIO, setExpandedStepIO] = useState<Set<string>>(new Set());
  const [isPending, startTransition] = useTransition();
  const [isResumeModalOpen, setIsResumeModalOpen] = useState(false);
  const [retryingNodeId, setRetryingNodeId] = useState<string | null>(null);

  const handleRetryFromNode = (nodeId: string) => {
    if (!execution || !nodeId) return;
    setRetryingNodeId(nodeId);
    startTransition(async () => {
      try {
        const res = await retryFromNodeAction(execution.id, nodeId);
        if (res.success && res.executionId) {
          toast.success("Nova execução iniciada a partir deste nó com sucesso!");
          router.push(`/executions/${res.executionId}`);
        } else {
          toast.error(res.error || "Falha ao retomar execução");
        }
      } catch (err: any) {
        toast.error(err?.message || "Erro inesperado ao retomar");
      } finally {
        setRetryingNodeId(null);
      }
    });
  };

  const toggleToolsExpand = (id: string) => {
    setExpandedTools((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const toggleModelDetails = (id: string) => {
    setExpandedModelDetails((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const toggleStepIO = (stepId: string) => {
    setExpandedStepIO((prev) => {
      const next = new Set(prev);
      if (next.has(stepId)) {
        next.delete(stepId);
      } else {
        next.add(stepId);
      }
      return next;
    });
  };

  const handleResume = () => {
    if (!execution) return;
    startTransition(async () => {
      const res = await resumeExecutionAction(execution.id);
      if (res.success) {
        toast.success("Execução retomada com sucesso");
        setIsResumeModalOpen(false);
      } else {
        toast.error(res.error || "Erro ao retomar execução");
      }
    });
  };

  if (!execution) {
    return (
      <div className="p-8 text-center border rounded-xl bg-card">
        <p className="text-muted-foreground">
          Execução não encontrada ou sem permissão de acesso.
        </p>
      </div>
    );
  }

  const renderStatusIcon = (status: string) => {
    switch (status) {
      case "success":
        return <CheckCircle2 className="w-5 h-5 text-emerald-500" />;
      case "error":
        return <XCircle className="w-5 h-5 text-destructive" />;
      case "running":
        return <Loader2 className="w-5 h-5 text-blue-500 animate-spin" />;
      case "skipped":
        return <SkipForward className="w-5 h-5 text-muted-foreground" />;
      default:
        return <Clock className="w-5 h-5 text-muted-foreground" />;
    }
  };

  const renderStatusBadge = (status: string) => {
    switch (status) {
      case "SUCCESS":
        return (
          <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded text-xs font-mono font-medium bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
            <CheckCircle2 className="w-3.5 h-3.5" />
            Concluída com Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded text-xs font-mono font-medium bg-destructive/10 text-destructive border border-destructive/20">
            <XCircle className="w-3.5 h-3.5" />
            Falha na Execução
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded text-xs font-mono font-medium bg-sky-500/10 text-sky-600 dark:text-sky-400 border border-sky-500/20">
            <Clock className="w-3.5 h-3.5 animate-spin" />
            {status}
          </span>
        );
    }
  };

  const toggleErrorExpand = (logId: string) => {
    setExpandedErrors((prev) => {
      const next = new Set(prev);
      if (next.has(logId)) {
        next.delete(logId);
      } else {
        next.add(logId);
      }
      return next;
    });
  };

  // Ordenar por step_order
  const sortedLogs = [...logs].sort((a, b) => a.step_order - b.step_order);
  // Filtrar nós auxiliares de IA (modelos, ferramentas estáticas, memória) para que seus dados fiquem embutidos no AI Agent
  const primaryLogs = sortedLogs.filter((l) => !isAISubNode(l.node_type));
  // Se não houver nós primários, exibe todos para garantir que a tela não fique em branco
  const displayLogs = primaryLogs.length > 0 ? primaryLogs : sortedLogs;

  const formatDuration = (ms?: number) => {
    if (ms === undefined || ms === null || ms <= 0) return "-";
    if (ms < 1000) return `${ms}ms`;
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor((ms % 60000) / 1000);
    return `${minutes}m ${seconds}s`;
  };

  return (
    <div className="space-y-6">
      {/* Banner de Retomar Execução */}
      {execution.status === "PAUSED" && (
        <div className="bg-amber-500/10 border border-amber-500/20 rounded-xl p-4 flex flex-col md:flex-row gap-4 items-start md:items-center justify-between">
          <div className="flex gap-3 items-start">
            <AlertTriangle className="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
            <div>
              {execution.child_execution_id ? (
                <>
                  <h3 className="font-semibold text-amber-700">Aguardar Sub-workflow</h3>
                  <p className="text-sm text-amber-700/80 mt-1">
                    Esta execução está pausada a aguardar a conclusão do sub-workflow.
                    {execution.paused_node_id && (
                      <span className="block mt-1 font-mono text-xs opacity-75">
                        Nó em espera: {execution.paused_node_id}
                      </span>
                    )}
                  </p>
                </>
              ) : (
                <>
                  <h3 className="font-semibold text-amber-700">A Aguardar Aprovação</h3>
                  <p className="text-sm text-amber-700/80 mt-1">
                    Esta execução foi pausada e aguarda a sua aprovação manual para continuar.
                    {execution.paused_node_id && (
                      <span className="block mt-1 font-mono text-xs opacity-75">
                        Nó pausado: {execution.paused_node_id}
                      </span>
                    )}
                  </p>
                </>
              )}
            </div>
          </div>
          <div className="flex gap-2">
            {execution.child_execution_id ? (
              <Link href={`/executions/${execution.child_execution_id}`}>
                <Button variant="outline" className="border-amber-500/50 text-amber-700 hover:bg-amber-500/10">
                  Ver Sub-workflow
                </Button>
              </Link>
            ) : (
              <Button
                onClick={() => setIsResumeModalOpen(true)}
                disabled={isPending}
                className="bg-amber-600 hover:bg-amber-700 text-white shrink-0"
              >
                {isPending ? (
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                ) : (
                  <Play className="w-4 h-4 mr-2" />
                )}
                Aprovar e Retomar
              </Button>
            )}
          </div>
        </div>
      )}

      {/* Header Card */}
      <Card className="border shadow-xs">
        <CardHeader className="flex flex-row items-center justify-between border-b pb-4">
          <div>
            <CardTitle className="text-lg font-bold">
              Execução #{execution.id.substring(0, 8)}
            </CardTitle>
            <p className="text-sm text-muted-foreground mt-1">
              Workflow:{" "}
              <span className="font-semibold text-foreground">
                {execution.workflow?.name || "Desconhecido"}
              </span>
            </p>
          </div>
          <div>{renderStatusBadge(execution.status)}</div>
        </CardHeader>
        <CardContent className="pt-4 grid grid-cols-1 md:grid-cols-4 gap-4 text-sm">
          <div>
            <span className="text-muted-foreground block text-xs">
              Iniciado em:
            </span>
            <span className="font-medium">
              {new Date(execution.started_at).toLocaleString("pt-PT")}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              Concluído em:
            </span>
            <span className="font-medium">
              {execution.completed_at
                ? new Date(execution.completed_at).toLocaleString("pt-PT")
                : "-"}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              Duração:
            </span>
            <span className="font-medium font-mono">
              {formatDuration(execution.duration_ms)}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">
              ID do Workflow:
            </span>
            <span className="font-mono text-xs">{execution.workflow_id}</span>
          </div>
        </CardContent>
      </Card>

      {/* Erro Global */}
      {execution.error && (
        <div className="p-4 border border-destructive/30 bg-destructive/10 rounded-xl text-destructive text-sm space-y-1">
          <span className="font-bold block">Mensagem de Erro:</span>
          <p className="font-mono text-xs">{execution.error}</p>
        </div>
      )}

      {/* Timeline de Nodes */}
      <Card className="border shadow-xs">
        <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
          <Terminal className="w-5 h-5 text-primary" />
          <CardTitle className="text-base font-bold">
            Timeline de Execução
          </CardTitle>
          <span className="text-xs text-muted-foreground ml-auto">
            {displayLogs.length} passo{displayLogs.length !== 1 ? "s" : ""}
          </span>
        </CardHeader>
        <CardContent className="p-6">
          {displayLogs.length === 0 ? (
            <div className="p-8 text-center text-sm text-muted-foreground">
              Nenhum log capturado para esta execução.
            </div>
          ) : (
            <div className="relative">
              {/* Linha vertical da timeline */}
              <div className="absolute left-6 top-0 bottom-0 w-0.5 bg-border" />

              <div className="space-y-6">
                {displayLogs.map((logItem, index) => {
                  const isExpanded = expandedErrors.has(logItem.id);
                  const isCached = logItem.message?.includes("cache idempotente") || logItem.message?.includes("recuperado do cache");
                  const isAgent = isAIAgentNode(logItem.node_type);
                  const agentAux = isAgent ? getAgentAuxiliaryInfo(logItem, logs, execution.output) : null;
                  const isModelExpanded = expandedModelDetails.has(logItem.id);

                  return (
                    <div key={logItem.id} className="relative pl-14">
                      {/* Indicador na timeline */}
                      <div className="absolute left-4 top-1 z-10">
                        {renderStatusIcon(logItem.status)}
                      </div>

                      {/* Conteudo do step */}
                      <div className="border rounded-lg p-4 bg-card hover:bg-accent/50 transition-colors">
                        {/* Header do step */}
                        <div className="flex items-center justify-between gap-2">
                          <div className="flex items-center gap-2 flex-1 min-w-0">
                            <span className="text-xs font-mono text-muted-foreground">
                              #{index + 1}
                            </span>
                            <span className="font-semibold text-sm truncate">
                              {logItem.node_name || logItem.node_type}
                            </span>
                          </div>

                          <div className="flex items-center gap-2 shrink-0">
                            {logItem.retry_count && logItem.retry_count > 0 ? (
                              <span className="text-xs font-semibold text-orange-500 bg-orange-500/10 px-1.5 py-0.5 rounded">
                                Retry {logItem.retry_count}
                              </span>
                            ) : null}
                            {isCached && (
                              <span className="flex items-center gap-1 text-xs font-semibold text-blue-500 bg-blue-500/10 border border-blue-500/20 px-1.5 py-0.5 rounded">
                                <Database className="w-3 h-3" />
                                Cached
                              </span>
                            )}
                            {(logItem as any).run_index !== undefined ? (
                              <span className="text-xs font-mono text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
                                Loop: {(logItem as any).run_index}
                              </span>
                            ) : null}
                            {logItem.duration_ms !== undefined &&
                              logItem.duration_ms > 0 && (
                                <span className="text-xs text-muted-foreground">
                                  {logItem.duration_ms}ms
                                </span>
                              )}
                            <span
                              className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                                logItem.status === "error"
                                  ? "bg-destructive text-destructive-foreground"
                                  : logItem.status === "success"
                                    ? "bg-emerald-500/20 text-emerald-600"
                                    : logItem.status === "running"
                                      ? "bg-blue-500/20 text-blue-600"
                                      : "bg-muted text-muted-foreground"
                              }`}
                            >
                              {logItem.status.toUpperCase()}
                            </span>
                          </div>
                        </div>

                        {/* Mensagem */}
                        <p className="text-sm text-muted-foreground mt-2">
                          {logItem.message}
                        </p>

                        {/* Seção Integrada do Modelo LLM e Agente de IA */}
                        {isAgent && agentAux && (
                          <div className="mt-3.5 p-3 rounded-lg border border-primary/20 bg-muted/20 space-y-2.5">
                            {/* Header do Modelo */}
                            <div className="flex items-center justify-between flex-wrap gap-2">
                              <div className="flex items-center gap-2 flex-wrap">
                                <div className="w-5 h-5 rounded flex items-center justify-center bg-primary/10 text-primary shrink-0">
                                  <Cpu className="w-3.5 h-3.5" />
                                </div>
                                <span className="text-xs font-semibold text-foreground">
                                  Modelo LLM:
                                </span>
                                <span className="inline-flex items-center gap-1 text-xs font-mono font-bold bg-background text-primary border border-primary/30 px-2 py-0.5 rounded shadow-2xs">
                                  <Bot className="w-3 h-3 text-amber-500" />
                                  {agentAux.modelName || agentAux.modelLog?.node_name || "Modelo IA"}
                                </span>
                                {agentAux.provider && (
                                  <span className="text-[10px] uppercase font-bold text-muted-foreground bg-muted px-1.5 py-0.5 rounded border border-border/50">
                                    {agentAux.provider}
                                  </span>
                                )}
                              </div>

                              {agentAux.modelLog && (
                                <div className="flex items-center gap-2 shrink-0">
                                  {agentAux.modelLog.duration_ms !== undefined && agentAux.modelLog.duration_ms > 0 && (
                                    <span className="text-[11px] font-mono text-muted-foreground bg-background px-1.5 py-0.5 rounded border border-border/50">
                                      Setup: {agentAux.modelLog.duration_ms}ms
                                    </span>
                                  )}
                                  <span
                                    className={`px-1.5 py-0.5 rounded text-[10px] font-bold ${
                                      agentAux.modelLog.status === "error"
                                        ? "bg-destructive/15 text-destructive border border-destructive/30"
                                        : "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30"
                                    }`}
                                  >
                                    {agentAux.modelLog.status.toUpperCase()}
                                  </span>

                                  {agentAux.modelLog.details && (
                                    <button
                                      type="button"
                                      onClick={() => toggleModelDetails(logItem.id)}
                                      className="text-[11px] text-primary hover:underline font-medium flex items-center gap-0.5 ml-1"
                                    >
                                      {isModelExpanded ? (
                                        <>
                                          <ChevronUp className="w-3 h-3" />
                                          Ocultar
                                        </>
                                      ) : (
                                        <>
                                          <ChevronDown className="w-3 h-3" />
                                          Config
                                        </>
                                      )}
                                    </button>
                                  )}
                                </div>
                              )}
                            </div>

                            {/* Detalhes de Configuração do Modelo (se expandido) */}
                            {isModelExpanded && agentAux.modelLog?.details && (
                              <div className="p-2.5 bg-background/80 rounded border border-border/60 font-mono text-[11px] overflow-x-auto space-y-1">
                                <span className="text-[10px] font-bold uppercase text-muted-foreground block font-sans">
                                  Configuração do Nó do Modelo ({agentAux.modelLog.node_name}):
                                </span>
                                <pre className="text-muted-foreground">
                                  {JSON.stringify(agentAux.modelLog.details, null, 2)}
                                </pre>
                              </div>
                            )}

                            {/* Estatísticas de Raciocínio & Tokens */}
                            {(agentAux.usage || agentAux.iterations) && (
                              <div className="flex items-center gap-3 pt-2 border-t border-border/40 text-[11px] text-muted-foreground flex-wrap">
                                {agentAux.iterations !== undefined && (
                                  <span className="flex items-center gap-1.5">
                                    <Bot className="w-3.5 h-3.5 text-primary/80" />
                                    <strong className="text-foreground">{agentAux.iterations}</strong> iterações no loop
                                  </span>
                                )}
                                {agentAux.usage?.totalTokens !== undefined && (
                                  <span className="flex items-center gap-1.5">
                                    <Coins className="w-3.5 h-3.5 text-amber-500" />
                                    <strong className="text-foreground">
                                      {agentAux.usage.totalTokens.toLocaleString()}
                                    </strong>{" "}
                                    tokens utilizados
                                    {agentAux.usage.promptTokens !== undefined && agentAux.usage.completionTokens !== undefined && (
                                      <span className="text-[10px] opacity-75">
                                        ({agentAux.usage.promptTokens.toLocaleString()} prompt + {agentAux.usage.completionTokens.toLocaleString()} resposta)
                                      </span>
                                    )}
                                  </span>
                                )}
                              </div>
                            )}

                            {/* Outros Componentes Auxiliares Conectados */}
                            {agentAux.otherSubNodeLogs.length > 0 && (
                              <div className="pt-2 border-t border-border/40 flex items-center gap-2 flex-wrap">
                                <span className="text-[10px] font-bold uppercase text-muted-foreground">
                                  Outros Módulos:
                                </span>
                                {agentAux.otherSubNodeLogs.map((sn) => (
                                  <span
                                    key={sn.id}
                                    className="inline-flex items-center gap-1 text-[11px] font-mono bg-background border px-1.5 py-0.5 rounded text-foreground"
                                  >
                                    <Database className="w-3 h-3 text-blue-500" />
                                    {sn.node_name || sn.node_type}
                                    {sn.duration_ms !== undefined && sn.duration_ms > 0 && (
                                      <span className="text-[10px] text-muted-foreground font-sans">
                                        ({sn.duration_ms}ms)
                                      </span>
                                    )}
                                  </span>
                                ))}
                              </div>
                            )}
                          </div>
                        )}

                        {/* Detalhes do erro e Ação de Retomada */}
                        {logItem.status === "error" && (
                          <div className="mt-3 flex flex-col gap-2">
                            <div className="flex items-center justify-between flex-wrap gap-2">
                              {logItem.error_message ? (
                                <button
                                  onClick={() => toggleErrorExpand(logItem.id)}
                                  className="flex items-center gap-1 text-xs text-destructive hover:text-destructive/80 transition-colors"
                                >
                                  {isExpanded ? (
                                    <ChevronUp className="w-3 h-3" />
                                  ) : (
                                    <ChevronDown className="w-3 h-3" />
                                  )}
                                  Ver detalhes do erro
                                </button>
                              ) : <span />}

                              {logItem.node_id && (
                                <Button
                                  size="sm"
                                  variant="outline"
                                  disabled={isPending || retryingNodeId === logItem.node_id}
                                  onClick={() => handleRetryFromNode(logItem.node_id)}
                                  className="border-destructive/30 hover:bg-destructive/10 text-destructive text-xs font-semibold h-7 px-2.5 gap-1.5 shadow-2xs ml-auto"
                                >
                                  {retryingNodeId === logItem.node_id ? (
                                    <Loader2 className="w-3.5 h-3.5 animate-spin" />
                                  ) : (
                                    <RotateCcw className="w-3.5 h-3.5" />
                                  )}
                                  Reexecutar a partir desta falha
                                </Button>
                              )}
                            </div>
                            {isExpanded && logItem.error_message && (
                              <div className="mt-1 space-y-2">
                                <div className="p-3 bg-destructive/5 border border-destructive/20 rounded text-xs font-mono text-destructive overflow-x-auto whitespace-pre-wrap">
                                  {logItem.error_message}
                                </div>
                                {logItem.details && typeof logItem.details === "object" && Object.keys(logItem.details).length > 0 && (
                                  <div className="p-3 bg-muted/40 border border-border/70 rounded text-xs font-mono overflow-x-auto">
                                    <div className="text-[11px] font-semibold text-foreground mb-2">
                                      Dados / Contexto capturados no momento da falha:
                                    </div>
                                    {Boolean(logItem.details.__inputItems) && (
                                      <div className="mb-2">
                                        <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                                          Dados de Entrada Recebidos (Inputs):
                                        </span>
                                        <pre className="p-2 bg-background border rounded text-[11px] text-muted-foreground overflow-x-auto">
                                          {JSON.stringify(logItem.details.__inputItems, null, 2)}
                                        </pre>
                                      </div>
                                    )}
                                    <div>
                                      <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                                        Contexto / Saída Parcial:
                                      </span>
                                      <pre className="p-2 bg-background border rounded text-[11px] text-muted-foreground overflow-x-auto">
                                        {JSON.stringify(
                                          Object.fromEntries(
                                            Object.entries(logItem.details).filter(([k]) => k !== "__inputItems")
                                          ),
                                          null,
                                          2
                                        )}
                                      </pre>
                                    </div>
                                  </div>
                                )}
                              </div>
                            )}
                          </div>
                        )}

                        {/* Collapsible Sub-Timeline de AI Tools */}
                        {(() => {
                          const intermediateSteps = getIntermediateSteps(logItem, execution.output);
                          if (!intermediateSteps || intermediateSteps.length === 0) {
                            return null;
                          }

                          const isToolsExpanded = expandedTools.has(logItem.id);
                          let totalToolDurationMs = 0;
                          let hasToolDuration = false;
                          let hasToolError = false;

                          for (const step of intermediateSteps) {
                            if (step.durationMs && step.durationMs > 0) {
                              totalToolDurationMs += step.durationMs;
                              hasToolDuration = true;
                            }
                            if (step.success === false || Boolean(step.error) || step.output === null) {
                              hasToolError = true;
                            }
                          }

                          const totalToolTimeText = hasToolDuration
                            ? totalToolDurationMs >= 1000
                              ? `${(totalToolDurationMs / 1000).toFixed(1)}s`
                              : `${totalToolDurationMs}ms`
                            : null;

                          return (
                            <div className="mt-3.5 border border-primary/20 rounded-lg bg-muted/20 overflow-hidden shadow-2xs">
                              {/* Header do Colapsável */}
                              <button
                                type="button"
                                onClick={() => toggleToolsExpand(logItem.id)}
                                className="w-full flex items-center justify-between px-3.5 py-2.5 bg-muted/40 hover:bg-muted/60 transition-colors text-left"
                              >
                                <div className="flex items-center gap-2 min-w-0">
                                  <div className="w-5 h-5 rounded flex items-center justify-center bg-primary/10 text-primary shrink-0">
                                    <Wrench className="w-3 h-3" />
                                  </div>
                                  <span className="text-xs font-bold text-foreground">
                                    Sub-execuções de Ferramentas (AI Tools)
                                  </span>
                                  <span className="px-1.5 py-0.5 rounded text-[10px] font-mono font-semibold bg-background border text-muted-foreground shrink-0">
                                    {intermediateSteps.length} chamada{intermediateSteps.length !== 1 ? "s" : ""}
                                  </span>
                                </div>

                                <div className="flex items-center gap-2 shrink-0">
                                  {totalToolTimeText && (
                                    <span className="text-[11px] font-mono text-muted-foreground flex items-center gap-1 bg-background/80 px-1.5 py-0.5 rounded border border-border/50">
                                      <Timer className="w-3 h-3 text-amber-500" />
                                      {totalToolTimeText}
                                    </span>
                                  )}
                                  {hasToolError ? (
                                    <span className="text-[10px] font-bold text-destructive bg-destructive/10 border border-destructive/20 px-1.5 py-0.5 rounded">
                                      Falhas detectadas
                                    </span>
                                  ) : (
                                    <span className="text-[10px] font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 border border-emerald-500/20 px-1.5 py-0.5 rounded">
                                      Concluídas
                                    </span>
                                  )}
                                  {isToolsExpanded ? (
                                    <ChevronUp className="w-4 h-4 text-muted-foreground shrink-0" />
                                  ) : (
                                    <ChevronDown className="w-4 h-4 text-muted-foreground shrink-0" />
                                  )}
                                </div>
                              </button>

                              {/* Corpo do Colapsável: Lista de Tools */}
                              {isToolsExpanded && (
                                <div className="p-3 space-y-2.5 bg-card/60">
                                  <div className="border-l-2 border-dashed border-primary/30 ml-2.5 pl-3.5 space-y-2.5">
                                    {intermediateSteps.map((step: any, sIdx: number) => {
                                      const stepId = `${logItem.id}-step-${sIdx}`;
                                      const isStepIOExpanded = expandedStepIO.has(stepId);
                                      const isStepError = step.success === false || Boolean(step.error) || step.output === null;
                                      const durationMs = step.durationMs || 0;
                                      const durationText = step.duration || (durationMs > 0 ? (durationMs >= 1000 ? `${(durationMs / 1000).toFixed(1)}s` : `${durationMs}ms`) : null);
                                      const isSlow = durationMs >= 10000;

                                      return (
                                        <div
                                          key={stepId}
                                          className="p-2.5 rounded-lg border border-border/70 bg-background/95 shadow-2xs hover:border-primary/30 transition-colors"
                                        >
                                          <div className="flex items-center justify-between gap-2 flex-wrap">
                                            <div className="flex items-center gap-2 min-w-0 flex-1">
                                              <span className="text-[10px] font-mono font-bold text-primary px-1.5 py-0.5 rounded bg-primary/10 shrink-0">
                                                #{step.iteration || sIdx + 1}
                                              </span>
                                              <span className="text-xs font-semibold text-foreground font-mono truncate" title={step.tool}>
                                                {step.tool}
                                              </span>
                                            </div>

                                            <div className="flex items-center gap-2 shrink-0">
                                              {/* Badge de tempo de execução proeminente */}
                                              {durationText && (
                                                <span
                                                  className={`inline-flex items-center gap-1 text-[11px] font-mono font-bold px-2 py-0.5 rounded border ${
                                                    isSlow
                                                      ? "bg-amber-500/15 text-amber-600 dark:text-amber-400 border-amber-500/30 animate-pulse"
                                                      : "bg-muted text-foreground border-border"
                                                  }`}
                                                  title={`Tempo de execução desta ferramenta: ${durationText}`}
                                                >
                                                  <Clock className="w-3 h-3 opacity-80" />
                                                  {durationText}
                                                </span>
                                              )}

                                              {/* Status badge */}
                                              {isStepError ? (
                                                <span className="inline-flex items-center gap-1 text-[10px] font-bold text-destructive bg-destructive/10 border border-destructive/20 px-1.5 py-0.5 rounded">
                                                  <XCircle className="w-3 h-3" />
                                                  Erro
                                                </span>
                                              ) : (
                                                <span className="inline-flex items-center gap-1 text-[10px] font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 border border-emerald-500/20 px-1.5 py-0.5 rounded">
                                                  <CheckCircle2 className="w-3 h-3" />
                                                  Sucesso
                                                </span>
                                              )}
                                            </div>
                                          </div>

                                          {/* Detalhe do erro caso a ferramenta tenha falhado */}
                                          {step.error && (
                                            <div className="mt-2 p-2 bg-destructive/10 border border-destructive/25 rounded text-[11px] font-mono text-destructive break-words whitespace-pre-wrap">
                                              {step.error}
                                            </div>
                                          )}

                                          {/* Rodapé do passo com I/O toggle */}
                                          <div className="mt-2 pt-2 border-t border-border/40 flex items-center justify-between text-[11px] text-muted-foreground">
                                            <span className="text-[10px]">
                                              {step.timestamp ? new Date(step.timestamp).toLocaleTimeString("pt-PT") : ""}
                                            </span>

                                            <button
                                              type="button"
                                              onClick={() => toggleStepIO(stepId)}
                                              className="flex items-center gap-1 text-[11px] text-primary hover:underline font-medium ml-auto"
                                            >
                                              {isStepIOExpanded ? (
                                                <>
                                                  <ChevronUp className="w-3 h-3" />
                                                  Ocultar Entrada / Saída
                                                </>
                                              ) : (
                                                <>
                                                  <ChevronDown className="w-3 h-3" />
                                                  Ver Entrada / Saída
                                                </>
                                              )}
                                            </button>
                                          </div>

                                          {isStepIOExpanded && (
                                            <div className="mt-2 space-y-2 pt-2 border-t border-dashed border-border/50 text-xs">
                                              {step.input !== undefined && (
                                                <div>
                                                  <span className="text-[10px] font-bold uppercase text-muted-foreground block mb-1">
                                                    Parâmetros de Entrada (Input):
                                                  </span>
                                                  <pre className="p-2 bg-muted/40 rounded border font-mono text-[11px] overflow-x-auto max-h-40">
                                                    {typeof step.input === "string"
                                                      ? step.input
                                                      : JSON.stringify(step.input, null, 2)}
                                                  </pre>
                                                </div>
                                              )}

                                              {step.output !== undefined && (
                                                <div>
                                                  <span className="text-[10px] font-bold uppercase text-muted-foreground block mb-1">
                                                    Resposta da Ferramenta (Output):
                                                  </span>
                                                  <pre className="p-2 bg-muted/40 rounded border font-mono text-[11px] overflow-x-auto max-h-40">
                                                    {typeof step.output === "string"
                                                      ? step.output
                                                      : JSON.stringify(step.output, null, 2)}
                                                  </pre>
                                                </div>
                                              )}
                                            </div>
                                          )}
                                        </div>
                                      );
                                    })}
                                  </div>
                                </div>
                              )}
                            </div>
                          );
                        })()}

                        {/* Timestamp */}
                        <div className="mt-2 text-[11px] text-muted-foreground">
                          {new Date(logItem.created_at).toLocaleString("pt-PT")}
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Output JSON */}
      {execution.output && (
        <Card className="border shadow-xs">
          <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
            <FileCode className="w-5 h-5 text-primary" />
            <CardTitle className="text-base font-bold">
              Output Resultante (JSON)
            </CardTitle>
          </CardHeader>
          <CardContent className="p-4 bg-muted/30 font-mono text-xs overflow-x-auto">
            <pre className="text-foreground">
              {JSON.stringify(execution.output, null, 2)}
            </pre>
          </CardContent>
        </Card>
      )}

      <AlertDialog open={isResumeModalOpen} onOpenChange={setIsResumeModalOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Aprovar e Retomar?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que pretende retomar esta execução? Esta acção pode desencadear efeitos colaterais reais (ex: pagamentos, envio de emails, operações em base de dados) configurados nos próximos passos do workflow.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-amber-600 hover:bg-amber-700 text-white"
              onClick={handleResume}
            >
              Confirmar e Retomar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
