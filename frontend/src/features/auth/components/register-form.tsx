"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { registerSchema, RegisterFormValues } from "../schemas/auth.schema";
import { registerAction } from "../actions/auth.actions";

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

  return (
    <div className="flex flex-col gap-6">
      <Card className="rounded-2xl border bg-card/85 backdrop-blur-md shadow-xl border-border/80 p-3 sm:p-5 transition-all duration-300">
        <CardHeader className="text-center pb-4 space-y-1.5">
          <CardTitle className="text-2xl font-bold tracking-tight">Começar</CardTitle>
          <CardDescription className="text-sm text-muted-foreground">Crie a sua conta para começar</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={form.handleSubmit(onSubmit)}>
            <div className="space-y-5">
              <div className="space-y-4">
                <div className="grid gap-2">
                  <Label htmlFor="name">Nome</Label>
                  <Input
                    id="name"
                    placeholder="João Silva"
                    {...form.register("name")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.name && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.name.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="email">Email</Label>
                  <Input
                    id="email"
                    type="email"
                    placeholder="exemplo@email.com"
                    {...form.register("email")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.email && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.email.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="password">Palavra-passe</Label>
                  <Input
                    id="password"
                    type="password"
                    placeholder="*********"
                    {...form.register("password")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.password && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.password.message}
                    </p>
                  )}
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="confirmPassword">Confirmar Palavra-passe</Label>
                  <Input
                    id="confirmPassword"
                    type="password"
                    placeholder="*********"
                    {...form.register("confirmPassword")}
                    className="focus-visible:ring-primary/20 focus-visible:border-primary"
                  />
                  {form.formState.errors.confirmPassword && (
                    <p className="text-sm text-destructive">
                      {form.formState.errors.confirmPassword.message}
                    </p>
                  )}
                </div>
                <Button type="submit" className="w-full font-semibold transition-all duration-200 active:scale-[0.98]" disabled={isPending}>
                  {isPending ? "A criar conta..." : "Registar"}
                </Button>
              </div>
              <div className="text-center text-sm text-muted-foreground pt-2 border-t border-border/50">
                Já tem uma conta?{" "}
                <Link href="/login" className="text-primary hover:underline font-medium underline-offset-4">
                  Iniciar sessão
                </Link>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
