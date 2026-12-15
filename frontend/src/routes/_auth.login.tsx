import { createFileRoute } from '@tanstack/react-router';
import { LoginView } from '@/features/auth/views/login-view';

export const Route = createFileRoute('/_auth/login')({
  // O callback do Google volta para aqui com o motivo da recusa na query. Sem declarar o parâmetro,
  // o router descarta-o e a mensagem desaparecia sem deixar rasto.
  //
  // O tipo de retorno é `{ error?: string }` explícito, e não inferido. Inferido, a chave `error`
  // sai obrigatória (o valor é `string | undefined`, mas a chave existe sempre) e o TanStack Router
  // passa a exigir `search` em todas as navegações para /login — que são dez, e nenhuma tem erro
  // para passar. Como parâmetro de query, `error` é opcional por natureza.
  validateSearch: (search: Record<string, unknown>): { error?: string } => ({
    error: typeof search.error === 'string' ? search.error : undefined,
  }),
  component: LoginView,
});
