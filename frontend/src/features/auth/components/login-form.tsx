"use client";

import { useEffect, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Link, useNavigate, useSearch } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { AlertCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { loginSchema, LoginFormValues } from "../schemas/auth.schema";
import { loginAction } from "../actions/auth.actions";
import { useAuthConfig } from "../hooks/use-auth-config";
import { PasswordInput } from "./password-input";
import { GoogleButton } from "./google-button";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
  authLinkClassName,
  authSubmitClassName,
} from "./auth-field-styles";

export function LoginForm() {
  const navigate = useNavigate();
  // O callback do Google volta para aqui com o motivo da recusa na query — é uma navegação do
  // browser, por isso não há outra forma de trazer a mensagem.
  const { error: callbackError } = useSearch({ from: "/_auth/login" });
  const [formError, setFormError] = useState<string | null>(null);
  const config = useAuthConfig();

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: "",
      password: "",
    },
  });

  const errors = form.formState.errors;
  const isPending = form.formState.isSubmitting;

  useEffect(() => {
    if (callbackError) setFormError(callbackError);
  }, [callbackError]);

  const onSubmit = async (values: LoginFormValues) => {
    setFormError(null);
    const res = await loginAction(values);

    if (!res.success || !res.user) {
      setFormError(res.error ?? "Erro ao iniciar sessão");
      return;
    }

    // Uma conta por confirmar tem sessão mas não tem painel — vai para o ecrã que explica o que
    // falta, em vez de bater num 403 na primeira chamada à API.
    if (!res.user.email_verified) {
      void navigate({ to: "/verify-pending" });
      return;
    }

    toast.success("Início de sessão com sucesso!");
    void navigate({ to: "/dashboard" });
  };

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-2 text-center">
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em] text-balance">
          Bem-vindo de volta
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Inicie sessão para continuar
        </p>
      </header>

      {formError && (
        <p
          role="alert"
          className={`${authErrorClassName} flex items-start gap-2 rounded-lg border border-destructive/25 bg-destructive/5 px-3 py-2`}
        >
          <AlertCircle className="mt-0.5 size-3.5 shrink-0" />
          <span>{formError}</span>
        </p>
      )}

      <form onSubmit={form.handleSubmit(onSubmit)} className="flex flex-col gap-4">
        <div className="grid gap-2">
          <Label htmlFor="email" className={authLabelClassName}>
            Email
          </Label>
          <Input
            id="email"
            type="email"
            placeholder="exemplo@email.com"
            autoComplete="email"
            {...form.register("email")}
            className={authFieldClassName}
            aria-invalid={Boolean(errors.email)}
          />
          {errors.email && (
            <p role="alert" className={authErrorClassName}>
              {errors.email.message}
            </p>
          )}
        </div>

        <div className="grid gap-2">
          <div className="flex items-baseline justify-between">
            <Label htmlFor="password" className={authLabelClassName}>
              Palavra-passe
            </Label>
            <Link to="/forgot-password" className="text-[12px] text-muted-foreground hover:text-foreground">
              Esqueceu-se?
            </Link>
          </div>
          <PasswordInput
            id="password"
            placeholder="*********"
            autoComplete="current-password"
            {...form.register("password")}
            className={authFieldClassName}
            aria-invalid={Boolean(errors.password)}
          />
          {errors.password && (
            <p role="alert" className={authErrorClassName}>
              {errors.password.message}
            </p>
          )}
        </div>

        <Button type="submit" className={authSubmitClassName} disabled={isPending}>
          {isPending ? "A iniciar sessão..." : "Iniciar Sessão"}
        </Button>
      </form>

      {config.google_enabled && (
        <>
          <div className="flex items-center gap-3">
            <span className="h-px flex-1 bg-border" />
            <span className="text-[11px] tracking-wide text-muted-foreground uppercase">ou</span>
            <span className="h-px flex-1 bg-border" />
          </div>

          <GoogleButton />
        </>
      )}

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        {config.registration_enabled ? (
          <>
            Não tem uma conta?{" "}
            <Link to="/register" className={authLinkClassName}>
              Registe-se
            </Link>
          </>
        ) : (
          // Numa instalação autohospedada as contas são criadas por um administrador. Dizer isso é
          // melhor do que um link para um formulário que responde 403.
          "As contas desta instalação são criadas por um administrador."
        )}
      </p>
    </div>
  );
}
