import { fetchApi } from "@/lib/api";
import { CreateWorkflowInput, UpdateWorkflowInput } from "../types/workflow.types";

export async function createWorkflowAction(data: CreateWorkflowInput) {
  try {
    const res = await fetchApi("/workflows", {
      method: "POST",
      body: JSON.stringify(data),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function updateWorkflowAction(id: string, data: Record<string, any>) {
  try {
    const res = await fetchApi(`/workflows/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteWorkflowAction(id: string) {
  try {
    await fetchApi(`/workflows/${id}`, {
      method: "DELETE",
    });

    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export interface ExecuteWorkflowOptions {
  test?: boolean;
  mode?: "single" | "upto";
  nodeId?: string;
  pinnedData?: Record<string, any>;
}

export async function executeWorkflowAction(id: string, options?: ExecuteWorkflowOptions) {
  try {
    let url = `/workflows/${id}/execute`;
    const params = new URLSearchParams();
    
    if (options?.test) params.append("test", "true");
    if (options?.mode) params.append("mode", options.mode);
    if (options?.nodeId) params.append("nodeId", options.nodeId);
    // Sempre envia editor=true quando executado a partir do editor.
    // Isto activa eventos WebSocket em tempo real no canvas do editor.
    params.append("editor", "true");
    
    const queryString = params.toString();
    if (queryString) {
      url += `?${queryString}`;
    }

    const res = await fetchApi(url, {
      method: "POST",
      body: options?.pinnedData ? JSON.stringify({ pinnedData: options.pinnedData }) : undefined,
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function testWebhookAction(id: string, payload?: any) {
  try {
    const res = await fetchApi(`/webhooks/${id}/test`, {
      method: "POST",
      body: JSON.stringify(payload || { test: true, timestamp: new Date().toISOString() }),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowVersionsAction(id: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/versions`, {
      method: "GET",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function restoreWorkflowVersionAction(id: string, versionId: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/versions/${versionId}/restore`, {
      method: "POST",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowAction(id: string) {
  return await fetchApi(`/workflows/${id}`);
}

export async function publishWorkflowAction(id: string, version?: number) {
  try {
    const res = await fetchApi(`/workflows/${id}/publish`, {
      method: "POST",
      body: version ? JSON.stringify({ version }) : undefined,
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
