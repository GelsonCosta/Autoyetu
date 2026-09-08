"use client";

import { useState, useRef, useEffect, useCallback } from "react";
import Cookies from "js-cookie";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import {
  MessageSquare,
  Send,
  Sparkles,
  Wrench,
  RotateCcw,
  Bot,
  User,
  Copy,
  Check,
  Globe,
  Loader2,
  StopCircle,
} from "lucide-react";
import { toast } from "sonner";

import { CollapsibleToolCard } from "./collapsible-tool-card";
import type { ToolCallTrace } from "../store/atoms";

interface ChatMessage {
  id: string;
  role: "user" | "assistant" | "system" | "error";
  content: string;
  thought?: string;
  toolCalls?: ToolCallTrace[];
  totalTokens?: number;
  timestamp: number;
}

interface ChatTestModalProps {
  workflowId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function ChatTestModal({
  workflowId,
  open,
  onOpenChange,
}: ChatTestModalProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [isStreaming, setIsStreaming] = useState(false);
  const [sessionId, setSessionId] = useState<string>(() => `session_${Date.now()}`);
  const [copiedUrl, setCopiedUrl] = useState(false);
  const abortControllerRef = useRef<AbortController | null>(null);
  const messagesEndRef = useRef<HTMLDivElement | null>(null);
  const inputRef = useRef<HTMLTextAreaElement | null>(null);

  const apiBase =
    (typeof window !== "undefined" ? window.location.origin : "") ||
    "http://localhost:8080";
  const publicChatUrl = `${apiBase}/api/chat/${workflowId}`;

  const scrollToBottom = useCallback(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, []);

  useEffect(() => {
    scrollToBottom();
  }, [messages, scrollToBottom]);

  useEffect(() => {
    if (open) {
      setTimeout(() => {
        inputRef.current?.focus();
      }, 150);
    }
  }, [open]);

  const handleCopyUrl = async () => {
    try {
      await navigator.clipboard.writeText(publicChatUrl);
      setCopiedUrl(true);
      toast.success("URL do endpoint de Chat copiada!");
      setTimeout(() => setCopiedUrl(false), 2000);
    } catch {
      toast.error("Erro ao copiar URL");
    }
  };

  const handleNewSession = () => {
    if (isStreaming) {
      abortControllerRef.current?.abort();
      setIsStreaming(false);
    }
    setSessionId(`session_${Date.now()}`);
    setMessages([]);
    toast.info("Nova sessão de chat iniciada!");
  };

  const handleStop = () => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
      abortControllerRef.current = null;
    }
    setIsStreaming(false);
  };

  const handleSendMessage = async () => {
    const trimmed = input.trim();
    if (!trimmed || isStreaming) return;

    const userMsgId = `msg_${Date.now()}_u`;
    const botMsgId = `msg_${Date.now()}_b`;

    const userMsg: ChatMessage = {
      id: userMsgId,
      role: "user",
      content: trimmed,
      timestamp: Date.now(),
    };

    const initialBotMsg: ChatMessage = {
      id: botMsgId,
      role: "assistant",
      content: "",
      thought: "",
      toolCalls: [],
      timestamp: Date.now(),
    };

    setMessages((prev) => [...prev, userMsg, initialBotMsg]);
    setInput("");
    setIsStreaming(true);

    const abortController = new AbortController();
    abortControllerRef.current = abortController;

    try {
      const token = Cookies.get("token");
      const headers: Record<string, string> = {
        "Content-Type": "application/json",
      };
      if (token) {
        headers["Authorization"] = `Bearer ${token}`;
      }

      const response = await fetch(`/api/chat-test/${workflowId}`, {
        method: "POST",
        headers,
        body: JSON.stringify({
          message: trimmed,
          sessionId: sessionId,
        }),
        signal: abortController.signal,
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || `Erro na requisição: ${response.status}`);
      }

      if (!response.body) {
        throw new Error("Resposta do servidor não suporta streaming");
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder("utf-8");
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split("\n");
        // Keep the last incomplete line in buffer
        buffer = lines.pop() || "";

        let currentEvent = "message";

        for (const line of lines) {
          const trimmedLine = line.trim();
          if (!trimmedLine) continue;

          if (trimmedLine.startsWith("event:")) {
            currentEvent = trimmedLine.replace("event:", "").trim();
            continue;
          }

          if (trimmedLine.startsWith("data:")) {
            const rawData = trimmedLine.replace("data:", "").trim();
            if (rawData === "[DONE]") {
              setIsStreaming(false);
              continue;
            }

            let parsedData: any = rawData;
            try {
              parsedData = JSON.parse(rawData);
            } catch {
              // Plain text or unparseable JSON
            }

            // Process based on event type
            setMessages((prev) => {
              const next = [...prev];
              const target = next.find((m) => m.id === botMsgId);
              if (!target) return prev;

              if (currentEvent === "token") {
                const token =
                  typeof parsedData === "string"
                    ? parsedData
                    : parsedData?.content || parsedData?.token || "";
                target.content = (target.content || "") + token;
              } else if (currentEvent === "thought") {
                const thought =
                  typeof parsedData === "string"
                    ? parsedData
                    : parsedData?.content || parsedData?.thought || "";
                target.thought = (target.thought || "") + thought;
              } else if (currentEvent === "tool_call") {
                const toolCalls = [...(target.toolCalls || [])];
                const toolData = parsedData?.data || parsedData;
                const toolName =
                  typeof parsedData === "string"
                    ? parsedData
                    : toolData?.name || toolData?.tool || parsedData?.name || parsedData?.content || "Ferramenta";
                const toolArgs = toolData?.args !== undefined ? toolData.args : parsedData?.args;
                const iteration = toolData?.iteration;
                toolCalls.push({
                  name: toolName,
                  tool: toolName,
                  args: toolArgs,
                  iteration: iteration,
                  timestamp: Date.now(),
                });
                target.toolCalls = toolCalls;
              } else if (currentEvent === "tool_result") {
                const toolCalls = [...(target.toolCalls || [])];
                const toolData = parsedData?.data || parsedData;
                if (toolCalls.length > 0) {
                  const last = toolCalls[toolCalls.length - 1];
                  toolCalls[toolCalls.length - 1] = {
                    ...last,
                    result: toolData?.result !== undefined ? toolData.result : (parsedData?.result ?? parsedData),
                    durationMs: toolData?.durationMs,
                    duration: toolData?.duration,
                    success: toolData?.success,
                    error: toolData?.error,
                  };
                }
                target.toolCalls = toolCalls;
              } else if (currentEvent === "done") {
                setIsStreaming(false);
                const doneData = parsedData?.data || parsedData;
                if (doneData?.totalTokens) {
                  target.totalTokens = doneData.totalTokens;
                }
              }

              return next;
            });
          }
        }
      }
    } catch (err: any) {
      if (err.name === "AbortError") {
        console.log("[ChatTest] Stream aborted by user");
      } else {
        console.error("[ChatTest] Error:", err);
        setMessages((prev) => [
          ...prev,
          {
            id: `msg_err_${Date.now()}`,
            role: "error",
            content: err.message || "Erro durante o streaming da resposta.",
            timestamp: Date.now(),
          },
        ]);
      }
    } finally {
      setIsStreaming(false);
      abortControllerRef.current = null;
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSendMessage();
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl h-[85vh] flex flex-col p-0 gap-0 overflow-hidden bg-card border-border shadow-2xl">
        {/* Header */}
        <DialogHeader className="p-4 border-b border-border/60 bg-muted/30">
          <div className="flex items-center justify-between pr-6">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-violet-600/10 border border-violet-500/20 flex items-center justify-center text-violet-500">
                <MessageSquare className="w-4 h-4" />
              </div>
              <div>
                <DialogTitle className="text-base font-semibold flex items-center gap-2">
                  Testar Chat Workflow
                  <Badge
                    variant="outline"
                    className="text-[10px] px-1.5 py-0 border-emerald-500/30 text-emerald-500 bg-emerald-500/10 gap-1 font-medium"
                  >
                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse" />
                    SSE Stream
                  </Badge>
                </DialogTitle>
                <DialogDescription className="text-xs text-muted-foreground">
                  Sessão: <span className="font-mono text-foreground/80">{sessionId}</span>
                </DialogDescription>
              </div>
            </div>

            <div className="flex items-center gap-1.5">
              <Button
                variant="ghost"
                size="sm"
                onClick={handleCopyUrl}
                className="h-8 px-2 text-xs text-muted-foreground hover:text-foreground"
                title="Copiar URL pública do Chat"
              >
                {copiedUrl ? (
                  <Check className="w-3.5 h-3.5 text-emerald-500 mr-1" />
                ) : (
                  <Globe className="w-3.5 h-3.5 mr-1" />
                )}
                API URL
              </Button>

              <Button
                variant="outline"
                size="sm"
                onClick={handleNewSession}
                className="h-8 px-2 text-xs text-muted-foreground hover:text-foreground"
                title="Reiniciar Sessão"
              >
                <RotateCcw className="w-3.5 h-3.5 mr-1" />
                Nova Sessão
              </Button>
            </div>
          </div>
        </DialogHeader>

        {/* Message Thread */}
        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {messages.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center text-center p-6 text-muted-foreground">
              <div className="w-12 h-12 rounded-2xl bg-violet-500/10 border border-violet-500/20 flex items-center justify-center text-violet-500 mb-3 shadow-inner">
                <Bot className="w-6 h-6" />
              </div>
              <h3 className="text-sm font-semibold text-foreground mb-1">
                Ambiente de Teste Interativo
              </h3>
              <p className="text-xs max-w-sm text-muted-foreground/80 leading-relaxed mb-4">
                Envie uma mensagem para acionar o <strong>Chat Trigger</strong>. As respostas
                e raciocínios do AI Agent serão transmitidos em tempo real via SSE.
              </p>
              <div className="flex flex-wrap gap-1.5 justify-center max-w-md">
                {[
                  "Olá! Quem é você e o que pode fazer?",
                  "Qual é a previsão do tempo para hoje?",
                  "Explique como você funciona passo a passo",
                ].map((prompt, i) => (
                  <button
                    key={i}
                    type="button"
                    onClick={() => {
                      setInput(prompt);
                      inputRef.current?.focus();
                    }}
                    className="text-[11px] px-2.5 py-1 rounded-full bg-secondary hover:bg-secondary/80 text-secondary-foreground transition-colors border border-border/60 cursor-pointer"
                  >
                    &ldquo;{prompt}&rdquo;
                  </button>
                ))}
              </div>
            </div>
          ) : (
            messages.map((msg) => {
              if (msg.role === "user") {
                return (
                  <div key={msg.id} className="flex justify-end gap-2.5">
                    <div className="max-w-[80%] rounded-2xl rounded-tr-xs bg-violet-600 text-white px-3.5 py-2.5 shadow-sm text-xs leading-relaxed whitespace-pre-wrap">
                      {msg.content}
                    </div>
                    <div className="w-7 h-7 rounded-full bg-violet-600/20 border border-violet-500/30 flex items-center justify-center text-violet-600 shrink-0 text-xs">
                      <User className="w-3.5 h-3.5" />
                    </div>
                  </div>
                );
              }

              if (msg.role === "error") {
                return (
                  <div
                    key={msg.id}
                    className="p-3 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs leading-relaxed"
                  >
                    ⚠️ {msg.content}
                  </div>
                );
              }

              // Assistant message
              return (
                <div key={msg.id} className="flex gap-2.5">
                  <div className="w-7 h-7 rounded-full bg-gradient-to-tr from-violet-600 to-purple-500 flex items-center justify-center text-white shrink-0 shadow-sm text-xs mt-0.5">
                    <Bot className="w-3.5 h-3.5" />
                  </div>

                  <div className="flex-1 space-y-2 max-w-[85%]">
                    {/* Reasoning Block */}
                    {msg.thought && (
                      <details
                        className="rounded-xl bg-secondary/50 border border-border/50 p-2 text-xs"
                        open={isStreaming && !msg.content}
                      >
                        <summary className="cursor-pointer font-medium text-purple-500 hover:text-purple-400 text-[11px] flex items-center gap-1.5 select-none">
                          <Sparkles className="w-3 h-3" />
                          Raciocínio Interno
                        </summary>
                        <div className="mt-1.5 max-h-36 overflow-y-auto font-mono italic text-[11px] text-muted-foreground whitespace-pre-wrap leading-tight">
                          {msg.thought}
                        </div>
                      </details>
                    )}

                    {/* Collapsible Tool Traces */}
                    {msg.toolCalls && msg.toolCalls.length > 0 && (
                      <div className="space-y-1.5 w-full">
                        {msg.toolCalls.map((tc, idx) => (
                          <CollapsibleToolCard
                            key={idx}
                            toolCall={tc}
                            defaultExpanded={isStreaming && idx === msg.toolCalls!.length - 1}
                          />
                        ))}
                      </div>
                    )}

                    {/* Content */}
                    <div className="rounded-2xl rounded-tl-xs bg-card border border-border/60 px-4 py-3 text-xs text-foreground leading-relaxed shadow-xs whitespace-pre-wrap">
                      {msg.content || (
                        isStreaming && (
                          <span className="text-muted-foreground italic flex items-center gap-1.5">
                            <Loader2 className="w-3.5 h-3.5 animate-spin" />
                            Gerando resposta...
                          </span>
                        )
                      )}
                      {isStreaming && msg.content && (
                        <span className="inline-block w-1.5 h-3.5 ml-0.5 bg-violet-500 animate-pulse align-middle" />
                      )}
                    </div>

                    {/* Token Usage Badge */}
                    {msg.totalTokens ? (
                      <div className="flex items-center gap-1 text-[10px] font-mono text-muted-foreground px-1">
                        <span>🪙</span>
                        <span>{msg.totalTokens.toLocaleString()} tokens consumidos</span>
                      </div>
                    ) : null}
                  </div>
                </div>
              );
            })
          )}
          <div ref={messagesEndRef} />
        </div>

        {/* Input Footer */}
        <div className="p-3 border-t border-border/60 bg-muted/20">
          <div className="relative flex items-end gap-2">
            <Textarea
              ref={inputRef}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="Escreva uma mensagem para o Chat Workflow... (Enter para enviar, Shift+Enter para nova linha)"
              className="min-h-[44px] max-h-32 text-xs resize-none pr-20 bg-background/80 focus-visible:ring-violet-500"
              rows={1}
            />

            <div className="absolute right-2 bottom-1.5 flex items-center gap-1">
              {isStreaming ? (
                <Button
                  type="button"
                  size="sm"
                  variant="destructive"
                  onClick={handleStop}
                  className="h-8 px-2.5 text-xs cursor-pointer gap-1"
                >
                  <StopCircle className="w-3.5 h-3.5" />
                  Parar
                </Button>
              ) : (
                <Button
                  type="button"
                  size="sm"
                  disabled={!input.trim()}
                  onClick={handleSendMessage}
                  className="h-8 px-2.5 text-xs cursor-pointer bg-violet-600 hover:bg-violet-700 text-white gap-1"
                >
                  <Send className="w-3.5 h-3.5" />
                  Enviar
                </Button>
              )}
            </div>
          </div>
          <div className="flex items-center justify-between mt-2 px-1 text-[10px] text-muted-foreground">
            <span>Pressione <strong>Enter</strong> para enviar, <strong>Shift+Enter</strong> para quebra de linha</span>
            <span className="font-mono text-[9px] opacity-75">Endpoint: POST /api/chat/:id</span>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
