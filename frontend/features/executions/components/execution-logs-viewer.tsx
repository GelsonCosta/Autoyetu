"use client";

import { Execution, ExecutionLog } from "../types/execution.types";
import { CheckCircle2, XCircle, Clock, PlayCircle, Terminal, FileCode } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

interface ExecutionLogsViewerProps {
  execution: Execution | null;
  logs: ExecutionLog[];
}

export function ExecutionLogsViewer({ execution, logs }: ExecutionLogsViewerProps) {
  if (!execution) {
    return (
      <div className="p-8 text-center border rounded-xl bg-card">
        <p className="text-muted-foreground">Execução não encontrada ou sem permissão de acesso.</p>
      </div>
    );
  }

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

  return (
    <div className="space-y-6">
      <Card className="border shadow-xs">
        <CardHeader className="flex flex-row items-center justify-between border-b pb-4">
          <div>
            <CardTitle className="text-lg font-bold">
              Execução #{execution.id}
            </CardTitle>
            <p className="text-sm text-muted-foreground mt-1">
              Workflow: <span className="font-semibold text-foreground">{execution.workflow?.name || "Desconhecido"}</span>
            </p>
          </div>
          <div>{renderStatusBadge(execution.status)}</div>
        </CardHeader>
        <CardContent className="pt-4 grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
          <div>
            <span className="text-muted-foreground block text-xs">Iniciado em:</span>
            <span className="font-medium">{new Date(execution.started_at).toLocaleString("pt-PT")}</span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">Concluído em:</span>
            <span className="font-medium">
              {execution.completed_at ? new Date(execution.completed_at).toLocaleString("pt-PT") : "-"}
            </span>
          </div>
          <div>
            <span className="text-muted-foreground block text-xs">ID do Workflow:</span>
            <span className="font-mono text-xs">{execution.workflow_id}</span>
          </div>
        </CardContent>
      </Card>

      {execution.error && (
        <div className="p-4 border border-destructive/30 bg-destructive/10 rounded-xl text-destructive text-sm space-y-1">
          <span className="font-bold block">Mensagem de Erro:</span>
          <p className="font-mono text-xs">{execution.error}</p>
        </div>
      )}

      {/* Tabela de Logs */}
      <Card className="border shadow-xs">
        <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
          <Terminal className="w-5 h-5 text-primary" />
          <CardTitle className="text-base font-bold">Logs de Passo a Passo</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {!logs || logs.length === 0 ? (
            <div className="p-8 text-center text-sm text-muted-foreground">
              Nenhum log individual capturado para esta execução.
            </div>
          ) : (
            <div className="divide-y font-mono text-xs">
              {logs.map((logItem) => (
                <div key={logItem.id} className="p-4 hover:bg-muted/40 transition-colors flex flex-col md:flex-row md:items-center justify-between gap-2">
                  <div className="flex items-center gap-3">
                    <span className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                      logItem.level === "ERROR" ? "bg-destructive text-destructive-foreground" : "bg-primary/10 text-primary"
                    }`}>
                      {logItem.level}
                    </span>
                    <span className="text-muted-foreground">[{logItem.node_type || "NODE"}]</span>
                    <span className="font-sans font-medium text-sm text-foreground">{logItem.message}</span>
                  </div>
                  <div className="text-muted-foreground text-[11px] shrink-0">
                    {new Date(logItem.created_at).toLocaleTimeString("pt-PT")}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* Output Payload JSON */}
      {execution.output && (
        <Card className="border shadow-xs">
          <CardHeader className="border-b pb-3 flex flex-row items-center gap-2">
            <FileCode className="w-5 h-5 text-primary" />
            <CardTitle className="text-base font-bold">Output Resultante (JSON)</CardTitle>
          </CardHeader>
          <CardContent className="p-4 bg-muted/30 font-mono text-xs overflow-x-auto">
            <pre className="text-foreground">{JSON.stringify(execution.output, null, 2)}</pre>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
