import axios, { AxiosError, AxiosRequestConfig } from "axios";
import Cookies from "js-cookie";
import { appPath } from "./app-path";
import { clearStoredSession } from "./session-storage";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

export const api = axios.create({
  baseURL: API_URL,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  const token = Cookies.get("token");
  if (token && !config.headers["Authorization"]) {
    config.headers["Authorization"] = `Bearer ${token}`;
  }

  const workspaceId = Cookies.get("x-workspace-id");
  if (workspaceId && !config.headers["X-Workspace-ID"]) {
    config.headers["X-Workspace-ID"] = workspaceId;
  }

  return config;
});

// A rejected token must end the session on the client too, otherwise the app keeps rendering
// authenticated pages whose every request fails. The guard on /auth/me is excluded so the router can
// perform its own client-side redirect instead of fighting a full page reload.
api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const status = error.response?.status;
    const url = error.config?.url || "";

    if (status === 401 && !url.includes("/auth/me") && !url.includes("/auth/login")) {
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

export function getWsUrl(token: string): string {
  let envApiUrl = "http://localhost:8080/api";
  if (typeof process !== "undefined" && process.env?.NEXT_PUBLIC_API_URL) {
    envApiUrl = process.env.NEXT_PUBLIC_API_URL;
  } else if (typeof import.meta !== "undefined" && (import.meta as any).env?.VITE_API_URL) {
    envApiUrl = (import.meta as any).env.VITE_API_URL;
  }

  let wsUrl = envApiUrl.replace(/^http/, "ws");
  if (!wsUrl.endsWith("/ws")) {
    if (wsUrl.endsWith("/api")) {
      wsUrl = `${wsUrl}/ws`;
    } else {
      wsUrl = `${wsUrl}/api/ws`;
    }
  }

  return `${wsUrl}?token=${encodeURIComponent(token)}`;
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

/**
 * Resolves the bearer token used for a streaming request.
 *
 * A fresh token is preferred over the cached one. A cached JWT goes stale while a tab stays open —
 * the WebSocket, which asks for a token on every connection, keeps working, while a request carrying
 * the cached one is refused with an opaque 401 and the feature breaks for no visible reason. The
 * cache is only a fallback for when the endpoint cannot be reached.
 */
export async function resolveToken(): Promise<string> {
  try {
    const response = await fetchApi("/auth/ws-token");
    const fresh = response?.token || response?.ws_token || response?.wsToken || "";
    if (fresh) {
      Cookies.set("token", fresh, { path: "/", sameSite: "lax" });
      localStorage.setItem("token", fresh);
      return fresh;
    }
  } catch {
    // Fall through to whatever is cached.
  }

  return (
    Cookies.get("token") ||
    localStorage.getItem("token") ||
    sessionStorage.getItem("token") ||
    ""
  );
}
