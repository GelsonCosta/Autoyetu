import { Button } from "@/components/ui/button";

import { FlaskConicalIcon } from "lucide-react";

export const ExecuteWorkflowButton = ({
  workflowId,
}: {
  workflowId: string;
}) => {
  const handleExecute = () => {
    //executeWorkflow.mutate({ id: workflowId });
  };

  return (
    <Button size="lg" onClick={handleExecute} disabled={false}>
      <FlaskConicalIcon className="size-4" />
      Execute workflow
    </Button>
  );
};
