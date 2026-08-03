import axios, { AxiosError, AxiosRequestConfig } from "axios";
import Cookies from "js-cookie";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

export const api = axios.create({
  baseURL: API_URL,
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  const token = Cookies.get("token");
  const workspaceId = Cookies.get("x-workspace-id");

  if (token && !config.headers.Authorization) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  if (workspaceId && !config.headers["X-Workspace-ID"]) {
    config.headers["X-Workspace-ID"] = workspaceId;
  }

  return config;
});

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
