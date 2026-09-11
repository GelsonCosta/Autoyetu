import { fetchApi } from "./api";
import { clearStoredSession } from "./session-storage";

export interface SessionPayload {
  user_id?: number;
  sub?: number;
  role: string;
  exp: number;
  iat: number;
}

export async function checkAuth(): Promise<any> {
  try {
    const data = await fetchApi('/auth/me');
    // Strict: only a real user object counts as a session. Returning the raw payload made an empty
    // response look like an authenticated user.
    const user = data?.user;
    if (user && (user.id || user.ID || user.email)) {
      return user;
    }
    if (data?.id && data?.email) {
      return data;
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
