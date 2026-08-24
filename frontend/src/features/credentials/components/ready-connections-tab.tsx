import { useState, useTransition, useEffect } from "react";
import { toast } from "sonner";
import {
  ExternalLink,
  ShieldCheck,
  Plus,
  Sparkles,
  Link as LinkIcon,
  CheckCircle2,
  Lock,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { connectOAuthAppAction } from "../actions/credential.actions";
import { OAuthApp } from "../types/credential.types";
import { getOAuthPresetByApp } from "../config/oauth-presets";
import { useQueryClient } from "@tanstack/react-query";

interface ReadyConnectionsTabProps {
  oauthApps: OAuthApp[];
  isLoading: boolean;
  onNavigateToSetup: () => void;
}

export function ReadyConnectionsTab({
  oauthApps,
  isLoading,
  onNavigateToSetup,
}: ReadyConnectionsTabProps) {
  const [connectingAppId, setConnectingAppId] = useState<string | null>(null);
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

        // Fallback popup check interval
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
        <Button
          onClick={onNavigateToSetup}
          variant="outline"
          size="sm"
          className="gap-2 shrink-0 border-dashed hover:border-primary text-xs"
        >
          <Plus className="w-3.5 h-3.5" />
          Configurar Nova Integração
        </Button>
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
              Para conectar contas com 1 clique (Google, AppyPay, Shopify, GitHub, etc.), configure primeiro a sua aplicação na aba de Presets.
            </p>
          </div>
          <Button
            onClick={onNavigateToSetup}
            size="sm"
            className="gap-2 text-xs bg-primary hover:bg-primary/90 text-primary-foreground font-medium"
          >
            <Plus className="w-4 h-4" />
            Configurar Minha Primeira Integração
          </Button>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {oauthApps.map((app) => {
            const preset = getOAuthPresetByApp(app.name, app.auth_url);
            const isConnecting = connectingAppId === app.id;

            return (
              <Card
                key={app.id}
                className="flex flex-col justify-between border-border/80 bg-card/80 hover:bg-card hover:border-primary/50 hover:shadow-md transition-all group"
              >
                <CardHeader className="p-4 pb-3">
                  <div className="flex items-start justify-between gap-3">
                    <div className="p-2.5 rounded-lg bg-muted/60 border border-border shrink-0 flex items-center justify-center">
                      {preset.logo("w-6 h-6")}
                    </div>
                    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
                      <CheckCircle2 className="w-3 h-3" />
                      Pronto para Conectar
                    </span>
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
                        <span>Conectar Conta</span>
                      </>
                    )}
                  </Button>
                </CardFooter>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
