import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { DashboardLayout } from '@/components/layout/dashboard-layout';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/_dashboard')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (!user) {
      throw redirect({ to: '/login' });
    }
    // O portão do painel. O servidor recusa na mesma (middleware.RequireVerified) — isto existe
    // para a pessoa ver uma explicação em vez de um 403 seco na primeira chamada à API.
    //
    // O destino é uma rota de topo, não um filho deste layout: um filho herdaria esta mesma
    // guarda e ficava num ciclo de redireccionamentos.
    if (!user.email_verified) {
      throw redirect({ to: '/verify-pending' });
    }
    return { user };
  },
  component: () => (
    <DashboardLayout>
      <Outlet />
    </DashboardLayout>
  ),
});
