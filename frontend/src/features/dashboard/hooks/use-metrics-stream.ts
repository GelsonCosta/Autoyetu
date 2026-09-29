import { useEffect, useState, useRef } from "react";
import Cookies from "js-cookie";

export interface DashboardMetrics {
  role?: string;
  // User metrics
  user_workflows?: number;
  user_executions?: number;
  success_executions?: number;
  failed_executions?: number;
  // Admin metrics
  total_users?: number;
  total_workflows?: number;
  total_executions?: number;
  nodes_executed?: number;
  workflows_executed?: number;
  // Queue & Worker metrics (High performance O(1) Redis)
  queue_waiting?: number;
  queue_processing?: number;
  queue_total?: number;
  queue_used?: number;
  queue_size?: number;
  workers?: number;
  load_percentage?: number;
  load_per_worker?: number;
  executions_per_sec?: number;
}

export function useMetricsStream(initialData?: DashboardMetrics | null, workspaceIdParam?: string) {
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(initialData || null);
  const [isConnected, setIsConnected] = useState(false);
  const eventSourceRef = useRef<EventSource | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  // Sync initialData when provided or updated via query (or when workspace changes)
  useEffect(() => {
    setMetrics(initialData ?? null);
  }, [initialData, workspaceIdParam]);

  useEffect(() => {
    function connect() {
      if (typeof window === "undefined") return;

      const workspaceId = workspaceIdParam || Cookies.get("x-workspace-id");

      let apiBase = "/api";
      if (typeof import.meta !== "undefined" && (import.meta as any).env?.VITE_API_URL) {
        apiBase = (import.meta as any).env.VITE_API_URL;
      }

      // O EventSource não deixa pôr cabeçalhos, por isso a sessão vai pelo cookie — que o
      // `withCredentials` abaixo envia. O token já aqui andou como parâmetro da query, e um JWT de
      // 24 horas acaba em logs de acesso, histórico e Referer.
      const sseUrl = new URL(apiBase.replace(/\/$/, "") + "/metrics/stream", window.location.origin);
      if (workspaceId) {
        sseUrl.searchParams.set("workspace_id", workspaceId);
      }

      const eventSource = new EventSource(sseUrl.toString(), { withCredentials: true });
      eventSourceRef.current = eventSource;

      eventSource.onopen = () => {
        setIsConnected(true);
      };

      eventSource.onmessage = (event) => {
        try {
          if (!event.data) return;
          const data: DashboardMetrics = JSON.parse(event.data);
          setMetrics(data);
        } catch {
          // ignore malformed frame
        }
      };

      eventSource.onerror = () => {
        setIsConnected(false);
        eventSource.close();
        eventSourceRef.current = null;

        // Auto-reconnect after 3 seconds
        if (!reconnectTimeoutRef.current) {
          reconnectTimeoutRef.current = setTimeout(() => {
            reconnectTimeoutRef.current = null;
            connect();
          }, 3000);
        }
      };
    }

    connect();

    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
        reconnectTimeoutRef.current = null;
      }
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
      setIsConnected(false);
    };
  }, [workspaceIdParam]);

  return { metrics, isConnected };
}
