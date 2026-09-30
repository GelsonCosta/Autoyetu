"use client";

import { useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import { MailCheck, Loader2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { AuthLayout } from "@/components/layout/auth-layout";
import { resendVerificationAction, logoutAction } from "../actions/auth.actions";
import { authErrorClassName, authLinkClassName } from "./auth-field-styles";

/**
 * Onde pára quem se registou e ainda não confirmou o email.
 *
 * Esta página existe porque o portão do painel tem de ter uma saída: sem ela, quem se registasse
 * ficava com uma sessão válida e nenhum sítio onde a usar, sem perceber porquê. O botão de
 * reenviar mostra o erro do servidor tal e qual — é o caminho em que "o SMTP ainda não está
 * configurado" aparece como uma frase, em vez de um 500.
 */
export function VerifyPendingView({ email }: { email: string }) {
  const navigate = useNavigate();
  const [isSending, setIsSending] = useState(false);
  const [isLeaving, setIsLeaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sent, setSent] = useState(false);

  const handleResend = async () => {
    setIsSending(true);
    setError(null);

    const result = await resendVerificationAction();
    setIsSending(false);

    if (result.success) {
      setSent(true);
      toast.success("Email de confirmação reenviado.");
      return;
    }
    setError(result.error ?? "Não foi possível enviar o email.");
  };

  return (
    <AuthLayout>
      <div className="flex flex-col gap-6">
        <div className="flex flex-col items-center gap-3 text-center">
          <span className="flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
            <MailCheck className="size-6" />
          </span>
          <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em] text-balance">
            Confirme o seu email
          </h1>
          <p className="text-sm leading-relaxed text-muted-foreground text-balance">
            Enviámos um link de confirmação para{" "}
            <span className="font-medium text-foreground">{email}</span>. A conta só fica activa
            depois de clicar nele.
          </p>
        </div>

        {error && (
          <p role="alert" className={`${authErrorClassName} text-center`}>
            {error}
          </p>
        )}

        {sent && !error && (
          <p className="text-center text-[13px] text-muted-foreground">
            Não chegou? Verifique a pasta de spam antes de pedir outro.
          </p>
        )}

        <Button
          type="button"
          onClick={handleResend}
          disabled={isSending}
          className="h-11 w-full rounded-xl font-semibold"
        >
          {isSending ? (
            <>
              <Loader2 className="size-4 animate-spin" />
              A enviar...
            </>
          ) : (
            "Reenviar email de confirmação"
          )}
        </Button>

        <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
          Escreveu o email errado?{" "}
          <button
            type="button"
            disabled={isLeaving}
            className={`${authLinkClassName} disabled:opacity-60`}
            onClick={async () => {
              // Sair tem de terminar ANTES de navegar: o layout de /login manda quem tem sessão
              // para o painel, e a sessão por confirmar apanhava-a de volta para aqui — um vaivém
              // que parecia o botão não fazer nada.
              setIsLeaving(true);
              await logoutAction();
              void navigate({ to: "/login" });
            }}
          >
            {isLeaving ? "A sair..." : "Sair e corrigir"}
          </button>
        </p>
      </div>
    </AuthLayout>
  );
}
