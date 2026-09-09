"use client";

import { Link } from "@tanstack/react-router";
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { CheckCircle2, XCircle, Clock, PlayCircle, Eye, Play, Filter } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { usePathname, useRouter, useSearchParams } from "@/lib/next-compat";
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
import { Execution, ExecutionListResponse } from "../types/execution.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { resumeExecutionAction } from "../actions/execution.actions";

interface ExecutionsTableProps {
  data: ExecutionListResponse | null;
}

export function ExecutionsTable({ data }: ExecutionsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [executionToResume, setExecutionToResume] = useState<string | null>(null);

  const searchParams = useSearchParams();
  const pathname = usePathname();
  const router = useRouter();

  const currentStatus = searchParams.get("status") || "all";

  const handleStatusChange = (newStatus: string) => {
    const params = new URLSearchParams(searchParams.toString());
    if (newStatus && newStatus !== "all") {
      params.set("status", newStatus);
    } else {
      params.delete("status");
    }
    params.set("page", "1");
    router.push(pathname + "?" + params.toString());
  };

  const page = data?.page || 1;
  const totalPages = data?.totalPages || 1;
  const total = data?.total !== undefined ? data.total : 0;

  const handleResume = (id: string) => {
    startTransition(async () => {
      const res = await resumeExecutionAction(id);
      if (res.success) {
        toast.success("Execução retomada com sucesso");
      } else {
        toast.error(res.error || "Erro ao retomar execução");
      }
    });
  };

  const renderStatusBadge = (status: string) => {
    switch (status) {
      case "SUCCESS":
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
            <CheckCircle2 className="w-3 h-3" />
            Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20">
            <XCircle className="w-3 h-3" />
            Falhou
          </span>
        );
      case "RUNNING":
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-blue-500/10 text-blue-600 dark:text-blue-400 border border-blue-500/20">
            <span className="w-1.5 h-1.5 rounded-full bg-blue-500 animate-ping" />
            Executando
          </span>
        );
      case "PAUSED":
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-muted/70 text-muted-foreground border border-border">
            <Clock className="w-3 h-3" />
            Pausado
          </span>
        );
      case "RETRYING":
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20">
            <Clock className="w-3 h-3" />
            Retentando
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-muted text-muted-foreground border border-border">
            {status}
          </span>
        );
    }
  };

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
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold tracking-tight">Histórico de Execuções</h2>
          <p className="text-sm text-muted-foreground">
            Acompanhe o estado de todas as execuções manuais e agendadas dos seus workflows.
          </p>
        </div>
        <div className="flex items-center gap-2 shrink-0">
          <Filter className="w-4 h-4 text-muted-foreground" />
          <NativeSelect
            value={currentStatus}
            onChange={(e) => handleStatusChange(e.target.value)}
            size="sm"
            className="w-44"
          >
            <NativeSelectOption value="all">Todos os Estados</NativeSelectOption>
            <NativeSelectOption value="SUCCESS">Sucesso</NativeSelectOption>
            <NativeSelectOption value="FAILED">Falhou</NativeSelectOption>
            <NativeSelectOption value="RUNNING">A Executar</NativeSelectOption>
            <NativeSelectOption value="PAUSED">Pausado</NativeSelectOption>
            <NativeSelectOption value="QUEUED">Em Fila</NativeSelectOption>
            <NativeSelectOption value="RETRYING">A Retentar</NativeSelectOption>
            <NativeSelectOption value="CANCELLED">Cancelado</NativeSelectOption>
          </NativeSelect>
        </div>
      </div>

      <div className="border border-border rounded-lg bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent border-b border-border bg-muted/40">
              <TableHead className="py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">ID da Execução</TableHead>
              <TableHead className="py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Workflow</TableHead>
              <TableHead className="py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Estado</TableHead>
              <TableHead className="py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Duração</TableHead>
              <TableHead className="py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Iniciado em</TableHead>
              <TableHead className="text-right py-2.5 px-3 sm:px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Logs</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.executions || data.executions.length === 0) ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center h-32 text-muted-foreground text-xs">
                  Nenhuma execução registada até ao momento.
                </TableCell>
              </TableRow>
            ) : (
              data.executions.map((exec: Execution) => (
                <TableRow key={exec.id} className="hover:bg-muted/40 transition-colors border-b border-border/60">
                  <TableCell className="font-mono text-[11px] py-2.5 px-3 sm:px-4 font-semibold text-muted-foreground">
                    #{exec.id.substring(0, 8)}
                  </TableCell>
                  <TableCell className="font-medium text-xs py-2.5 px-3 sm:px-4 text-foreground">
                    {exec.workflow?.name || "Workflow Removido"}
                  </TableCell>
                  <TableCell className="py-2.5 px-3 sm:px-4">
                    {renderStatusBadge(exec.status)}
                  </TableCell>
                  <TableCell className="py-2.5 px-3 sm:px-4 text-[11px] font-mono text-muted-foreground">
                    {formatDuration(exec.duration_ms)}
                  </TableCell>
                  <TableCell className="py-2.5 px-3 sm:px-4 text-xs text-muted-foreground font-mono">
                    {new Date(exec.started_at).toLocaleString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-2.5 px-3 sm:px-4">
                    <div className="flex items-center justify-end gap-1.5">
                      {exec.status === "PAUSED" && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setExecutionToResume(exec.id)}
                          disabled={isPending}
                          className="h-7 px-2 text-[11px] gap-1 text-amber-600 hover:text-amber-700 hover:bg-amber-500/10"
                        >
                          <Play className="w-3 h-3" />
                          Retomar
                        </Button>
                      )}
                      <Link to="/executions/$id" params={{ id: exec.id }}>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-7 px-2 text-[11px] gap-1 text-primary hover:text-primary hover:bg-primary/10"
                        >
                          <Eye className="w-3 h-3" />
                          Ver Logs
                        </Button>
                      </Link>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <div className="pt-2 border-t border-border/40 mt-4">
        <PaginationControls page={page} totalPages={totalPages} total={total} entityName="execuções" />
      </div>

      <AlertDialog
        open={executionToResume !== null}
        onOpenChange={(open) => !open && setExecutionToResume(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Retomar execução?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que pretende retomar esta execução? Esta acção pode desencadear efeitos colaterais reais, dependendo dos nós seguintes no workflow (ex: envio de emails, atualizações na base de dados).
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-amber-600 hover:bg-amber-700 text-white"
              onClick={() => {
                if (executionToResume !== null) {
                  handleResume(executionToResume);
                  setExecutionToResume(null);
                }
              }}
            >
              Confirmar e Retomar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
