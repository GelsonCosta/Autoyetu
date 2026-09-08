import { fetchApi } from "@/lib/api";

export async function getExecutionAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}`);
    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function getExecutionLogsAction(id: string) {
  try {
    const res = await fetchApi(`/executions/${id}/logs`);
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

export async function retryFromNodeAction(executionId: string, nodeId: string) {
  try {
    const res = await fetchApi(`/executions/${executionId}/retry-from-node/${nodeId}`, {
      method: "POST",
    });
    return { success: true, data: res, executionId: res?.executionId };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
