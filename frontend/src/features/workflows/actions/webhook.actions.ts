import { fetchApi } from "@/lib/api";

/**
 * Fetches the webhook HMAC secret for a workflow.
 *
 * O segredo já não vem no payload do workflow: é uma chave que valida chamadas vindas de fora, por
 * isso só é pedida quando alguém abre o painel que a mostra.
 */
export async function getWebhookSecretAction(workflowId: string) {
  try {
    const data = await fetchApi(`/workflows/${workflowId}/webhook-secret`);
    return { success: true, secret: (data?.webhook_secret as string) ?? "" };
  } catch (error: unknown) {
    console.error("Error fetching webhook secret:", error);
    const message = error instanceof Error ? error.message : "Erro desconhecido";
    return { success: false, error: message, secret: "" };
  }
}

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

/**
 * Fetches quarantined dead letter webhooks for a given workflow.
 */
export async function getWebhookDeadLettersAction(workflowId: string, status?: string) {
  try {
    const query = status ? `?status=${encodeURIComponent(status)}` : "";
    const res = await fetchApi(`/webhooks/${workflowId}/dead-letters${query}`);
    return { success: true, deadLetters: res?.deadLetters || [] };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Erro desconhecido";
    return { success: false, error: message, deadLetters: [] };
  }
}

/**
 * Resubmits a quarantined webhook from the DLQ for execution.
 */
export async function reprocessWebhookDeadLetterAction(id: string) {
  try {
    const res = await fetchApi(`/webhooks/dead-letters/${id}/reprocess`, {
      method: "POST",
    });
    return { success: true, data: res, executionId: res?.executionId };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Erro ao reprocessar webhook";
    return { success: false, error: message };
  }
}

/**
 * Discards a quarantined dead letter webhook.
 */
export async function discardWebhookDeadLetterAction(id: string) {
  try {
    const res = await fetchApi(`/webhooks/dead-letters/${id}`, {
      method: "DELETE",
    });
    return { success: true, data: res };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "Erro ao descartar webhook";
    return { success: false, error: message };
  }
}
