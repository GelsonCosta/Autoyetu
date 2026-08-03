import { useTransition, useState, useEffect } from "react";
import { toast } from "sonner";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { updateFolderAction, getFolders } from "@/features/folders/actions/folder.actions";
import { updateWorkflowAction } from "@/features/workflows/actions/workflow.actions";
import { Folder } from "@/features/folders/types";
import { FolderIcon, Home } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";

interface MoveDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item: { type: 'folder' | 'workflow', id: string, name: string };
  currentFolderId?: string | null;
}

export function MoveDialog({ open, onOpenChange, item, currentFolderId }: MoveDialogProps) {
  const [isPending, startTransition] = useTransition();
  const [folders, setFolders] = useState<Folder[]>([]);
  const [selectedFolderId, setSelectedFolderId] = useState<string | null>(currentFolderId || null);
  const [isLoading, setIsLoading] = useState(false);
  const queryClient = useQueryClient();

  useEffect(() => {
    if (open) {
      setSelectedFolderId(currentFolderId || null);
      setIsLoading(true);
      getFolders(null, true).then((res) => {
        if (res && res.folders) {
          const validFolders = res.folders.filter(f => !(item.type === 'folder' && f.id === item.id));
          setFolders(validFolders);
        }
        setIsLoading(false);
      });
    }
  }, [open, item, currentFolderId]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    startTransition(async () => {
      let res;
      if (item.type === 'folder') {
        res = await updateFolderAction(item.id, { parent_folder_id: selectedFolderId });
      } else {
        res = await updateWorkflowAction(item.id, { folder_id: selectedFolderId });
      }

      if (res.success) {
        toast.success(`${item.name} movido com sucesso`);
        queryClient.invalidateQueries({ queryKey: ["folders"] });
        queryClient.invalidateQueries({ queryKey: ["workflows"] });
        onOpenChange(false);
      } else {
        toast.error(res.error || "Ocorreu um erro ao mover");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Mover "{item.name}"</DialogTitle>
          <DialogDescription>
            Selecione a pasta de destino para este {item.type === 'folder' ? 'diretório' : 'workflow'}.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4 pt-4">
          
          <div className="border rounded-md max-h-[300px] overflow-y-auto p-1 bg-muted/20">
            {isLoading ? (
              <div className="p-4 text-center text-sm text-muted-foreground">A carregar pastas...</div>
            ) : (
              <div className="flex flex-col gap-1">
                <button
                  type="button"
                  onClick={() => setSelectedFolderId(null)}
                  className={`flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left transition-colors ${
                    selectedFolderId === null 
                      ? "bg-accent text-accent-foreground font-medium" 
                      : "hover:bg-accent/50"
                  }`}
                >
                  <Home className="w-4 h-4 text-muted-foreground" />
                  Diretório Raiz
                </button>
                
                {folders.map((f) => (
                  <button
                    key={f.id}
                    type="button"
                    onClick={() => setSelectedFolderId(f.id)}
                    className={`flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left transition-colors ${
                      selectedFolderId === f.id 
                        ? "bg-accent text-accent-foreground font-medium" 
                        : "hover:bg-accent/50"
                    }`}
                  >
                    <FolderIcon className="w-4 h-4 text-primary fill-primary/20" />
                    {f.name}
                  </button>
                ))}

                {folders.length === 0 && (
                  <div className="p-4 text-center text-sm text-muted-foreground">
                    Não existem outras pastas.
                  </div>
                )}
              </div>
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={isPending}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending || isLoading || selectedFolderId === (currentFolderId || null)}>
              {isPending ? "A mover..." : "Mover"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
