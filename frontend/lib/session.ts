import { cookies } from "next/headers";

export interface SessionPayload {
  user_id?: number;
  sub?: number;
  role: string;
  exp: number;
  iat: number;
}

export function decodeJwt(token: string): SessionPayload | null {
  try {
    const base64Url = token.split('.')[1];
    if (!base64Url) return null;
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split('')
        .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    );
    return JSON.parse(jsonPayload) as SessionPayload;
  } catch (error) {
    return null;
  }
}

export async function getSessionRole(): Promise<string | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get("token")?.value;
  if (!token) return null;
  
  const payload = decodeJwt(token);
  return payload?.role || null;
}

export async function getSessionToken(): Promise<string | null> {
  const cookieStore = await cookies();
  return cookieStore.get("token")?.value || null;
}
