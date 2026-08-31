"use client";

import { useEffect, useRef, useState, useCallback } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ExecutionLog } from "../types/execution.types";
import { fetchApi, getWsUrl } from "@/lib/api";

interface WsLogEvent {
  type: string;
  executionId?: string;
  nodeId?: string;
  status?: string;
  message?: string;
  step?: string;
}

export function useExecutionLogs(executionId: string, initialLogs: ExecutionLog[]) {
  const [logs, setLogs] = useState<ExecutionLog[]>(initialLogs);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;
  const queryClient = useQueryClient();

  // Atualizar logs quando initialLogs mudar
  useEffect(() => {
    setLogs(initialLogs);
  }, [initialLogs]);

  const connect = useCallback(async () => {
    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res?.token || res?.ws_token;
    } catch {
      return;
    }
    if (!token) return;

    const url = getWsUrl(token);
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttempts.current = 0;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsLogEvent = JSON.parse(event.data);

        // Se o evento pertencer a outra execução, ignorar para evitar re-renders desnecessários
        if (data.executionId && data.executionId !== executionId) {
          return;
        }

        if (data.type === "execution-completed") {
          // Invalida suavemente a query desta execução específica no React Query
          queryClient.invalidateQueries({ queryKey: ["execution", executionId] });
          queryClient.invalidateQueries({ queryKey: ["execution-logs", executionId] });
          return;
        }

        if ((data.type === "execution-log" || data.type === "node-status") && data.nodeId && data.status) {
          setLogs((prev) => {
            const existingIndex = prev.findIndex(
              (l) => l.node_id === data.nodeId && (l.status === "running" || (l.status as string) === "loading")
            );

            const normalizedStatus = (data.status === "loading" ? "running" : data.status) as ExecutionLog["status"];

            if (existingIndex >= 0) {
              // Atualizar log existente
              const updated = [...prev];
              updated[existingIndex] = {
                ...updated[existingIndex],
                status: normalizedStatus,
                message: data.message || updated[existingIndex].message,
              };
              return updated;
            }

            // Criar novo log
            const newLog: ExecutionLog = {
              id: crypto.randomUUID(),
              execution_id: data.executionId || executionId,
              node_id: data.nodeId || "",
              node_type: "",
              node_name: "",
              step_order: data.step ? parseInt(data.step) : prev.length,
              status: normalizedStatus,
              level: data.status === "error" ? "ERROR" : "SUCCESS",
              message: data.message || "",
              created_at: new Date().toISOString(),
            };
            return [...prev, newLog];
          });
        }
      } catch {
        // ignore malformed messages
      }
    };

    ws.onerror = () => {
      ws.close();
    };
  }, [executionId, queryClient]);

  useEffect(() => {
    if (!wsRef.current) return;

    wsRef.current.onclose = () => {
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };
  }, [connect]);

  useEffect(() => {
    connect();
    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
    };
  }, [connect]);

  const updateNodeName = useCallback(async (nodeId: string, nodeName: string) => {
    try {
      const res = await fetch(`/api/executions/logs/${nodeId}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ node_name: nodeName }),
      });

      if (res.ok) {
        setLogs((prev) =>
          prev.map((log) =>
            log.node_id === nodeId ? { ...log, node_name: nodeName } : log
          )
        );
      }
    } catch {
      // ignore
    }
  }, []);

  return { logs, updateNodeName };
}
