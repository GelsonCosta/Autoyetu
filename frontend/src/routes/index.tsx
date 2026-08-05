import { createFileRoute, redirect } from '@tanstack/react-router';
import { checkAuth } from '@/lib/session';

export const Route = createFileRoute('/')({
  beforeLoad: async () => {
    const user = await checkAuth();
    if (user) {
      throw redirect({ to: '/dashboard' });
    } else {
      throw redirect({ to: '/login' });
    }
  },
});
