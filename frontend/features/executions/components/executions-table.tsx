"use client";

import Link from "next/link";
import { useTransition, useState } from "react";
import { toast } from "sonner";
import { CheckCircle2, XCircle, Clock, PlayCircle, Eye, Play } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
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
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-500 border border-emerald-500/20">
            <CheckCircle2 className="w-3.5 h-3.5" />
            Sucesso
          </span>
        );
      case "FAILED":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-destructive/10 text-destructive border border-destructive/20">
            <XCircle className="w-3.5 h-3.5" />
            Falhou
          </span>
        );
      case "RUNNING":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-500 border border-blue-500/20 animate-pulse">
            <Clock className="w-3.5 h-3.5 animate-spin" />
            A Executar
          </span>
        );
      case "PAUSED":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-500 border border-amber-500/20">
            <Clock className="w-3.5 h-3.5" />
            Pausado
          </span>
        );
      case "RETRYING":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-orange-500/10 text-orange-500 border border-orange-500/20">
            <Clock className="w-3.5 h-3.5" />
            A Retentar
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-slate-500/10 text-slate-500 border border-slate-500/20">
            <PlayCircle className="w-3.5 h-3.5" />
            {status}
          </span>
        );
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <div>
          <h2 className="text-xl font-bold tracking-tight">Histórico de Execuções</h2>
          <p className="text-sm text-muted-foreground">
            Acompanhe o estado de todas as execuções manuais e agendadas dos seus workflows.
          </p>
        </div>
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">ID da Execução</TableHead>
              <TableHead className="py-4 px-6">Workflow</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Iniciado em</TableHead>
              <TableHead className="text-right py-4 px-6">Logs</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.executions || data.executions.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhuma execução registada até ao momento.
                </TableCell>
              </TableRow>
            ) : (
              data.executions.map((exec: Execution) => (
                <TableRow key={exec.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="font-mono text-xs py-4 px-6 font-semibold">
                    {exec.id.substring(0, 8)}...
                  </TableCell>
                  <TableCell className="font-medium py-4 px-6">
                    {exec.workflow?.name || "Workflow Removido"}
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    {renderStatusBadge(exec.status)}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {new Date(exec.started_at).toLocaleString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6">
                    <div className="flex items-center justify-end gap-2">
                      {exec.status === "PAUSED" && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setExecutionToResume(exec.id)}
                          disabled={isPending}
                          className="gap-1.5 text-xs text-amber-600 hover:text-amber-700 hover:bg-amber-500/10"
                        >
                          <Play className="w-3.5 h-3.5" />
                          Retomar
                        </Button>
                      )}
                      <Link href={`/executions/${exec.id}`}>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="gap-1.5 text-xs text-primary hover:text-primary hover:bg-primary/10"
                        >
                          <Eye className="w-3.5 h-3.5" />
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
