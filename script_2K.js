import http from "k6/http";
import crypto from "k6/crypto";
import { check } from "k6";

// Configurações do seu Autoyetu
const BASE_URL = "http://host.docker.internal:8080";
const WORKFLOW_ID = "94ff248b-a7d9-4a5f-ada6-0fbd89dc286e";
const WEBHOOK_SECRET = ""; // Deixe vazio ('') se o Require Signature estiver desligado

export const options = {
  scenarios: {
    load_test: {
      executor: "shared-iterations",

      // Total de requests que serão executados
      iterations: 2000,

      // Máximo de VUs simultâneos
      vus: 50,

      // Tempo máximo permitido para o teste
      maxDuration: "5m",
    },
  },

  thresholds: {
    http_req_duration: ["p(95)<500"],
    http_req_failed: ["rate<0.05"],
  },
};

export default function () {
  const url = `${BASE_URL}/api/webhooks/${WORKFLOW_ID}`;

  const payload = JSON.stringify({
    event: "test_load",
    user_id: __VU,
    timestamp: Date.now(),
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  // Assinatura HMAC caso esteja habilitada
  if (WEBHOOK_SECRET !== "") {
    const signature = crypto.hmac(
      "sha256",
      WEBHOOK_SECRET,
      payload,
      "hex"
    );

    params.headers["X-Autoyetu-Signature"] = signature;
  }

  const res = http.post(url, payload, params);

  check(res, {
    "status é 200 ou 202": (r) =>
      r.status === 200 || r.status === 202,
  });
}