import { createFileRoute } from '@tanstack/react-router';
import { AuthLayout } from '@/components/layout/auth-layout';
import { ForgotPasswordForm } from '@/features/auth/components/forgot-password-form';

/**
 * Rota de topo, como as outras do ciclo de conta.
 *
 * Debaixo de `_auth` herdava a guarda que manda quem tem sessão para /dashboard — e quem abre um
 * link de recuperação pode tê-la, por exemplo no telemóvel. Aí o link era engolido por um
 * redireccionamento e a pessoa ficava sem perceber porquê.
 */
export const Route = createFileRoute('/forgot-password')({
  component: ForgotPasswordRoute,
});

function ForgotPasswordRoute() {
  return (
    <AuthLayout>
      <ForgotPasswordForm />
    </AuthLayout>
  );
}
