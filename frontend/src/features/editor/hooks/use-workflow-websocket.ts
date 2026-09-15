"use client";

import { useEffect, useRef, useCallback } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { toast } from "sonner";
import {
  nodesAtom,
  edgesAtom,
  nodeIODataAtom,
  nodeStreamingStateAtom,
  nodeRunMetricsAtom,
  workflowRunSummaryAtom,
  agentConsoleStateAtom,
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
  /** Node run time, and the total on the terminal event. */
  durationMs?: number;
  /** Why a node failed, sent with the error status. */
  errorMessage?: string;
}

export function useWorkflowWebSocket() {
  const [, setNodes] = useAtom(nodesAtom);
  const [, setEdges] = useAtom(edgesAtom);
  const [, setNodeIOData] = useAtom(nodeIODataAtom);
  const setNodeStreamingState = useSetAtom(nodeStreamingStateAtom);
  const setNodeRunMetrics = useSetAtom(nodeRunMetricsAtom);
  const setWorkflowRunSummary = useSetAtom(workflowRunSummaryAtom);
  const setAgentConsole = useSetAtom(agentConsoleStateAtom);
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
  const processedChunksRef = useRef<Set<string>>(new Set());
  const isConnectingRef = useRef(false);
  const isMountedRef = useRef(true);

  const resetNodesToInitial = useCallback(() => {
    processedChunksRef.current.clear();
    setNodes((prev) =>
      prev.map((node) => ({
        ...node,
        data: { ...node.data, status: "initial" as NodeStatus, error: undefined },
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
    // A new run starts from a clean slate: the previous run's times and failures would otherwise
    // stay on nodes this run never reaches, reading as if it had run them.
    setNodeRunMetrics({});
  }, [setNodes, setEdges, setNodeIOData, setNodeStreamingState, setNodeRunMetrics]);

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
        data.type === "node-retry" ||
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
            setWorkflowRunSummary({
              executionId: data.executionId || activeExecutionIdRef.current || "",
              status: "running",
              startedAt: Date.now(),
            });
          }

          // The run facts: how long the node took and, when it failed, why. Recorded on the same
          // events that drive the status ring, so the label and the ring can never disagree.
          const finishedAt = Date.now();
          setNodeRunMetrics((prev) => {
            const current = prev[nodeId];
            if (status === "loading") {
              return {
                ...prev,
                [nodeId]: {
                  status: "loading",
                  startedAt: finishedAt,
                  runs: (current?.runs ?? 0) + 1,
                },
              };
            }
            return {
              ...prev,
              [nodeId]: {
                status,
                startedAt: current?.startedAt,
                runs: current?.runs ?? 1,
                // The server's number is the authoritative one; the local clock is only a fallback
                // for events that arrive without it (an older backend, or a resumed run).
                durationMs:
                  data.durationMs ??
                  (current?.startedAt ? finishedAt - current.startedAt : undefined),
                error: data.errorMessage ?? current?.error,
              },
            };
          });

          if (status === "loading") {
            setNodes((prev) =>
              prev.map((node) =>
                node.id === nodeId ? { ...node, data: { ...node.data, status: "loading" } } : node
              )
            );
            setEdges((prev) =>
              prev.map((edge) => {
                const connectsToNode = edge.target === nodeId || edge.source === nodeId;
                if (!connectsToNode) return edge;

                const isSub =
                  edge.targetHandle === "model" ||
                  edge.sourceHandle === "model" ||
                  edge.targetHandle === "tools" ||
                  edge.sourceHandle === "tool" ||
                  edge.sourceHandle === "tools" ||
                  edge.targetHandle === "memory" ||
                  edge.sourceHandle === "memory" ||
                  edge.targetHandle === "embedding" ||
                  edge.sourceHandle === "embedding" ||
                  edge.targetHandle === "vectorStore" ||
                  edge.sourceHandle === "vectorStore" ||
                  edge.targetHandle === "document" ||
                  edge.sourceHandle === "document";

                if (isSub) {
                  const isModelOrMemory =
                    edge.targetHandle === "model" ||
                    edge.sourceHandle === "model" ||
                    edge.targetHandle === "memory" ||
                    edge.sourceHandle === "memory";

                  if (isModelOrMemory) {
                    return { ...edge, animated: false };
                  }

                  // Linhas de ferramentas SÓ devem animar se o nó em loading for a própria ferramenta!
                  // NUNCA quando for o AI Agent executando.
                  const isToolItselfExecuting = edge.source === nodeId;
                  return { ...edge, animated: isToolItselfExecuting };
                }

                // Aresta de fluxo linear principal
                return { ...edge, animated: true };
              })
            );
          } else {
            // Garantir que a animação de "loading" fica visível por pelo menos 300ms
            setTimeout(() => {
              setNodes((prev) =>
                prev.map((node) =>
                  node.id === nodeId
                    ? {
                        ...node,
                        data: {
                          ...node.data,
                          status,
                          // The node's settings panel reads its error from here, and its ERROR tab
                          // existed but was always empty because nothing ever wrote this field.
                          error:
                            status === "error"
                              ? {
                                  message:
                                    data.errorMessage ||
                                    (node.data?.error as { message?: string } | undefined)?.message,
                                }
                              : undefined,
                        },
                      }
                    : node
                )
              );
              setEdges((prev) =>
                prev.map((edge) => {
                  if (edge.target === nodeId || edge.source === nodeId) {
                    if (status === "success") {
                      return { ...edge, animated: false };
                    }
                    if (status === "error") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#dc2626" } };
                    }
                    if (status === "paused") {
                      return { ...edge, animated: false, style: { ...edge.style, stroke: "#f59e0b" } };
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

          // Deduplicação estrita de chunks para evitar tokens/thoughts duplicados
          const chunkKey = chunk.id
            ? chunk.id
            : `${data.executionId || ""}_${targetNodeId}_${chunk.type}_${chunk.index ?? chunk.timestamp ?? ""}_${chunk.content || ""}`;

          if (processedChunksRef.current.has(chunkKey)) {
            return;
          }
          processedChunksRef.current.add(chunkKey);
          if (processedChunksRef.current.size > 3000) {
            const iter = processedChunksRef.current.values();
            for (let i = 0; i < 1000; i++) {
              const val = iter.next().value;
              if (val) processedChunksRef.current.delete(val);
            }
          }

          // Garante que o console de execução da IDE seja aberto para o nó em streaming
          setAgentConsole((prev) => {
            if (!prev.open || prev.activeNodeId !== targetNodeId) {
              return { ...prev, open: true, activeNodeId: targetNodeId };
            }
            return prev;
          });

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
              const iteration = dataObj.iteration || 1;
              const callId = dataObj.id || `${toolName}_${iteration}`;

              // Procura se a chamada de ferramenta já foi registrada anteriormente
              const existingIdx = toolCalls.findIndex(
                (tc) => tc.id === callId || (tc.name === toolName && tc.iteration === iteration && tc.status === "running")
              );

              if (existingIdx >= 0) {
                // Atualiza in-place para não instanciar elementos duplicados
                toolCalls[existingIdx] = {
                  ...toolCalls[existingIdx],
                  id: callId,
                  name: toolName,
                  tool: toolName,
                  args: toolArgs,
                  iteration: iteration,
                  status: "running",
                };
              } else {
                toolCalls.push({
                  id: callId,
                  name: toolName,
                  tool: toolName,
                  args: toolArgs,
                  iteration: iteration,
                  status: "running",
                  timestamp: Date.now(),
                });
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
            } else if (chunk.type === "tool_result") {
              const toolCalls = [...(current.toolCalls || [])];
              const dataObj = typeof chunk.data === "object" && chunk.data !== null ? (chunk.data as Record<string, any>) : {};
              const toolName = chunk.content || dataObj.name || dataObj.tool || "Ferramenta";
              const iteration = dataObj.iteration;
              const callId = dataObj.id || (iteration ? `${toolName}_${iteration}` : undefined);

              // 1. Procura primeiro por callId
              let targetIdx = callId ? toolCalls.findIndex((tc) => tc.id === callId) : -1;
              // 2. Se não encontrou por ID, procura por nome de ferramenta que esteja no estado "running"
              if (targetIdx === -1 && toolName) {
                targetIdx = toolCalls.findIndex((tc) => tc.name === toolName && (tc.status === "running" || tc.result === undefined));
              }
              // 3. Se ainda não encontrou, busca o último que esteja em "running"
              if (targetIdx === -1 && toolCalls.length > 0) {
                for (let i = toolCalls.length - 1; i >= 0; i--) {
                  if (toolCalls[i].status === "running" || toolCalls[i].result === undefined) {
                    targetIdx = i;
                    break;
                  }
                }
              }
              // 4. Fallback final: último item do array
              if (targetIdx === -1 && toolCalls.length > 0) {
                targetIdx = toolCalls.length - 1;
              }

              const isSuccess = dataObj.success !== false && !dataObj.error;
              const resultData = dataObj.result !== undefined ? dataObj.result : chunk.data;

              if (targetIdx >= 0) {
                // ATUALIZAÇÃO IN-PLACE DO MESMO ELEMENTO!
                toolCalls[targetIdx] = {
                  ...toolCalls[targetIdx],
                  result: resultData,
                  durationMs: dataObj.durationMs,
                  duration: dataObj.duration,
                  success: isSuccess,
                  error: dataObj.error,
                  status: isSuccess ? "success" : "error",
                };
              } else {
                toolCalls.push({
                  id: callId || `${toolName}_${Date.now()}`,
                  name: toolName,
                  tool: toolName,
                  result: resultData,
                  durationMs: dataObj.durationMs,
                  duration: dataObj.duration,
                  success: isSuccess,
                  error: dataObj.error,
                  status: isSuccess ? "success" : "error",
                  timestamp: Date.now(),
                });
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

        case "node-retry": {
          // Emitted while a node backs off between attempts. Without this the canvas showed a node
          // sitting in "loading" for seconds with nothing to explain the wait.
          if (!data.nodeId) return;
          setNodeRunMetrics((prev) => {
            const current = prev[data.nodeId!];
            if (!current) return prev;
            return { ...prev, [data.nodeId!]: { ...current, retry: data.retry ?? 1 } };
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
            setWorkflowRunSummary((prev) =>
              prev
                ? {
                    ...prev,
                    status: data.status === "failed" ? "failed" : "success",
                    durationMs: data.durationMs ?? Date.now() - prev.startedAt,
                  }
                : prev,
            );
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
    [
      setNodes,
      setEdges,
      setNodeIOData,
      setNodeRunMetrics,
      setWorkflowRunSummary,
      resetNodesToInitial,
      setActiveExecutionId,
      setEditorMode,
    ],
  );

  const handleMessageRef = useRef(handleMessage);
  useEffect(() => {
    handleMessageRef.current = handleMessage;
  });

  const connect = useCallback(async () => {
    if (isConnectingRef.current) return;
    if (
      wsRef.current &&
      (wsRef.current.readyState === WebSocket.OPEN || wsRef.current.readyState === WebSocket.CONNECTING)
    ) {
      return;
    }

    isConnectingRef.current = true;
    let token = "";
    try {
      const res = await fetchApi("/auth/ws-token");
      token = res?.token || res?.ws_token;
    } catch {
      isConnectingRef.current = false;
      return;
    } finally {
      isConnectingRef.current = false;
    }

    if (!isMountedRef.current || !token) return;

    // Se nesse meio tempo outra conexão foi estabelecida, não criar uma segunda
    if (
      wsRef.current &&
      (wsRef.current.readyState === WebSocket.OPEN || wsRef.current.readyState === WebSocket.CONNECTING)
    ) {
      return;
    }

    // Fechar com segurança qualquer socket anterior
    if (wsRef.current) {
      try {
        wsRef.current.close();
      } catch {}
      wsRef.current = null;
    }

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
        handleMessageRef.current(data);
      } catch (err) {
        console.warn("[WS] Error parsing JSON message:", err, event.data);
      }
    };

    ws.onclose = (event) => {
      console.log("[WS] Editor WebSocket closed:", event.code, event.reason || "Connection lost");
      if (wsRef.current === ws) {
        wsRef.current = null;
      }
      if (isMountedRef.current && reconnectAttempts.current < maxReconnectAttempts) {
        const delay = Math.min(1000 * 2 ** reconnectAttempts.current, 30000);
        reconnectAttempts.current++;
        console.log(`[WS] Reconnecting in ${delay}ms (attempt ${reconnectAttempts.current}/${maxReconnectAttempts})`);
        reconnectTimeoutRef.current = setTimeout(() => {
          if (isMountedRef.current) connect();
        }, delay);
      }
    };

    ws.onerror = (err) => {
      console.error("[WS] WebSocket error:", err);
      ws.close();
    };
  }, []);

  useEffect(() => {
    isMountedRef.current = true;
    connect();
    return () => {
      isMountedRef.current = false;
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        try {
          wsRef.current.close();
        } catch {}
        wsRef.current = null;
      }
    };
  }, [connect]);
}
