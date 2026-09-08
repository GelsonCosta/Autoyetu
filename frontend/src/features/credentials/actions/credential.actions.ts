import { fetchApi } from "@/lib/api";

export async function listCredentialsAction() {
  try {
    const res = await fetchApi("/credentials");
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
    
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`, {
      method: "DELETE",
    });
    
    return { success: true, message: (res as any)?.message };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getDecryptedCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}`);
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function registerOAuthAppAction(data: {
  name: string;
  client_id: string;
  client_secret: string;
  auth_url: string;
  token_url: string;
  scopes?: string;
}) {
  try {
    const res = await fetchApi("/oauth-apps", {
      method: "POST",
      body: JSON.stringify(data),
    });
    return { success: true, app: res };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao cadastrar app OAuth2" };
  }
}

export async function listOAuthAppsAction() {
  try {
    const res = await fetchApi("/oauth-apps");
    return { success: true, apps: (res as any)?.apps || [] };
  } catch (error: any) {
    return { success: false, error: error.message, apps: [] };
  }
}

export async function connectOAuthAppAction(appId: string) {
  try {
    const res = await fetchApi(`/oauth-apps/${appId}/connect`, {
      method: "GET",
    });
    return {
      success: true,
      auth_url: (res as any)?.auth_url as string,
    };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao gerar URL de conexão OAuth2" };
  }
}

export async function updateOAuthAppAction(
  id: string,
  data: {
    name?: string;
    client_id?: string;
    client_secret?: string;
    auth_url?: string;
    token_url?: string;
    scopes?: string;
  }
) {
  try {
    const res = await fetchApi(`/oauth-apps/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
    return { success: true, app: res };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao atualizar app OAuth2" };
  }
}

export async function deleteOAuthAppAction(id: string) {
  try {
    await fetchApi(`/oauth-apps/${id}`, {
      method: "DELETE",
    });
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message || "Falha ao eliminar app OAuth2" };
  }
}

export async function restoreCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}/restore`, {
      method: "POST",
    });
    
    return { success: true, message: (res as any)?.message };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function reconnectOAuthCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}/reconnect`, {
      method: "GET",
    });
    return {
      success: true,
      auth_url: (res as any)?.auth_url as string,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Falha ao gerar URL de reconexão OAuth2",
    };
  }
}

export async function testCredentialAction(id: string) {
  try {
    const res = await fetchApi(`/credentials/${id}/test`, {
      method: "POST",
    });
    return {
      success: true,
      valid: Boolean((res as any)?.valid),
      message: (res as any)?.message as string,
    };
  } catch (error: any) {
    return {
      success: false,
      valid: false,
      error: error.message || "Falha ao testar credencial",
    };
  }
}
