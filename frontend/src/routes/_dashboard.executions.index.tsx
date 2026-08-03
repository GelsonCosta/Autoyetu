import { createFileRoute } from '@tanstack/react-router';
import { ExecutionsView } from '@/features/executions/views/executions-view';

export const Route = createFileRoute('/_dashboard/executions/')({
  component: ExecutionsView,
});
