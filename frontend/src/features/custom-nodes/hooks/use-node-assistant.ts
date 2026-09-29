"use client";

import { useCallback, useRef, useState } from "react";
import Cookies from "js-cookie";
import type { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import { getBaseApiUrl, resolveToken } from "@/lib/api";
import { clientFetchApi } from "@/lib/client-api";

export interface NodeAssistantMessage {
  id: string;
  role: "user" | "assistant";
  content: string;
  thinking?: string;
  timestamp: number;
}

export interface NodeAssistantToolActivity {
  tool: string;
  status: string;
  summary?: string;
}

export interface NodeDraft {
  thinking?: string;
  explanation?: string;
  descriptor: NodeDescriptor;
  executionConfig: Record<string, any>;
}

interface StreamOptions {
  prompt: string;
  nodeType: string;
  descriptor: NodeDescriptor;
  executionConfig: any;
  sampleInput?: any;
  model?: string;
  /** The user's opt-in for the copilot being allowed to run the node while writing it. */
  runCode: boolean;
  credentialId?: string;
  /** The user's opt-in for the copilot looking up documentation on its own. */
  allowWebSearch: boolean;
  /** The node being authored, when it has been saved and so has an id. */
  customNodeId?: string;
  onDraft: (draft: NodeDraft) => void;
}

/**
 * Streams a node definition from the copilot.
 *
 * The wire format is the same as the workflow copilot's, so the reading loop is familiar — but
 * nothing here builds a graph. What comes back is a descriptor and the code, and it lands in the
 * editor's own draft state rather than in a JSON blob to accept, so the review happens in the tabs
 * the user already works in.
 */
export function useNodeAssistant() {
  const [messages, setMessages] = useState<NodeAssistantMessage[]>([]);
  const [streamingText, setStreamingText] = useState("");
  const [thinking, setThinking] = useState("");
  const [toolActivity, setToolActivity] = useState<NodeAssistantToolActivity[]>([]);
  const [isGenerating, setIsGenerating] = useState(false);
  const [warnings, setWarnings] = useState<string[]>([]);
  // Held in a ref as well: the stream callback closes over it, and state updates land too late.
  const [conversationId, setConversationId] = useState<string | null>(null);
  const conversationIdRef = useRef<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  const cancel = useCallback(() => {
    abortRef.current?.abort();
    abortRef.current = null;
    setIsGenerating(false);
    setStreamingText("");
  }, []);

  /** Starts a new thread. The old one is deleted, not just forgotten. */
  const reset = useCallback(async () => {
    const id = conversationIdRef.current;
    abortRef.current?.abort();
    abortRef.current = null;
    conversationIdRef.current = null;
    setConversationId(null);
    setMessages([]);
    setStreamingText("");
    setThinking("");
    setToolActivity([]);
    setWarnings([]);
    setIsGenerating(false);

    if (id) {
      try {
        await clientFetchApi(`/node-assistant/conversations/${id}`, { method: "DELETE" });
      } catch {
        // The thread is gone from the screen either way; failing to delete it server-side is not
        // worth interrupting the user for.
      }
    }
  }, []);

  /** Picks a previous thread back up, messages and all. */
  const loadConversation = useCallback(async (id: string) => {
    try {
      const response = await clientFetchApi(`/node-assistant/conversations/${id}`);
      const stored: any[] = response?.messages ?? [];
      conversationIdRef.current = id;
      setConversationId(id);
      setMessages(
        stored
          // A turn is worth showing if it said something *or* delivered a definition. Dropping the
          // ones with no text is what made the copilot's replies vanish from a restored thread.
          .filter((message) => message.content || message.plan)
          .map((message) => ({
            id: message.id ?? crypto.randomUUID(),
            role: message.role === "user" ? "user" : "assistant",
            content: message.content || summarizePlan(message.plan),
            thinking: message.thinking,
            timestamp: message.createdAt ? Date.parse(message.createdAt) : Date.now(),
          })),
      );
    } catch {
      // A thread that cannot be read is not worth an error banner; the user can start another.
    }
  }, []);

  const send = useCallback(async (options: StreamOptions) => {
    const { prompt } = options;

    setMessages((prev) => [
      ...prev,
      { id: crypto.randomUUID(), role: "user", content: prompt, timestamp: Date.now() },
    ]);
    setStreamingText("");
    setThinking("");
    setToolActivity([]);
    setWarnings([]);
    setIsGenerating(true);

    const controller = new AbortController();
    abortRef.current = controller;

    // Read before the request, not after: a stale token reads as a 401 and sends the user looking
    // for a problem in their node.
    const token = await resolveToken();
    if (!token) {
      setMessages((prev) => [
        ...prev,
        {
          id: crypto.randomUUID(),
          role: "assistant",
          content: "A sessão expirou. Volta a entrar para continuar.",
          timestamp: Date.now(),
        },
      ]);
      setIsGenerating(false);
      return;
    }

    const headers: Record<string, string> = {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    };
    const workspaceId = Cookies.get("x-workspace-id");
    if (workspaceId) headers["X-Workspace-ID"] = workspaceId;

    let finalText = "";

    try {
      const response = await fetch(`${getBaseApiUrl()}/node-assistant/chat`, {
        method: "POST",
        headers,
        credentials: "include",
        signal: controller.signal,
        body: JSON.stringify({
          conversationId: conversationIdRef.current || undefined,
          prompt: options.prompt,
          workspaceId,
          customNodeId: options.customNodeId,
          nodeType: options.nodeType,
          descriptor: options.descriptor,
          executionConfig: options.executionConfig,
          sampleInput: options.sampleInput,
          model: options.model || "deepseek-flash",
          runCode: options.runCode,
          credentialId: options.credentialId,
          allowWebSearch: options.allowWebSearch,
        }),
      });

      if (!response.ok || !response.body) {
        let detail = `Erro de resposta do servidor (${response.status})`;
        try {
          const body = await response.json();
          if (body?.error) detail = body.error;
        } catch {
          // The body was not JSON; the status is all there is.
        }
        throw new Error(detail);
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const blocks = buffer.split("\n\n");
        buffer = blocks.pop() || "";

        for (const block of blocks) {
          if (!block.trim()) continue;

          let eventType = "message";
          let data = "";
          for (const line of block.split("\n")) {
            if (line.startsWith("event: ")) eventType = line.slice(7).trim();
            else if (line.startsWith("data: ")) data = line.slice(6).trim();
          }
          if (!data) continue;

          let payload: any;
          try {
            payload = JSON.parse(data);
          } catch {
            payload = data;
          }

          switch (eventType) {
            case "conversation":
              if (payload?.conversationId) {
                conversationIdRef.current = payload.conversationId;
                setConversationId(payload.conversationId);
              }
              break;
            case "token":
              finalText += payload?.content ?? "";
              setStreamingText(finalText);
              break;
            case "thinking":
              setThinking(payload?.content ?? "");
              break;
            case "tool_activity":
              setToolActivity((prev) => {
                if (payload?.status === "running") {
                  return [...prev, { tool: payload.tool, status: "running" }];
                }
                const next = [...prev];
                const index = next.findIndex(
                  (entry) => entry.tool === payload.tool && entry.status === "running",
                );
                const done = { tool: payload.tool, status: "done", summary: payload.summary };
                if (index >= 0) next[index] = done;
                else next.push(done);
                return next;
              });
              break;
            case "warning":
              setWarnings((prev) => [
                ...prev,
                ...(payload?.messages ?? (payload?.message ? [payload.message] : [])),
              ]);
              break;
            case "plan_ready":
              if (payload?.descriptor) options.onDraft(payload as NodeDraft);
              break;
            case "error":
              throw new Error(payload?.message || "O copilot falhou");
            default:
              break;
          }
        }
      }
    } catch (err: any) {
      if (err?.name !== "AbortError") {
        setMessages((prev) => [
          ...prev,
          {
            id: crypto.randomUUID(),
            role: "assistant",
            content: err?.message || "Não consegui gerar a definição.",
            timestamp: Date.now(),
          },
        ]);
      }
      setIsGenerating(false);
      return;
    } finally {
      abortRef.current = null;
    }

    setMessages((prev) => [
      ...prev,
      {
        id: crypto.randomUUID(),
        role: "assistant",
        content: finalText || "Definição aplicada no editor.",
        timestamp: Date.now(),
      },
    ]);
    setStreamingText("");
    setIsGenerating(false);
  }, []);

  return {
    messages,
    streamingText,
    thinking,
    toolActivity,
    warnings,
    isGenerating,
    conversationId,
    send,
    cancel,
    reset,
    loadConversation,
  };
}

/**
 * A one-line stand-in for a turn that stored a definition but no text.
 *
 * Turns saved before the copilot was made to answer in prose are like this, and an empty bubble
 * reads as a lost reply rather than as an older one.
 */
function summarizePlan(plan: any): string {
  const descriptor = plan?.descriptor;
  const name = descriptor?.displayName || descriptor?.type;
  const fields = Array.isArray(descriptor?.properties) ? descriptor.properties.length : 0;
  if (!name) return "Definição gerada.";
  return `Definição de **${name}** com ${fields} campo(s).`;
}
