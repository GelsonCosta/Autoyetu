import { createFileRoute } from '@tanstack/react-router';
import { WorkflowsView } from '@/features/workflows/views/workflows-view';

export const Route = createFileRoute('/_dashboard/workflows/')({
  component: WorkflowsView,
});
