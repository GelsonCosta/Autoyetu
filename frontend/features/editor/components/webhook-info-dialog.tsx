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
import { Webhook, Copy, Check, Eye, EyeOff, KeyRound, Loader2, RefreshCw } from "lucide-react";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Workflow } from "../../workflows/types/workflow.types";
import { regenerateWebhookSecretAction } from "../../workflows/actions/webhook.actions";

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
  const [copiedUrl, setCopiedUrl] = useState(false);
  const [copiedCurl, setCopiedCurl] = useState(false);
  const [copiedSecret, setCopiedSecret] = useState(false);
  const [showSecret, setShowSecret] = useState(false);
  const [showRegenerateAlert, setShowRegenerateAlert] = useState(false);
  const [isPending, startTransition] = useTransition();

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const webhookUrl = `${API_BASE}/api/webhooks/${workflow.id}`;
  
  // O tipo de workflow deve conter webhook_secret, mas se não vier usamos fallback
  const webhookSecret = (workflow as any).webhook_secret || "N/A";
  
  const curlExample = `curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\
  -d '{"key": "value"}'`;

  const handleCopy = (text: string, type: "url" | "curl" | "secret") => {
    navigator.clipboard.writeText(text);
    if (type === "url") {
      setCopiedUrl(true);
      setTimeout(() => setCopiedUrl(false), 2000);
      toast.success("URL copiado!");
    } else if (type === "secret") {
      setCopiedSecret(true);
      setTimeout(() => setCopiedSecret(false), 2000);
      toast.success("Segredo copiado!");
    } else {
      setCopiedCurl(true);
      setTimeout(() => setCopiedCurl(false), 2000);
      toast.success("Comando cURL copiado!");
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
      <DialogContent className="sm:max-w-[650px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Webhook className="w-5 h-5 text-primary" />
            Informação e Segurança do Webhook
          </DialogTitle>
          <DialogDescription>
            Utilize este URL e o segredo de assinatura para acionar a execução deste workflow a partir de sistemas externos com segurança.
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6 py-4">
          <div className="space-y-2">
            <Label>Webhook URL</Label>
            <div className="flex gap-2">
              <Input readOnly value={webhookUrl} className="font-mono text-xs bg-muted/50" />
              <Button
                variant="outline"
                size="icon"
                onClick={() => handleCopy(webhookUrl, "url")}
                className="shrink-0"
              >
                {copiedUrl ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </Button>
            </div>
          </div>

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
                <strong>Importante:</strong> Os pedidos para este webhook irão falhar com <code>401 Unauthorized</code> se não incluírem o cabeçalho <code>X-Autoyetu-Signature</code>.
              </p>
              <p>
                A assinatura deve ser um hash <strong>HMAC-SHA256</strong> do raw body do pedido, utilizando o segredo acima como chave, codificado em formato <strong>hexadecimal</strong>.
              </p>
            </div>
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
          
          <div className="space-y-2">
            <Label>Exemplo NodeJS (Assinatura HMAC)</Label>
            <div className="relative">
              <pre className="bg-muted p-4 rounded-lg font-mono text-xs overflow-x-auto text-muted-foreground border">
{`const crypto = require('crypto');

const payload = JSON.stringify({ key: "value" });
const secret = "${showSecret ? webhookSecret : 'SEU_SEGREDO_AQUI'}";

const signature = crypto
  .createHmac('sha256', secret)
  .update(payload)
  .digest('hex');

console.log("X-Autoyetu-Signature:", signature);`}
              </pre>
            </div>
          </div>

        </div>
      </DialogContent>
      <AlertDialog open={showRegenerateAlert} onOpenChange={setShowRegenerateAlert}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Regenerar Segredo</AlertDialogTitle>
            <AlertDialogDescription>
              Tem a certeza que deseja regenerar o segredo? Todos os sistemas que enviam webhooks atualmente irão falhar com erro 401 até serem atualizados.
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
