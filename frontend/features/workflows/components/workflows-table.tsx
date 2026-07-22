"use client";

import { useTransition, useState } from "react";
import { toast } from "sonner";
import { Trash2, Pencil, Plus, Workflow as WorkflowIcon } from "lucide-react";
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
              <TableHead className="py-4 px-6">ID</TableHead>
              <TableHead className="py-4 px-6">Nome</TableHead>
              <TableHead className="py-4 px-6">Data de Criação</TableHead>
              <TableHead className="text-right py-4 px-6">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!data || !data.workflows || data.workflows.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={4}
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
                  <TableCell className="py-4 px-6 font-mono text-xs text-muted-foreground">
                    {wf.id}
                  </TableCell>
                  <TableCell className="font-medium py-4 px-6">
                    {wf.name}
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

      {data && data.pagination && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls pagination={data.pagination} />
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
