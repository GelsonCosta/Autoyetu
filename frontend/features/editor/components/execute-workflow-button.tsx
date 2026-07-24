"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2 } from "lucide-react";
import {
  useExecuteWorkflow,
  useUpdateWorkflow,
} from "@/features/workflows/hooks/use-workflows";
import { useAtomValue } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";

export const ExecuteWorkflowButton = ({
  workflowId,
}: {
  workflowId: string;
}) => {
  const editor = useAtomValue(editorAtom);
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const executeWorkflow = useExecuteWorkflow();
  const saveWorkflow = useUpdateWorkflow();

  const handleExecute = async () => {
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
    <Button
      size="sm"
      variant="outline"
      onClick={handleExecute}
      disabled={isPending}
      className="cursor-pointer border-emerald-500/30 text-emerald-600 hover:bg-emerald-500/10 hover:text-emerald-700"
    >
      {isPending ? (
        <Loader2 className="size-4 animate-spin" />
      ) : (
        <Play className="size-4 fill-emerald-600" />
      )}
      Executar
    </Button>
  );
};
