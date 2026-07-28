"use server";

import { fetchApi } from "@/lib/api";

export async function getExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}`, {
      cache: "no-store",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getExecutionLogsAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/logs`, {
      cache: "no-store",
    });
    return { success: true, logs: res?.logs || [] };
  } catch (error: any) {
    return { success: false, error: error.message, logs: [] };
  }
}

export async function updateNodeNameAction(
  executionId: string,
  nodeId: string,
  nodeName: string
) {
  try {
    const res = await fetchApi(`/executions/${executionId}/logs/${nodeId}`, {
      method: "PATCH",
      body: JSON.stringify({ node_name: nodeName }),
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function resumeExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/resume`, {
      method: "POST",
    });
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

