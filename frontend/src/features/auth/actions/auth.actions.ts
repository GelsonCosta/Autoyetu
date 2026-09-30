import { fetchApi, getBaseApiUrl } from "@/lib/api";
import Cookies from "js-cookie";
import { LoginFormValues, RegisterFormValues } from "../schemas/auth.schema";
import { clearSession } from "@/lib/session";
import type { AuthUser } from "@/lib/session";

export type { AuthUser };

/**
 * A sessão vive num cookie HttpOnly escrito pelo servidor. Estas acções deixaram de guardar uma
 * cópia do token: era isso que punha a credencial ao alcance de qualquer JavaScript na página e
 * tornava o HttpOnly decorativo. O sucesso passou a medir-se pelo utilizador devolvido, porque é
 * o que o servidor manda agora.
 */

export interface AuthResult {
  success: boolean;
  user?: AuthUser;
  error?: string;
  /** O servidor criou a conta mas não conseguiu enviar o email de confirmação. */
  emailError?: string;
}

export async function loginAction(data: LoginFormValues): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
    });

    if (!res?.user) {
      return { success: false, error: "Falha ao iniciar sessão" };
    }

    // O workspace anterior é de outra conta: manter o cookie fazia o pedido seguinte ir buscar
    // dados de um workspace que já não é desta sessão.
    Cookies.remove("x-workspace-id");
    return { success: true, user: res.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Erro ao iniciar sessão";
    return { success: false, error: message };
  }
}

export async function registerAction(data: RegisterFormValues): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/register", {
      method: "POST",
      body: JSON.stringify({
        name: data.name,
        email: data.email,
        password: data.password,
      }),
    });

    if (!res?.user) {
      return { success: false, error: "Falha ao criar a conta" };
    }

    Cookies.remove("x-workspace-id");
    return { success: true, user: res.user, emailError: res.email_error };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Erro ao criar a conta";
    return { success: false, error: message };
  }
}

export async function logoutAction(): Promise<void> {
  try {
    await fetchApi("/auth/logout", { method: "POST" });
  } catch (error) {
    console.error("Erro ao efetuar logout:", error);
  }
  // O servidor apaga o cookie de sessão; aqui só sobra o workspace escolhido.
  clearSession();
}

/** O endereço para onde mandar o browser para começar o login com Google. */
export function googleLoginUrl(): string {
  return `${getBaseApiUrl()}/auth/google/start`;
}

/** O que esta instalação oferece. Igual para todos, e público. */
export interface AuthConfig {
  registration_enabled: boolean;
  google_enabled: boolean;
  email_verification_required: boolean;
}

export async function getAuthConfigAction(): Promise<AuthConfig> {
  // Em caso de falha assume-se tudo ligado: é o estado por omissão do servidor, e mostrar um botão
  // a mais é melhor do que esconder uma forma de entrar que existia.
  const fallback: AuthConfig = {
    registration_enabled: true,
    google_enabled: false,
    email_verification_required: true,
  };

  try {
    const res = await fetchApi("/auth/config");
    return {
      registration_enabled: res?.registration_enabled ?? fallback.registration_enabled,
      google_enabled: res?.google_enabled ?? fallback.google_enabled,
      email_verification_required:
        res?.email_verification_required ?? fallback.email_verification_required,
    };
  } catch {
    return fallback;
  }
}

// ── Confirmação de conta ──────────────────────────────────────────────────────

export async function verifyEmailAction(token: string): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/verify-email", {
      method: "POST",
      body: JSON.stringify({ token }),
    });
    return { success: true, user: res?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível confirmar o email";
    return { success: false, error: message };
  }
}

export async function resendVerificationAction(): Promise<{ success: boolean; error?: string }> {
  try {
    await fetchApi("/auth/resend-verification", { method: "POST" });
    return { success: true };
  } catch (error: unknown) {
    // O servidor responde 503 quando o envio falha, com o motivo. É este o caminho que faz a
    // interface dizer "não foi possível enviar" em vez de um erro genérico.
    const message = error instanceof Error ? error.message : "Não foi possível enviar o email";
    return { success: false, error: message };
  }
}

// ── Recuperação de senha ──────────────────────────────────────────────────────

/**
 * Pede um link de recuperação.
 *
 * O servidor responde o mesmo quer a conta exista quer não, para o formulário não servir para
 * descobrir quem tem conta. O único erro que pode vir de lá é "o envio de email não está
 * configurado", que é uma condição da instalação e não daquele endereço.
 */
export async function forgotPasswordAction(email: string): Promise<{ success: boolean; message?: string; error?: string }> {
  try {
    const res = await fetchApi("/auth/forgot-password", {
      method: "POST",
      body: JSON.stringify({ email }),
    });
    return { success: true, message: res?.message };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível enviar o pedido";
    return { success: false, error: message };
  }
}

export async function resetPasswordAction(token: string, newPassword: string): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/reset-password", {
      method: "POST",
      body: JSON.stringify({ token, newPassword }),
    });
    return { success: true, user: res?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível repor a senha";
    return { success: false, error: message };
  }
}

// ── Senha ─────────────────────────────────────────────────────────────────────

export async function changePasswordAction(
  currentPassword: string,
  newPassword: string,
): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/password", {
      method: "PUT",
      body: JSON.stringify({ currentPassword, newPassword }),
    });
    return { success: true, user: res?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível trocar a senha";
    return { success: false, error: message };
  }
}

export async function logoutAllAction(): Promise<{ success: boolean; error?: string }> {
  try {
    await fetchApi("/auth/logout-all", { method: "POST" });
    clearSession();
    return { success: true };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível terminar as sessões";
    return { success: false, error: message };
  }
}

// ── Perfil ────────────────────────────────────────────────────────────────────

export async function updateProfileAction(name: string): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/profile", {
      method: "PUT",
      body: JSON.stringify({ name }),
    });
    return { success: true, user: res?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível guardar o nome";
    return { success: false, error: message };
  }
}

/**
 * Carrega a foto de perfil.
 *
 * Vai por fetch cru e não pelo cliente axios: o corpo é multipart, e a instância partilhada mete
 * `Content-Type: application/json` em todos os pedidos — definir o boundary à mão é uma fonte de
 * erros que se evita deixando o browser fazê-lo.
 */
export async function uploadAvatarAction(file: File): Promise<AuthResult> {
  try {
    const body = new FormData();
    body.append("avatar", file);

    const response = await fetch(`${getBaseApiUrl()}/auth/avatar`, {
      method: "POST",
      body,
      credentials: "include",
    });

    const data = await response.json().catch(() => null);
    if (!response.ok) {
      return { success: false, error: data?.error || "Não foi possível carregar a foto" };
    }
    return { success: true, user: data?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível carregar a foto";
    return { success: false, error: message };
  }
}

export async function clearAvatarAction(): Promise<AuthResult> {
  try {
    const res = await fetchApi("/auth/avatar", { method: "DELETE" });
    return { success: true, user: res?.user };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Não foi possível remover a foto";
    return { success: false, error: message };
  }
}
