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
