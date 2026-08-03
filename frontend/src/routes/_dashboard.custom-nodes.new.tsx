import { createFileRoute } from '@tanstack/react-router';
import { NewCustomNodeView } from '@/features/custom-nodes/views/new-custom-node-view';

export const Route = createFileRoute('/_dashboard/custom-nodes/new')({
  component: NewCustomNodeView,
});
