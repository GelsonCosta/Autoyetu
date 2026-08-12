"use client";

import { useState } from "react";
import { useCustomNodes, useDeleteCustomNode, useUpdateCustomNode } from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Plus, Code2, Trash2, FolderPlus, Download, Upload, Folder, ChevronRight, Home, FolderInput, Edit2 } from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { toast } from "sonner";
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
import { CustomNode } from "../types/custom-node.types";
import { CustomNodesExportDialog } from "../components/custom-nodes-export-dialog";
import { CustomNodesImportDialog } from "../components/custom-nodes-import-dialog";
import { FolderDialog } from "@/features/folders/components/folder-dialog";
import { Folder as FolderType } from "@/features/folders/types";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { clientFetchApi } from "@/lib/client-api";
import { deleteFolderAction } from "@/features/folders/actions/folder.actions";

interface FolderBreadcrumb {
  id: string | null;
  name: string;
}

export function CustomNodesView() {
  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () => clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";

  const pageTitle = isAdmin ? "Nós Nativos" : "Nós Personalizados";
  const pageDescription = isAdmin
    ? "Crie, organize em pastas e gerie nós nativos globais do sistema."
    : "Crie, organize em pastas e reutilize nós personalizados de automação.";
  const newButtonLabel = isAdmin ? "Novo Nó Nativo" : "Novo Nó Personalizado";

  useDocumentTitle(pageTitle);
  const queryClient = useQueryClient();
  const [currentFolderId, setCurrentFolderId] = useState<string | null>(null);
  const [breadcrumbs, setBreadcrumbs] = useState<FolderBreadcrumb[]>([
    { id: null, name: "Raiz" },
  ]);

  // Dialog States
  const [showFolderDialog, setShowFolderDialog] = useState(false);
  const [folderToEdit, setFolderToEdit] = useState<FolderType | null>(null);
  const [showExportDialog, setShowExportDialog] = useState(false);
  const [showImportDialog, setShowImportDialog] = useState(false);
  const [nodeToDelete, setNodeToDelete] = useState<CustomNode | null>(null);
  const [folderToDelete, setFolderToDelete] = useState<FolderType | null>(null);
  const [nodeToMove, setNodeToMove] = useState<CustomNode | null>(null);

  // Queries
  const { data: customNodes = [], isLoading: isLoadingNodes } = useCustomNodes(
    currentFolderId || "root",
  );

  const { data: foldersRes, isLoading: isLoadingFolders } = useQuery({
    queryKey: ["folders", "CUSTOM_NODE", currentFolderId],
    queryFn: async () => {
      const url = currentFolderId
        ? `/folders?type=CUSTOM_NODE&parent_id=${currentFolderId}`
        : "/folders?type=CUSTOM_NODE";
      const res = await clientFetchApi(url);
      return res;
    },
  });

  const folders: FolderType[] = Array.isArray(foldersRes?.folders)
    ? foldersRes.folders
    : Array.isArray(foldersRes)
    ? foldersRes
    : [];

  const { data: allFoldersRes } = useQuery({
    queryKey: ["folders", "CUSTOM_NODE", "all"],
    queryFn: async () => {
      const res = await clientFetchApi("/folders?type=CUSTOM_NODE&all=true");
      return res;
    },
    enabled: !!nodeToMove,
  });

  const allDestinationFolders: FolderType[] = Array.isArray(allFoldersRes?.folders)
    ? allFoldersRes.folders
    : Array.isArray(allFoldersRes)
    ? allFoldersRes
    : [];

  const deleteMutation = useDeleteCustomNode();
  const updateMutation = useUpdateCustomNode();

  const handleNavigateToFolder = (folder: FolderType) => {
    setCurrentFolderId(folder.id);
    setBreadcrumbs((prev) => [...prev, { id: folder.id, name: folder.name }]);
  };

  const handleNavigateBreadcrumb = (index: number) => {
    const target = breadcrumbs[index];
    setCurrentFolderId(target.id);
    setBreadcrumbs((prev) => prev.slice(0, index + 1));
  };

  const handleDeleteConfirm = async () => {
    if (!nodeToDelete) return;
    try {
      await deleteMutation.mutateAsync(nodeToDelete.id);
      toast.success(`Nó "${nodeToDelete.name}" eliminado com sucesso!`);
    } catch (err: any) {
      toast.error(err?.message || (isAdmin ? "Erro ao eliminar nó nativo" : "Erro ao eliminar nó personalizado"));
    } finally {
      setNodeToDelete(null);
    }
  };

  const handleDeleteFolderConfirm = async () => {
    if (!folderToDelete) return;
    try {
      const res = await deleteFolderAction(folderToDelete.id);
      if (res.success) {
        toast.success(`Pasta "${folderToDelete.name}" eliminada com sucesso!`);
        queryClient.invalidateQueries({ queryKey: ["folders"] });
      } else {
        toast.error(res.error || "Erro ao eliminar pasta");
      }
    } catch (err: any) {
      toast.error(err?.message || "Erro ao eliminar pasta");
    } finally {
      setFolderToDelete(null);
    }
  };

  const handleMoveNodeConfirm = async (targetFolderId: string | null) => {
    if (!nodeToMove) return;
    try {
      await updateMutation.mutateAsync({
        id: nodeToMove.id,
        data: { folder_id: targetFolderId as any },
      });
      toast.success(`Nó "${nodeToMove.name}" movido com sucesso!`);
    } catch (err: any) {
      toast.error(err?.message || "Erro ao mover nó");
    } finally {
      setNodeToMove(null);
    }
  };

  const currentFolderName = breadcrumbs[breadcrumbs.length - 1]?.name;

  return (
    <div className="p-4 md:p-8 max-w-6xl mx-auto w-full overflow-y-auto flex-1 space-y-6">
      {/* Header & Actions */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight flex items-center gap-2">
            <Code2 className="w-6 h-6 text-primary" />
            {pageTitle}
          </h1>
          <p className="text-sm text-muted-foreground">
            {pageDescription}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => setShowExportDialog(true)}
            className="gap-1.5 text-xs h-9"
          >
            <Download className="size-3.5" />
            Exportar
          </Button>

          <Button
            variant="outline"
            size="sm"
            onClick={() => setShowImportDialog(true)}
            className="gap-1.5 text-xs h-9"
          >
            <Upload className="size-3.5" />
            Importar
          </Button>

          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setFolderToEdit(null);
              setShowFolderDialog(true);
            }}
            className="gap-1.5 text-xs h-9"
          >
            <FolderPlus className="size-3.5 text-amber-500" />
            Nova Pasta
          </Button>

          <Link to="/custom-nodes/new">
            <Button size="sm" className="gap-1.5 text-xs h-9">
              <Plus className="size-4" />
              {newButtonLabel}
            </Button>
          </Link>
        </div>
      </div>

      {/* Breadcrumb Navigation */}
      <div className="flex items-center gap-1 text-xs text-muted-foreground bg-card border rounded-lg px-3 py-2 shadow-2xs overflow-x-auto">
        {breadcrumbs.map((crumb, idx) => (
          <div key={crumb.id || "root"} className="flex items-center gap-1 shrink-0">
            {idx > 0 && <ChevronRight className="size-3 text-muted-foreground/60" />}
            <button
              onClick={() => handleNavigateBreadcrumb(idx)}
              className={`hover:text-foreground transition-colors flex items-center gap-1 font-medium ${
                idx === breadcrumbs.length - 1 ? "text-foreground font-semibold" : ""
              }`}
            >
              {idx === 0 && <Home className="size-3.5 text-primary" />}
              {crumb.name}
            </button>
          </div>
        ))}
      </div>

      {/* Folder & Custom Nodes Directory Content */}
      {isLoadingNodes || isLoadingFolders ? (
        <div className="h-64 flex items-center justify-center border rounded-xl animate-pulse bg-muted/20 text-xs">
          A carregar diretório de nós personalizados...
        </div>
      ) : folders.length === 0 && customNodes.length === 0 ? (
        <div className="border rounded-xl p-12 text-center flex flex-col items-center justify-center space-y-4 bg-card shadow-2xs">
          <Code2 className="w-12 h-12 text-muted-foreground/50" />
          <h3 className="font-semibold text-base">Pasta Vazia</h3>
          <p className="text-xs text-muted-foreground max-w-sm">
            Nenhum nó ou subpasta encontrado neste diretório. Crie um novo nó ou importe um pacote JSON.
          </p>
          <div className="flex items-center gap-2 pt-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => setShowFolderDialog(true)}
              className="gap-1.5 text-xs"
            >
              <FolderPlus className="size-3.5 text-amber-500" />
              Nova Pasta
            </Button>

            <Link to="/custom-nodes/new">
              <Button size="sm" className="gap-1.5 text-xs">
                <Plus className="size-4" />
                Criar Nó
              </Button>
            </Link>
          </div>
        </div>
      ) : (
        <div className="space-y-6">
          {/* Subfolders Grid */}
          {folders.length > 0 && (
            <div className="space-y-2">
              <h2 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
                <Folder className="size-3.5 text-amber-500" />
                Diretórios ({folders.length})
              </h2>
              <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
                {folders.map((folder) => (
                  <Card
                    key={folder.id}
                    className="border shadow-2xs hover:border-amber-500/50 hover:bg-amber-500/5 transition-all cursor-pointer group"
                    onClick={() => handleNavigateToFolder(folder)}
                  >
                    <CardHeader className="p-3.5 flex flex-row items-center justify-between space-y-0">
                      <div className="flex items-center gap-2.5 min-w-0">
                        <Folder className="size-5 text-amber-500 fill-amber-500/20 shrink-0" />
                        <CardTitle className="text-xs font-semibold truncate group-hover:text-amber-600 dark:group-hover:text-amber-400">
                          {folder.name}
                        </CardTitle>
                      </div>
                      <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-6 text-muted-foreground hover:text-foreground"
                          onClick={(e) => {
                            e.stopPropagation();
                            setFolderToEdit(folder);
                            setShowFolderDialog(true);
                          }}
                          title="Renomear Pasta"
                        >
                          <Edit2 className="size-3" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-6 text-destructive hover:bg-destructive/10"
                          onClick={(e) => {
                            e.stopPropagation();
                            setFolderToDelete(folder);
                          }}
                          title="Eliminar Pasta"
                        >
                          <Trash2 className="size-3" />
                        </Button>
                      </div>
                    </CardHeader>
                  </Card>
                ))}
              </div>
            </div>
          )}

          {/* Custom Nodes Grid */}
          {customNodes.length > 0 && (
            <div className="space-y-2">
              <h2 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
                <Code2 className="size-3.5 text-primary" />
                {isAdmin ? "Nós Nativos" : "Custom Nodes"} ({customNodes.length})
              </h2>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                {customNodes.map((node) => (
                  <Card key={node.id} className="border shadow-2xs hover:border-primary/50 transition-all flex flex-col justify-between">
                    <CardHeader className="p-4">
                      <div className="flex items-start justify-between gap-2">
                        <CardTitle className="text-sm font-bold line-clamp-1">{node.name}</CardTitle>
                        <span className="text-[10px] font-mono text-muted-foreground bg-muted px-2 py-0.5 rounded border shrink-0">
                          {node.type}
                        </span>
                      </div>
                      <CardDescription className="line-clamp-2 text-xs pt-1">
                        {node.descriptor?.description || "Sem descrição informada."}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="p-4 pt-0 flex justify-between items-center border-t border-border/40 mt-2">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setNodeToMove(node)}
                        className="h-7 text-[11px] text-muted-foreground hover:text-foreground gap-1 px-2"
                        title="Mover de pasta"
                      >
                        <FolderInput className="size-3 text-amber-500" />
                        Mover
                      </Button>

                      <div className="flex items-center gap-1.5">
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setNodeToDelete(node)}
                          className="size-7 text-destructive hover:bg-destructive/10"
                          title="Eliminar Nó"
                        >
                          <Trash2 className="size-3.5" />
                        </Button>

                        <Link to="/custom-nodes/$id" params={{ id: node.id }}>
                          <Button variant="outline" size="sm" className="h-7 text-xs px-3">
                            Editar
                          </Button>
                        </Link>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            </div>
          )}
        </div>
      )}

      {/* Export Dialog */}
      <CustomNodesExportDialog
        open={showExportDialog}
        onOpenChange={setShowExportDialog}
        currentFolderId={currentFolderId}
        currentFolderName={currentFolderName}
      />

      {/* Import Dialog */}
      <CustomNodesImportDialog
        open={showImportDialog}
        onOpenChange={setShowImportDialog}
        targetFolderId={currentFolderId}
      />

      {/* Folder Create/Edit Dialog */}
      <FolderDialog
        open={showFolderDialog}
        onOpenChange={setShowFolderDialog}
        folderToEdit={folderToEdit}
        currentFolderId={currentFolderId}
        type="CUSTOM_NODE"
      />

      {/* Node Delete Confirmation Modal */}
      <AlertDialog open={!!nodeToDelete} onOpenChange={(open) => !open && setNodeToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{isAdmin ? "Eliminar Nó Nativo?" : "Eliminar Nó Personalizado?"}</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar o nó <strong>"{nodeToDelete?.name}"</strong>?
              <br />
              <br />
              Se este nó estiver em uso por workflows ativos, ele deixará de aparecer no catálogo de novos nós, mas os workflows ativos continuarão a funcionar normalmente.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteConfirm}
              className="bg-destructive hover:bg-destructive/90 text-destructive-foreground"
            >
              Eliminar Nó
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Folder Delete Confirmation Modal */}
      <AlertDialog open={!!folderToDelete} onOpenChange={(open) => !open && setFolderToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Pasta?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a pasta <strong>"{folderToDelete?.name}"</strong>?
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteFolderConfirm}
              className="bg-destructive hover:bg-destructive/90 text-destructive-foreground"
            >
              Eliminar Pasta
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Move Custom Node Modal */}
      <AlertDialog open={!!nodeToMove} onOpenChange={(open) => !open && setNodeToMove(null)}>
        <AlertDialogContent className="sm:max-w-[400px]">
          <AlertDialogHeader>
            <AlertDialogTitle>Mover Nó de Pasta</AlertDialogTitle>
            <AlertDialogDescription>
              Selecione o diretório de destino para o nó <strong>"{nodeToMove?.name}"</strong>.
            </AlertDialogDescription>
          </AlertDialogHeader>

          <div className="py-3 space-y-2 max-h-60 overflow-y-auto">
            <Button
              variant="outline"
              onClick={() => handleMoveNodeConfirm(null)}
              className="w-full justify-start gap-2 text-xs h-9"
            >
              <Home className="size-3.5 text-primary" />
              Diretório Raiz (Sem pasta)
            </Button>

            {allDestinationFolders.map((f) => (
              <Button
                key={f.id}
                variant="outline"
                onClick={() => handleMoveNodeConfirm(f.id)}
                className="w-full justify-start gap-2 text-xs h-9"
              >
                <Folder className="size-3.5 text-amber-500 fill-amber-500/20" />
                {f.name}
              </Button>
            ))}
          </div>

          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
