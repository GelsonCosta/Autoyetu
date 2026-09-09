import { useState, useTransition, useEffect } from "react";
import { toast } from "sonner";
import {
  ExternalLink,
  ShieldCheck,
  Link as LinkIcon,
  CheckCircle2,
  Lock,
  Pencil,
  Trash2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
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
import { connectOAuthAppAction, deleteOAuthAppAction } from "../actions/credential.actions";
import { OAuthApp } from "../types/credential.types";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { useQueryClient } from "@tanstack/react-query";

interface ReadyConnectionsTabProps {
  oauthApps: OAuthApp[];
  isLoading: boolean;
  onEditApp?: (app: OAuthApp) => void;
}

export function ReadyConnectionsTab({
  oauthApps,
  isLoading,
  onEditApp,
}: ReadyConnectionsTabProps) {
  const [connectingAppId, setConnectingAppId] = useState<string | null>(null);
  const [appToDelete, setAppToDelete] = useState<{ id: string; name: string } | null>(null);
  const [isPending, startTransition] = useTransition();
  const queryClient = useQueryClient();

  // Listen for OAuth completion window message
  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data === "oauth_success" || event.data?.type === "oauth_success") {
        toast.success("Conexão OAuth2 autorizada e salva com sucesso!");
        queryClient.invalidateQueries({ queryKey: ["credentials"] });
        setConnectingAppId(null);
      }
    };

    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [queryClient]);

  const handleConnect = (app: OAuthApp) => {
    setConnectingAppId(app.id);
    startTransition(async () => {
      const res = await connectOAuthAppAction(app.id);
      if (res.success && res.auth_url) {
        const width = 600;
        const height = 700;
        const left = window.screen.width / 2 - width / 2;
        const top = window.screen.height / 2 - height / 2;

        const popup = window.open(
          res.auth_url,
          `Conectar ${app.name}`,
          `width=${width},height=${height},top=${top},left=${left},scrollbars=yes,status=yes`
        );

        const timer = setInterval(() => {
          if (popup && popup.closed) {
            clearInterval(timer);
            setConnectingAppId(null);
            queryClient.invalidateQueries({ queryKey: ["credentials"] });
          }
        }, 1000);
      } else {
        toast.error(res.error || "Falha ao gerar URL de autorização OAuth");
        setConnectingAppId(null);
      }
    });
  };

  const handleDeleteApp = (id: string) => {
    startTransition(async () => {
      const res = await deleteOAuthAppAction(id);
      if (res.success) {
        toast.success("Aplicação OAuth2 excluída com sucesso");
        queryClient.invalidateQueries({ queryKey: ["oauth-apps"] });
      } else {
        toast.error(res.error || "Erro ao excluir aplicação");
      }
      setAppToDelete(null);
    });
  };

  const handleOpenEdit = (app: OAuthApp) => {
    onEditApp?.(app);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 bg-card/60 border border-border/60 p-4 rounded-xl backdrop-blur-xs">
        <div className="space-y-1">
          <h3 className="text-base font-semibold flex items-center gap-2">
            <ShieldCheck className="w-4 h-4 text-primary" />
            Conectar Contas com 1 Clique
          </h3>
          <p className="text-xs text-muted-foreground">
            Escolha uma das suas integrações já configuradas e clique em conectar para autorizar uma nova conta via OAuth2.
          </p>
        </div>
      </div>

      {isLoading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {[1, 2, 3].map((i) => (
            <div
              key={i}
              className="h-48 border rounded-xl bg-card/40 animate-pulse flex items-center justify-center text-muted-foreground text-xs"
            >
              A carregar conexões disponíveis...
            </div>
          ))}
        </div>
      ) : oauthApps.length === 0 ? (
        <div className="rounded-xl border border-dashed p-10 text-center space-y-4 bg-muted/10">
          <div className="p-3.5 rounded-full bg-primary/10 border border-primary/20 w-fit mx-auto">
            <LinkIcon className="w-6 h-6 text-primary" />
          </div>
          <div className="space-y-1.5 max-w-md mx-auto">
            <h4 className="text-sm font-semibold">Nenhuma Aplicação OAuth2 Configurada</h4>
            <p className="text-xs text-muted-foreground">
              Para conectar contas com 1 clique (Google, GitHub, Slack, Notion, etc.), utilize o botão 'Adicionar Nova Credencial' no topo da página.
            </p>
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {oauthApps.map((app) => {
            const preset = getOAuthPresetByApp(app.name, app.auth_url);
            const isConnecting = connectingAppId === app.id;

            return (
              <Card
                key={app.id}
                className="flex flex-col justify-between border-border/80 bg-card hover:border-primary/50 hover:shadow-sm transition-all group"
              >
                <CardHeader className="p-4 pb-3">
                  <div className="flex items-start justify-between gap-3">
                    <div className="p-2.5 rounded-lg bg-muted/60 border border-border shrink-0 flex items-center justify-center">
                      {preset.logo("w-6 h-6")}
                    </div>
                    <div className="flex items-center gap-1.5">
                      <div className="flex items-center gap-1 text-[11px] text-emerald-600 dark:text-emerald-400 font-medium bg-emerald-500/10 px-2 py-0.5 rounded-full border border-emerald-500/20">
                        <CheckCircle2 className="w-3 h-3" />
                        <span>Pronto</span>
                      </div>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        onClick={() => handleOpenEdit(app)}
                        className="size-7 text-muted-foreground hover:text-foreground"
                        title="Editar integração"
                      >
                        <Pencil className="w-3 h-3" />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        onClick={() => setAppToDelete({ id: app.id, name: app.name })}
                        className="size-7 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
                        title="Excluir integração"
                      >
                        <Trash2 className="w-3 h-3" />
                      </Button>
                    </div>
                  </div>
                  <div className="space-y-1 mt-3">
                    <CardTitle className="text-sm font-bold truncate group-hover:text-primary transition-colors">
                      {app.name}
                    </CardTitle>
                    <CardDescription className="text-[11px] font-mono text-muted-foreground truncate">
                      {app.auth_url}
                    </CardDescription>
                  </div>
                </CardHeader>

                <CardContent className="p-4 pt-0 space-y-2 text-xs">
                  {app.scopes ? (
                    <div className="bg-muted/40 p-2 rounded-md border text-[11px] text-muted-foreground space-y-1">
                      <span className="font-semibold text-foreground/80 block">Permissões (Scopes):</span>
                      <p className="font-mono line-clamp-2 leading-relaxed">{app.scopes}</p>
                    </div>
                  ) : (
                    <div className="bg-muted/20 p-2 rounded-md border border-dashed text-[11px] text-muted-foreground flex items-center gap-1.5">
                      <Lock className="w-3 h-3 opacity-60" />
                      Permissões padrão do provedor
                    </div>
                  )}
                </CardContent>

                <CardFooter className="p-4 pt-0">
                  <Button
                    onClick={() => handleConnect(app)}
                    disabled={isConnecting || isPending}
                    className="w-full gap-2 text-xs font-semibold bg-primary hover:bg-primary/90 text-primary-foreground shadow-xs"
                    size="sm"
                  >
                    {isConnecting ? (
                      <>
                        <div className="w-3.5 h-3.5 rounded-full border-2 border-primary-foreground border-t-transparent animate-spin" />
                        <span>A autorizar...</span>
                      </>
                    ) : (
                      <>
                        <ExternalLink className="w-3.5 h-3.5" />
                        <span>Conectar Conta (1-Clique)</span>
                      </>
                    )}
                  </Button>
                </CardFooter>
              </Card>
            );
          })}
        </div>
      )}

      {/* Delete App Confirmation */}
      <AlertDialog
        open={Boolean(appToDelete)}
        onOpenChange={(open) => !open && setAppToDelete(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Excluir Integração OAuth2</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja excluir a integração{" "}
              <strong>{appToDelete?.name}</strong>? As contas já conectadas que utilizam esta
              aplicação poderão perder acesso após a expiração dos tokens.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={isPending}
              onClick={() => appToDelete && handleDeleteApp(appToDelete.id)}
            >
              {isPending ? "A excluir..." : "Sim, excluir"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
