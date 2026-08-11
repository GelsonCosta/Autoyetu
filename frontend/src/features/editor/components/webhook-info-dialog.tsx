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
import { Textarea } from "@/components/ui/textarea";
import { Webhook, Copy, Check, Eye, EyeOff, KeyRound, Loader2, RefreshCw, Play } from "lucide-react";
import { useState, useTransition, useMemo } from "react";
import { toast } from "sonner";
import { useAtomValue, useSetAtom } from "jotai";
import { nodesAtom, activeExecutionIdAtom, editorModeAtom } from "../store/atoms";
import { Workflow } from "../../workflows/types/workflow.types";
import { regenerateWebhookSecretAction } from "../../workflows/actions/webhook.actions";
import { testWebhookAction } from "../../workflows/actions/workflow.actions";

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
  const [copiedCurl, setCopiedCurl] = useState(false);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [showSecret, setShowSecret] = useState(false);
  const [showRegenerateAlert, setShowRegenerateAlert] = useState(false);
  const [isPending, startTransition] = useTransition();
  const [testPayload, setTestPayload] = useState('{\n  "event": "test_webhook",\n  "data": { "sample": true }\n}');
  const [isTesting, startTestTransition] = useTransition();

  const nodes = useAtomValue(nodesAtom);
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const defaultWebhookUrl = `${API_BASE}/api/webhooks/${workflow.id}`;

  const webhookSecret = (workflow as any).webhook_secret || workflow.webhook_secret || "N/A";

  const webhookNodes = useMemo(() => {
    return nodes.filter((n) => n.type === "WEBHOOK_TRIGGER");
  }, [nodes]);

  const customWebhookUrls = useMemo(() => {
    return webhookNodes.map((n) => {
      const path = n.data?.webhookPath ? String(n.data.webhookPath).replace(/^\//, "") : "";
      return {
        id: n.id,
        name: (n.data?.name as string) || "Webhook Trigger",
        path,
        url: path ? `${API_BASE}/api/webhooks/${workflow.id}/${path}` : defaultWebhookUrl,
        requireSignature: n.data?.requireSignature !== false,
      };
    });
  }, [webhookNodes, workflow.id, API_BASE, defaultWebhookUrl]);

  const curlExample = `curl -X POST ${defaultWebhookUrl} \\
  -H "Content-Type: application/json" \\
  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\
  -d '${testPayload.replace(/\n/g, "")}'`;

  const handleCopy = (text: string, type: "curl" | "secret" | string) => {
    navigator.clipboard.writeText(text);
    if (type === "secret") {
      setCopiedSecret(true);
      setTimeout(() => setCopiedSecret(false), 2000);
      toast.success("Segredo copiado!");
    } else if (type === "curl") {
      setCopiedCurl(true);
      setTimeout(() => setCopiedCurl(false), 2000);
      toast.success("Comando cURL copiado!");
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

  const handleTestWebhook = () => {
    let parsedBody: any = { test: true };
    try {
      if (testPayload.trim()) {
        parsedBody = JSON.parse(testPayload);
      }
    } catch {
      toast.error("Payload JSON inválido. Por favor corrija a sintaxe.");
      return;
    }

    startTestTransition(async () => {
      const res = await testWebhookAction(workflow.id, parsedBody);
      if (res.success && res.data) {
        toast.success("Webhook de teste disparado com sucesso!");
        if (res.data.execution_id) {
          setActiveExecutionId(res.data.execution_id);
          setEditorMode("EXECUTION_MODE");
          onOpenChange(false);
        }
      } else {
        toast.error(res.error || "Erro ao disparar webhook de teste");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[650px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Webhook className="w-5 h-5 text-primary" />
            Endpoints & Segurança de Webhook
          </DialogTitle>
          <DialogDescription>
            Utilize as URLs e o segredo de assinatura para acionar a execução deste workflow a partir de sistemas externos com total segurança.
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6 py-4">
          <div className="space-y-3">
            <Label className="font-bold text-sm">Default Webhook URL</Label>
            <div className="flex gap-2">
              <Input readOnly value={defaultWebhookUrl} className="font-mono text-xs bg-muted/50" />
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(defaultWebhookUrl, defaultWebhookUrl)}
                className="shrink-0"
              >
                {copiedUrl === defaultWebhookUrl ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
          </div>

          {customWebhookUrls.length > 0 && (
            <div className="space-y-3 p-4 border rounded-lg bg-muted/30">
              <Label className="font-bold text-xs">Endpoints de Webhook no Workflow ({customWebhookUrls.length})</Label>
              <div className="space-y-2">
                {customWebhookUrls.map((item) => (
                  <div key={item.id} className="space-y-1 bg-card p-2.5 rounded border">
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-semibold">{item.name}</span>
                      <span className="font-mono text-[10px] text-muted-foreground">
                        {item.path ? `Path: /${item.path}` : "Default Path"}
                      </span>
                    </div>
                    <div className="flex gap-2 mt-1">
                      <Input readOnly value={item.url} className="font-mono text-xs h-7 bg-muted/50" />
                      <Button
                        variant="outline"
                        size="icon"
                        onClick={() => handleCopy(item.url, item.url)}
                        className="shrink-0 h-7 w-7"
                      >
                        {copiedUrl === item.url ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          <div className="p-4 border rounded-lg bg-amber-500/5 space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <KeyRound className="w-4 h-4 text-amber-600" />
                <Label className="text-amber-700 font-bold">Segredo de Assinatura (HMAC)</Label>
              </div>
              <Button 
                variant="outline" 
                size="sm" 
                onClick={handleRegenerate}
                disabled={isPending}
                className="h-7 text-xs border-amber-200 hover:bg-amber-100 text-amber-700"
              >
                {isPending ? <Loader2 className="w-3 h-3 mr-1 animate-spin" /> : <RefreshCw className="w-3 h-3 mr-1" />}
                Regenerar
              </Button>
            </div>
            
            <div className="flex gap-2">
              <div className="relative flex-1">
                <Input 
                  readOnly 
                  type={showSecret ? "text" : "password"}
                  value={webhookSecret} 
                  className="font-mono text-xs pr-10" 
                />
                <Button
                  variant="ghost"
                  size="icon"
                  className="absolute right-1 top-1 h-7 w-7 text-muted-foreground"
                  onClick={() => setShowSecret(!showSecret)}
                >
                  {showSecret ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                </Button>
              </div>
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(webhookSecret, "secret")}
                className="shrink-0"
              >
                {copiedSecret ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
            
            <div className="text-xs text-amber-700/80 space-y-2">
              <p>
                <strong>Assinatura Obrigatória:</strong> Os pedidos que exigem validação devem incluir o cabeçalho <code>X-Autoyetu-Signature</code> contendo o hash <strong>HMAC-SHA256</strong> (hex) do raw body.
              </p>
            </div>
          </div>

          {/* Test Trigger Section */}
          <div className="p-4 border border-blue-500/20 bg-blue-500/5 rounded-lg space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-blue-600">Testar Webhook no Editor</span>
              <Button
                type="button"
                size="sm"
                onClick={handleTestWebhook}
                disabled={isTesting}
                className="bg-blue-600 hover:bg-blue-700 text-white text-xs h-8"
              >
                {isTesting ? (
                  <Loader2 className="w-3.5 h-3.5 mr-1.5 animate-spin" />
                ) : (
                  <Play className="w-3.5 h-3.5 mr-1.5" />
                )}
                Enviar Payload de Teste
              </Button>
            </div>
            <p className="text-xs text-muted-foreground">
              Dispare um evento de teste direto do editor para validar a execução do workflow e inspecionar a resposta em tempo real.
            </p>
            <Textarea
              value={testPayload}
              onChange={(e) => setTestPayload(e.target.value)}
              className="font-mono text-xs h-24 bg-card"
              placeholder="Digite o payload JSON de teste..."
            />
          </div>

          <div className="space-y-2">
            <Label>Exemplo (cURL)</Label>
            <div className="relative">
              <pre className="bg-muted p-4 rounded-lg font-mono text-xs overflow-x-auto text-muted-foreground border">
                {curlExample}
              </pre>
              <Button
                variant="ghost"
                size="icon"
                onClick={() => handleCopy(curlExample, "curl")}
                className="absolute top-2 right-2 h-7 w-7 bg-background/50 hover:bg-background shadow-xs"
              >
                {copiedCurl ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
              </Button>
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
