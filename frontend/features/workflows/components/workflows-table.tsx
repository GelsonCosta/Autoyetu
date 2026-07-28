"use client";

import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, Pencil, Plus, Workflow as WorkflowIcon, CheckCircle2, FileEdit } from "lucide-react";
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
import { deleteWorkflowAction } from "../actions/workflow.actions";
import { Workflow, WorkflowListResponse } from "../types/workflow.types";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { SearchInput } from "@/features/users/components/search-input";
import { useRouter } from "next/navigation";
import { WorkflowDialog } from "./workflow-dialog";

interface WorkflowsTableProps {
  data: WorkflowListResponse | null;
}

export function WorkflowsTable({ data }: WorkflowsTableProps) {
  const router = useRouter();
  const [isPending, startTransition] = useTransition();
  const [workflowToDelete, setWorkflowToDelete] = useState<string | null>(null);
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [workflowToEdit, setWorkflowToEdit] = useState<Workflow | null>(null);

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteWorkflowAction(id);
      if (res.success) {
        toast.success("Workflow eliminado com sucesso");
      } else {
        toast.error(res.error || "Erro ao eliminar workflow");
      }
    });
  };

  const handleOpenCreate = () => {
    setWorkflowToEdit(null);
    setIsDialogOpen(true);
  };

  const handleOpenEdit = (workflow: Workflow) => {
    setWorkflowToEdit(workflow);
    setIsDialogOpen(true);
  };

  const formatDate = (dateString: string) => {
    try {
      return new Date(dateString).toLocaleDateString("pt-PT", {
        day: "2-digit",
        month: "2-digit",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch {
      return dateString;
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4">
        <SearchInput placeholder="Pesquisar workflows por nome..." />
        <Button onClick={handleOpenCreate} className="gap-2 shrink-0">
          <Plus className="w-4 h-4" />
          Novo Workflow
        </Button>
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Estado</TableHead>
              <TableHead className="py-4 px-6">Nodes</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.workflows || data.workflows.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={5}
                  className="text-center h-36 text-muted-foreground"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <WorkflowIcon className="w-8 h-8 text-muted-foreground/50" />
                    <p>Nenhum workflow encontrado.</p>
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              data.workflows.map((wf) => (
                <TableRow
                  key={wf.id}
                  onClick={() => router.push(`/workflows/${wf.id}`)}
                  className={`${
                    isPending ? "opacity-50 pointer-events-none" : ""
                  } hover:bg-muted/50 transition-colors cursor-pointer`}
                >
                  <TableCell className="font-medium py-4 px-6">
                    <div>
                      <span>{wf.name}</span>
                      <span className="block text-xs font-mono text-muted-foreground mt-0.5">{wf.id.substring(0, 8)}...</span>
                    </div>
                  </TableCell>
                  <TableCell className="py-4 px-6">
                    {wf.active_version > 0 ? (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                        <CheckCircle2 className="w-3 h-3" />
                        Publicado v{wf.active_version}
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-600 border border-amber-500/20">
                        <FileEdit className="w-3 h-3" />
                        Rascunho v{wf.draft_version}
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-4 px-6 text-sm text-muted-foreground">
                    {wf.nodes?.length || 0} nodes
                  </TableCell>
                  <TableCell className="py-4 px-6 text-muted-foreground text-sm">
                    {formatDate(wf.created_at)}
                  </TableCell>
                  <TableCell className="text-right py-4 px-6" onClick={(e) => e.stopPropagation()}>
                    <div className="flex items-center justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleOpenEdit(wf);
                        }}
                        disabled={isPending}
                        className="h-9 w-9 rounded-lg hover:bg-accent hover:text-accent-foreground"
                      >
                        <Pencil className="w-4 h-4" />
                        <span className="sr-only">Editar</span>
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={(e) => {
                          e.stopPropagation();
                          setWorkflowToDelete(wf.id);
                        }}
                        disabled={isPending}
                        className="h-9 w-9 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                      >
                        <Trash2 className="w-4 h-4" />
                        <span className="sr-only">Eliminar</span>
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {data && data.totalPages > 1 && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls page={data.page} totalPages={data.totalPages} total={data.total} entityName="workflows" />
        </div>
      )}

      <WorkflowDialog
        open={isDialogOpen}
        onOpenChange={setIsDialogOpen}
        workflowToEdit={workflowToEdit}
      />

      <AlertDialog
        open={workflowToDelete !== null}
        onOpenChange={(open) => !open && setWorkflowToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente. O workflow será totalmente eliminado.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (workflowToDelete !== null) {
                  handleDelete(workflowToDelete);
                  setWorkflowToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
