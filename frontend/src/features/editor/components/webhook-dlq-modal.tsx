"use client";

import { useEffect, useState, useTransition } from "react";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  AlertOctagon,
  RotateCcw,
  Trash2,
  Loader2,
  CheckCircle2,
  Clock,
  ChevronDown,
  ChevronUp,
  RefreshCw,
  Search,
} from "lucide-react";
import { toast } from "sonner";
import {
  getWebhookDeadLettersAction,
  reprocessWebhookDeadLetterAction,
  discardWebhookDeadLetterAction,
} from "../../workflows/actions/webhook.actions";

export interface WebhookDeadLetterItem {
  id: string;
  workflow_id: string;
  workspace_id: string;
  method: string;
  headers?: Record<string, any>;
  query_params?: Record<string, any>;
  body?: string;
  error_message: string;
  execution_id?: string;
  status: "PENDING" | "REPROCESSED" | "DISCARDED" | string;
  retry_count: number;
  created_at: string;
  updated_at: string;
}

interface WebhookDLQModalProps {
  workflowId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function WebhookDLQModal({
  workflowId,
  open,
  onOpenChange,
}: WebhookDLQModalProps) {
  const [items, setItems] = useState<WebhookDeadLetterItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [statusFilter, setStatusFilter] = useState<string>("ALL");
  const [expandedItems, setExpandedItems] = useState<Set<string>>(new Set());
  const [activeActionId, setActiveActionId] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();

  const loadDeadLetters = async () => {
    if (!workflowId) return;
    setLoading(true);
    try {
      const res = await getWebhookDeadLettersAction(
        workflowId,
        statusFilter === "ALL" ? undefined : statusFilter
      );
      if (res.success) {
        setItems(res.deadLetters);
      } else {
        toast.error(res.error || "Falha ao carregar fila morta de webhooks");
      }
    } catch (err: any) {
      toast.error(err?.message || "Erro inesperado");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (open) {
      loadDeadLetters();
    }
  }, [open, workflowId, statusFilter]);

  const toggleExpand = (id: string) => {
    setExpandedItems((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const handleReprocess = (id: string) => {
    setActiveActionId(id);
    startTransition(async () => {
      try {
        const res = await reprocessWebhookDeadLetterAction(id);
        if (res.success) {
          toast.success("Webhook reinjetado com sucesso no workflow!");
          loadDeadLetters();
        } else {
          toast.error(res.error || "Falha ao reprocessar webhook");
        }
      } catch (err: any) {
        toast.error(err?.message || "Erro ao reprocessar");
      } finally {
        setActiveActionId(null);
      }
    });
  };

  const handleDiscard = (id: string) => {
    setActiveActionId(id);
    startTransition(async () => {
      try {
        const res = await discardWebhookDeadLetterAction(id);
        if (res.success) {
          toast.success("Webhook descartado com sucesso");
          loadDeadLetters();
        } else {
          toast.error(res.error || "Falha ao descartar webhook");
        }
      } catch (err: any) {
        toast.error(err?.message || "Erro ao descartar");
      } finally {
        setActiveActionId(null);
      }
    });
  };

  const pendingCount = items.filter((i) => i.status === "PENDING").length;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl max-h-[85vh] flex flex-col p-0 gap-0 overflow-hidden">
        <DialogHeader className="p-5 border-b bg-muted/20">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-destructive/10 text-destructive flex items-center justify-center">
                <AlertOctagon className="w-4 h-4" />
              </div>
              <div>
                <DialogTitle className="text-base font-bold flex items-center gap-2">
                  Fila Morta de Webhooks (DLQ)
                  {pendingCount > 0 && (
                    <Badge variant="destructive" className="text-xs px-2 py-0">
                      {pendingCount} Pendente{pendingCount !== 1 ? "s" : ""}
                    </Badge>
                  )}
                </DialogTitle>
                <DialogDescription className="text-xs mt-0.5">
                  Requisições de webhooks recebidas que falharam por indisponibilidade, timeout ou saturação da fila.
                </DialogDescription>
              </div>
            </div>

            <Button
              variant="outline"
              size="sm"
              onClick={loadDeadLetters}
              disabled={loading}
              className="h-8 gap-1 text-xs"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin" : ""}`} />
              Atualizar
            </Button>
          </div>

          {/* Filtros de Status */}
          <div className="flex items-center gap-1.5 mt-4">
            {["ALL", "PENDING", "REPROCESSED", "DISCARDED"].map((status) => (
              <button
                key={status}
                type="button"
                onClick={() => setStatusFilter(status)}
                className={`text-xs px-3 py-1 rounded-full font-medium transition-colors ${
                  statusFilter === status
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted hover:bg-muted/80 text-muted-foreground"
                }`}
              >
                {status === "ALL" && "Todos"}
                {status === "PENDING" && "Pendentes"}
                {status === "REPROCESSED" && "Reprocessados"}
                {status === "DISCARDED" && "Descartados"}
              </button>
            ))}
          </div>
        </DialogHeader>

        {/* Lista de Registros Retidos */}
        <div className="flex-1 overflow-y-auto p-5 space-y-3">
          {loading && items.length === 0 ? (
            <div className="p-12 text-center text-sm text-muted-foreground flex flex-col items-center gap-2">
              <Loader2 className="w-6 h-6 animate-spin text-primary" />
              A carregar eventos da fila morta...
            </div>
          ) : items.length === 0 ? (
            <div className="p-12 text-center border border-dashed rounded-lg bg-muted/10 text-muted-foreground">
              <CheckCircle2 className="w-8 h-8 mx-auto text-emerald-500 mb-2 opacity-80" />
              <p className="font-semibold text-foreground text-sm">Nenhum webhook retido</p>
              <p className="text-xs text-muted-foreground mt-1">
                Todas as requisições enviadas para este workflow foram processadas ou não há falhas registradas.
              </p>
            </div>
          ) : (
            items.map((item) => {
              const isExpanded = expandedItems.has(item.id);
              const isItemPending = activeActionId === item.id && isPending;

              return (
                <div
                  key={item.id}
                  className="border rounded-lg bg-card overflow-hidden transition-all shadow-xs hover:border-border/80"
                >
                  {/* Header do Item */}
                  <div className="p-3.5 flex items-center justify-between gap-3 bg-muted/20">
                    <div className="flex items-center gap-2.5 min-w-0 flex-1">
                      <span className="font-mono text-xs font-semibold px-1.5 py-0.5 rounded bg-muted border border-border text-foreground">
                        {item.method}
                      </span>

                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-mono text-xs text-muted-foreground truncate">
                            ID: {item.id.substring(0, 8)}...
                          </span>
                          <span className="text-[11px] text-muted-foreground">
                            {new Date(item.created_at).toLocaleString("pt-PT")}
                          </span>
                        </div>
                        <p className="text-xs text-destructive font-medium truncate mt-0.5" title={item.error_message}>
                          {item.error_message}
                        </p>
                      </div>
                    </div>

                    <div className="flex items-center gap-2 shrink-0">
                      <span
                        className={`text-[10px] font-mono font-medium uppercase px-1.5 py-0.5 rounded border ${
                          item.status === "PENDING"
                            ? "bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20"
                            : item.status === "REPROCESSED"
                            ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20"
                            : "bg-muted text-muted-foreground border-border"
                        }`}
                      >
                        {item.status}
                      </span>

                      {item.status === "PENDING" && (
                        <div className="flex items-center gap-1.5 ml-2">
                          <Button
                            size="sm"
                            variant="outline"
                            disabled={isItemPending}
                            onClick={() => handleReprocess(item.id)}
                            className="h-7 px-2.5 text-xs gap-1 border-primary/40 text-primary hover:bg-primary/10"
                          >
                            {isItemPending ? (
                              <Loader2 className="w-3.5 h-3.5 animate-spin" />
                            ) : (
                              <RotateCcw className="w-3.5 h-3.5" />
                            )}
                            Reprocessar
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            disabled={isItemPending}
                            onClick={() => handleDiscard(item.id)}
                            className="h-7 px-2 text-xs text-destructive hover:bg-destructive/10"
                            title="Descartar"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </Button>
                        </div>
                      )}

                      <button
                        type="button"
                        onClick={() => toggleExpand(item.id)}
                        className="p-1 rounded hover:bg-muted text-muted-foreground ml-1"
                      >
                        {isExpanded ? (
                          <ChevronUp className="w-4 h-4" />
                        ) : (
                          <ChevronDown className="w-4 h-4" />
                        )}
                      </button>
                    </div>
                  </div>

                  {/* Detalhes do Payload Retido */}
                  {isExpanded && (
                    <div className="p-4 border-t space-y-3 bg-background text-xs">
                      {item.execution_id && (
                        <div>
                          <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                            Execução Gerada:
                          </span>
                          <span className="font-mono text-xs text-primary">
                            {item.execution_id}
                          </span>
                        </div>
                      )}

                      {item.headers && Object.keys(item.headers).length > 0 && (
                        <div>
                          <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                            Cabeçalhos HTTP (Headers):
                          </span>
                          <pre className="p-2.5 bg-muted/40 rounded border font-mono text-[11px] overflow-x-auto max-h-36">
                            {JSON.stringify(item.headers, null, 2)}
                          </pre>
                        </div>
                      )}

                      {item.query_params && Object.keys(item.query_params).length > 0 && (
                        <div>
                          <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                            Parâmetros de URL (Query):
                          </span>
                          <pre className="p-2.5 bg-muted/40 rounded border font-mono text-[11px] overflow-x-auto max-h-28">
                            {JSON.stringify(item.query_params, null, 2)}
                          </pre>
                        </div>
                      )}

                      <div>
                        <span className="text-[10px] uppercase font-bold text-muted-foreground block mb-1">
                          Corpo da Requisição (Payload Body):
                        </span>
                        <pre className="p-2.5 bg-muted/40 rounded border font-mono text-[11px] overflow-x-auto max-h-48">
                          {item.body || "(corpo vazio)"}
                        </pre>
                      </div>
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
