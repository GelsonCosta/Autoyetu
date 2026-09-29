"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { registerSchema, RegisterFormValues } from "../schemas/auth.schema";
import { registerAction } from "../actions/auth.actions";
import { PasswordInput } from "./password-input";
import {
  authErrorClassName,
  authFieldClassName,
  authLabelClassName,
  authLinkClassName,
  authSubmitClassName,
} from "./auth-field-styles";

export function RegisterForm() {
  const router = useRouter();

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
    if (res.success) {
      toast.success("Conta criada com sucesso!");
      router.push("/dashboard");
    } else {
      toast.error(res.error || "Erro ao criar conta");
    }
  };

  const isPending = form.formState.isSubmitting;
  const errors = form.formState.errors;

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

      <p className="border-t border-border/60 pt-5 text-center text-[13px] text-muted-foreground">
        Já tem uma conta?{" "}
        <Link href="/login" className={authLinkClassName}>
          Iniciar sessão
        </Link>
      </p>
    </div>
  );
}
