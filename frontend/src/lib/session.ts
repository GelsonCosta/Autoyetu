import { fetchApi } from "./api";
import { clearStoredSession } from "./session-storage";

/**
 * O utilizador da sessão, tal como o servidor o devolve em /auth/me.
 *
 * Vive aqui, e não em `features/auth`, porque é o `lib` que o produz — e uma camada partilhada que
 * importa de uma funcionalidade deixa de ser partilhada.
 */
export interface AuthUser {
  id: number;
  name: string;
  email: string;
  role: string;

  /** Só contas confirmadas entram no painel. */
  email_verified: boolean;

  avatar_url?: string;

  /** Falso em contas que só entram pelo Google: não há senha actual a confirmar. */
  has_password: boolean;

  google_linked: boolean;
  created_at?: string;
}

export interface SessionPayload {
  user_id?: number;
  sub?: number;
  role: string;
  exp: number;
  iat: number;
}

export async function checkAuth(): Promise<AuthUser | null> {
  try {
    const data = await fetchApi('/auth/me');
    // Strict: only a real user object counts as a session. Returning the raw payload made an empty
    // response look like an authenticated user.
    const user = data?.user;
    if (user && (user.id || user.ID || user.email)) {
      return user as AuthUser;
    }
    if (data?.id && data?.email) {
      return data as AuthUser;
    }
    return null;
  } catch (error) {
    return null;
  }
}

export { clearStoredSession as clearSession } from "./session-storage";

export async function logout(): Promise<void> {
  try {
    await fetchApi('/auth/logout', { method: 'POST' });
  } catch (error) {
    console.error("Logout error", error);
  }
}
