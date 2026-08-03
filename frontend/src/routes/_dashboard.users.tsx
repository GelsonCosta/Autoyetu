import { createFileRoute } from '@tanstack/react-router';
import { UsersView } from '@/features/users/views/users-view';

export const Route = createFileRoute('/_dashboard/users')({
  component: UsersView,
});
