import { useEffect, useRef, useState } from 'react';
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router';
import { CheckCircle2, Loader2, XCircle } from 'lucide-react';
import { AuthLayout } from '@/components/layout/auth-layout';
import { Button } from '@/components/ui/button';
import { verifyEmailAction } from '@/features/auth/actions/auth.actions';
import { authLinkClassName } from '@/features/auth/components/auth-field-styles';

export const Route = createFileRoute('/verify-email')({
  validateSearch: (search: Record<string, unknown>) => ({
    token: typeof search.token === 'string' ? search.token : '',
  }),
  component: VerifyEmailRoute,
});

type State =
  | { kind: 'working' }
  | { kind: 'done' }
  | { kind: 'failed'; message: string };

function VerifyEmailRoute() {
  const { token } = Route.useSearch();
  const navigate = useNavigate();
  const [state, setState] = useState<State>({ kind: 'working' });

  // O efeito tem de correr uma vez só. O React em modo estrito monta duas vezes em
  // desenvolvimento, e o token é de uso único: a segunda chamada queimava o link e mostrava
  // "inválido ou já usado" a quem tinha acabado de o usar correctamente.
  const alreadyRan = useRef(false);

  useEffect(() => {
    if (alreadyRan.current) return;
    alreadyRan.current = true;

    if (!token) {
      setState({ kind: 'failed', message: 'O link não traz um código de confirmação.' });
      return;
    }

    verifyEmailAction(token).then((result) => {
      if (result.success) {
        setState({ kind: 'done' });
        return;
      }
      setState({ kind: 'failed', message: result.error ?? 'Não foi possível confirmar o email.' });
    });
  }, [token]);

  return (
    <AuthLayout>
      <div className="flex flex-col gap-6 text-center">
        {state.kind === 'working' && (
          <>
            <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
              <Loader2 className="size-6 animate-spin" />
            </span>
            <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
              A confirmar o seu email...
            </h1>
          </>
        )}

        {state.kind === 'done' && (
          <>
            <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
              <CheckCircle2 className="size-6" />
            </span>
            <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
              Email confirmado
            </h1>
            <p className="text-sm leading-relaxed text-muted-foreground">
              A sua conta está activa.
            </p>
            <Button
              className="h-11 w-full rounded-xl font-semibold"
              onClick={() => void navigate({ to: '/dashboard' })}
            >
              Ir para o painel
            </Button>
          </>
        )}

        {state.kind === 'failed' && (
          <>
            <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-destructive/10 text-destructive">
              <XCircle className="size-6" />
            </span>
            <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
              Não foi possível confirmar
            </h1>
            <p className="text-sm leading-relaxed text-muted-foreground text-balance">
              {state.message}
            </p>
            <Button
              variant="outline"
              className="h-11 w-full rounded-xl font-medium"
              onClick={() => void navigate({ to: '/verify-pending' })}
            >
              Pedir um link novo
            </Button>
          </>
        )}

        <p className="border-t border-border/60 pt-5 text-[13px] text-muted-foreground">
          <Link to="/login" className={authLinkClassName}>
            Voltar ao início de sessão
          </Link>
        </p>
      </div>
    </AuthLayout>
  );
}
