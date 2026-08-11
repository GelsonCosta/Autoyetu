"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Field,
  FieldDescription,
  FieldLabel,
} from "@/components/ui/field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { CopyIcon, CheckIcon, ShieldCheck, ShieldAlert, Play, Loader2 } from "lucide-react";
import { useState, useTransition } from "react";
import { useParams } from "@tanstack/react-router";
import { toast } from "sonner";
import { testWebhookAction } from "@/features/workflows/actions/workflow.actions";
import { useSetAtom } from "jotai";
import { activeExecutionIdAtom, editorModeAtom } from "@/features/editor/store/atoms";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowId?: string;
  nodeData?: Record<string, any>;
}

export const WebhookTriggerDialog = ({
  open,
  onOpenChange,
  workflowId,
  nodeData,
}: Props) => {
  const [copied, setCopied] = useState(false);
  const [testPayload, setTestPayload] = useState('{\n  "event": "test_webhook",\n  "message": "Mensagem de teste do editor"\n}');
  const [isTesting, startTestTransition] = useTransition();

  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const routeParams = useParams({ strict: false }) as { id?: string };
  const effectiveWorkflowId =
    workflowId && !workflowId.startsWith("node") && workflowId.length > 20
      ? workflowId
      : routeParams.id || "";

  const customPath = nodeData?.webhookPath
    ? `/${String(nodeData.webhookPath).replace(/^\//, "")}`
    : "";
  const webhookUrl = `${API_BASE_URL}/api/webhooks/${effectiveWorkflowId}${customPath}`;

  const requireSignature = nodeData?.requireSignature !== false;

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(webhookUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
      toast.success("URL do Webhook copiada!");
    } catch {
      // Fallback
    }
  };

  const handleTestWebhook = () => {
    if (!effectiveWorkflowId) {
      toast.error("ID do workflow inválido.");
      return;
    }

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
      const res = await testWebhookAction(effectiveWorkflowId, parsedBody);
      if (res.success && res.data) {
        toast.success("Webhook de teste disparado com sucesso!");
        if (res.data.execution_id) {
          setActiveExecutionId(res.data.execution_id);
          setEditorMode("EXECUTION_MODE");
        }
      } else {
        toast.error(res.error || "Erro ao disparar webhook de teste");
      }
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-[650px] max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center justify-between gap-2">
            <span>Webhook Trigger</span>
            {requireSignature ? (
              <span className="inline-flex items-center gap-1 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-amber-500/10 text-amber-600 border border-amber-500/20">
                <ShieldCheck className="w-3.5 h-3.5" /> Assinatura HMAC Ativa
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-emerald-500/10 text-emerald-600 border border-emerald-500/20">
                <ShieldAlert className="w-3.5 h-3.5" /> Sem Assinatura (Público)
              </span>
            )}
          </DialogTitle>
          <DialogDescription>
            Configure o endpoint HTTP para acionar este workflow externamente.
          </DialogDescription>
        </DialogHeader>

        <div className="mt-4 space-y-5">
          <Field>
            <FieldLabel>Webhook URL</FieldLabel>
            <div className="flex gap-2 items-start">
              <div className="flex-1 min-w-0 p-2.5 bg-muted rounded-lg border font-mono text-xs break-all select-all">
                {webhookUrl}
              </div>
              <Button
                type="button"
                variant="outline"
                size="icon"
                onClick={handleCopy}
                className="shrink-0"
              >
                {copied ? (
                  <CheckIcon className="h-4 w-4 text-emerald-500" />
                ) : (
                  <CopyIcon className="h-4 w-4" />
                )}
              </Button>
            </div>
            <FieldDescription>
              {customPath
                ? `Endpoint personalizado para o nó "${nodeData?.name || "Webhook"}".`
                : "URL padrão do webhook deste workflow."}
            </FieldDescription>
          </Field>

          <div className="p-4 bg-muted/40 border rounded-lg text-sm space-y-2">
            <p className="font-semibold text-xs">Variáveis injetadas no contexto:</p>
            <ul className="text-muted-foreground text-xs space-y-1 font-mono">
              <li><code>{"{{webhook.method}}"}</code> - Método HTTP da requisição (ex: POST)</li>
              <li><code>{"{{webhook.headers}}"}</code> - Objeto com os cabeçalhos recebidos</li>
              <li><code>{"{{webhook.body}}"}</code> - Corpo do payload (JSON/Text/Form)</li>
              <li><code>{"{{webhook.path}}"}</code> - Caminho relativo da requisição</li>
            </ul>
          </div>

          <div className="p-4 bg-muted/40 border rounded-lg text-sm space-y-3">
            <p className="font-semibold text-xs">Exemplo de Chamada (cURL):</p>
            <pre className="text-xs text-muted-foreground font-mono overflow-x-auto whitespace-pre-wrap break-all p-3 bg-card border rounded">
{`curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
${requireSignature ? '  -H "X-Autoyetu-Signature: <hmac-sha256-signature>" \\\n' : ''}  -d '${testPayload.replace(/\n/g, "")}'`}
            </pre>
          </div>

          {/* Secção de Teste do Webhook */}
          <div className="p-4 border border-blue-500/20 bg-blue-500/5 rounded-lg space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-blue-600">Disparar Teste no Editor</span>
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
              Simule um envio de webhook com este payload para ver a animação de nós no editor.
            </p>
            <Textarea
              value={testPayload}
              onChange={(e) => setTestPayload(e.target.value)}
              className="font-mono text-xs h-24 bg-card"
              placeholder="Digite o payload JSON de teste..."
            />
          </div>
        </div>

        <DialogFooter className="mt-6">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
