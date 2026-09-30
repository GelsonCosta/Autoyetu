import { createFileRoute } from '@tanstack/react-router';
import { LoginView } from '@/features/auth/views/login-view';

export const Route = createFileRoute('/_auth/login')({
  // O callback do Google volta para aqui com o motivo da recusa na query. Sem declarar o parâmetro,
  // o router descarta-o e a mensagem desaparecia sem deixar rasto.
  validateSearch: (search: Record<string, unknown>) => ({
    error: typeof search.error === 'string' ? search.error : undefined,
  }),
  component: LoginView,
});
