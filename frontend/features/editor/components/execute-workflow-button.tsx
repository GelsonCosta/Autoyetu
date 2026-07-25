"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2 } from "lucide-react";
import {
  useExecuteWorkflow,
  useUpdateWorkflow,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
import { useState } from "react";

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
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();
  const [showTooltip, setShowTooltip] = useState(false);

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
      // Se o save falhar, não executa
      return;
    }

    executeWorkflow.mutate({ id: workflowId });
  };

  const isPending = executeWorkflow.isPending || saveWorkflow.isPending;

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
          <Play className="size-4 fill-emerald-600 disabled:fill-muted-foreground" />
        )}
        Executar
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
