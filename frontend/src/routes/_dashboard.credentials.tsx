import { createFileRoute } from '@tanstack/react-router';
import { CredentialsView } from '@/features/credentials/views/credentials-view';

export const Route = createFileRoute('/_dashboard/credentials')({
  component: CredentialsView,
});
