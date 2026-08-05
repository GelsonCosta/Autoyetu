"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { toast } from "sonner";
import {
  nodesAtom,
  edgesAtom,
  nodeIODataAtom,
  activeExecutionIdAtom,
  editorModeAtom,
} from "../store/atoms";
import { NodeStatus } from "@/components/node-status-indicator";


import { fetchApi } from "@/lib/api";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

interface WsEvent {
  type: string;
  executionId?: string;
  nodeId?: string;
  status?: string;
  step?: string;
  retry?: number;
  message?: string;
  output?: unknown;
  data?: unknown;
}

export function useWorkflowWebSocket() {
  const [, setNodes] = useAtom(nodesAtom);
  const [, setEdges] = useAtom(edgesAtom);
  const [, setNodeIOData] = useAtom(nodeIODataAtom);
  const activeExecutionId = useAtomValue(activeExecutionIdAtom);
  const activeExecutionIdRef = useRef(activeExecutionId);
  const setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  useEffect(() => {
    activeExecutionIdRef.current = activeExecutionId;
  }, [activeExecutionId]);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;
  const executionStartedRef = useRef(false);

  const resetNodesToInitial = useCallback(() => {
    setNodes((prev) =>
      prev.map((node) => ({
        ...node,
        data: { ...node.data, status: "initial" as NodeStatus },
      })),
    );
    setEdges((prev) =>
      prev.map((edge) => ({
        ...edge,
        animated: false,
        style: {},
      })),
    );
    // Clear I/O data for new execution
    setNodeIOData({});
  }, [setNodes, setEdges, setNodeIOData]);

  const handleMessage = useCallback(
    (data: WsEvent) => {
      console.log("[Editor WebSocket Event]", data);

      // Regra de Ouro: Ignora eventos de nodes se o evento tiver um executionId diferente do activeExecutionId.
      // Se não houver activeExecutionId definido (EDIT_MODE), ignoramos atualizações visuais de execuções em background.
      if (
        data.type === "node-status" ||
        data.type === "node-input" ||
        data.type === "node-output"
      ) {
        if (!activeExecutionIdRef.current) return;
        if (data.executionId && data.executionId !== activeExecutionIdRef.current) return;
      }

      switch (data.type) {
        case "node-status": {
          if (!data.nodeId || !data.status) return;
          const status = data.status as NodeStatus;
          const nodeId = data.nodeId;

          console.log(`[WS Node Status] Node: ${nodeId} -> ${status}`);

          if (!executionStartedRef.current && status === "loading") {
            executionStartedRef.current = true;
            resetNodesToInitial();
          }

          if (status === "loading") {
            setNodes((prev) =>
              prev.map((node) =>
                node.id === nodeId ? { ...node, data: { ...node.data, status: "loading" } } : node
              )
            );
            setEdges((prev) =>
              prev.map((edge) =>
                edge.target === nodeId
                  ? { ...edge, animated: true, style: { ...edge.style, stroke: "#3b82f6", strokeWidth: 2 } }
                  : edge
              )
            );
          } else {
            // Garantir que a animação de "loading" fica visível por pelo menos 300ms
            setTimeout(() => {
              setNodes((prev) =>
                prev.map((node) =>
                  node.id === nodeId ? { ...node, data: { ...node.data, status } } : node
                )
              );
              setEdges((prev) =>
                prev.map((edge) => {
                  if (edge.target === nodeId) {
                    if (status === "success") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#16a34a", strokeWidth: 2 } };
                    }
                    if (status === "error") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#dc2626", strokeWidth: 2 } };
                    }
                    if (status === "paused") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#f59e0b", strokeWidth: 2 } };
                    }
                  }
                  return edge;
                })
              );
            }, 300);
          }
          break;
        }

        case "node-input": {
          if (!data.nodeId || !data.data) return;
          console.log(`[WS Node Input] Node: ${data.nodeId}`, data.data);
          setNodeIOData((prev) => ({
            ...prev,
            [data.nodeId!]: {
              ...prev[data.nodeId!],
              input: data.data,
            },
          }));
          break;
        }

        case "node-output": {
          if (!data.nodeId || !data.data) return;
          console.log(`[WS Node Output] Node: ${data.nodeId}`, data.data);
          setNodeIOData((prev) => ({
            ...prev,
            [data.nodeId!]: {
              ...prev[data.nodeId!],
              output: data.data,
            },
          }));
          break;
        }

        case "execution-completed": {
          console.log(`[WS Execution Completed] Status: ${data.status}`, data.message);
          if (!data.executionId || !activeExecutionIdRef.current || data.executionId === activeExecutionIdRef.current) {
            setTimeout(() => {
              executionStartedRef.current = false;
              setEdges((prev) =>
                prev.map((edge) => ({
                  ...edge,
                  animated: false,
                })),
              );
              setActiveExecutionId(null);
              setEditorMode("EDIT_MODE");
            }, 700);
          }
          break;
        }

        case "oauth-success": {
          console.log("[WS OAuth Success]", data.message, data.data);
          toast.success(data.message || "Conexão OAuth2 estabelecida com sucesso!");
          break;
        }
      }
    },
    [setNodes, setEdges, setNodeIOData, resetNodesToInitial, setActiveExecutionId, setEditorMode],
  );

  const connect = useCallback(async () => {
    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res.token;
    } catch {
      return;
    }
    if (!token) return;

    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${protocol}//${window.location.host}/api/ws?token=${encodeURIComponent(token)}`;
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log("[WS] Editor WebSocket connected successfully!");
      reconnectAttempts.current = 0;
      executionStartedRef.current = false;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsEvent = JSON.parse(event.data);
        handleMessage(data);
      } catch (err) {
        console.warn("[WS] Error parsing JSON message:", err, event.data);
      }
    };

    ws.onclose = (event) => {
      console.log("[WS] Editor WebSocket closed:", event.reason || "Connection lost");
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = (err) => {
      console.error("[WS] WebSocket error:", err);
      ws.close();
    };
  }, [handleMessage]);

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
}
