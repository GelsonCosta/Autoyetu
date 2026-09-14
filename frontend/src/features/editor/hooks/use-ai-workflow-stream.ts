"use client";

import { useCallback, useRef } from "react";
import Cookies from "js-cookie";
import { useSetAtom, useAtomValue } from "jotai";
import {
  aiAssistantGeneratingAtom,
  aiAssistantCurrentStageAtom,
  aiAssistantMessagesAtom,
  aiAssistantThinkingAtom,
  aiAssistantStreamingTextAtom,
  aiAssistantPlanAtom,
  aiAssistantWarningsAtom,
  aiAssistantAutoApplyAtom,
  aiAssistantConversationIdAtom,
  aiAssistantToolActivityAtom,
  aiAssistantWebSearchAtom,
  AIAssistantMessage,
} from "../store/atoms";
import { fetchApi } from "@/lib/api";
import { toast } from "sonner";

const getBaseApiUrl = (): string => {
  if (typeof window !== "undefined") {
    const envUrl = (import.meta as any).env?.VITE_API_URL;
    if (envUrl) return envUrl.replace(/\/+$/, "");
    return "/api";
  }
  return "http://localhost:8080/api";
};

export interface StreamCallbacks {
  onPlanCompleted?: (graph: any) => Promise<void> | void;
  onError?: (error: string) => void;
}

/**
 * Resolves the bearer token used for the SSE request.
 *
 * A fresh token is preferred over the cached one. A cached JWT goes stale while a tab stays open —
 * the WebSocket, which asks for a token on every connection, keeps working, while a request carrying
 * the cached one is refused with an opaque 401 and the user sees the copilot break for no visible
 * reason. The cache is only a fallback for when the endpoint cannot be reached.
 */
async function resolveToken(): Promise<string> {
  try {
    const response = await fetchApi("/auth/ws-token");
    const fresh = response?.token || ws_res_token(response) || "";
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

function ws_res_token(response: any): string {
  return response?.ws_token || response?.wsToken || "";
}

export function useAIWorkflowStream(workflowId: string) {
  const setIsGenerating = useSetAtom(aiAssistantGeneratingAtom);
  const setCurrentStage = useSetAtom(aiAssistantCurrentStageAtom);
  const setMessages = useSetAtom(aiAssistantMessagesAtom);
  const setThinking = useSetAtom(aiAssistantThinkingAtom);
  const setStreamingText = useSetAtom(aiAssistantStreamingTextAtom);
  const setPendingPlan = useSetAtom(aiAssistantPlanAtom);
  const setWarnings = useSetAtom(aiAssistantWarningsAtom);
  const setToolActivity = useSetAtom(aiAssistantToolActivityAtom);
  const autoApply = useAtomValue(aiAssistantAutoApplyAtom);
  const webSearch = useAtomValue(aiAssistantWebSearchAtom);
  const conversationId = useAtomValue(aiAssistantConversationIdAtom);
  const setConversationId = useSetAtom(aiAssistantConversationIdAtom);

  // Holds the in-flight request so the user can stop generation at any time.
  const abortRef = useRef<AbortController | null>(null);
  const conversationIdRef = useRef<string | null>(conversationId);
  conversationIdRef.current = conversationId;
  // Read at send time: the toggle can flip while a stream is idle, and the ref keeps the callback
  // identity stable without dropping the latest value.
  const webSearchRef = useRef(webSearch);
  webSearchRef.current = webSearch;

  const stop = useCallback(() => {
    abortRef.current?.abort();
    abortRef.current = null;
    setIsGenerating(false);
    setCurrentStage("");
  }, [setCurrentStage, setIsGenerating]);

  const applyPlan = useCallback(
    async (plan: any, callbacks?: StreamCallbacks) => {
      if (!plan) return;
      setCurrentStage("A montar nós no canvas...");

      // Multi-agent is inline: the whole team — supervisor and specialists — is part of this plan
      // and lands on this canvas.
      if (callbacks?.onPlanCompleted) {
        await callbacks.onPlanCompleted(plan);
      }

      setPendingPlan(null);
      setCurrentStage("");
    },
    [setCurrentStage, setPendingPlan],
  );

  const sendPrompt = useCallback(
    async (
      prompt: string,
      currentNodes: any[],
      currentEdges: any[],
      callbacks?: StreamCallbacks,
      model?: string,
    ) => {
      if (!prompt.trim()) return;

      // Warnings are also shown as toasts: some of them (a rejected credential, missing parameters)
      // never reach the review panel, and silently keeping them in an atom is the same as hiding
      // them. Duplicates are collapsed and the list is capped so a bad plan cannot spam the user.
      const shownWarnings = new Set<string>();
      const showWarning = (message: string) => {
        if (!message || shownWarnings.has(message) || shownWarnings.size >= 4) return;
        shownWarnings.add(message);
        toast.warning(message);
      };

      // Resolved before anything is written to the thread: firing the request without a token comes
      // back as a bare 401, and the turn would be left showing a prompt that will never be answered.
      const token = await resolveToken();
      if (!token) {
        const message = "A sessão expirou. Volta a entrar para continuar.";
        toast.error(message);
        callbacks?.onError?.(message);
        return;
      }

      const controller = new AbortController();
      abortRef.current = controller;

      setIsGenerating(true);
      setCurrentStage("A conectar ao orquestrador de IA...");
      setThinking("");
      setStreamingText("");
      setWarnings([]);
      setToolActivity([]);

      const userMsg: AIAssistantMessage = {
        id: crypto.randomUUID(),
        role: "user",
        content: prompt,
        timestamp: Date.now(),
      };
      setMessages((prev) => [...prev, userMsg]);

      const workspaceId = Cookies.get("x-workspace-id");

      const payload = {
        conversationId: conversationIdRef.current || undefined,
        prompt,
        model: model || "deepseek-flash",
        workflowId,
        workspaceId,
        autoApply,
        allowWebSearch: webSearchRef.current,
        currentNodes: currentNodes
          .filter((n) => n.type !== "INITIAL" && (n.type as any) !== "initial")
          .map((n) => ({
            id: n.id,
            type: n.type,
            name: n.data?.name || n.data?.label || n.type,
            data: n.data,
            position: n.position,
          })),
        currentEdges: currentEdges.map((e) => ({
          id: e.id,
          source: e.source,
          target: e.target,
          sourceHandle: e.sourceHandle,
          targetHandle: e.targetHandle,
        })),
      };

      try {
        const baseApiUrl = getBaseApiUrl();
        // The token travels in the Authorization header only: query strings end up in access logs
        // and browser history.
        const endpoint = `${baseApiUrl}/workflows/${workflowId}/assistant/chat`;

        const headers: Record<string, string> = {
          "Content-Type": "application/json",
        };
        if (token) {
          headers["Authorization"] = `Bearer ${token}`;
        }
        if (workspaceId) {
          headers["X-Workspace-ID"] = workspaceId;
        }

        const response = await fetch(endpoint, {
          method: "POST",
          headers,
          credentials: "include",
          body: JSON.stringify(payload),
          signal: controller.signal,
        });

        if (!response.ok || !response.body) {
          let errDetail = `Erro de resposta do servidor (${response.status})`;
          try {
            const errJson = await response.json();
            if (errJson?.error) errDetail = errJson.error;
          } catch {
            // Ignore
          }
          throw new Error(errDetail);
        }

        const reader = response.body.getReader();
        const decoder = new TextDecoder();
        let buffer = "";

        while (true) {
          const { done, value } = await reader.read();
          if (done) break;

          buffer += decoder.decode(value, { stream: true });
          const parts = buffer.split("\n\n");
          buffer = parts.pop() || "";

          for (const block of parts) {
            if (!block.trim()) continue;

            const lines = block.split("\n");
            let eventType = "message";
            let dataStr = "";

            for (const line of lines) {
              if (line.startsWith("event: ")) {
                eventType = line.slice(7).trim();
              } else if (line.startsWith("data: ")) {
                dataStr = line.slice(6).trim();
              }
            }

            if (!dataStr) continue;

            let parsedPayload: any;
            try {
              parsedPayload = JSON.parse(dataStr);
            } catch {
              parsedPayload = dataStr;
            }

            switch (eventType) {
              case "conversation":
                if (parsedPayload?.conversationId) {
                  conversationIdRef.current = parsedPayload.conversationId;
                  setConversationId(parsedPayload.conversationId);
                }
                break;

              case "thinking":
                if (typeof parsedPayload === "object" && parsedPayload.message) {
                  setCurrentStage(parsedPayload.message);
                  if (parsedPayload.stage === "thought_complete") {
                    setThinking(parsedPayload.message);
                  }
                }
                break;

              case "thinking_chunk":
                setThinking((prev) => prev + String(parsedPayload));
                break;

              case "token":
                setStreamingText((prev) => prev + String(parsedPayload));
                break;

              case "tool_activity":
                if (parsedPayload?.tool) {
                  setToolActivity((prev) => [
                    ...prev,
                    {
                      tool: String(parsedPayload.tool),
                      status: String(parsedPayload.status || ""),
                      summary: String(parsedPayload.summary || ""),
                    },
                  ]);
                }
                break;

              case "warning":
                setWarnings((prev) => [...prev, String(parsedPayload)]);
                showWarning(String(parsedPayload));
                break;

              case "plan_ready":
                setPendingPlan(parsedPayload);
                if (parsedPayload.warnings && Array.isArray(parsedPayload.warnings)) {
                  setWarnings(parsedPayload.warnings);
                  parsedPayload.warnings.forEach((warning: any) => showWarning(String(warning)));
                }
                break;

              case "completed": {
                setCurrentStage("Concluído!");
                const planGraph = parsedPayload;
                const assistantMsg: AIAssistantMessage = {
                  id: crypto.randomUUID(),
                  role: "assistant",
                  content: planGraph.explanation || "Automação concebida com sucesso!",
                  thinking: planGraph.thinking,
                  architectureType: planGraph.architectureType,
                  plan: planGraph,
                  warnings: planGraph.warnings,
                  timestamp: Date.now(),
                };
                setMessages((prev) => [...prev, assistantMsg]);

                if (autoApply) {
                  await applyPlan(planGraph, callbacks);
                }
                break;
              }

              case "error":
                callbacks?.onError?.(String(parsedPayload));
                break;
            }
          }
        }
      } catch (err: any) {
        if (err?.name === "AbortError") {
          setCurrentStage("");
          return;
        }
        const errMsg = err.message || "Erro inesperado ao gerar automação.";
        callbacks?.onError?.(errMsg);
        const errAssistantMsg: AIAssistantMessage = {
          id: crypto.randomUUID(),
          role: "assistant",
          content: `⚠️ Erro: ${errMsg}`,
          timestamp: Date.now(),
        };
        setMessages((prev) => [...prev, errAssistantMsg]);
      } finally {
        abortRef.current = null;
        setIsGenerating(false);
        setCurrentStage("");
        setStreamingText("");
      }
    },
    [
      workflowId,
      autoApply,
      setIsGenerating,
      setCurrentStage,
      setMessages,
      setThinking,
      setStreamingText,
      setPendingPlan,
      setWarnings,
      setToolActivity,
      setConversationId,
      applyPlan,
    ],
  );

  return {
    sendPrompt,
    applyPlan,
    stop,
  };
}
