"use server";

import { revalidatePath } from "next/cache";

/**
 * Regenerates the webhook secret for a given workflow.
 */
export async function regenerateWebhookSecretAction(workflowId: string) {
  try {
    const apiUrl = process.env.API_URL || "http://localhost:8080/api";
    
    const response = await fetch(`${apiUrl}/workflows/${workflowId}/webhook-secret`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
    });

    if (!response.ok) {
      const errorText = await response.text();
      return { success: false, error: errorText || "Falha ao regenerar o secret" };
    }

    const data = await response.json();
    revalidatePath("/workflows");
    revalidatePath(`/workflows/${workflowId}`);
    return { success: true, secret: data.webhook_secret };
  } catch (error: unknown) {
    console.error("Error regenerating webhook secret:", error);
    const message = error instanceof Error ? error.message : "Erro desconhecido";
    return { success: false, error: message };
  }
}
