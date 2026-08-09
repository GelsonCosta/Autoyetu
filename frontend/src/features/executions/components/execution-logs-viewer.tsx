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
} from "lucide-react";
import Link from "next/link";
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
import { resumeExecutionAction } from "../actions/execution.actions";

interface ExecutionLogsViewerProps {
  execution: Execution | null;
  logs: ExecutionLog[];
}

export function ExecutionLogsViewer({
  execution,
  logs,
}: ExecutionLogsViewerProps) {
  const [expandedErrors, setExpandedErrors] = useState<Set<string>>(new Set());
  const [isPending, startTransition] = useTransition();
  const [isResumeModalOpen, setIsResumeModalOpen] = useState(false);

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
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-500 border border-emerald-500/20">
            <CheckCircle2 className="w-4 h-4" />
            Concluída com Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-destructive/10 text-destructive border border-destructive/20">
            <XCircle className="w-4 h-4" />
            Falha na Execução
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-500 border border-blue-500/20">
            <Clock className="w-4 h-4 animate-spin" />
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
            {sortedLogs.length} passo{sortedLogs.length !== 1 ? "s" : ""}
          </span>
        </CardHeader>
        <CardContent className="p-6">
          {sortedLogs.length === 0 ? (
            <div className="p-8 text-center text-sm text-muted-foreground">
              Nenhum log capturado para esta execução.
            </div>
          ) : (
            <div className="relative">
              {/* Linha vertical da timeline */}
              <div className="absolute left-6 top-0 bottom-0 w-0.5 bg-border" />

              <div className="space-y-6">
                {sortedLogs.map((logItem) => {
                  const isExpanded = expandedErrors.has(logItem.id);
                  const isCached = logItem.message?.includes("cache idempotente") || logItem.message?.includes("recuperado do cache");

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
                              #{logItem.step_order + 1}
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

                        {/* Detalhes do erro */}
                        {logItem.status === "error" && logItem.error_message && (
                          <div className="mt-3">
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
                            {isExpanded && (
                              <div className="mt-2 p-3 bg-destructive/5 border border-destructive/20 rounded text-xs font-mono text-destructive overflow-x-auto whitespace-pre-wrap">
                                {logItem.error_message}
                              </div>
                            )}
                          </div>
                        )}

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
