"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom } from "jotai";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { NodeStatus } from "@/components/node-status-indicator";
import { getWsToken } from "@/features/auth/actions/get-ws-token";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

interface WsEvent {
  type: string;
  nodeId?: string;
  status?: string;
  step?: string;
  retry?: number;
  message?: string;
  output?: unknown;
}

export function useWorkflowWebSocket() {
  const [, setNodes] = useAtom(nodesAtom);
  const [, setEdges] = useAtom(edgesAtom);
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
  }, [setNodes, setEdges]);

  const connect = useCallback(async () => {
    const token = await getWsToken();
    if (!token) return;

    const url = `${WS_BASE}/api/ws?token=${token}`;
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      reconnectAttempts.current = 0;
      executionStartedRef.current = false;
    };

    ws.onmessage = (event) => {
      try {
        const data: WsEvent = JSON.parse(event.data);
        handleMessage(data);
      } catch {
        // ignore malformed messages
      }
    };

    ws.onclose = () => {
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        reconnectTimeoutRef.current = setTimeout(() => connect(), delay);
      }
    };

    ws.onerror = () => {
      ws.close();
    };
  }, []);

  const handleMessage = useCallback(
    (data: WsEvent) => {
      if (data.type === "node-status" && data.nodeId && data.status) {
        if (!executionStartedRef.current && data.status === "loading") {
          executionStartedRef.current = true;
          resetNodesToInitial();
        }

        const status = data.status as NodeStatus;

        setNodes((prev) =>
          prev.map((node) => {
            if (node.id === data.nodeId) {
              return {
                ...node,
                data: { ...node.data, status },
              };
            }
            return node;
          }),
        );

        setEdges((prev) =>
          prev.map((edge) => {
            if (status === "loading") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: true,
                  style: { ...edge.style, stroke: "#3b82f6", strokeWidth: 2 },
                };
              }
            }
            if (status === "success") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: false,
                  style: { ...edge.style, stroke: "#16a34a", strokeWidth: 2 },
                };
              }
            }
            if (status === "error") {
              if (edge.target === data.nodeId) {
                return {
                  ...edge,
                  animated: false,
                  style: { ...edge.style, stroke: "#dc2626", strokeWidth: 2 },
                };
              }
            }
            return edge;
          }),
        );
      }

      if (data.type === "execution-completed") {
        executionStartedRef.current = false;
        setEdges((prev) =>
          prev.map((edge) => ({
            ...edge,
            animated: false,
            style: {},
          })),
        );
      }
    },
    [setNodes, setEdges, resetNodesToInitial],
  );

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
