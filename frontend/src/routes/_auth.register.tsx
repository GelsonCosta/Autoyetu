import { createFileRoute } from '@tanstack/react-router';
import { RegisterView } from '@/features/auth/views/register-view';

export const Route = createFileRoute('/_auth/register')({
  component: RegisterView,
});
