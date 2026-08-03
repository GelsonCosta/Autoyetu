import { createFileRoute } from '@tanstack/react-router';
import { CustomNodesView } from '@/features/custom-nodes/views/custom-nodes-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/')({
  component: CustomNodesView,
});
