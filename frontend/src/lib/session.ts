import { fetchApi } from "./api";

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
    return data?.user || data;
  } catch (error) {
    return null;
  }
}

export async function logout(): Promise<void> {
  try {
    await fetchApi('/auth/logout', { method: 'POST' });
  } catch (error) {
    console.error("Logout error", error);
  }
}
