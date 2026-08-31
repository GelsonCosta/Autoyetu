import http from "k6/http";
import crypto from "k6/crypto";
import { check, sleep } from "k6";

// Configurações do seu Autoyetu
const BASE_URL = "http://host.docker.internal:8080";
const WORKFLOW_ID = "ef9f66aa-fd3c-48d5-9e72-e80de0ea8094";
const WEBHOOK_SECRET = ""; // Deixe vazio ('') se o Require Signature estiver desligado

// Configuração do Teste de Carga
export const options = {
  stages: [
    { duration: "30s", target: 50 }, // Sobe para 50 requisições simultâneas em 30s
    { duration: "1m", target: 50 }, // Mantém 50 requisições simultâneas por 1 minuto
    { duration: "20s", target: 0 }, // Desce gradualmente para 0
  ],
  thresholds: {
    http_req_duration: ["p(95)<500"], // 95% dos pedidos devem responder em menos de 500ms
    http_req_failed: ["rate<0.05"], // Menos de 5% de falhas
  },
};

export default function () {
  const url = `${BASE_URL}/api/webhook-test/${WORKFLOW_ID}`;

  // Payload que enviamos para o webhook
  const payload = JSON.stringify({
    event: "test_load",
    user_id: __VU, // ID da iteração virtual do K6
    timestamp: Date.now(),
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  // Se o workflow exigir assinatura HMAC, calculamos aqui
  if (WEBHOOK_SECRET !== "") {
    const signature = crypto.hmac("sha256", WEBHOOK_SECRET, payload, "hex");
    params.headers["X-Autoyetu-Signature"] = signature;
  }

  // Faz o pedido POST
  const res = http.post(url, payload, params);

  // Verifica se a resposta foi 200 OK ou 202 Accepted
  check(res, {
    "status é 200 ou 202": (r) => r.status === 200 || r.status === 202,
  });
}
