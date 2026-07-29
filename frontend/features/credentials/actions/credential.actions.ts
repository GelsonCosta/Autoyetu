"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function listCredentialsAction() {
  try {
    const res = await fetchApi("/credentials", { cache: "no-store" });
    return { success: true, credentials: (res as any)?.credentials || [] };
  } catch (error: any) {
    return { success: false, error: error.message, credentials: [] };
  }
}

export async function createCredentialAction(data: { name: string; value: string; type: string }) {
  try {
    const res = await fetchApi("/credentials", {
      method: "POST",
      body: JSON.stringify(data),
    });
    
    revalidatePath("/credentials");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateCredentialAction(id: string, data: { name?: string; value?: string; type?: string }) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    
    revalidatePath("/credentials");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteCredentialAction(id: string) {
  try {
    await fetchApi(`/credentials/${id}`, {
      method: "DELETE",
    });
    
    revalidatePath("/credentials");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getDecryptedCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      cache: "no-store",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function connectOAuthAction(provider: string) {
  try {
    const res = await fetchApi(`/oauth/${provider}/connect`, {
      method: "GET",
      cache: "no-store",
    });
    return {
      success: true,
      auth_url: (res as any)?.auth_url as string,
      state: (res as any)?.state as string,
    };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao iniciar autenticação OAuth" };
  }
}
