import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { AuthLayout } from '@/components/layout/auth-layout';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/_auth')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (user) {
      throw redirect({ to: '/dashboard' });
    }
  },
  component: () => (
    <AuthLayout>
      <Outlet />
    </AuthLayout>
  ),
});
