"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useNavigate } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { registerSchema, RegisterFormValues } from "../schemas/auth.schema";
import { registerAction } from "../actions/auth.actions";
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

export function RegisterForm() {
  const navigate = useNavigate();
  const config = useAuthConfig();

  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      name: "",
      email: "",
      password: "",
      confirmPassword: "",
    },
  });

  const onSubmit = async (values: RegisterFormValues) => {
    const res = await registerAction(values);

    if (!res.success) {
      toast.error(res.error || "Erro ao criar conta");
      return;
    }

    // Numa instalação que não exige confirmação, a conta já está pronta — não há razão para a
    // mandar esperar por um email que não vai sair.
    if (!config.email_verification_required) {
      toast.success("Conta criada.");
      void navigate({ to: "/dashboard" });
      return;
    }

    // A conta existe mas o email ainda não saiu: o ecrã de confirmação mostra o motivo e deixa
    // pedir outro. O aviso fica no ecrã e não num toast, porque o toast desaparece e a pessoa fica
    // à espera de um email que nunca vem.
    if (res.emailError) {
      toast.warning("Conta criada, mas o email de confirmação não saiu.");
    } else {
      toast.success("Conta criada. Confirme o seu email para começar.");
    }

    void navigate({ to: "/verify-pending" });
  };

  const isPending = form.formState.isSubmitting;
  const errors = form.formState.errors;

  // Numa instalação onde as contas são criadas por um administrador, este formulário não tem o que
  // fazer. Mostrar os campos e recusar na submissão seria pior: a pessoa escrevia tudo para
  // descobrir no fim que não era por ali.
  if (!config.registration_enabled) {
    return (
      <div className="flex flex-col gap-6 text-center">
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em]">
          Registo fechado
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          As contas desta instalação são criadas por um administrador. Peça a quem gere a
          plataforma que lhe crie a sua.
        </p>
        <Link to="/login" className={`${authLinkClassName} text-[13px]`}>
          Voltar ao início de sessão
        </Link>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-2 text-center">
        <h1 className="font-heading text-[26px] leading-tight font-semibold tracking-[-0.015em] text-balance">
          Começar
        </h1>
        <p className="text-sm leading-relaxed text-muted-foreground text-balance">
          Crie a sua conta para começar
        </p>
      </header>

      <form onSubmit={form.handleSubmit(onSubmit)} className="flex flex-col gap-4">
        <div className="grid gap-2">
          <Label htmlFor="name" className={authLabelClassName}>
            Nome
          </Label>
          <Input
            id="name"
            placeholder="João Silva"
            autoComplete="name"
            {...form.register("name")}
            className={authFieldClassName}
            aria-invalid={Boolean(errors.name)}
          />
          {errors.name && (
            <p role="alert" className={authErrorClassName}>
              {errors.name.message}
            </p>
          )}
        </div>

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
          <Label htmlFor="password" className={authLabelClassName}>
            Palavra-passe
          </Label>
          <PasswordInput
            id="password"
            placeholder="*********"
            autoComplete="new-password"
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

        <div className="grid gap-2">
          <Label htmlFor="confirmPassword" className={authLabelClassName}>
            Confirmar palavra-passe
          </Label>
          <PasswordInput
            id="confirmPassword"
            placeholder="*********"
            autoComplete="new-password"
            {...form.register("confirmPassword")}
            className={authFieldClassName}
            aria-invalid={Boolean(errors.confirmPassword)}
          />
          {errors.confirmPassword && (
            <p role="alert" className={authErrorClassName}>
              {errors.confirmPassword.message}
            </p>
          )}
        </div>

        <Button
          type="submit"
          className={authSubmitClassName}
          disabled={isPending}
        >
          {isPending ? "A criar conta..." : "Registar"}
        </Button>
      </form>

      {config.google_enabled && (
        <>
          <div className="flex items-center gap-3">
            <span className="h-px flex-1 bg-border" />
            <span className="text-[11px] tracking-wide text-muted-foreground uppercase">ou</span>
            <span className="h-px flex-1 bg-border" />
          </div>

          <GoogleButton label="Registar com Google" />
        </>
      )}

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        Já tem uma conta?{" "}
        <Link href="/login" className={authLinkClassName}>
          Iniciar sessão
        </Link>
      </p>
    </div>
  );
}
