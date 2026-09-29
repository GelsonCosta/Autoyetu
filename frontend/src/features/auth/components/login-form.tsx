"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { loginSchema, LoginFormValues } from "../schemas/auth.schema";
import { loginAction } from "../actions/auth.actions";
import { PasswordInput } from "./password-input";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
  authLinkClassName,
  authSubmitClassName,
} from "./auth-field-styles";

export function LoginForm() {
  const router = useRouter();

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: "",
      password: "",
    },
  });

  const onSubmit = async (values: LoginFormValues) => {
    const res = await loginAction(values);
    if (res.success) {
      toast.success("Início de sessão com sucesso!");
      router.push("/dashboard");
    } else {
      toast.error(res.error || "Erro ao iniciar sessão");
    }
  };

  const isPending = form.formState.isSubmitting;
  const errors = form.formState.errors;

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
          <Label htmlFor="password" className={authLabelClassName}>
            Palavra-passe
          </Label>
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

        <Button
          type="submit"
          className={authSubmitClassName}
          disabled={isPending}
        >
          {isPending ? "A iniciar sessão..." : "Iniciar Sessão"}
        </Button>
      </form>

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        Não tem uma conta?{" "}
        <Link href="/register" className={authLinkClassName}>
          Registe-se
        </Link>
      </p>
    </div>
  );
}
