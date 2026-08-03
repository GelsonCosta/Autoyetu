import { fetchApi } from "@/lib/api";

/**
 * Regenerates the webhook secret for a given workflow.
 */
export async function regenerateWebhookSecretAction(workflowId: string) {
  try {
    const data = await fetchApi(`/workflows/${workflowId}/webhook-secret`, {
      method: "PUT",
    });

    return { success: true, secret: data.webhook_secret };
  } catch (error: unknown) {
    console.error("Error regenerating webhook secret:", error);
    const message = error instanceof Error ? error.message : "Erro desconhecido";
    return { success: false, error: message };
  }
}
