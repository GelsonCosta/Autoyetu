"use client";

import { useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { MailCheck, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { forgotPasswordAction } from "../actions/auth.actions";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
  authLinkClassName,
  authSubmitClassName,
} from "./auth-field-styles";

/**
 * Pedir o link de recuperação.
 *
 * Depois de enviado, o ecrã diz sempre a mesma coisa — tenha ou não conta aquele endereço. Não é
 * uma limitação: é o que impede este formulário de servir para descobrir quem tem conta na
 * plataforma, e é a razão pela qual a mensagem não varia.
 */
export function ForgotPasswordForm() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [isSending, setIsSending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sent, setSent] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setIsSending(true);

    const result = await forgotPasswordAction(email);
    setIsSending(false);

    if (result.success) {
      setSent(true);
      return;
    }
    // Só chega aqui o caso de a instalação não ter servidor de email configurado, ou de a rede
    // ter falhado. Um email sem conta nenhuma devolve sucesso, como todos os outros.
    setError(result.error ?? "Não foi possível enviar o pedido.");
  };

  if (sent) {
    return (
      <div className="flex flex-col gap-6 text-center">
        <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
          <MailCheck className="size-6" />
        </span>
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
          Verifique o seu email
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Se existir uma conta com <span className="font-medium text-foreground">{email}</span>,
          enviámos um link para repor a senha. O link é válido durante uma hora.
        </p>
        <p className="text-[13px] text-muted-foreground">
          Não chegou? Verifique a pasta de spam antes de pedir outro.
        </p>
        <Button
          variant="outline"
          className="h-11 w-full rounded-xl font-medium"
          onClick={() => {
            setSent(false);
            setEmail("");
          }}
        >
          Tentar outro email
        </Button>
        <p className="border-t border-border/60 pt-5 text-[13px] text-muted-foreground">
          <Link to="/login" className={authLinkClassName}>
            Voltar ao início de sessão
          </Link>
        </p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-2 text-center">
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em] text-balance">
          Repor a senha
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Indique o email da conta e enviamos-lhe um link para escolher uma nova.
        </p>
      </header>

      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <div className="grid gap-2">
          <Label htmlFor="forgot-email" className={authLabelClassName}>
            Email
          </Label>
          <Input
            id="forgot-email"
            type="email"
            placeholder="exemplo@email.com"
            autoComplete="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className={authFieldClassName}
          />
        </div>

        {error && (
          <p role="alert" className={authErrorClassName}>
            {error}
          </p>
        )}

        <Button type="submit" className={authSubmitClassName} disabled={isSending || !email}>
          {isSending ? (
            <>
              <Loader2 className="size-4 animate-spin" />
              A enviar...
            </>
          ) : (
            "Enviar link"
          )}
        </Button>
      </form>

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        Lembrou-se da senha?{" "}
        <button
          type="button"
          className={authLinkClassName}
          onClick={() => void navigate({ to: "/login" })}
        >
          Iniciar sessão
        </button>
      </p>
    </div>
  );
}
