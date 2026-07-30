"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";
import { CreateWorkflowInput, UpdateWorkflowInput } from "../types/workflow.types";

export async function createWorkflowAction(data: CreateWorkflowInput) {
  try {
    const res = await fetchApi("/workflows", {
      method: "POST",
      body: JSON.stringify(data),
    });

    revalidatePath("/workflows");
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

    revalidatePath("/workflows");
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

    revalidatePath("/workflows");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function executeWorkflowAction(id: string, test?: boolean) {
  try {
    const url = test ? `/workflows/${id}/execute?test=true` : `/workflows/${id}/execute`;
    const res = await fetchApi(url, {
      method: "POST",
    });

    revalidatePath("/executions");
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

    revalidatePath("/executions");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowVersionsAction(id: string) {
  try {
    const res = await fetchApi(`/workflows/${id}/versions`, {
      method: "GET",
      cache: "no-store",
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
    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getWorkflowAction(id: string) {
  return await fetchApi(`/workflows/${id}`, {
    cache: "no-store",
  });
}

export async function publishWorkflowAction(id: string, version?: number) {
  try {
    const res = await fetchApi(`/workflows/${id}/publish`, {
      method: "POST",
      body: version ? JSON.stringify({ version }) : undefined,
    });

    revalidatePath("/workflows");
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
