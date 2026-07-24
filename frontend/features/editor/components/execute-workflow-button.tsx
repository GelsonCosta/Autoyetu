"use client";

import { Button } from "@/components/ui/button";
import { Play, Loader2 } from "lucide-react";
import { useExecuteWorkflow } from "@/features/workflows/hooks/use-workflows";

export const ExecuteWorkflowButton = ({
  workflowId,
}: {
  workflowId: string;
}) => {
  const executeWorkflow = useExecuteWorkflow();

  const handleExecute = () => {
    executeWorkflow.mutate({ id: workflowId });
  };

  return (
    <Button
      size="sm"
      variant="outline"
      onClick={handleExecute}
      disabled={executeWorkflow.isPending}
      className="cursor-pointer border-emerald-500/30 text-emerald-600 hover:bg-emerald-500/10 hover:text-emerald-700"
    >
      {executeWorkflow.isPending ? (
        <Loader2 className="size-4 animate-spin" />
      ) : (
        <Play className="size-4 fill-emerald-600" />
      )}
      Executar
    </Button>
  );
};
