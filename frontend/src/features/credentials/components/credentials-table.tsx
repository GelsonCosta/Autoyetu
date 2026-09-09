import { useState, useTransition } from "react";
import { toast } from "sonner";
import { KeyRound, Trash2, Eye, EyeOff, ArchiveRestore } from "lucide-react";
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
import { deleteCredentialAction, getDecryptedCredentialAction, restoreCredentialAction } from "../actions/credential.actions";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { Credential, CredentialListResponse } from "../types/credential.types";
import { CreateCredentialModal } from "./create-credential-modal";
import { useQueryClient } from "@tanstack/react-query";

interface CredentialsTableProps {
  data: CredentialListResponse | null;
  isArchived?: boolean;
}

export function CredentialsTable({ data, isArchived }: CredentialsTableProps) {
  const [isPending, startTransition] = useTransition();
  const [credToDelete, setCredToDelete] = useState<string | null>(null);
  const [credToRestore, setCredToRestore] = useState<string | null>(null);
  const [revealedCreds, setRevealedCreds] = useState<Record<string, string>>({});
  const [loadingReveals, setLoadingReveals] = useState<Record<string, boolean>>({});
  const queryClient = useQueryClient();

  const handleDelete = (id: string) => {
    startTransition(async () => {
      const res = await deleteCredentialAction(id);
      if (res.success) {
        toast.success(res.message || "Credencial eliminada com sucesso");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
      } else {
        toast.error(res.error || "Erro ao eliminar credencial");
      }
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

    if (res.success && res.data?.value) {
      setRevealedCreds((prev) => ({ ...prev, [id]: res.data.value }));
    } else {
      toast.error(res.error || "Não foi possível desencriptar a credencial");
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center gap-4">
        <div />
        {!isArchived && <CreateCredentialModal />}
      </div>

      <div className="border rounded-xl bg-card shadow-xs overflow-hidden">
        <Table className="table-fixed w-full">
          <TableHeader>
            <TableRow className="hover:bg-transparent bg-muted/30">
              <TableHead className="py-3.5 px-4 sm:px-6 w-[34%] sm:w-[30%] min-w-0">Nome</TableHead>
              <TableHead className="py-3.5 px-3 sm:px-4 w-[24%] sm:w-[22%] min-w-0">Tipo</TableHead>
              <TableHead className="py-3.5 px-3 sm:px-4 w-[26%] sm:w-[26%] min-w-0">Segredo / Valor</TableHead>
              <TableHead className="py-3.5 px-4 hidden md:table-cell w-[130px]">Data de Criação</TableHead>
              <TableHead className="text-right py-3.5 px-4 sm:px-6 w-[84px] sm:w-[94px] shrink-0">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(!data || !data.credentials || data.credentials.length === 0) ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center h-32 text-muted-foreground">
                  Nenhuma credencial guardada. Clique em "Nova Credencial" para adicionar.
                </TableCell>
              </TableRow>
            ) : (
              data.credentials.map((cred: Credential) => (
                <TableRow key={cred.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="font-medium py-3.5 px-4 sm:px-6 min-w-0 max-w-0">
                    <div className="flex items-center gap-2.5 min-w-0">
                      {cred.type === "oauth2" ? (
                        <div className="shrink-0">
                          {getOAuthPresetByApp(cred.provider || cred.name).logo("w-4 h-4")}
                        </div>
                      ) : (
                        <KeyRound className="w-4 h-4 text-primary shrink-0" />
                      )}
                      <span className="truncate flex-1 min-w-0 font-semibold" title={cred.name}>
                        {cred.name}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-3 sm:px-4 min-w-0 max-w-0">
                    <span 
                      className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-muted text-muted-foreground border uppercase max-w-full truncate"
                      title={cred.type === "oauth2" && cred.provider ? `OAuth2 (${cred.provider})` : cred.type}
                    >
                      <span className="truncate">
                        {cred.type === "oauth2" && cred.provider
                          ? `OAuth2 (${cred.provider})`
                          : cred.type}
                      </span>
                    </span>
                  </TableCell>
                  <TableCell className="py-3.5 px-3 sm:px-4 font-mono text-xs min-w-0 max-w-0">
                    {cred.type === "oauth2" ? (
                      <span className="inline-flex items-center gap-1.5 font-medium text-emerald-600 dark:text-emerald-400 text-xs truncate">
                        <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse shrink-0" />
                        <span className="truncate">Conectado (Token Ativo)</span>
                      </span>
                    ) : revealedCreds[cred.id] ? (
                      <span 
                        className="text-foreground font-semibold bg-muted/80 px-2 py-1 rounded border truncate inline-block max-w-full select-all"
                        title={revealedCreds[cred.id]}
                      >
                        {revealedCreds[cred.id]}
                      </span>
                    ) : (
                      <span className="text-muted-foreground font-bold tracking-widest">
                        ••••••••••••
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-sm text-muted-foreground hidden md:table-cell whitespace-nowrap">
                    {new Date(cred.created_at).toLocaleDateString("pt-PT")}
                  </TableCell>
                  <TableCell className="text-right py-3.5 px-3 sm:px-6 whitespace-nowrap">
                    <div className="flex justify-end gap-1">
                      {cred.type === "oauth2" ? (
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger render={<span className="inline-block cursor-not-allowed" />}>
                              <Button
                                variant="ghost"
                                size="icon"
                                disabled
                                className="h-8 w-8 rounded-lg text-muted-foreground/40 pointer-events-none"
                              >
                                <Eye className="w-4 h-4" />
                                <span className="sr-only">Revelar</span>
                              </Button>
                            </TooltipTrigger>
                            <TooltipContent side="top">
                              Credenciais OAuth2 não podem ser descriptografadas.
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      ) : (
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => toggleReveal(cred.id)}
                          disabled={loadingReveals[cred.id]}
                          className="h-8 w-8 rounded-lg text-muted-foreground hover:text-foreground"
                        >
                          {revealedCreds[cred.id] ? (
                            <EyeOff className="w-4 h-4" />
                          ) : (
                            <Eye className="w-4 h-4" />
                          )}
                          <span className="sr-only">Revelar</span>
                        </Button>
                      )}
                      {!isArchived ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setCredToDelete(cred.id)}
                          disabled={isPending}
                          className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                        >
                          <Trash2 className="w-4 h-4" />
                          <span className="sr-only">Eliminar</span>
                        </Button>
                      ) : (
                        <>
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => setCredToRestore(cred.id)}
                            disabled={isPending}
                            className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-emerald-500/10 hover:text-emerald-600"
                            title="Restaurar"
                          >
                            <ArchiveRestore className="w-4 h-4" />
                            <span className="sr-only">Restaurar</span>
                          </Button>

                          {cred.usage_count && cred.usage_count > 0 ? (
                            <TooltipProvider>
                              <Tooltip>
                                <TooltipTrigger render={<span className="inline-block cursor-not-allowed" />}>
                                  <Button
                                      variant="ghost"
                                      size="icon"
                                      disabled
                                      className="h-8 w-8 rounded-lg text-muted-foreground/40 pointer-events-none"
                                    >
                                      <Trash2 className="w-4 h-4" />
                                      <span className="sr-only">Eliminar Permanentemente</span>
                                    </Button>
                                </TooltipTrigger>
                                <TooltipContent side="top">
                                  Está a ser utilizada em {cred.usage_count} versão(ões) de workflows.
                                </TooltipContent>
                              </Tooltip>
                            </TooltipProvider>
                          ) : (
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={() => setCredToDelete(cred.id)}
                              disabled={isPending}
                              className="h-8 w-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                              title="Eliminar Permanentemente"
                            >
                              <Trash2 className="w-4 h-4" />
                              <span className="sr-only">Eliminar Permanentemente</span>
                            </Button>
                          )}
                        </>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <AlertDialog open={credToDelete !== null} onOpenChange={(open) => !open && setCredToDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{isArchived ? "Eliminar Permanentemente?" : "Eliminar Credencial?"}</AlertDialogTitle>
            <AlertDialogDescription>
              {isArchived
                ? "Esta ação tentará eliminar a credencial permanentemente da base de dados. Se ela ainda estiver a ser usada em alguma versão de workflow, a eliminação será bloqueada."
                : "Se a credencial estiver a ser utilizada por alguma automação ou versão de workflow, será arquivada em segurança. Caso contrário, será eliminada permanentemente."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                if (credToDelete !== null) {
                  handleDelete(credToDelete);
                  setCredToDelete(null);
                }
              }}
            >
              Confirmar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={credToRestore !== null} onOpenChange={(open) => !open && setCredToRestore(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Restaurar Credencial?</AlertDialogTitle>
            <AlertDialogDescription>
              A credencial deixará de estar arquivada e voltará a estar disponível para ser usada em novos workflows.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (credToRestore !== null) {
                  handleRestore(credToRestore);
                  setCredToRestore(null);
                }
              }}
            >
              Restaurar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
