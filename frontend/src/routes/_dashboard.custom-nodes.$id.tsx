import { createFileRoute } from '@tanstack/react-router';
import { EditCustomNodeView } from '@/features/custom-nodes/views/edit-custom-node-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/$id')({
  component: EditCustomNodeRoute,
});

function EditCustomNodeRoute() {
  const { id } = Route.useParams();
  return <EditCustomNodeView id={id} />;
}
