"use client";

import { useState } from "react";
import {
  useCustomNodes,
  useDeleteCustomNode,
  useUpdateCustomNode,
} from "@/features/custom-nodes/hooks/use-custom-nodes";
import { Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import {
  Plus,
  Code2,
  Trash2,
  FolderPlus,
  Download,
  Upload,
  Folder,
  ChevronRight,
  Home,
  FolderInput,
  Edit2,
  GlobeIcon,
  WebhookIcon,
  ClockIcon,
  BrainIcon,
  ZapIcon,
  SparklesIcon,
  Layers2,
  CheckCircle2,
  AlertCircle,
  Search,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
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

type NodeFilter = "all" | "action" | "trigger";

const NODE_TYPE_META: Record<
  string,
  {
    label: string;
    icon: React.ElementType;
    color: string;
    bg: string;
    border: string;
  }
> = {
  HTTP: {
    label: "HTTP",
    icon: GlobeIcon,
    color: "text-blue-500",
    bg: "bg-blue-500/10",
    border: "border-blue-500/20",
  },
  CODE: {
    label: "JS",
    icon: Code2,
    color: "text-yellow-500",
    bg: "bg-yellow-500/10",
    border: "border-yellow-500/20",
  },
  EXPR: {
    label: "Go Expr",
    icon: BrainIcon,
    color: "text-purple-500",
    bg: "bg-purple-500/10",
    border: "border-purple-500/20",
  },
  WEBHOOK: {
    label: "Webhook",
    icon: WebhookIcon,
    color: "text-emerald-500",
    bg: "bg-emerald-500/10",
    border: "border-emerald-500/20",
  },
  POLLING: {
    label: "Polling",
    icon: ClockIcon,
    color: "text-orange-500",
    bg: "bg-orange-500/10",
    border: "border-orange-500/20",
  },
};

function getNodeTypeMeta(type: string) {
  return (
    NODE_TYPE_META[type] ?? {
      label: type,
      icon: Code2,
      color: "text-muted-foreground",
      bg: "bg-muted",
      border: "border-border",
    }
  );
}

function isTriggerNode(node: CustomNode) {
  return (
    node.type === "WEBHOOK" ||
    node.type === "POLLING" ||
    !!(node.descriptor as any)?.isTrigger ||
    node.descriptor?.category === "trigger" ||
    node.descriptor?.rootCategoryId === "app_trigger"
  );
}

export function CustomNodesView() {
  const { data: currentUser } = useQuery({
    queryKey: ["auth-me"],
    queryFn: () =>
      clientFetchApi("/auth/me").then((res: any) => res?.user || res),
    staleTime: 300000,
  });
  const isAdmin = currentUser?.role === "admin";

  const pageTitle = isAdmin ? "Nós Nativos" : "Nós Personalizados";
  const pageDescription = isAdmin
    ? "Crie e publique nós nativos globais — actions, webhooks e pollings — disponíveis em todos os workspaces."
    : "Crie, organize e reutilize nós personalizados de automação nos seus workflows.";
  const newButtonLabel = isAdmin ? "Novo Nó Nativo" : "Novo Nó";

  useDocumentTitle(pageTitle);
  const queryClient = useQueryClient();
  const [currentFolderId, setCurrentFolderId] = useState<string | null>(null);
  const [breadcrumbs, setBreadcrumbs] = useState<FolderBreadcrumb[]>([
    { id: null, name: "Raiz" },
  ]);
  const [activeFilter, setActiveFilter] = useState<NodeFilter>("all");
  const [searchQuery, setSearchQuery] = useState("");

  const [showFolderDialog, setShowFolderDialog] = useState(false);
  const [folderToEdit, setFolderToEdit] = useState<FolderType | null>(null);
  const [showExportDialog, setShowExportDialog] = useState(false);
  const [showImportDialog, setShowImportDialog] = useState(false);
  const [nodeToDelete, setNodeToDelete] = useState<CustomNode | null>(null);
  const [folderToDelete, setFolderToDelete] = useState<FolderType | null>(null);
  const [nodeToMove, setNodeToMove] = useState<CustomNode | null>(null);

  const { data: customNodes = [], isLoading: isLoadingNodes } = useCustomNodes(
    currentFolderId || "root",
  );

  const { data: foldersRes, isLoading: isLoadingFolders } = useQuery({
    queryKey: ["folders", "CUSTOM_NODE", currentFolderId],
    queryFn: async () => {
      const url = currentFolderId
        ? `/folders?type=CUSTOM_NODE&parent_id=${currentFolderId}`
        : "/folders?type=CUSTOM_NODE";
      return await clientFetchApi(url);
    },
  });

  const folders: FolderType[] = Array.isArray(foldersRes?.folders)
    ? foldersRes.folders
    : Array.isArray(foldersRes)
      ? foldersRes
      : [];

  const { data: allFoldersRes } = useQuery({
    queryKey: ["folders", "CUSTOM_NODE", "all"],
    queryFn: async () =>
      await clientFetchApi("/folders?type=CUSTOM_NODE&all=true"),
    enabled: !!nodeToMove,
  });

  const allDestinationFolders: FolderType[] = Array.isArray(
    allFoldersRes?.folders,
  )
    ? allFoldersRes.folders
    : Array.isArray(allFoldersRes)
      ? allFoldersRes
      : [];

  const deleteMutation = useDeleteCustomNode();
  const updateMutation = useUpdateCustomNode();

  const filteredNodes = customNodes.filter((node) => {
    const matchesSearch =
      !searchQuery ||
      node.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      node.descriptor?.description
        ?.toLowerCase()
        .includes(searchQuery.toLowerCase());

    const matchesFilter =
      activeFilter === "all" ||
      (activeFilter === "trigger" && isTriggerNode(node)) ||
      (activeFilter === "action" && !isTriggerNode(node));

    return matchesSearch && matchesFilter;
  });

  const triggerCount = customNodes.filter(isTriggerNode).length;
  const actionCount = customNodes.filter((n) => !isTriggerNode(n)).length;
  const publishedCount = customNodes.filter(
    (n) => (n.active_version ?? 0) > 0,
  ).length;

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
      toast.error(err?.message || "Erro ao eliminar nó");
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
  const isRoot = breadcrumbs.length === 1;

  return (
    <div className="flex flex-col h-full overflow-hidden">
      {/* ── Premium Header ── */}
      <div className="shrink-0 border-b bg-card">
        <div className="p-5 pb-4 max-w-7xl mx-auto w-full">
          <div className="flex flex-col md:flex-row md:items-start justify-between gap-4">
            <div className="space-y-1">
              <h1 className="text-xl font-bold tracking-tight flex items-center gap-2">
                <span className="size-7 rounded-lg bg-primary/10 border border-primary/20 flex items-center justify-center">
                  <SparklesIcon className="size-4 text-primary" />
                </span>
                {pageTitle}
              </h1>
              <p className="text-xs text-muted-foreground max-w-lg">
                {pageDescription}
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-2 shrink-0">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowExportDialog(true)}
                className="gap-1.5 text-xs h-8"
              >
                <Download className="size-3.5" /> Exportar
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setShowImportDialog(true)}
                className="gap-1.5 text-xs h-8"
              >
                <Upload className="size-3.5" /> Importar
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => {
                  setFolderToEdit(null);
                  setShowFolderDialog(true);
                }}
                className="gap-1.5 text-xs h-8"
              >
                <FolderPlus className="size-3.5 text-amber-500" /> Nova Pasta
              </Button>
              <Link to="/custom-nodes/new">
                <Button size="sm" className="gap-1.5 text-xs h-8">
                  <Plus className="size-4" /> {newButtonLabel}
                </Button>
              </Link>
            </div>
          </div>

          {/* Stats Row */}
          {customNodes.length > 0 && (
            <div className="flex items-center gap-4 mt-4 pt-4 border-t flex-wrap">
              <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <Layers2 className="size-3.5 text-primary" />
                <span>
                  <strong className="text-foreground">
                    {customNodes.length}
                  </strong>{" "}
                  nós
                </span>
              </div>
              <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <CheckCircle2 className="size-3.5 text-emerald-500" />
                <span>
                  <strong className="text-foreground">{publishedCount}</strong>{" "}
                  publicados
                </span>
              </div>
              {triggerCount > 0 && (
                <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <ZapIcon className="size-3.5 text-amber-500" />
                  <span>
                    <strong className="text-foreground">{triggerCount}</strong>{" "}
                    triggers
                  </span>
                </div>
              )}
              {actionCount > 0 && (
                <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <Code2 className="size-3.5 text-blue-500" />
                  <span>
                    <strong className="text-foreground">{actionCount}</strong>{" "}
                    actions
                  </span>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {/* ── Main Content ── */}
      <div className="flex-1 overflow-y-auto">
        <div className="p-5 max-w-7xl mx-auto w-full space-y-5">
          {/* Breadcrumb */}
          <div className="flex items-center gap-0.5 text-xs text-muted-foreground overflow-x-auto">
            {breadcrumbs.map((crumb, idx) => (
              <div
                key={crumb.id || "root"}
                className="flex items-center gap-0.5 shrink-0"
              >
                {idx > 0 && (
                  <ChevronRight className="size-3 text-muted-foreground/40 mx-0.5" />
                )}
                <button
                  onClick={() => handleNavigateBreadcrumb(idx)}
                  className={`hover:text-foreground transition-colors flex items-center gap-1 font-medium px-1.5 py-0.5 rounded hover:bg-muted/60 ${
                    idx === breadcrumbs.length - 1
                      ? "text-foreground font-semibold"
                      : ""
                  }`}
                >
                  {idx === 0 && <Home className="size-3 text-primary" />}
                  {crumb.name}
                </button>
              </div>
            ))}
          </div>

          {/* Toolbar: Search + Filter */}
          {customNodes.length > 0 && (
            <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3">
              <div className="relative flex-1 max-w-xs">
                <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 size-3.5 text-muted-foreground" />
                <Input
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder="Pesquisar nós..."
                  className="h-8 pl-8 text-xs"
                />
              </div>
              <div className="flex items-center gap-0.5 bg-muted/50 border rounded-lg p-0.5">
                {[
                  {
                    id: "all" as NodeFilter,
                    label: "Todos",
                    count: customNodes.length,
                  },
                  {
                    id: "action" as NodeFilter,
                    label: "Actions",
                    count: actionCount,
                  },
                  {
                    id: "trigger" as NodeFilter,
                    label: "Triggers",
                    count: triggerCount,
                  },
                ].map(({ id, label, count }) => (
                  <button
                    key={id}
                    onClick={() => setActiveFilter(id)}
                    className={`px-3 py-1 rounded-md text-xs font-medium transition-all flex items-center gap-1.5 ${
                      activeFilter === id
                        ? "bg-background border shadow-xs text-foreground"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {label}
                    <span
                      className={`text-[10px] px-1.5 rounded-full font-bold ${
                        activeFilter === id
                          ? "bg-primary/10 text-primary"
                          : "bg-muted/80 text-muted-foreground"
                      }`}
                    >
                      {count}
                    </span>
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Content Area */}
          {isLoadingNodes || isLoadingFolders ? (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {[...Array(6)].map((_, i) => (
                <div
                  key={i}
                  className="h-32 rounded-xl border bg-muted/30 animate-pulse"
                />
              ))}
            </div>
          ) : folders.length === 0 && filteredNodes.length === 0 ? (
            <div className="border border-dashed rounded-xl p-14 text-center flex flex-col items-center justify-center space-y-4">
              {searchQuery ? (
                <>
                  <Search className="size-10 text-muted-foreground/40" />
                  <div>
                    <h3 className="font-semibold text-sm">
                      Nenhum nó encontrado
                    </h3>
                    <p className="text-xs text-muted-foreground mt-1">
                      Sem resultados para "<strong>{searchQuery}</strong>".
                    </p>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setSearchQuery("")}
                    className="text-xs h-8"
                  >
                    Limpar pesquisa
                  </Button>
                </>
              ) : (
                <>
                  <div className="size-16 rounded-2xl bg-primary/5 border border-primary/20 flex items-center justify-center">
                    <SparklesIcon className="size-7 text-primary/60" />
                  </div>
                  <div>
                    <h3 className="font-semibold text-base">
                      {isRoot ? "Sem nós criados ainda" : "Pasta Vazia"}
                    </h3>
                    <p className="text-xs text-muted-foreground mt-1 max-w-xs mx-auto">
                      {isRoot
                        ? "Crie o seu primeiro nó ou importe um pacote existente para começar a automatizar."
                        : "Nenhum nó ou subpasta encontrado neste diretório."}
                    </p>
                  </div>
                  <div className="flex items-center gap-2 pt-2">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setShowFolderDialog(true)}
                      className="gap-1.5 text-xs h-8"
                    >
                      <FolderPlus className="size-3.5 text-amber-500" /> Nova
                      Pasta
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => setShowImportDialog(true)}
                      className="gap-1.5 text-xs h-8"
                    >
                      <Upload className="size-3.5" /> Importar
                    </Button>
                    <Link to="/custom-nodes/new">
                      <Button size="sm" className="gap-1.5 text-xs h-8">
                        <Plus className="size-4" /> Criar Nó
                      </Button>
                    </Link>
                  </div>
                </>
              )}
            </div>
          ) : (
            <div className="space-y-7">
              {/* Folders */}
              {folders.length > 0 && (
                <div className="space-y-2.5">
                  <h2 className="text-[11px] font-semibold uppercase tracking-widest text-muted-foreground flex items-center gap-1.5">
                    <Folder className="size-3.5 text-amber-500" />
                    Diretórios ({folders.length})
                  </h2>
                  <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
                    {folders.map((folder) => (
                      <button
                        key={folder.id}
                        className="group border rounded-xl p-3.5 flex items-center gap-3 hover:border-amber-500/40 hover:bg-amber-500/5 transition-all text-left bg-card"
                        onClick={() => handleNavigateToFolder(folder)}
                      >
                        <div className="size-9 rounded-lg bg-amber-500/10 border border-amber-500/20 flex items-center justify-center shrink-0">
                          <Folder className="size-4 text-amber-500" />
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="text-xs font-semibold truncate group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                            {folder.name}
                          </div>
                        </div>
                        <div className="flex items-center gap-0.5 opacity-0 group-hover:opacity-100 transition-opacity shrink-0">
                          <button
                            className="p-1.5 rounded hover:bg-muted text-muted-foreground hover:text-foreground"
                            onClick={(e) => {
                              e.stopPropagation();
                              setFolderToEdit(folder);
                              setShowFolderDialog(true);
                            }}
                          >
                            <Edit2 className="size-3" />
                          </button>
                          <button
                            className="p-1.5 rounded hover:bg-destructive/10 text-muted-foreground hover:text-destructive"
                            onClick={(e) => {
                              e.stopPropagation();
                              setFolderToDelete(folder);
                            }}
                          >
                            <Trash2 className="size-3" />
                          </button>
                        </div>
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {/* Nodes */}
              {filteredNodes.length > 0 && (
                <div className="space-y-2.5">
                  <h2 className="text-[11px] font-semibold uppercase tracking-widest text-muted-foreground flex items-center gap-1.5">
                    <Code2 className="size-3.5 text-primary" />
                    {isAdmin ? "Nós Nativos" : "Custom Nodes"} (
                    {filteredNodes.length})
                  </h2>
                  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    {filteredNodes.map((node) => {
                      const meta = getNodeTypeMeta(node.type);
                      const Icon = meta.icon;
                      const isPublished = (node.active_version ?? 0) > 0;
                      const isTrigger = isTriggerNode(node);
                      return (
                        <div
                          key={node.id}
                          className="group border rounded-xl bg-card flex flex-col hover:border-primary/30 hover:shadow-sm transition-all overflow-hidden"
                        >
                          <div className="p-4 flex items-start gap-3 flex-1">
                            <div
                              className={`size-9 rounded-lg border flex items-center justify-center shrink-0 ${meta.bg} ${meta.border}`}
                            >
                              <Icon className={`size-4 ${meta.color}`} />
                            </div>
                            <div className="flex-1 min-w-0 space-y-1">
                              <div className="flex items-center gap-1.5 flex-wrap">
                                <span className="text-sm font-semibold truncate">
                                  {node.name}
                                </span>
                                {isTrigger && (
                                  <Badge className="text-[9px] px-1.5 py-0 bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20 font-bold uppercase">
                                    Trigger
                                  </Badge>
                                )}
                              </div>
                              <p className="text-[11px] text-muted-foreground line-clamp-2 leading-relaxed">
                                {node.descriptor?.description ||
                                  "Sem descrição."}
                              </p>
                            </div>
                          </div>

                          <div className="px-4 pb-3 flex items-center justify-between border-t border-border/50 pt-3">
                            <div className="flex items-center gap-2">
                              <Badge
                                variant="outline"
                                className={`text-[9px] px-1.5 py-0 font-mono ${meta.color} ${meta.border} ${meta.bg}`}
                              >
                                {meta.label}
                              </Badge>
                              {isPublished ? (
                                <div className="flex items-center gap-1 text-[10px] text-emerald-600 dark:text-emerald-400">
                                  <CheckCircle2 className="size-3" />v
                                  {node.active_version}
                                </div>
                              ) : (
                                <div className="flex items-center gap-1 text-[10px] text-muted-foreground">
                                  <AlertCircle className="size-3" />
                                  Rascunho
                                </div>
                              )}
                            </div>
                            <div className="flex items-center gap-1 opacity-70 group-hover:opacity-100 transition-opacity">
                              <Button
                                variant="ghost"
                                size="icon"
                                onClick={() => setNodeToMove(node)}
                                className="size-7 text-muted-foreground hover:text-foreground"
                                title="Mover de pasta"
                              >
                                <FolderInput className="size-3.5" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="icon"
                                onClick={() => setNodeToDelete(node)}
                                className="size-7 text-destructive hover:bg-destructive/10"
                                title="Eliminar"
                              >
                                <Trash2 className="size-3.5" />
                              </Button>
                              <Link
                                to="/custom-nodes/$id"
                                params={{ id: node.id }}
                              >
                                <Button
                                  variant="outline"
                                  size="sm"
                                  className="h-7 text-xs px-3"
                                >
                                  Editar
                                </Button>
                              </Link>
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {/* ── Dialogs ── */}
      <CustomNodesExportDialog
        open={showExportDialog}
        onOpenChange={setShowExportDialog}
        currentFolderId={currentFolderId}
        currentFolderName={currentFolderName}
      />
      <CustomNodesImportDialog
        open={showImportDialog}
        onOpenChange={setShowImportDialog}
        targetFolderId={currentFolderId}
      />
      <FolderDialog
        open={showFolderDialog}
        onOpenChange={setShowFolderDialog}
        folderToEdit={folderToEdit}
        currentFolderId={currentFolderId}
        type="CUSTOM_NODE"
      />

      <AlertDialog
        open={!!nodeToDelete}
        onOpenChange={(open) => !open && setNodeToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {isAdmin ? "Eliminar Nó Nativo?" : "Eliminar Nó Personalizado?"}
            </AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar o nó{" "}
              <strong>"{nodeToDelete?.name}"</strong>?
              <br />
              <br />
              Os workflows que já usam este nó continuarão a funcionar, mas ele
              deixará de estar disponível no catálogo.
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

      <AlertDialog
        open={!!folderToDelete}
        onOpenChange={(open) => !open && setFolderToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Pasta?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a pasta{" "}
              <strong>"{folderToDelete?.name}"</strong>?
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

      <AlertDialog
        open={!!nodeToMove}
        onOpenChange={(open) => !open && setNodeToMove(null)}
      >
        <AlertDialogContent className="sm:max-w-100">
          <AlertDialogHeader>
            <AlertDialogTitle>Mover Nó de Pasta</AlertDialogTitle>
            <AlertDialogDescription>
              Selecione o destino para <strong>"{nodeToMove?.name}"</strong>.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <div className="py-3 space-y-2 max-h-60 overflow-y-auto">
            <Button
              variant="outline"
              onClick={() => handleMoveNodeConfirm(null)}
              className="w-full justify-start gap-2 text-xs h-9"
            >
              <Home className="size-3.5 text-primary" /> Diretório Raiz (Sem
              pasta)
            </Button>
            {allDestinationFolders.map((f) => (
              <Button
                key={f.id}
                variant="outline"
                onClick={() => handleMoveNodeConfirm(f.id)}
                className="w-full justify-start gap-2 text-xs h-9"
              >
                <Folder className="size-3.5 text-amber-500 fill-amber-500/20" />{" "}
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
