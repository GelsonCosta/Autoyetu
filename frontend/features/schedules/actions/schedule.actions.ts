"use server";

import { fetchApi } from "@/lib/api";
import { revalidatePath } from "next/cache";

export async function createScheduleAction(workflowId: string, cronExpr: string) {
  try {
    const res = await fetchApi(`/workflows/${workflowId}/schedule`, {
      method: "POST",
      body: JSON.stringify({ cron_expr: cronExpr }),
    });

    revalidatePath("/schedules");
    revalidatePath(`/workflows/${workflowId}`);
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

    revalidatePath("/schedules");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message };
  }
}
