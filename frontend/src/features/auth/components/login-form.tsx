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
import { loginSchema, LoginFormValues } from "../schemas/auth.schema";
import { loginAction } from "../actions/auth.actions";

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

  return (
    <div className="flex flex-col gap-6">
      <Card className="rounded-2xl border bg-card/85 backdrop-blur-md shadow-xl border-border/80 p-3 sm:p-5 transition-all duration-300">
        <CardHeader className="text-center pb-4 space-y-1.5">
          <CardTitle className="text-2xl font-bold tracking-tight">Bem-vindo de volta</CardTitle>
          <CardDescription className="text-sm text-muted-foreground">Inicie sessão para continuar</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={form.handleSubmit(onSubmit)}>
            <div className="space-y-5">
              <div className="space-y-4">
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
                <Button type="submit" className="w-full font-semibold transition-all duration-200 active:scale-[0.98]" disabled={isPending}>
                  {isPending ? "A iniciar sessão..." : "Iniciar Sessão"}
                </Button>
              </div>
              <div className="text-center text-sm text-muted-foreground pt-2 border-t border-border/50">
                Não tem uma conta?{" "}
                <Link href="/register" className="text-primary hover:underline font-medium underline-offset-4">
                  Registe-se
                </Link>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
