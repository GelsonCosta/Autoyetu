"use client";

import Link from "next/link";
import { CheckCircle2, XCircle, Clock, PlayCircle, Eye } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Execution, ExecutionListResponse } from "../types/execution.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";

interface ExecutionsTableProps {
  data: ExecutionListResponse | null;
}

export function ExecutionsTable({ data }: ExecutionsTableProps) {
  const page = data?.page || 1;
  const totalPages = data?.totalPages || 1;
  const total = data?.total !== undefined ? data.total : 0;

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
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-500 border border-amber-500/20">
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
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <div className="pt-2 border-t border-border/40 mt-4">
        <PaginationControls page={page} totalPages={totalPages} total={total} />
      </div>
    </div>
  );
}
