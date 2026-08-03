import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import Cookies from 'js-cookie';
import { AuthLayout } from '@/components/layout/auth-layout';

export const Route = createFileRoute('/_auth')({
  beforeLoad: () => {
    const token = Cookies.get('token');
    if (token) {
      throw redirect({ to: '/dashboard' });
    }
  },
  component: () => (
    <AuthLayout>
      <Outlet />
    </AuthLayout>
  ),
});
