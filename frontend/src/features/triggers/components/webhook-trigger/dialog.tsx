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
import { CopyIcon, CheckIcon } from "lucide-react";
import { useState } from "react";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workflowId: string;
}

export const WebhookTriggerDialog = ({
  open,
  onOpenChange,
  workflowId,
}: Props) => {
  const [copied, setCopied] = useState(false);

  const webhookUrl = `${API_BASE_URL}/api/webhooks/${workflowId}`;

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(webhookUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Webhook Trigger</DialogTitle>
          <DialogDescription>
            Configure o webhook para acionar este workflow externamente.
          </DialogDescription>
        </DialogHeader>

        <div className="mt-4 space-y-4">
          <Field>
            <FieldLabel>Webhook URL</FieldLabel>
            <div className="flex gap-2 items-start">
              <div className="flex-1 min-w-0 p-2 bg-muted rounded border font-mono text-xs break-all">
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
              Envie uma requisição POST para esta URL para acionar o workflow.
            </FieldDescription>
          </Field>

          <div className="p-4 bg-muted/50 rounded-lg text-sm space-y-2">
            <p className="font-medium">Dados disponíveis no workflow:</p>
            <ul className="text-muted-foreground text-xs space-y-1 font-mono">
              <li>{"{{webhook.method}}"} - Método HTTP</li>
              <li>{"{{webhook.headers}}"} - Headers da requisição</li>
              <li>{"{{webhook.body}}"} - Body da requisição</li>
            </ul>
          </div>

          <div className="p-4 bg-muted/50 rounded-lg text-sm">
            <p className="font-medium mb-2">Exemplo de uso:</p>
            <pre className="text-xs text-muted-foreground font-mono overflow-x-auto whitespace-pre-wrap break-all">
{`curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
  -d '{"key": "value"}'`}
            </pre>
          </div>
        </div>

        <DialogFooter className="mt-6">
          <Button type="button" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
