import { createFileRoute } from '@tanstack/react-router';
import { ExecutionDetailView } from '@/features/executions/views/execution-detail-view';

export const Route = createFileRoute('/_dashboard/executions/$id')({
  component: ExecutionDetailRoute,
});

function ExecutionDetailRoute() {
  const { id } = Route.useParams();
  return <ExecutionDetailView id={id} />;
}
