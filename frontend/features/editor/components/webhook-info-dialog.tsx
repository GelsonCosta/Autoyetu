"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Webhook, Copy, Check } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Workflow } from "../../workflows/types/workflow.types";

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

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const webhookUrl = `${API_BASE}/api/webhooks/${workflow.id}`;
  
  const curlExample = `curl -X POST ${webhookUrl} \\
  -H "Content-Type: application/json" \\
  -d '{"key": "value"}'`;

  const handleCopy = (text: string, type: "url" | "curl") => {
    navigator.clipboard.writeText(text);
    if (type === "url") {
      setCopiedUrl(true);
      setTimeout(() => setCopiedUrl(false), 2000);
      toast.success("URL copiado!");
    } else {
      setCopiedCurl(true);
      setTimeout(() => setCopiedCurl(false), 2000);
      toast.success("Comando cURL copiado!");
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[550px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Webhook className="w-5 h-5 text-primary" />
            Informação do Webhook
          </DialogTitle>
          <DialogDescription>
            Utilize este URL para acionar a execução deste workflow a partir de sistemas externos.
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
            <p className="text-[11px] text-muted-foreground">
              Faça um pedido POST para este URL para iniciar a execução.
            </p>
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
    </Dialog>
  );
}
