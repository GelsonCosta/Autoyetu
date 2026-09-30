"use client";

import { useEffect, useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { CheckCircle2, Loader2, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { PasswordInput } from "./password-input";
import { resetPasswordAction } from "../actions/auth.actions";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
  authLinkClassName,
  authSubmitClassName,
} from "./auth-field-styles";

/**
 * Escolher a senha nova, a partir do link do email.
 *
 * Não valida o token ao abrir: só o faz quando a pessoa submete. Um link expirado não deve impedir
 * alguém de escrever a senha antes de descobrir que precisa de pedir outro — e validar exigiria um
 * endpoint de verificação que não serve mais nada.
 */
export function ResetPasswordForm({ token }: { token: string }) {
  const navigate = useNavigate();
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);

  useEffect(() => {
    if (!token) setError("O link não traz um código de recuperação.");
  }, [token]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (newPassword !== confirmPassword) {
      setError("As palavras-passe não coincidem.");
      return;
    }
    if (newPassword.length < 6) {
      setError("A senha deve ter pelo menos 6 caracteres.");
      return;
    }

    setIsSaving(true);
    const result = await resetPasswordAction(token, newPassword);
    setIsSaving(false);

    if (result.success) {
      setDone(true);
      return;
    }
    setError(result.error ?? "Não foi possível repor a senha.");
  };

  if (done) {
    return (
      <div className="flex flex-col gap-6 text-center">
        <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
          <CheckCircle2 className="size-6" />
        </span>
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
          Senha reposta
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Já pode entrar com a nova senha. As sessões que estavam abertas noutros dispositivos foram
          terminadas.
        </p>
        <Button
          className="h-11 w-full rounded-xl font-semibold"
          onClick={() => void navigate({ to: "/dashboard" })}
        >
          Ir para o painel
        </Button>
      </div>
    );
  }

  const isBlocked = !token;

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-2 text-center">
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em] text-balance">
          Escolher nova senha
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Ao guardar, terminamos a sessão em todos os dispositivos onde a conta esteja aberta.
        </p>
      </header>

      {isBlocked ? (
        <>
          <p role="alert" className={`${authErrorClassName} flex items-start justify-center gap-2 text-center`}>
            <XCircle className="mt-0.5 size-3.5 shrink-0" />
            <span>O link não traz um código de recuperação. Peça um novo.</span>
          </p>
          <Button
            variant="outline"
            className="h-11 w-full rounded-xl font-medium"
            onClick={() => void navigate({ to: "/forgot-password" })}
          >
            Pedir um link novo
          </Button>
        </>
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="grid gap-2">
            <Label htmlFor="reset-password" className={authLabelClassName}>
              Nova senha
            </Label>
            <PasswordInput
              id="reset-password"
              autoComplete="new-password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className={authFieldClassName}
            />
          </div>

          <div className="grid gap-2">
            <Label htmlFor="reset-confirm" className={authLabelClassName}>
              Confirmar nova senha
            </Label>
            <PasswordInput
              id="reset-confirm"
              autoComplete="new-password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              className={authFieldClassName}
            />
          </div>

          {error && (
            <p role="alert" className={authErrorClassName}>
              {error}
            </p>
          )}

          <Button type="submit" className={authSubmitClassName} disabled={isSaving}>
            {isSaving ? (
              <>
                <Loader2 className="size-4 animate-spin" />
                A guardar...
              </>
            ) : (
              "Guardar nova senha"
            )}
          </Button>
        </form>
      )}

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        <Link to="/login" className={authLinkClassName}>
          Voltar ao início de sessão
        </Link>
      </p>
    </div>
  );
}
