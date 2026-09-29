"use client";

import * as React from "react";
import { Eye, EyeOff } from "lucide-react";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

/**
 * Campo de palavra-passe com botão de mostrar/ocultar.
 *
 * Escrever uma palavra-passe longa às cegas é onde os erros de digitação acontecem — e num ecrã de
 * início de sessão um erro de digitação é indistinguível de credenciais erradas, por isso o
 * utilizador reescreve em vez de corrigir. O botão continua alcançável por teclado: quem navega
 * sem rato também precisa de conferir o que escreveu.
 */
export function PasswordInput({
  className,
  ...props
}: React.ComponentProps<"input">) {
  const [isVisible, setIsVisible] = React.useState(false);

  return (
    <div className="relative">
      <Input
        {...props}
        type={isVisible ? "text" : "password"}
        className={cn("pr-10", className)}
      />
      <button
        type="button"
        onClick={() => setIsVisible((current) => !current)}
        aria-label={isVisible ? "Ocultar palavra-passe" : "Mostrar palavra-passe"}
        aria-pressed={isVisible}
        className="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground transition-colors hover:text-foreground focus-visible:text-foreground focus-visible:outline-none"
      >
        {isVisible ? (
          <EyeOff className="size-4" aria-hidden />
        ) : (
          <Eye className="size-4" aria-hidden />
        )}
      </button>
    </div>
  );
}
