"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2, RefreshCw, Webhook, Clock } from "lucide-react";
import {
  useExecuteWorkflow,
  useUpdateWorkflow,
  useTestWebhook,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom, activeExecutionIdAtom, editorModeAtom } from "../store/atoms";
import { useState, useMemo } from "react";

interface ExecuteWorkflowButtonProps {
  workflowId: string;
  disabled?: boolean;
  disabledReason?: string;
}

export const ExecuteWorkflowButton = ({
  workflowId,
  disabled = false,
  disabledReason,
}: ExecuteWorkflowButtonProps) => {
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const executeWorkflow = useExecuteWorkflow();
  const testWebhook = useTestWebhook();
  const saveWorkflow = useUpdateWorkflow();
  const [showTooltip, setShowTooltip] = useState(false);

  // Identifica o tipo de trigger conectado no workflow
  const triggerType = useMemo(() => {
    const triggerNode = nodes.find(
      (node) =>
        node.type === "MANUAL_TRIGGER" ||
        node.type === "WEBHOOK_TRIGGER" ||
        node.type === "POLLING_TRIGGER" ||
        node.type === "CRON_TRIGGER" ||
        (node.type && node.type.includes("TRIGGER")),
    );
    return triggerNode?.type || "MANUAL_TRIGGER";
  }, [nodes]);

  const buttonConfig = useMemo(() => {
    switch (triggerType) {
      case "POLLING_TRIGGER":
        return {
          label: "Buscar Dados Agora",
          icon: RefreshCw,
          isTest: true,
          mode: "polling",
        };
      case "WEBHOOK_TRIGGER":
        return {
          label: "Escutar Webhook",
          icon: Webhook,
          isTest: true,
          mode: "webhook",
        };
      case "CRON_TRIGGER":
        return {
          label: "Executar Uma Vez",
          icon: Clock,
          isTest: true,
          mode: "cron",
        };
      default:
        return {
          label: "Executar Workflow",
          icon: Play,
          isTest: false,
          mode: "manual",
        };
    }
  }, [triggerType]);

  const handleExecute = async () => {
    if (disabled) return;

    const currentNodes = editor?.getNodes() || nodes;
    const currentEdges = editor?.getEdges() || edges;

    // Auto-save antes de executar
    try {
      await saveWorkflow.mutateAsync({
        id: workflowId,
        nodes: currentNodes,
        edges: currentEdges,
      });
    } catch {
      return;
    }

    try {
      let res: any;
      if (buttonConfig.mode === "webhook") {
        res = await testWebhook.mutateAsync({ id: workflowId });
      } else {
        res = await executeWorkflow.mutateAsync({
          id: workflowId,
          options: { test: buttonConfig.isTest },
        });
      }

      if (res?.execution_id) {
        setActiveExecutionId(res.execution_id);
        setEditorMode("EXECUTION_MODE");
      }
    } catch (err) {
      console.error("Falha ao iniciar teste:", err);
    }
  };

  const isPending =
    executeWorkflow.isPending || testWebhook.isPending || saveWorkflow.isPending;
  const IconComponent = buttonConfig.icon;

  return (
    <div className="relative">
      <Button
        size="sm"
        variant="outline"
        onClick={handleExecute}
        onMouseEnter={() => disabled && setShowTooltip(true)}
        onMouseLeave={() => setShowTooltip(false)}
        disabled={disabled || isPending}
        className="cursor-pointer border-emerald-500/30 text-emerald-600 hover:bg-emerald-500/10 hover:text-emerald-700 disabled:opacity-50 disabled:cursor-not-allowed disabled:border-muted-foreground/30 disabled:text-muted-foreground disabled:hover:bg-transparent"
      >
        {isPending ? (
          <Loader2 className="size-4 animate-spin" />
        ) : (
          <IconComponent className="size-4 fill-emerald-600/20 text-emerald-600 disabled:fill-muted-foreground" />
        )}
        {buttonConfig.label}
      </Button>
      {disabled && showTooltip && disabledReason && (
        <div className="absolute top-full mt-2 left-1/2 -translate-x-1/2 px-3 py-2 bg-popover border border-border rounded-lg shadow-lg text-xs text-muted-foreground whitespace-nowrap z-50">
          {disabledReason}
          <div className="absolute -top-1 left-1/2 -translate-x-1/2 w-2 h-2 bg-popover border-l border-t border-border rotate-45" />
        </div>
      )}
    </div>
  );
};
