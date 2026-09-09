import { useTransition, useState } from "react";
import { toast } from "sonner";
import {
  Folder as FolderIcon,
  Workflow as WorkflowIcon,
  Plus,
  CheckCircle2,
  FileEdit,
  FolderPlus,
} from "lucide-react";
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
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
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
import { deleteWorkflowAction } from "@/features/workflows/actions/workflow.actions";
import { deleteFolderAction } from "@/features/folders/actions/folder.actions";
import { Workflow } from "@/features/workflows/types/workflow.types";
import { Folder } from "@/features/folders/types";
import { useNavigate } from "@tanstack/react-router";
import { WorkflowDialog } from "@/features/workflows/components/workflow-dialog";
import { FolderDialog } from "@/features/folders/components/folder-dialog";
import { MoveDialog } from "./move-dialog";
import { SearchInput } from "@/features/users/components/search-input";
import { PaginationControls } from "@/features/users/components/pagination-controls";
import { useQueryClient } from "@tanstack/react-query";

interface FileExplorerProps {
  folders: Folder[];
  workflows: Workflow[];
  currentFolderId: string | null;
  page?: number;
  totalPages?: number;
  total?: number;
  folderPaths?: Record<string, string>;
}

export function FileExplorer({
  folders,
  workflows,
  currentFolderId,
  page,
  totalPages,
  total,
  folderPaths,
}: FileExplorerProps) {
  const navigate = useNavigate();
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  // Modals state
  const [itemToDelete, setItemToDelete] = useState<{
    type: "folder" | "workflow";
    id: string;
  } | null>(null);

  const [workflowToEdit, setWorkflowToEdit] = useState<Workflow | null>(null);
  const [isWorkflowDialogOpen, setIsWorkflowDialogOpen] = useState(false);

  const [folderToEdit, setFolderToEdit] = useState<Folder | null>(null);
  const [isFolderDialogOpen, setIsFolderDialogOpen] = useState(false);

  const [itemToMove, setItemToMove] = useState<{
    type: "folder" | "workflow";
    id: string;
    name: string;
  } | null>(null);

  const handleDelete = () => {
    if (!itemToDelete) return;

    startTransition(async () => {
      if (itemToDelete.type === "folder") {
        const res = await deleteFolderAction(itemToDelete.id);
        if (res.success) {
          toast.success("Pasta eliminada com sucesso");
          queryClient.invalidateQueries({ queryKey: ["folders"] });
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
        } else toast.error(res.error || "Erro ao eliminar pasta");
      } else {
        const res = await deleteWorkflowAction(itemToDelete.id);
        if (res.success) {
          toast.success("Workflow eliminado com sucesso");
          queryClient.invalidateQueries({ queryKey: ["workflows"] });
          queryClient.invalidateQueries({ queryKey: ["metrics"] });
        } else toast.error(res.error || "Erro ao eliminar workflow");
      }
      setItemToDelete(null);
    });
  };

  const handleOpenWorkflowDialog = (workflow?: Workflow) => {
    setWorkflowToEdit(workflow || null);
    setIsWorkflowDialogOpen(true);
  };

  const handleOpenFolderDialog = (folder?: Folder) => {
    setFolderToEdit(folder || null);
    setIsFolderDialogOpen(true);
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

  const onRowClick = (type: "folder" | "workflow", id: string) => {
    if (type === "folder") {
      navigate({ to: "/workflows", search: { folderId: id } });
    } else {
      navigate({ to: "/workflows/$workflowId", params: { workflowId: id } });
    }
  };

  const onOpenLocation = (folderId?: string | null) => {
    if (folderId) {
      navigate({ to: "/workflows", search: { folderId } });
    } else {
      navigate({ to: "/workflows" });
    }
  };

  const hasItems = folders.length > 0 || workflows.length > 0;

  return (
    <div className="flex flex-col flex-1 min-h-0 space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-stretch sm:items-center gap-4 shrink-0">
        <SearchInput placeholder="Pesquisar..." />
        <div className="flex items-center gap-2 shrink-0">
          <Button
            variant="outline"
            onClick={() => handleOpenFolderDialog()}
            className="gap-2"
          >
            <FolderPlus className="w-4 h-4" />
            Nova Pasta
          </Button>
          <Button onClick={() => handleOpenWorkflowDialog()} className="gap-2">
            <Plus className="w-4 h-4" />
            Novo Workflow
          </Button>
        </div>
      </div>

      <div className="border border-border rounded-lg bg-card shadow-xs overflow-hidden flex flex-col flex-1 min-h-0">
        <Table>
          <TableHeader className="sticky top-0 bg-card z-10 border-b border-border">
            <TableRow className="hover:bg-transparent">
              <TableHead className="py-2.5 px-4 w-[50%] text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Nome</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Estado / Tipo</TableHead>
              <TableHead className="py-2.5 px-4 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">Data de Modificação</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!hasItems ? (
              <TableRow>
                <TableCell
                  colSpan={3}
                  className="text-center h-32 text-muted-foreground"
                >
                  <div className="flex flex-col items-center justify-center gap-2">
                    <FolderIcon className="w-6 h-6 text-muted-foreground/50" />
                    <p className="text-xs">Esta pasta está vazia.</p>
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              <>
                {folders.map((folder) => (
                  <ContextMenu key={`folder-${folder.id}`}>
                    <ContextMenuTrigger
                      render={
                        <TableRow
                          className="hover:bg-muted/40 cursor-pointer transition-colors border-b border-border/60"
                          onClick={() => onRowClick("folder", folder.id)}
                        />
                      }
                    >
                      <TableCell className="font-medium py-2.5 px-4">
                        <div className="flex items-center gap-2.5">
                          <FolderIcon className="w-4 h-4 text-primary shrink-0" />
                          <span
                            className="truncate max-w-[200px] sm:max-w-[300px] block text-xs font-medium text-foreground"
                            title={folder.name}
                          >
                            {folder.name}
                          </span>
                        </div>
                      </TableCell>
                      <TableCell className="py-2.5 px-4 text-muted-foreground text-xs font-mono">
                        Pasta
                      </TableCell>
                      <TableCell className="py-2.5 px-4 text-muted-foreground text-xs font-mono">
                        {formatDate(folder.updated_at || folder.created_at)}
                      </TableCell>
                    </ContextMenuTrigger>
                    <ContextMenuContent className="w-48">
                      <ContextMenuItem
                        onClick={() => onRowClick("folder", folder.id)}
                      >
                        Abrir
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() => handleOpenFolderDialog(folder)}
                      >
                        Mudar Nome
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() =>
                          setItemToMove({
                            type: "folder",
                            id: folder.id,
                            name: folder.name,
                          })
                        }
                      >
                        Mover Para...
                      </ContextMenuItem>
                      <ContextMenuSeparator />
                      <ContextMenuItem
                        variant="destructive"
                        onClick={() =>
                          setItemToDelete({ type: "folder", id: folder.id })
                        }
                      >
                        Eliminar
                      </ContextMenuItem>
                    </ContextMenuContent>
                  </ContextMenu>
                ))}

                {workflows.map((wf) => (
                  <ContextMenu key={`wf-${wf.id}`}>
                    <ContextMenuTrigger
                      render={
                        <TableRow
                          className="hover:bg-muted/40 cursor-pointer transition-colors border-b border-border/60"
                          onClick={() => onRowClick("workflow", wf.id)}
                        />
                      }
                    >
                      <TableCell className="font-medium py-2.5 px-4">
                        <div className="flex items-center gap-2.5">
                          <WorkflowIcon className="w-4 h-4 text-primary shrink-0" />
                          <div className="flex flex-col overflow-hidden">
                            <span
                              className="truncate max-w-[200px] sm:max-w-[300px] block text-xs font-medium text-foreground"
                              title={wf.name}
                            >
                              {wf.name}
                            </span>
                            {folderPaths &&
                              wf.folder_id &&
                              folderPaths[wf.folder_id] && (
                                <span className="text-[11px] text-muted-foreground flex items-center gap-1 mt-0.5 font-mono">
                                  <FolderIcon className="w-3 h-3" />
                                  {folderPaths[wf.folder_id]}
                                </span>
                              )}
                          </div>
                        </div>
                      </TableCell>
                      <TableCell className="py-2.5 px-4">
                        {wf.active_version > 0 ? (
                          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
                            <CheckCircle2 className="w-3 h-3" />
                            Publicado v{wf.active_version}
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-mono font-medium bg-muted/70 text-muted-foreground border border-border">
                            <FileEdit className="w-3 h-3" />
                            Rascunho v{wf.draft_version}
                          </span>
                        )}
                      </TableCell>
                      <TableCell className="py-2.5 px-4 text-muted-foreground text-xs font-mono">
                        {formatDate(wf.updated_at || wf.created_at)}
                      </TableCell>
                    </ContextMenuTrigger>
                    <ContextMenuContent className="w-48">
                      <ContextMenuItem
                        onClick={() => onRowClick("workflow", wf.id)}
                      >
                        Abrir (Editar)
                      </ContextMenuItem>
                      <ContextMenuItem
                        onClick={() => handleOpenWorkflowDialog(wf)}
                      >
                        Propriedades
                      </ContextMenuItem>
                      {folderPaths && (
                        <ContextMenuItem
                          onClick={() => onOpenLocation(wf.folder_id)}
                        >
                          Abrir Localização
                        </ContextMenuItem>
                      )}
                      <ContextMenuItem
                        onClick={() =>
                          setItemToMove({
                            type: "workflow",
                            id: wf.id,
                            name: wf.name,
                          })
                        }
                      >
                        Mover Para...
                      </ContextMenuItem>
                      <ContextMenuSeparator />
                      <ContextMenuItem
                        variant="destructive"
                        onClick={() =>
                          setItemToDelete({ type: "workflow", id: wf.id })
                        }
                      >
                        Eliminar
                      </ContextMenuItem>
                    </ContextMenuContent>
                  </ContextMenu>
                ))}
              </>
            )}
          </TableBody>
        </Table>
      </div>

      {(totalPages || 0) > 1 && (
        <div className="pt-2 border-t border-border/40 mt-4">
          <PaginationControls
            page={page || 1}
            totalPages={totalPages}
            total={total || 0}
            entityName="itens"
          />
        </div>
      )}

      {/* Modals */}
      <WorkflowDialog
        open={isWorkflowDialogOpen}
        onOpenChange={setIsWorkflowDialogOpen}
        workflowToEdit={workflowToEdit}
        currentFolderId={currentFolderId}
      />

      <FolderDialog
        open={isFolderDialogOpen}
        onOpenChange={setIsFolderDialogOpen}
        folderToEdit={folderToEdit}
        currentFolderId={currentFolderId}
      />

      {itemToMove && (
        <MoveDialog
          open={!!itemToMove}
          onOpenChange={(open) => !open && setItemToMove(null)}
          item={itemToMove}
          currentFolderId={currentFolderId}
        />
      )}

      <AlertDialog
        open={itemToDelete !== null}
        onOpenChange={(open) => !open && setItemToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tem a certeza?</AlertDialogTitle>
            <AlertDialogDescription>
              Esta ação é permanente.
              {itemToDelete?.type === "folder"
                ? " O conteúdo da pasta será movido para o diretório raiz."
                : " O workflow e o seu histórico de execuções serão apagados."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={handleDelete}>
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
