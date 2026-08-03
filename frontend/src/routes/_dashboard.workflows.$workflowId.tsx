import { createFileRoute } from '@tanstack/react-router';
import { WorkflowDetailView } from '@/features/workflows/views/workflow-detail-view';

export const Route = createFileRoute('/_dashboard/workflows/$workflowId')({
  component: WorkflowDetailRoute,
});

function WorkflowDetailRoute() {
  const { workflowId } = Route.useParams();
  return <WorkflowDetailView workflowId={workflowId} />;
}
