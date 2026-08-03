import { fetchApi } from "@/lib/api";

export async function createScheduleAction(workflowId: string, cronExpr: string) {
  try {
    const res = await fetchApi(`/workflows/${workflowId}/schedule`, {
      method: "POST",
      body: JSON.stringify({ cron_expr: cronExpr }),
    });

    return { success: true, data: res };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}

export async function deleteScheduleAction(id: string) {
  try {
    await fetchApi(`/schedules/${id}`, {
      method: "DELETE",
    });

    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
