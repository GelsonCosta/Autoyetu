"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { toast } from "sonner";
import {
  nodesAtom,
  edgesAtom,
  nodeIODataAtom,
  nodeStreamingStateAtom,
  activeExecutionIdAtom,
  editorModeAtom,
} from "../store/atoms";
import { NodeStatus } from "@/components/node-status-indicator";
import { fetchApi } from "@/lib/api";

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
  const setNodeStreamingState = useSetAtom(nodeStreamingStateAtom);
  const activeExecutionId = useAtomValue(activeExecutionIdAtom);
  const activeExecutionIdRef = useRef(activeExecutionId);
  const _setActiveExecutionId = useSetAtom(activeExecutionIdAtom);
  const setEditorMode = useSetAtom(editorModeAtom);

  const editorMode = useAtomValue(editorModeAtom);
  const editorModeRef = useRef(editorMode);

  // Wrapper que actualiza o ref imediatamente (síncrono) E o atom (assíncrono via re-render).
  // Resolve a race condition: eventos WS podem chegar antes do useEffect sincronizar o ref.
  const setActiveExecutionId = useCallback((id: string | null) => {
    activeExecutionIdRef.current = id; // imediato — sem esperar re-render
    _setActiveExecutionId(id);
  }, [_setActiveExecutionId]);

  // useEffect como backup para manter o ref sincronizado com mudanças externas ao hook
  useEffect(() => {
    activeExecutionIdRef.current = activeExecutionId;
  }, [activeExecutionId]);

  useEffect(() => {
    editorModeRef.current = editorMode;
  }, [editorMode]);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 10;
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
    setNodeIOData({});
    setNodeStreamingState({});
  }, [setNodes, setEdges, setNodeIOData, setNodeStreamingState]);

  const handleMessage = useCallback(
    (data: WsEvent) => {
      console.log("[Editor WebSocket Event]", data);

      // Filtro estrito por executionId para eventos de nodes.
      // Só processa eventos onde executionId === activeExecutionId exactamente.
      // Isto protege o editor de execuções de produção (scheduler, webhooks em prod, etc.)
      // mesmo que o backend envie algum evento inesperadamente.
      if (
        data.type === "node-status" ||
        data.type === "node-input" ||
        data.type === "node-output" ||
        data.type === "stream_chunk"
      ) {
        let activeId = activeExecutionIdRef.current;
        const currentMode = editorModeRef.current;

        // Se estamos à escuta de um webhook e chega um evento de node (que contém o executionId)
        if (currentMode === "WEBHOOK_LISTENING" && !activeId && data.executionId) {
          console.log(`[WS] First event received while listening for webhook. Locking to ExecutionID: ${data.executionId}`);
          setActiveExecutionId(data.executionId);
          setEditorMode("EXECUTION_MODE");
          activeId = data.executionId;
        }

        // Sem execução de teste activa no editor → ignora qualquer evento de node
        if (!activeId) return;
        // executionId do evento não coincide com a execução activa → ignora
        if (data.executionId && data.executionId !== activeId) return;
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
          if (!data.nodeId) return;
          const outputData = data.data ?? data.output;
          if (!outputData) return;
          console.log(`[WS Node Output] Node: ${data.nodeId}`, outputData);
          setNodeIOData((prev) => ({
            ...prev,
            [data.nodeId!]: {
              ...prev[data.nodeId!],
              output: outputData,
            },
          }));
          break;
        }

        case "stream_chunk": {
          const chunk = (data.output || data.data) as any;
          if (!chunk) return;
          const targetNodeId = chunk.nodeId || data.nodeId;
          if (!targetNodeId) return;

          setNodeStreamingState((prev) => {
            const current = prev[targetNodeId] || {
              text: "",
              thought: "",
              toolCalls: [],
              isStreaming: true,
              timestamp: Date.now(),
            };

            if (chunk.type === "token") {
              return {
                ...prev,
                [targetNodeId]: {
                  ...current,
                  text: (current.text || "") + (chunk.content || ""),
                  isStreaming: true,
                  timestamp: Date.now(),
                },
              };
            } else if (chunk.type === "thought") {
              return {
                ...prev,
                [targetNodeId]: {
                  ...current,
                  thought: (current.thought || "") + (chunk.content || ""),
                  isStreaming: true,
                  timestamp: Date.now(),
                },
              };
            } else if (chunk.type === "tool_call") {
              const toolCalls = [...(current.toolCalls || [])];
              const dataObj = typeof chunk.data === "object" && chunk.data !== null ? (chunk.data as Record<string, any>) : {};
              const toolName = chunk.content || dataObj.name || dataObj.tool || "Ferramenta";
              const toolArgs = dataObj.args !== undefined ? dataObj.args : chunk.data;
              const iteration = dataObj.iteration;
              toolCalls.push({
                name: toolName,
                tool: toolName,
                args: toolArgs,
                iteration: iteration,
                timestamp: Date.now(),
              });
              return {
                ...prev,
                [targetNodeId]: {
                  ...current,
                  toolCalls,
                  isStreaming: true,
                  timestamp: Date.now(),
                },
              };
            } else if (chunk.type === "tool_result") {
              const toolCalls = [...(current.toolCalls || [])];
              const dataObj = typeof chunk.data === "object" && chunk.data !== null ? (chunk.data as Record<string, any>) : {};
              if (toolCalls.length > 0) {
                const last = toolCalls[toolCalls.length - 1];
                toolCalls[toolCalls.length - 1] = {
                  ...last,
                  result: dataObj.result !== undefined ? dataObj.result : chunk.data,
                  durationMs: dataObj.durationMs,
                  duration: dataObj.duration,
                  success: dataObj.success,
                  error: dataObj.error,
                };
              }
              return {
                ...prev,
                [targetNodeId]: {
                  ...current,
                  toolCalls,
                  isStreaming: true,
                  timestamp: Date.now(),
                },
              };
            } else if (chunk.type === "done") {
              const dataObj = typeof chunk.data === "object" && chunk.data !== null ? (chunk.data as Record<string, any>) : {};
              return {
                ...prev,
                [targetNodeId]: {
                  ...current,
                  isStreaming: false,
                  totalTokens: dataObj.totalTokens,
                },
              };
            }
            return prev;
          });
          break;
        }

        case "execution-completed": {
          console.log(`[WS Execution Completed] Status: ${data.status}`, data.message);
          setNodeStreamingState((prev) => {
            const next: typeof prev = {};
            for (const [k, v] of Object.entries(prev)) {
              next[k] = { ...v, isStreaming: false };
            }
            return next;
          });
          const activeId = activeExecutionIdRef.current;
          if (activeId && (!data.executionId || data.executionId === activeId)) {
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
    // Não abrir uma segunda conexão se já há uma activa
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) return;

    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res?.token || res?.ws_token;
    } catch {
      return;
    }
    if (!token) return;

    // Usar window.location para passar pelo proxy Vite (ws: true em vite.config.ts → localhost:8080)
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${protocol}//${window.location.host}/api/ws?token=${encodeURIComponent(token)}`;

    console.log("[WS] Connecting to:", url);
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
      console.log("[WS] Editor WebSocket closed:", event.code, event.reason || "Connection lost");
      wsRef.current = null;
      if (reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        console.log(`[WS] Reconnecting in ${delay}ms (attempt ${reconnectAttempts.current}/${maxReconnectAttempts})`);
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
