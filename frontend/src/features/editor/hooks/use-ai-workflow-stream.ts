"use client";

import { useCallback } from "react";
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
  AIAssistantMessage,
} from "../store/atoms";
import { fetchApi } from "@/lib/api";

const getBaseApiUrl = (): string => {
  if (typeof window !== "undefined") {
    const envUrl = (import.meta as any).env?.VITE_API_URL;
    if (envUrl) return envUrl.replace(/\/+$/, "");
    return "/api";
  }
  return "http://localhost:8080/api";
};

export interface StreamCallbacks {
  onSubWorkflowCreated?: (subWorkflow: { id: string; name: string; description: string }) => void;
  onNodeAdded?: (node: any) => void;
  onEdgeAdded?: (edge: any) => void;
  onPlanCompleted?: (graph: any) => Promise<void> | void;
  onError?: (error: string) => void;
}

export function useAIWorkflowStream(workflowId: string) {
  const setIsGenerating = useSetAtom(aiAssistantGeneratingAtom);
  const setCurrentStage = useSetAtom(aiAssistantCurrentStageAtom);
  const setMessages = useSetAtom(aiAssistantMessagesAtom);
  const setThinking = useSetAtom(aiAssistantThinkingAtom);
  const setStreamingText = useSetAtom(aiAssistantStreamingTextAtom);
  const setPendingPlan = useSetAtom(aiAssistantPlanAtom);
  const setWarnings = useSetAtom(aiAssistantWarningsAtom);
  const autoApply = useAtomValue(aiAssistantAutoApplyAtom);
  const [conversationId, setConversationId] = [
    useAtomValue(aiAssistantConversationIdAtom),
    useSetAtom(aiAssistantConversationIdAtom),
  ];

  const applyPlan = useCallback(
    async (plan: any, callbacks?: StreamCallbacks) => {
      if (!plan) return;
      setCurrentStage("A montar nós no canvas...");

      // If subworkflows exist
      if (plan.subWorkflows && Array.isArray(plan.subWorkflows)) {
        for (const sw of plan.subWorkflows) {
          callbacks?.onSubWorkflowCreated?.(sw);
        }
      }

      // Stream nodes with smooth stagger
      if (plan.nodes && Array.isArray(plan.nodes)) {
        for (const n of plan.nodes) {
          callbacks?.onNodeAdded?.(n);
          await new Promise((r) => setTimeout(r, 60));
        }
      }

      // Stream edges with smooth stagger
      if (plan.edges && Array.isArray(plan.edges)) {
        for (const e of plan.edges) {
          callbacks?.onEdgeAdded?.(e);
          await new Promise((r) => setTimeout(r, 40));
        }
      }

      if (callbacks?.onPlanCompleted) {
        await callbacks.onPlanCompleted(plan);
      }

      setPendingPlan(null);
      setCurrentStage("");
    },
    [callbacksReferenceHelper, setCurrentStage, setPendingPlan]
  );

  const sendPrompt = useCallback(
    async (
      prompt: string,
      currentNodes: any[],
      currentEdges: any[],
      callbacks?: StreamCallbacks,
      model?: string
    ) => {
      if (!prompt.trim()) return;

      setIsGenerating(true);
      setCurrentStage("A conectar ao orquestrador de IA...");
      setThinking("");
      setStreamingText("");
      setWarnings([]);

      const userMsg: AIAssistantMessage = {
        id: crypto.randomUUID(),
        role: "user",
        content: prompt,
        timestamp: Date.now(),
      };
      setMessages((prev) => [...prev, userMsg]);

      // Multi-layer token resolution: cookies -> localStorage -> sessionStorage -> /auth/ws-token
      let token = Cookies.get("token") || "";
      if (!token && typeof window !== "undefined") {
        token = localStorage.getItem("token") || sessionStorage.getItem("token") || "";
      }
      if (!token) {
        try {
          const wsRes = await fetchApi("/auth/ws-token");
          token = wsRes?.token || wsRes?.ws_token || "";
          if (token) {
            Cookies.set("token", token, { path: "/", sameSite: "lax" });
            localStorage.setItem("token", token);
          }
        } catch {
          // Ignore
        }
      }

      const workspaceId = Cookies.get("x-workspace-id");

      const payload = {
        conversationId: conversationId || undefined,
        prompt,
        model: model || "deepseek-v4-flash",
        workflowId,
        workspaceId,
        autoApply,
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
        const endpoint = `${baseApiUrl}/workflows/${workflowId}/assistant/chat${
          token ? `?token=${encodeURIComponent(token)}` : ""
        }`;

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

              case "warning":
                setWarnings((prev) => [...prev, String(parsedPayload)]);
                break;

              case "plan_ready":
                setPendingPlan(parsedPayload);
                if (parsedPayload.warnings && Array.isArray(parsedPayload.warnings)) {
                  setWarnings(parsedPayload.warnings);
                }
                break;

              case "subworkflow_created":
                callbacks?.onSubWorkflowCreated?.(parsedPayload);
                break;

              case "node_added":
                callbacks?.onNodeAdded?.(parsedPayload);
                break;

              case "edge_added":
                callbacks?.onEdgeAdded?.(parsedPayload);
                break;

              case "completed":
                setCurrentStage("Concluído!");
                const planGraph = parsedPayload;
                const assistantMsg: AIAssistantMessage = {
                  id: crypto.randomUUID(),
                  role: "assistant",
                  content: planGraph.explanation || "Automação concebida com sucesso!",
                  thinking: planGraph.thinking,
                  architectureType: planGraph.architectureType,
                  subWorkflows: planGraph.subWorkflows,
                  plan: planGraph,
                  warnings: planGraph.warnings,
                  timestamp: Date.now(),
                };
                setMessages((prev) => [...prev, assistantMsg]);

                if (autoApply) {
                  await callbacks?.onPlanCompleted?.(planGraph);
                }
                break;

              case "error":
                callbacks?.onError?.(String(parsedPayload));
                break;
            }
          }
        }
      } catch (err: any) {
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
        setIsGenerating(false);
        setCurrentStage("");
        setStreamingText("");
      }
    },
    [
      workflowId,
      conversationId,
      autoApply,
      setIsGenerating,
      setCurrentStage,
      setMessages,
      setThinking,
      setStreamingText,
      setPendingPlan,
      setWarnings,
    ]
  );

  return {
    sendPrompt,
    applyPlan,
  };
}

function callbacksReferenceHelper() {}
