import { useTransition, useState, useEffect } from "react";
import { toast } from "sonner";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { createFolderAction, updateFolderAction } from "../actions/folder.actions";
import { Folder } from "../types";
import { useQueryClient } from "@tanstack/react-query";

interface FolderDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  folderToEdit?: Folder | null;
  currentFolderId?: string | null;
  type?: "WORKFLOW" | "CUSTOM_NODE";
}

export function FolderDialog({
  open,
  onOpenChange,
  folderToEdit,
  currentFolderId,
  type = "WORKFLOW",
}: FolderDialogProps) {
  const [isPending, startTransition] = useTransition();
  const [name, setName] = useState("");
  const queryClient = useQueryClient();

  useEffect(() => {
    if (open) {
      setName(folderToEdit?.name || "");
    }
  }, [open, folderToEdit]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;

    startTransition(async () => {
      let res;
      if (folderToEdit) {
        res = await updateFolderAction(folderToEdit.id, { name: name.trim() });
      } else {
        res = await createFolderAction(name.trim(), currentFolderId, type);
      }

      if (res.success) {
        toast.success(folderToEdit ? "Pasta atualizada" : "Pasta criada");
        queryClient.invalidateQueries({ queryKey: ["folders"] });
        queryClient.invalidateQueries({ queryKey: ["workflows"] });
        queryClient.invalidateQueries({ queryKey: ["custom-nodes"] });
        onOpenChange(false);
      } else {
        toast.error(res.error || "Ocorreu um erro");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{folderToEdit ? "Mudar Nome da Pasta" : "Nova Pasta"}</DialogTitle>
          <DialogDescription>
            {folderToEdit ? "Altere o nome da pasta selecionada." : "Crie uma nova pasta no diretório atual."}
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 pt-4">
          <Input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Nome da pasta"
            disabled={isPending}
            autoFocus
          />
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={isPending}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending || !name.trim()}>
              {isPending ? "A guardar..." : "Guardar"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
