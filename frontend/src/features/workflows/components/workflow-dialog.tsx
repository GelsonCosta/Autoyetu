import { useState, useTransition, useEffect } from "react";
import { toast } from "sonner";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Workflow } from "../types/workflow.types";
import { createWorkflowAction, updateWorkflowAction } from "../actions/workflow.actions";
import { useQueryClient } from "@tanstack/react-query";

interface WorkflowDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowToEdit?: Workflow | null;
  currentFolderId?: string | null;
}

export function WorkflowDialog({
  open,
  onOpenChange,
  workflowToEdit,
  currentFolderId,
}: WorkflowDialogProps) {
  const [name, setName] = useState("");
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  useEffect(() => {
    if (workflowToEdit) {
      setName(workflowToEdit.name);
    } else {
      setName("");
    }
  }, [workflowToEdit, open]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      toast.error("O nome do workflow é obrigatório.");
      return;
    }

    startTransition(async () => {
      if (workflowToEdit) {
        const res = await updateWorkflowAction(workflowToEdit.id, { name });
        if (res.success) {
          toast.success("Workflow atualizado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao atualizar workflow");
        }
      } else {
        const res = await createWorkflowAction({ name, folder_id: currentFolderId });
        if (res.success) {
          toast.success("Workflow criado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
          onOpenChange(false);
        } else {
          toast.error(res.error || "Erro ao criar workflow");
        }
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>
              {workflowToEdit ? "Editar Workflow" : "Novo Workflow"}
            </DialogTitle>
          </DialogHeader>

          <div className="py-4 space-y-2">
            <label className="text-sm font-medium leading-none">
              Nome do Workflow
            </label>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Ex: Automatização de Email"
              disabled={isPending}
              autoFocus
            />
          </div>

          <DialogFooter className="gap-2 sm:gap-0">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={isPending}
            >
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending
                ? "A guardar..."
                : workflowToEdit
                ? "Guardar Alterações"
                : "Criar Workflow"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
