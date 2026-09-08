import { useState, useTransition, useEffect } from "react";
import { toast } from "sonner";
import {
  KeyRound,
  Trash2,
  Eye,
  EyeOff,
  Copy,
  Check,
  ArchiveRestore,
  Plus,
  Shield,
  Clock,
  Sparkles,
  RefreshCw,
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
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  deleteCredentialAction,
  getDecryptedCredentialAction,
  restoreCredentialAction,
  reconnectOAuthCredentialAction,
} from "../actions/credential.actions";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { Credential, CredentialListResponse } from "../types/credential.types";
import { useQueryClient } from "@tanstack/react-query";
import { cn } from "@/lib/utils";

interface SavedCredentialsTabProps {
  data: CredentialListResponse | null;
  isLoading: boolean;
  isArchived: boolean;
  onNavigateToSetup: () => void;
}

export function SavedCredentialsTab({
  data,
  isLoading,
  isArchived,
  onNavigateToSetup,
}: SavedCredentialsTabProps) {
  const [isPending, startTransition] = useTransition();
  const [credToDelete, setCredToDelete] = useState<{ id: string; name: string } | null>(null);
  const [credToRestore, setCredToRestore] = useState<{ id: string; name: string } | null>(null);
  const [revealedCreds, setRevealedCreds] = useState<Record<string, string>>({});
  const [loadingReveals, setLoadingReveals] = useState<Record<string, boolean>>({});
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [reconnectingId, setReconnectingId] = useState<string | null>(null);
  const queryClient = useQueryClient();

  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data === "oauth_success" || event.data?.type === "oauth_success") {
        toast.success("Credencial OAuth2 reconectada e renovada com sucesso!");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        setReconnectingId(null);
      }
    };

    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [queryClient]);

  const handleReconnect = async (cred: Credential) => {
    setReconnectingId(cred.id);
    const res = await reconnectOAuthCredentialAction(cred.id);
    if (res.success && res.auth_url) {
      const width = 600;
      const height = 700;
      const left = window.screen.width / 2 - width / 2;
      const top = window.screen.height / 2 - height / 2;

      const popup = window.open(
        res.auth_url,
        `Reconectar ${cred.name}`,
        `width=${width},height=${height},top=${top},left=${left},scrollbars=yes,status=yes`,
      );

      const timer = setInterval(() => {
        if (popup && popup.closed) {
          clearInterval(timer);
          setReconnectingId(null);
          queryClient.invalidateQueries({ queryKey: ["credentials"] });
        }
      }, 1000);
    } else {
      toast.error(res.error || "Falha ao iniciar reconexão OAuth2");
      setReconnectingId(null);
    }
  };

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteCredentialAction(id);
      if (res.success) {
        toast.success(res.message || "Credencial eliminada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      } else {
        toast.error(res.error || "Erro ao eliminar credencial");
      }
      setCredToDelete(null);
    });
  };

  const handleRestore = (id: string) => {
    startTransition(async () => {
      const res = await restoreCredentialAction(id);
      if (res.success) {
        toast.success(res.message || "Credencial restaurada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      } else {
        toast.error(res.error || "Erro ao restaurar credencial");
      }
      setCredToRestore(null);
    });
  };

  const toggleReveal = async (id: string) => {
    if (revealedCreds[id]) {
      const copy = { ...revealedCreds };
      delete copy[id];
      setRevealedCreds(copy);
      return;
    }

    setLoadingReveals((prev) => ({ ...prev, [id]: true }));
    const res = await getDecryptedCredentialAction(id);
    setLoadingReveals((prev) => ({ ...prev, [id]: false }));

    if (res.success && (res.data as any)?.value) {
      setRevealedCreds((prev) => ({ ...prev, [id]: (res.data as any).value }));
    } else {
      toast.error(res.error || "Não foi possível desencriptar a credencial");
    }
  };

  const copyToClipboard = (id: string, text: string) => {
    navigator.clipboard.writeText(text);
    setCopiedId(id);
    toast.success("Valor copiado para a área de transferência!");
    setTimeout(() => setCopiedId(null), 2000);
  };

  const credentials = data?.credentials || [];

  return (
    <div className="space-y-4">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 bg-card/60 border border-border/60 p-4 rounded-xl backdrop-blur-xs">
        <div className="space-y-1">
          <h3 className="text-base font-semibold flex items-center gap-2">
            <Shield className="w-4 h-4 text-emerald-500" />
            {isArchived ? "Credenciais Arquivadas" : "Cofre de Credenciais Ativas"}
          </h3>
          <p className="text-xs text-muted-foreground">
            Todas as chaves e tokens são armazenados com encriptação avançada AES-256-GCM.
          </p>
        </div>
        {!isArchived && (
          <Button
            onClick={onNavigateToSetup}
            size="sm"
            className="gap-2 shrink-0 bg-primary hover:bg-primary/90 text-primary-foreground shadow-xs font-medium"
          >
            <Plus className="w-4 h-4" />
            Adicionar Nova Credencial
          </Button>
        )}
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table className="table-fixed w-full">
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="py-3.5 px-3 sm:px-5 font-semibold text-xs text-muted-foreground uppercase tracking-wider w-[34%] sm:w-[30%] min-w-0">
                Nome da Credencial
              </TableHead>
              <TableHead className="py-3.5 px-2 sm:px-4 font-semibold text-xs text-muted-foreground uppercase tracking-wider w-[24%] sm:w-[22%] min-w-0">
                Tipo / Provedor
              </TableHead>
              <TableHead className="py-3.5 px-2 sm:px-4 font-semibold text-xs text-muted-foreground uppercase tracking-wider w-[26%] sm:w-[26%] min-w-0">
                Segredo / Valor
              </TableHead>
              <TableHead className="py-3.5 px-3 sm:px-4 font-semibold text-xs text-muted-foreground uppercase tracking-wider hidden md:table-cell w-[130px]">
                Criada em
              </TableHead>
              <TableHead className="text-right py-3.5 px-3 sm:px-5 font-semibold text-xs text-muted-foreground uppercase tracking-wider w-[84px] sm:w-[94px] shrink-0">
                Ações
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  <div className="flex items-center justify-center gap-2">
                    <div className="w-4 h-4 rounded-full border-2 border-primary border-t-transparent animate-spin" />
                    <span>A carregar credenciais do cofre...</span>
                  </div>
                </TableCell>
              </TableRow>
            ) : credentials.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-40">
                  <div className="flex flex-col items-center justify-center space-y-3 py-6">
                    <div className="p-3 rounded-full bg-muted/40 border">
                      <KeyRound className="w-6 h-6 text-muted-foreground" />
                    </div>
                    <div className="space-y-1">
                      <p className="text-sm font-semibold">
                        {isArchived ? "Nenhuma credencial arquivada" : "Nenhuma credencial guardada"}
                      </p>
                      <p className="text-xs text-muted-foreground max-w-sm">
                        {isArchived
                          ? "Credenciais eliminadas ou arquivadas aparecerão aqui para restauração."
                          : "Adicione chaves de API manuais ou conecte aplicações OAuth2 para usar nos seus nós."}
                      </p>
                    </div>
                    {!isArchived && (
                      <Button
                        onClick={onNavigateToSetup}
                        variant="outline"
                        size="sm"
                        className="mt-2 gap-1.5 text-xs"
                      >
                        <Plus className="w-3.5 h-3.5" />
                        Criar Primeira Credencial
                      </Button>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              credentials.map((cred: Credential) => {
                const preset = getOAuthPresetByApp(cred.provider || cred.name);
                const isOAuth = cred.type === "oauth2";
                const isRevealed = Boolean(revealedCreds[cred.id]);
                const isRevealing = Boolean(loadingReveals[cred.id]);

                return (
                  <TableRow key={cred.id} className="hover:bg-muted/40 transition-colors">
                    <TableCell className="font-medium py-3.5 px-3 sm:px-5 min-w-0 max-w-0">
                      <div className="flex items-center gap-2.5 sm:gap-3 min-w-0">
                        <div className="p-1.5 rounded-md bg-muted/60 border shrink-0 flex items-center justify-center">
                          {isOAuth ? (
                            preset.logo("w-4 h-4")
                          ) : (
                            <KeyRound className="w-4 h-4 text-primary" />
                          )}
                        </div>
                        <div className="min-w-0 flex-1">
                          <div 
                            className="font-semibold text-sm truncate" 
                            title={cred.name}
                          >
                            {cred.name}
                          </div>
                        </div>
                      </div>
                    </TableCell>

                    <TableCell className="py-3.5 px-2 sm:px-4 min-w-0 max-w-0">
                      <span 
                        className="inline-flex items-center gap-1.5 px-2 sm:px-2.5 py-1 rounded-md text-xs font-medium bg-muted/60 text-foreground border max-w-full truncate"
                        title={isOAuth && cred.provider ? `OAuth2 (${cred.provider})` : cred.type || "API_KEY"}
                      >
                        {isOAuth && cred.provider ? (
                          <>
                            <Sparkles className="w-3 h-3 text-amber-500 shrink-0" />
                            <span className="truncate">OAuth2 ({cred.provider})</span>
                          </>
                        ) : (
                          <span className="truncate">{cred.type || "API_KEY"}</span>
                        )}
                      </span>
                    </TableCell>

                    <TableCell className="py-3.5 px-2 sm:px-4 font-mono text-xs min-w-0 max-w-0">
                      {isOAuth ? (
                        <div className="flex items-center gap-1.5 flex-wrap">
                          {cred.status === "expired" ? (
                            <span
                              className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md font-medium text-destructive bg-destructive/10 border border-destructive/20 max-w-full truncate text-[11px]"
                              title="Token expirado (+7 dias no ambiente de teste). Clique em Reconectar para renovar."
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-destructive shrink-0" />
                              <span className="truncate">Expirado (Reconectar)</span>
                            </span>
                          ) : cred.status === "expiring_soon" ? (
                            <span
                              className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md font-medium text-amber-600 dark:text-amber-400 bg-amber-500/10 border border-amber-500/20 max-w-full truncate text-[11px]"
                              title={`Token expira em aproximadamente ${cred.expires_in_days} dia(s) (limite de 7 dias de teste do Google).`}
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0" />
                              <span className="truncate">Expira em {cred.expires_in_days}d</span>
                            </span>
                          ) : (
                            <span
                              className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 border border-emerald-500/20 max-w-full truncate text-[11px]"
                              title="Sessão autorizada e token OAuth2 ativo."
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse shrink-0" />
                              <span className="truncate">Conectado (Token Ativo)</span>
                            </span>
                          )}
                          {!isArchived && (
                            <Button
                              type="button"
                              variant="outline"
                              size="xs"
                              onClick={() => handleReconnect(cred)}
                              disabled={reconnectingId === cred.id}
                              className="h-6 px-1.5 text-[10.5px] gap-1 text-primary hover:bg-primary/10 border-primary/30"
                              title="Reconectar e renovar token OAuth2"
                            >
                              <RefreshCw
                                className={cn("w-3 h-3", reconnectingId === cred.id && "animate-spin")}
                              />
                              Reconectar
                            </Button>
                          )}
                        </div>
                      ) : isRevealed ? (
                        <div className="flex items-center gap-1.5 min-w-0 max-w-full">
                          <span 
                            className="bg-muted px-2 py-0.5 rounded border font-semibold text-foreground select-all truncate flex-1 min-w-0"
                            title={revealedCreds[cred.id]}
                          >
                            {revealedCreds[cred.id]}
                          </span>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-7 w-7 text-muted-foreground hover:text-foreground shrink-0"
                            onClick={() => copyToClipboard(cred.id, revealedCreds[cred.id])}
                            title="Copiar Segredo"
                          >
                            {copiedId === cred.id ? (
                              <Check className="w-3.5 h-3.5 text-emerald-500" />
                            ) : (
                              <Copy className="w-3.5 h-3.5" />
                            )}
                          </Button>
                        </div>
                      ) : (
                        <span className="text-muted-foreground/70 font-bold tracking-widest px-1 select-none text-xs">
                          ••••••••••••
                        </span>
                      )}
                    </TableCell>

                    <TableCell className="py-3.5 px-3 sm:px-4 text-xs text-muted-foreground hidden md:table-cell whitespace-nowrap">
                      <div className="flex items-center gap-1.5">
                        <Clock className="w-3.5 h-3.5 opacity-70 shrink-0" />
                        <span>
                          {new Date(cred.created_at).toLocaleDateString("pt-PT", {
                            day: "2-digit",
                            month: "short",
                            year: "numeric",
                          })}
                        </span>
                      </div>
                    </TableCell>

                    <TableCell className="text-right py-3.5 px-2 sm:px-5 whitespace-nowrap">
                      <div className="flex items-center justify-end gap-1.5">
                        {isOAuth && !isArchived && (
                          <TooltipProvider>
                            <Tooltip>
                              <TooltipTrigger
                                render={
                                  <Button
                                    variant="ghost"
                                    size="icon"
                                    className="h-8 w-8 text-primary hover:text-primary hover:bg-primary/10"
                                    onClick={() => handleReconnect(cred)}
                                    disabled={reconnectingId === cred.id}
                                  >
                                    <RefreshCw
                                      className={cn("w-4 h-4", reconnectingId === cred.id && "animate-spin")}
                                    />
                                  </Button>
                                }
                              />
                              <TooltipContent>Reconectar / Renovar Token OAuth2</TooltipContent>
                            </Tooltip>
                          </TooltipProvider>
                        )}
                        {!isOAuth && (
                          <TooltipProvider>
                            <Tooltip>
                              <TooltipTrigger
                                render={
                                  <Button
                                    variant="ghost"
                                    size="icon"
                                    className="h-8 w-8 text-muted-foreground hover:text-foreground"
                                    onClick={() => toggleReveal(cred.id)}
                                    disabled={isRevealing}
                                  >
                                    {isRevealed ? (
                                      <EyeOff className="w-4 h-4" />
                                    ) : (
                                      <Eye className="w-4 h-4" />
                                    )}
                                  </Button>
                                }
                              />
                              <TooltipContent>
                                {isRevealed ? "Ocultar segredo" : "Revelar segredo (AES-256)"}
                              </TooltipContent>
                            </Tooltip>
                          </TooltipProvider>
                        )}

                        {isArchived ? (
                          <TooltipProvider>
                            <Tooltip>
                              <TooltipTrigger
                                render={
                                  <Button
                                    variant="ghost"
                                    size="icon"
                                    className="h-8 w-8 text-emerald-500 hover:text-emerald-600 hover:bg-emerald-500/10"
                                    onClick={() =>
                                      setCredToRestore({ id: cred.id, name: cred.name })
                                    }
                                  >
                                    <ArchiveRestore className="w-4 h-4" />
                                  </Button>
                                }
                              />
                              <TooltipContent>Restaurar credencial</TooltipContent>
                            </Tooltip>
                          </TooltipProvider>
                        ) : (
                          <TooltipProvider>
                            <Tooltip>
                              <TooltipTrigger
                                render={
                                  <Button
                                    variant="ghost"
                                    size="icon"
                                    className="h-8 w-8 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
                                    onClick={() =>
                                      setCredToDelete({ id: cred.id, name: cred.name })
                                    }
                                  >
                                    <Trash2 className="w-4 h-4" />
                                  </Button>
                                }
                              />
                              <TooltipContent>Eliminar credencial</TooltipContent>
                            </Tooltip>
                          </TooltipProvider>
                        )}
                      </div>
                    </TableCell>
                  </TableRow>
                );
              })
            )}
          </TableBody>
        </Table>
      </div>

      {/* Delete Confirmation Modal */}
      <AlertDialog
        open={Boolean(credToDelete)}
        onOpenChange={(open) => !open && setCredToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar Credencial</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja eliminar a credencial{" "}
              <strong>{credToDelete?.name}</strong>? Os fluxos de trabalho que utilizam esta
              credencial poderão falhar.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={isPending}
              onClick={() => credToDelete && handleDelete(credToDelete.id)}
            >
              {isPending ? "A eliminar..." : "Sim, eliminar"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Restore Confirmation Modal */}
      <AlertDialog
        open={Boolean(credToRestore)}
        onOpenChange={(open) => !open && setCredToRestore(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Restaurar Credencial</AlertDialogTitle>
            <AlertDialogDescription>
              Deseja restaurar a credencial <strong>{credToRestore?.name}</strong> para o cofre
              ativo?
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              disabled={isPending}
              onClick={() => credToRestore && handleRestore(credToRestore.id)}
            >
              {isPending ? "A restaurar..." : "Restaurar"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
