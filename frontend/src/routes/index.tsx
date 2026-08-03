import { createFileRoute, redirect } from '@tanstack/react-router';
import Cookies from 'js-cookie';

export const Route = createFileRoute('/')({
  beforeLoad: () => {
    const token = Cookies.get('token');
    if (token) {
      throw redirect({ to: '/dashboard' });
    } else {
      throw redirect({ to: '/login' });
    }
  },
});
