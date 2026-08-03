import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import Cookies from 'js-cookie';
import { DashboardLayout } from '@/components/layout/dashboard-layout';

export const Route = createFileRoute('/_dashboard')({
  beforeLoad: () => {
    const token = Cookies.get('token');
    if (!token) {
      throw redirect({ to: '/login' });
    }
  },
  component: () => (
    <DashboardLayout>
      <Outlet />
    </DashboardLayout>
  ),
});
