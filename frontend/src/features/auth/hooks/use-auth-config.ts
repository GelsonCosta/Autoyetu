"use client";

import { useQuery } from "@tanstack/react-query";
import { getAuthConfigAction, type AuthConfig } from "../actions/auth.actions";

/**
 * O que esta instalação oferece: registo aberto, Google, confirmação de email.
 *
 * Vem do servidor em vez de ser adivinhado a partir da presença de variáveis de ambiente no build:
 * o frontend é compilado uma vez e servido em instalações diferentes, por isso o que é verdade numa
 * não é verdade na outra.
 */
export function useAuthConfig(): AuthConfig {
  const { data } = useQuery({
    queryKey: ["auth-config"],
    queryFn: getAuthConfigAction,
    // As regras da casa não mudam a meio de uma sessão de browser.
    staleTime: 5 * 60 * 1000,
  });

  return (
    data ?? {
      registration_enabled: true,
      google_enabled: false,
      email_verification_required: true,
    }
  );
}
