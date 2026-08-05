import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { DashboardLayout } from '@/components/layout/dashboard-layout';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/_dashboard')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (!user) {
      throw redirect({ to: '/login' });
    }
    return { user };
  },
  component: () => (
    <DashboardLayout>
      <Outlet />
    </DashboardLayout>
  ),
});
