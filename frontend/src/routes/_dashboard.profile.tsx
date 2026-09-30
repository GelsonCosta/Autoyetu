import { createFileRoute, getRouteApi } from '@tanstack/react-router';
import { ProfileView } from '@/features/auth/components/profile-view';

/**
 * O portão da conta confirmada, a sessão e o utilizador vêm do layout `_dashboard` — esta rota é
 * filha dele e herda tudo isso. Não repete a verificação.
 */
export const Route = createFileRoute('/_dashboard/profile')({
  component: ProfileRoute,
});

function ProfileRoute() {
  const { user } = getRouteApi('/_dashboard').useRouteContext();
  return <ProfileView user={user} />;
}
