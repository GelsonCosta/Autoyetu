"use server";

import { cookies } from "next/headers";

export async function getWsToken(): Promise<string | null> {
  const cookieStore = await cookies();
  return cookieStore.get("token")?.value || null;
}
