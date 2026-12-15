import axios, { AxiosError, AxiosRequestConfig } from "axios";
import Cookies from "js-cookie";
import { appPath } from "./app-path";
import { clearStoredSession } from "./session-storage";

// Relativo por omissão: em produção o SPA e a API estão na mesma origem (o SPA em /app, a API em
// /api), e em desenvolvimento o proxy do Vite trata do encaminhamento. O fallback anterior apontava
// para localhost:8080 — num deploy sem VITE_API_URL definido, todos os pedidos iam para a máquina
// de quem abrisse a página.
const API_URL = import.meta.env.VITE_API_URL || "/api";

export const api = axios.create({
  baseURL: API_URL,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  // Sem cabeçalho Authorization: a sessão viaja no cookie HttpOnly, que o browser anexa sozinho
  // (`withCredentials`). O SPA e a API estão na mesma origem, por isso o cookie chega a todos os
  // pedidos — incluindo ao WebSocket, que deixou de precisar do token na query string.
  const workspaceId = Cookies.get("x-workspace-id");
  if (workspaceId && !config.headers["X-Workspace-ID"]) {
    config.headers["X-Workspace-ID"] = workspaceId;
  }

  return config;
});

// A rejected token must end the session on the client too, otherwise the app keeps rendering
// authenticated pages whose every request fails. The guard on /auth/me is excluded so the router can
// perform its own client-side redirect instead of fighting a full page reload.
//
// /auth/verify-email fica de fora pela mesma razão que /auth/login: um link de confirmação expirado
// devolve 400 com a explicação, e sem a exclusão a página recarregava para /login e a pessoa nunca
// chegava a ler porquê. /auth/resend-verification responde 503 quando o SMTP ainda não está
// configurado — esse caminho tem de chegar à interface, não virar um reload.
api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const status = error.response?.status;
    const url = error.config?.url || "";

    const isAuthFlow =
      url.includes("/auth/me") ||
      url.includes("/auth/login") ||
      url.includes("/auth/verify-email") ||
      url.includes("/auth/resend-verification") ||
      url.includes("/auth/google");

    if (status === 401 && !isAuthFlow) {
      clearStoredSession();

      if (typeof window !== "undefined" && !window.location.pathname.startsWith(appPath("/login"))) {
        window.location.href = appPath("/login");
      }
    }

    return Promise.reject(error);
  },
);

export async function fetchApi(endpoint: string, options: AxiosRequestConfig & { body?: any; cache?: any } = {}) {
  try {
    const method = (options.method || "GET").toLowerCase();
    const data = options.body ? (typeof options.body === "string" ? JSON.parse(options.body) : options.body) : options.data;

    const response = await api.request({
      url: endpoint,
      method,
      data,
      headers: options.headers,
      params: options.params,
    });

    return response.data;
  } catch (error: any) {
    if (axios.isAxiosError(error)) {
      const serverMessage = error.response?.data?.error || error.response?.data?.message || error.response?.data;
      const errorMessage = typeof serverMessage === "string" ? serverMessage : error.message;
      throw new Error(errorMessage || `Erro na API: ${error.response?.status}`);
    }
    throw error;
  }
}

/**
 * Origem pública do backend (ex: "http://192.168.1.10:8080"), usada para
 * construir URLs completos de webhooks, chat público e WebSocket sem fixar
 * localhost.
 */
export function getApiOrigin(): string {
  const envUrl =
    (typeof import.meta !== "undefined" && (import.meta as any).env?.VITE_API_URL) ||
    (typeof process !== "undefined" && process.env?.NEXT_PUBLIC_API_URL) ||
    "";
  if (envUrl) {
    return String(envUrl).replace(/\/api\/?$/, "").replace(/\/+$/, "");
  }
  if (typeof window !== "undefined" && window.location?.origin) {
    return window.location.origin;
  }
  return "http://localhost:8080";
}

/**
 * URL do WebSocket.
 *
 * Deixou de levar `?token=`: o cookie de sessão acompanha o handshake, porque o SPA e a API estão
 * na mesma origem. Um JWT de 24 horas na query string ficava registado em claro nos logs de acesso
 * do servidor, no histórico do browser e em qualquer `Referer` que saísse da página.
 */
export function getWsUrl(): string {
  const envApiUrl =
    (typeof process !== "undefined" && process.env?.NEXT_PUBLIC_API_URL) ||
    (typeof import.meta !== "undefined" && (import.meta as any).env?.VITE_API_URL) ||
    `${getApiOrigin()}/api`;

  let wsUrl = String(envApiUrl).replace(/^http/, "ws");
  if (!wsUrl.endsWith("/ws")) {
    if (wsUrl.endsWith("/api")) {
      wsUrl = `${wsUrl}/ws`;
    } else {
      wsUrl = `${wsUrl}/api/ws`;
    }
  }

  return wsUrl;
}


/**
 * Base URL for the API, honouring the Vite proxy in development.
 *
 * Shared by the copilot streams, which cannot use the axios instance: they need a raw `fetch` to
 * read the response body as a stream, and a raw fetch has to build its own URL.
 */
export const getBaseApiUrl = (): string => {
  if (typeof window !== "undefined") {
    const envUrl = (import.meta as any).env?.VITE_API_URL;
    if (envUrl) return envUrl.replace(/\/+$/, "");
    return "/api";
  }
  return "http://localhost:8080/api";
};
