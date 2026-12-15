"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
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
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Webhook, Copy, Check, Eye, EyeOff, KeyRound, Loader2, RefreshCw, AlertOctagon } from "lucide-react";
import { useState, useEffect, useTransition, useMemo } from "react";
import { toast } from "sonner";
import { useAtomValue } from "jotai";
import { nodesAtom } from "../store/atoms";
import { Workflow } from "../../workflows/types/workflow.types";
import {
  getWebhookSecretAction,
  regenerateWebhookSecretAction,
} from "../../workflows/actions/webhook.actions";
import { WebhookDLQModal } from "./webhook-dlq-modal";
import { getApiOrigin } from "@/lib/api";

interface WebhookInfoDialogProps {
  workflow: Workflow;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function WebhookInfoDialog({
  workflow,
  open,
  onOpenChange,
}: WebhookInfoDialogProps) {
  const [copiedUrl, setCopiedUrl] = useState<string | null>(null);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [showSecret, setShowSecret] = useState(false);
  const [showRegenerateAlert, setShowRegenerateAlert] = useState(false);
  const [isPending, startTransition] = useTransition();
  const [isDLQOpen, setIsDLQOpen] = useState(false);

  const nodes = useAtomValue(nodesAtom);

  const API_BASE = getApiOrigin();

  // O segredo já não acompanha o workflow: é pedido só quando este painel abre, que é a única
  // altura em que alguém precisa de o ver. Antes viajava em cada leitura de workflow.
  const [webhookSecret, setWebhookSecret] = useState("");
  const [isSecretLoading, setIsSecretLoading] = useState(false);

  useEffect(() => {
    if (!open || !workflow.id) return;

    let cancelled = false;
    setIsSecretLoading(true);

    getWebhookSecretAction(workflow.id)
      .then((res) => {
        if (cancelled) return;
        if (res.success) setWebhookSecret(res.secret);
        else toast.error(res.error || "Erro ao obter o segredo do webhook");
      })
      .finally(() => {
        if (!cancelled) setIsSecretLoading(false);
      });

    // Fechar o painel antes da resposta chegar não pode escrever estado de um diálogo já fechado.
    return () => {
      cancelled = true;
    };
  }, [open, workflow.id]);

  const webhookNodes = useMemo(() => {
    return nodes.filter((n) => n.type === "WEBHOOK_TRIGGER");
  }, [nodes]);

  // Cada nó de webhook tem um endereço próprio, e este painel existe para os listar.
  //
  // A regra do caminho por omissão está repetida aqui a partir do backend (ver
  // webhook/service.go): um nó sem caminho escrito à mão é alcançável pelo seu próprio ID. São
  // duas cópias da mesma regra e isso é um risco — se divergirem, o painel mostra um URL que não
  // responde. Vale a pena mantê-las curtas e óbvias por isso mesmo.
  const webhookEndpoints = useMemo(() => {
    return webhookNodes.map((n) => {
      const path = n.data?.webhookPath
        ? String(n.data.webhookPath).replace(/^\//, "")
        : n.id;
      return {
        id: n.id,
        name: (n.data?.label as string) || (n.data?.name as string) || "Webhook Trigger",
        path,
        url: `${API_BASE}/api/webhooks/${workflow.id}/${path}`,
      };
    });
  }, [webhookNodes, workflow.id, API_BASE]);

  const handleCopy = (text: string, type: string) => {
    navigator.clipboard.writeText(text);
    if (type === "secret") {
      setCopiedSecret(true);
      setTimeout(() => setCopiedSecret(false), 2000);
      toast.success("Segredo copiado!");
    } else {
      setCopiedUrl(type);
      setTimeout(() => setCopiedUrl(null), 2000);
      toast.success("URL copiada!");
    }
  };

  const handleRegenerate = () => {
    setShowRegenerateAlert(true);
  };

  const confirmRegenerate = () => {
    startTransition(async () => {
      const res = await regenerateWebhookSecretAction(workflow.id);
      if (res.success) {
        toast.success("Segredo de Webhook regenerado com sucesso.");
        setShowRegenerateAlert(false);
      } else {
        toast.error(res.error || "Erro ao regenerar o segredo.");
        setShowRegenerateAlert(false);
      }
    });
  };


  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[850px] max-h-[90vh] overflow-y-auto p-0 border-none bg-background/95 backdrop-blur-xl shadow-2xl">
        <div className="bg-gradient-to-br from-indigo-500/10 via-purple-500/5 to-transparent p-6 border-b border-border/50">
          <DialogHeader>
            <div className="flex items-center justify-between flex-wrap gap-2">
              <DialogTitle className="flex items-center gap-3 text-xl font-bold">
                <div className="p-2 bg-primary/10 rounded-xl shadow-inner border border-primary/20">
                  <Webhook className="w-6 h-6 text-primary" />
                </div>
                Endpoints & Segurança de Webhook
              </DialogTitle>

              <Button
                variant="outline"
                size="sm"
                onClick={() => setIsDLQOpen(true)}
                className="gap-1.5 text-xs text-destructive border-destructive/30 hover:bg-destructive/10"
              >
                <AlertOctagon className="w-3.5 h-3.5" />
                Fila Morta (DLQ)
              </Button>
            </div>
            <DialogDescription className="text-sm mt-2 opacity-80">
              Utilize as URLs e o segredo de assinatura para acionar a execução deste workflow a partir de sistemas externos com total segurança.
            </DialogDescription>
          </DialogHeader>
        </div>

        <WebhookDLQModal
          workflowId={workflow.id}
          open={isDLQOpen}
          onOpenChange={setIsDLQOpen}
        />

        <div className="grid grid-cols-1 bg-background/50">
          
          {/* Coluna Esquerda: Configurações e URLs */}
          <div className="p-6 space-y-6">

            {/* Não há aqui um "URL do workflow", e é de propósito.
             *
             * Havia, e era o endereço sem caminho — que com dois nós de webhook não identifica
             * nenhum deles. O backend resolvia o empate ficando com a primeira entrada de um map
             * Go, cuja ordem é aleatorizada, por isso o mesmo POST podia bater em nós diferentes
             * entre pedidos. O que está abaixo é o endereço real de cada nó. */}
            {webhookEndpoints.length > 0 && (
              <div className="space-y-3">
                <Label className="text-xs uppercase tracking-wider font-semibold text-muted-foreground flex items-center justify-between">
                  Endpoints
                  <span className="bg-muted text-muted-foreground px-1.5 py-0.5 rounded text-[10px] font-mono font-medium border border-border">{webhookEndpoints.length}</span>
                </Label>
                <div className="space-y-3">
                  {webhookEndpoints.map((item) => (
                    <div key={item.id} className="space-y-2 p-3 rounded-lg border border-border bg-card shadow-xs relative overflow-hidden group">
                      <div className="absolute top-0 left-0 w-0.5 h-full bg-primary/40 group-hover:bg-primary transition-colors" />
                      <div className="flex items-center justify-between pl-2">
                        <span className="font-medium text-xs truncate">{item.name}</span>
                        <span className="font-mono text-[10px] text-muted-foreground bg-muted px-1.5 py-0.5 rounded border border-border">
                          /{item.path}
                        </span>
                      </div>
                      <div className="flex gap-2 pl-2 mt-2">
                        <Input readOnly value={item.url} className="font-mono text-xs h-8 bg-background border-border" />
                        <Button
                          variant="outline"
                          size="icon"
                          onClick={() => handleCopy(item.url, item.url)}
                          className="shrink-0 h-8 w-8 bg-background hover:bg-muted transition-colors"
                        >
                          {copiedUrl === item.url ? <Check className="w-3.5 h-3.5" /> : <Copy className="w-3.5 h-3.5" />}
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <div className="p-4 rounded-lg bg-muted/20 border border-border relative overflow-hidden">
              <div className="flex items-center justify-between mb-3 relative z-10">
                <div className="flex items-center gap-2">
                  <div className="p-1.5 bg-muted rounded-md border border-border">
                    <KeyRound className="w-4 h-4 text-muted-foreground" />
                  </div>
                  <Label className="text-foreground font-medium text-xs uppercase tracking-wider">Segredo (HMAC)</Label>
                </div>
                <Button 
                  variant="outline" 
                  size="sm" 
                  onClick={handleRegenerate}
                  disabled={isPending}
                  className="h-7 text-xs transition-colors"
                >
                  {isPending ? <Loader2 className="w-3 h-3 mr-1.5 animate-spin" /> : <RefreshCw className="w-3 h-3 mr-1.5" />}
                  Regenerar
                </Button>
              </div>
              
              <div className="flex gap-2 relative z-10">
                <div className="relative flex-1 group">
                  <Input
                    readOnly
                    type={showSecret ? "text" : "password"}
                    value={webhookSecret}
                    placeholder={isSecretLoading ? "A carregar..." : "Sem segredo"}
                    className="font-mono text-xs pr-10 bg-background border-border h-9"
                  />
                  <Button
                    variant="ghost"
                    size="icon"
                    className="absolute right-1 top-1 h-7 w-7 text-muted-foreground hover:text-foreground"
                    onClick={() => setShowSecret(!showSecret)}
                  >
                    {showSecret ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                  </Button>
                </div>
                <Button
                  variant="outline"
                  size="icon"
                  onClick={() => handleCopy(webhookSecret, "secret")}
                  disabled={!webhookSecret}
                  className="shrink-0 h-9 w-9 bg-background border-border hover:bg-muted transition-colors"
                >
                  {copiedSecret ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                </Button>
              </div>
            </div>
            <div className="p-4 border border-border bg-muted/20 rounded-lg space-y-3 shadow-xs">
              <div className="space-y-3 text-xs text-muted-foreground leading-relaxed">
                <p>
                  <strong className="text-foreground">Test URL (<code className="text-[10px] font-mono">/api/webhook-test/</code>)</strong><br/>
                  Executa a versão <strong>Draft</strong>. Abra o nó Webhook no canvas: o painel do nó tem o URL de teste, o botão de escuta e o envio de um payload de exemplo.
                </p>
                <div className="h-px w-full bg-border" />
                <p>
                  <strong className="text-foreground">Production URL (<code className="text-[10px] font-mono">/api/webhooks/</code>)</strong><br/>
                  Executa a versão <strong>Publicada</strong>. O editor não precisa de estar aberto.
                </p>
              </div>
            </div>
          </div>
        </div>
      </DialogContent>
      <AlertDialog open={showRegenerateAlert} onOpenChange={setShowRegenerateAlert}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Regenerar Segredo</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja regenerar o segredo? Todos os sistemas externos que enviam webhooks atualmente irão falhar com erro 401 até serem atualizados com o novo segredo.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction onClick={confirmRegenerate} disabled={isPending} className="bg-destructive hover:bg-destructive/90 text-destructive-foreground">
              {isPending ? <Loader2 className="w-4 h-4 animate-spin mr-2" /> : null}
              Regenerar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
