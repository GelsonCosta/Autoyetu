import { createFileRoute, redirect, getRouteApi } from '@tanstack/react-router';
import { checkAuth } from '@/lib/session';
import { VerifyPendingView } from '@/features/auth/components/verify-pending-view';

/**
 * Rota de topo de propósito.
 *
 * Debaixo de `_auth` herdaria a guarda que manda quem tem sessão para /dashboard — e quem chega
 * aqui TEM sessão, só não tem a conta confirmada, portanto seria inalcançável. Debaixo de
 * `_dashboard` herdaria o portão que a manda para aqui, e ficava em ciclo.
 */
export const Route = createFileRoute('/verify-pending')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (!user) {
      throw redirect({ to: '/login' });
    }
    if (user.email_verified) {
      throw redirect({ to: '/dashboard' });
    }
    return { user };
  },
  component: VerifyPendingRoute,
});

function VerifyPendingRoute() {
  const { user } = getRouteApi('/verify-pending').useRouteContext();
  return <VerifyPendingView email={user.email} />;
}
