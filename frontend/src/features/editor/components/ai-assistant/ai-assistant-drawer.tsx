"use client";

import { useState, useRef, useEffect } from "react";
import { useAtom, useAtomValue } from "jotai";
import {
  aiAssistantMessagesAtom,
  aiAssistantGeneratingAtom,
  aiAssistantCurrentStageAtom,
  aiAssistantModelAtom,
  aiAssistantThinkingAtom,
  aiAssistantPlanAtom,
  aiAssistantAutoApplyAtom,
  aiAssistantConversationIdAtom,
  aiAssistantToolActivityAtom,
  aiAssistantWarningsAtom,
  aiAssistantWebSearchAtom,
  nodesAtom,
  edgesAtom,
  AIAssistantMessage,
} from "../../store/atoms";
import { useAssistantOpen } from "../../hooks/use-assistant-open";
import { useAIWorkflowStream } from "../../hooks/use-ai-workflow-stream";
import { useWorkflowAnimationPlayer } from "../../hooks/use-workflow-animation-player";
import { useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import {
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
} from "../../config/node-types";
import {
  X,
  Loader2,
  Undo2,
  RotateCcw,
  SlidersHorizontal,
  Globe,
  ArrowUp,
  Bot,
  Square,
  History,
  Check,
  AlertCircle,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller";
import { Message, MessageContent } from "@/components/ui/message";
import { Bubble, BubbleContent } from "@/components/ui/bubble";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { toast } from "sonner";
import { cn } from "@/lib/utils";
import { fetchApi } from "@/lib/api";
import { ThinkingBlock } from "./thinking-block";
import { PlanReviewPanel } from "./plan-review-panel";
import { MarkdownView } from "@/components/markdown/markdown-view";
import { WorkspaceCredentialItem } from "./credential-binding-dropdown";
import { useCanvasHistory } from "../../hooks/use-canvas-history";
import { useResizableWidth } from "../../hooks/use-resizable-width";

interface AIAssistantDrawerProps {
  workflowId: string;
}

/**
 * Keeps the object that is already on the canvas whenever its data already matches what the server
 * returned.
 *
 * Adopting the saved canvas wholesale — which is what this used to do — hands React Flow a brand new
 * object for every node, so every node re-renders (and remounts) right after the plan was merged in.
 * The saved ids and positions are what we actually need from the response; the identity is worth
 * keeping.
 */
function mergeById<T extends { id: string; data?: unknown }>(current: T[], incoming: T[]): T[] {
  const byId = new Map(current.map((item) => [item.id, item]));

  return incoming.map((item) => {
    const existing = byId.get(item.id);
    if (!existing) return item;

    // The arrival ring is the canvas's own annotation — it never survives a save, and comparing it
    // would make every node the copilot just added look changed, replacing the object and wiping the
    // highlight the user is meant to see.
    const currentData = { ...((existing.data ?? {}) as Record<string, unknown>) };
    delete currentData.isAiHighlight;

    return sameData(currentData, (item.data ?? {}) as Record<string, unknown>)
      ? existing
      : item;
  });
}

/** Compares two data maps by value. Key order is not a difference. */
function sameData(a: Record<string, unknown>, b: Record<string, unknown>): boolean {
  const keysA = Object.keys(a);
  if (keysA.length !== Object.keys(b).length) return false;
  return keysA.every((key) => JSON.stringify(a[key]) === JSON.stringify(b[key]));
}

export const AVAILABLE_MODELS = [
  {
    id: "deepseek-flash",
    label: "DeepSeek V4.1 Flash",
    shortLabel: "Flash",
    tag: "Rápido",
  },
  {
    id: "deepseek-v4-pro",
    label: "DeepSeek V4 Pro",
    shortLabel: "Pro",
    tag: "Raciocínio",
  },
];

/** The three starter prompts, used until the server sends its own for this workspace. */
const FALLBACK_SUGGESTIONS = [
  {
    title: "Webhook para Google Sheets com validação",
    prompt:
      "Crie um workflow com Webhook POST que valide se o payload contém email, salve na planilha Google Sheets e retorne sucesso.",
  },
  {
    title: "Monitorização HTTP com aviso no Slack",
    prompt:
      "Crie um workflow agendado a cada 15 minutos com nó HTTP Request que verifique uma API e, se o status não for 200, envie mensagem no Slack.",
  },
  {
    title: "Agente de IA com ferramentas e memória",
    prompt:
      "Monte um Agente de IA com modelo DeepSeek, memória de conversação e ferramentas conectadas para responder a solicitações.",
  },
];

export function AIAssistantDrawer({ workflowId }: AIAssistantDrawerProps) {
  const { isOpen, setOpen } = useAssistantOpen(workflowId);
  const [messages, setMessages] = useAtom(aiAssistantMessagesAtom);
  const isGenerating = useAtomValue(aiAssistantGeneratingAtom);
  const currentStage = useAtomValue(aiAssistantCurrentStageAtom);
  const [selectedModel, setSelectedModel] = useAtom(aiAssistantModelAtom);

  const [thinkingText, setThinking] = useAtom(aiAssistantThinkingAtom);
  const [pendingPlan, setPendingPlan] = useAtom(aiAssistantPlanAtom);
  const [autoApply, setAutoApply] = useAtom(aiAssistantAutoApplyAtom);
  const [conversationId, setConversationId] = useAtom(aiAssistantConversationIdAtom);
  const [toolActivity, setToolActivity] = useAtom(aiAssistantToolActivityAtom);
  const [, setWarnings] = useAtom(aiAssistantWarningsAtom);
  const [webSearch, setWebSearch] = useAtom(aiAssistantWebSearchAtom);

  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);

  const [inputPrompt, setInputPrompt] = useState("");
  const [availableCredentials, setAvailableCredentials] = useState<
    WorkspaceCredentialItem[]
  >([]);
  const [suggestedPrompts, setSuggestedPrompts] = useState<any[]>([]);
  const [restoreTarget, setRestoreTarget] = useState<number | null>(null);

  const history = useCanvasHistory();
  const saveWorkflow = useUpdateWorkflow();

  // The header carries a lot of controls; the panel is the user's to size. 360px is the point below
  // which they stop fitting, so it is the floor.
  const { width: panelWidth, isResizing, handleProps: resizeHandleProps } = useResizableWidth({
    storageKey: "autoyetu_copilot_width",
    initialWidth: 420,
    minWidth: 360,
  });
  // Below this the toggle labels are dropped: the icons stay, so nothing is lost but the width.
  const showToggleLabels = panelWidth >= 470;

  const { playGraphAssemblyAnimation } = useWorkflowAnimationPlayer({
    workflowId,
    onComplete: async (finalNodes, finalEdges) => {
      try {
        const savedData: any = await saveWorkflow.mutateAsync({
          id: workflowId,
          nodes: finalNodes,
          edges: finalEdges,
        });
        const savedWf = savedData?.workflow || savedData;
        if (
          savedWf?.nodes &&
          Array.isArray(savedWf.nodes) &&
          savedWf.nodes.length > 0
        ) {
          const savedNodes = mapWorkflowNodesToReactFlowNodes(savedWf.nodes);
          const savedEdges = mapWorkflowConnectionsToReactFlowEdges(savedWf.connections, savedWf.nodes);
          setNodes((current) => mergeById(current, savedNodes));
          setEdges((current) => mergeById(current, savedEdges));
        }
        toast.success("Workflow aplicado e guardado no canvas com sucesso!");
      } catch (err: any) {
        console.error("Erro ao guardar workflow:", err);
        toast.warning(
          "Workflow desenhado no canvas. Guarde manualmente se necessário.",
        );
      }
    },
  });

  const { sendPrompt, applyPlan, stop } = useAIWorkflowStream(workflowId);

  // Load workspace context (credentials and dynamic suggestions)
  useEffect(() => {
    if (!isOpen) return;

    let mounted = true;
    const loadContext = async () => {
      try {
        const data = await fetchApi(
          `/workflows/${workflowId}/assistant/context`,
        );
        if (mounted && data) {
          if (Array.isArray(data.credentials)) {
            setAvailableCredentials(data.credentials);
          }
          if (
            Array.isArray(data.suggestedPrompts) &&
            data.suggestedPrompts.length > 0
          ) {
            setSuggestedPrompts(data.suggestedPrompts);
          }
        }
      } catch {
        // Fallback context
      }
    };
    loadContext();

    return () => {
      mounted = false;
    };
  }, [isOpen, workflowId]);

  // Rehydrate the most recent conversation so the chat — and with it the ability to restore the
  // canvas to any previous message — survives a page reload.
  // The chat state lives in global atoms and TanStack Router reuses the editor component when only
  // the route param changes. Without binding the chat to the workflow being edited, opening another
  // workflow kept showing the previous conversation and its conversationId — so the next prompt was
  // appended to the wrong thread. Here the state is reset per workflow and rehydrated from the
  // server, which also makes the thread (and "restore to this message") survive a reload.
  const boundWorkflowRef = useRef<string | null>(null);

  useEffect(() => {
    if (!isOpen) return;
    if (boundWorkflowRef.current === workflowId) return;
    boundWorkflowRef.current = workflowId;

    // A stream from the previous workflow must not keep writing into the new one's thread.
    stop();

    // Reset everything that belongs to the previous workflow's thread — including the web search
    // opt-in, which is a per-conversation choice.
    setMessages([]);
    setPendingPlan(null);
    setConversationId(null);
    setThinking("");
    setWarnings([]);
    setToolActivity([]);
    setInputPrompt("");
    setAvailableCredentials([]);
    setSuggestedPrompts([]);
    setWebSearch(false);

    let mounted = true;
    const loadConversation = async () => {
      try {
        const conversations = await fetchApi(
          `/workflows/${workflowId}/assistant/conversations`,
        );
        const latest = Array.isArray(conversations) ? conversations[0] : null;
        if (!latest?.id || !mounted) return;

        const stored = await fetchApi(
          `/workflows/${workflowId}/assistant/conversations/${latest.id}`,
        );
        if (!mounted || !Array.isArray(stored)) return;

        setConversationId(latest.id);
        setMessages(
          stored.map((message: any): AIAssistantMessage => ({
            id: message.id,
            role: message.role === "assistant" ? "assistant" : "user",
            content: message.content || "",
            thinking: message.thinking,
            architectureType: message.plan?.architectureType,
            plan: message.plan,
            warnings: message.plan?.warnings,
            timestamp: message.createdAt ? Date.parse(message.createdAt) : Date.now(),
          })),
        );
      } catch {
        // A thread that cannot be loaded is not worth interrupting the user for: the drawer simply
        // starts empty and the next prompt creates a new conversation.
      }
    };
    loadConversation();

    return () => {
      mounted = false;
    };
  }, [
    isOpen,
    workflowId,
    stop,
    setMessages,
    setPendingPlan,
    setConversationId,
    setThinking,
    setWarnings,
    setToolActivity,
    setWebSearch,
  ]);

  if (!isOpen) return null;

  const handleSubmit = async (promptToSend?: string) => {
    const text = promptToSend || inputPrompt;
    if (!text.trim() || isGenerating) return;

    setInputPrompt("");

    await sendPrompt(
      text,
      nodes,
      edges,
      {
        onPlanCompleted: async (graph: any) => {
          await playGraphAssemblyAnimation(
            graph.nodes,
            graph.Edges || graph.edges,
          );
        },
        onError: (err) => {
          toast.error(err);
        },
      },
      selectedModel,
    );
  };

  const handleApplyReviewedPlan = async (reviewedPlan: any) => {
    setPendingPlan(null);
    await applyPlan(reviewedPlan, {
      onPlanCompleted: async (graph: any) => {
        await playGraphAssemblyAnimation(
          graph.nodes,
          graph.Edges || graph.edges,
        );
      },
    });
  };

  const handleClearHistory = () => {
    setMessages([]);
    setPendingPlan(null);
    toast.info("Histórico da sessão limpo.");
  };

  /**
   * Restores the editor to the state captured at a given message of the conversation.
   *
   * The backend removes every message after the target one and returns the canvas snapshot of that
   * turn, so the canvas and the chat stay in sync — the same "go back to this point" behaviour a
   * chat interface offers.
   */
  const handleRestoreToMessage = async (index: number) => {
    if (!conversationId) {
      toast.error("Esta sessão ainda não tem histórico guardado.");
      return;
    }

    const target = messages[index];

    try {
      const response = await fetchApi(
        `/ai-assistant/conversations/${conversationId}/rewind`,
        { method: "POST", body: { index } },
      );

      setMessages((prev) => prev.slice(0, index + 1));
      setPendingPlan(null);

      const canvas = response?.canvas;
      const snapshotNodes = Array.isArray(canvas?.nodes) ? canvas.nodes : [];
      const snapshotEdges = Array.isArray(canvas?.edges) ? canvas.edges : [];

      if (snapshotNodes.length === 0) {
        setNodes(mapWorkflowNodesToReactFlowNodes([]));
        setEdges([]);
        toast.info("Canvas limpo até este ponto da conversa.");
        return;
      }

      setNodes(
        snapshotNodes.map((node: any) => ({
          id: node.id,
          type: node.type,
          position: node.position || { x: 0, y: 0 },
          data: node.data || { label: node.name || node.type },
        })),
      );
      setEdges(
        snapshotEdges.map((edge: any) => ({
          id: edge.id,
          source: edge.source,
          target: edge.target,
          sourceHandle: edge.sourceHandle,
          targetHandle: edge.targetHandle,
          type: "smart",
        })),
      );

      // Persist the restored canvas so the workflow matches what the user sees.
      try {
        await saveWorkflow.mutateAsync({
          id: workflowId,
          nodes: snapshotNodes,
          edges: snapshotEdges,
        });
      } catch {
        toast.warning("Canvas restaurado. Guarde o workflow manualmente.");
      }

      toast.success(
        target?.role === "user"
          ? "Canvas restaurado para o estado anterior a este pedido."
          : "Canvas restaurado para o estado gerado nesta resposta.",
      );
    } catch (error: any) {
      toast.error(error?.message || "Não foi possível restaurar o estado.");
    }
  };

  const handleSaveCanvas = async () => {
    try {
      await saveWorkflow.mutateAsync({
        id: workflowId,
        nodes,
        edges,
      });
      toast.success("Workflow guardado com sucesso!");
    } catch {
      toast.error("Erro ao guardar o workflow.");
    }
  };

  const suggestions =
    suggestedPrompts.length > 0 ? suggestedPrompts : FALLBACK_SUGGESTIONS;

  return (
    <aside
      style={{ width: panelWidth }}
      className={cn(
        "absolute top-0 right-0 bottom-0 z-50 flex h-full max-w-[90vw] flex-col border-l border-border bg-card/95 shadow-2xl backdrop-blur-md",
        // A transition would make the panel lag behind the pointer while it is being dragged.
        isResizing ? "select-none" : "transition-all duration-200",
      )}
    >
      {/* Drag to resize. The hit area is wider than the line it draws, and it rides the panel's own
          edge so it never covers the canvas. */}
      <div
        {...resizeHandleProps}
        role="separator"
        tabIndex={0}
        aria-orientation="vertical"
        aria-label="Ajustar a largura do copilot"
        aria-valuenow={Math.round(panelWidth)}
        aria-valuemin={360}
        title="Arraste para ajustar a largura (ou usa as setas)"
        className={cn(
          "absolute top-0 left-0 z-10 h-full w-1.5 -translate-x-1/2 cursor-col-resize outline-none",
          "after:absolute after:inset-y-0 after:left-1/2 after:w-px after:-translate-x-1/2 after:bg-transparent hover:after:bg-primary/60",
          "focus-visible:after:w-0.5 focus-visible:after:bg-primary",
          isResizing && "after:bg-primary",
        )}
      />
      <header className="flex h-12 shrink-0 items-center justify-between gap-2 border-b border-border px-3">
        <div className="flex min-w-0 items-center gap-2">
          <Bot className="size-4 shrink-0 text-muted-foreground" />
          <span className="truncate text-xs font-semibold tracking-tight">Copilot</span>

          <Select value={selectedModel} onValueChange={(value: any) => setSelectedModel(value)}>
            <SelectTrigger size="sm" className="ml-1 h-6 max-w-[132px] shrink-0 border-0 bg-muted/50 text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {AVAILABLE_MODELS.map((model) => (
                <SelectItem key={model.id} value={model.id} className="text-xs">
                  {model.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="flex shrink-0 items-center gap-0.5">
          {isGenerating && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                stop();
                toast.info("Geração interrompida.");
              }}
              className="h-7 gap-1.5 px-2 text-destructive hover:bg-destructive/10 hover:text-destructive"
            >
              <Square className="size-3 fill-current" />
              Parar
            </Button>
          )}

          {/* Web search opt-in: per conversation, and off by default. Hidden while a request is
              running: both toggles are read when the prompt is sent, so changing them mid-flight
              does nothing — and the space belongs to the stop button. */}
          {!isGenerating && (
            <>
              <Button
                variant="ghost"
                size="sm"
                aria-pressed={webSearch}
                onClick={() => setWebSearch(!webSearch)}
                title={
                  webSearch
                    ? "O copilot pode procurar documentação na web"
                    : "O copilot só lê as páginas que lhe indicares"
                }
                className={cn(
                  "h-7 gap-1.5 px-2 text-xs",
                  !showToggleLabels && "px-1.5",
                  webSearch && "bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary",
                )}
              >
                <Globe className="size-3.5" />
                {showToggleLabels && "Web"}
              </Button>

              <Button
                variant="ghost"
                size="sm"
                aria-pressed={autoApply}
                onClick={() => setAutoApply(!autoApply)}
                title={
                  autoApply
                    ? "Aplica o plano direto no canvas"
                    : "Mostra o plano para revisão antes de aplicar"
                }
                className={cn(
                  "h-7 gap-1.5 px-2 text-xs",
                  !showToggleLabels && "px-1.5",
                  autoApply && "bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary",
                )}
              >
                <SlidersHorizontal className="size-3.5" />
                {showToggleLabels && (autoApply ? "Auto" : "Rever")}
              </Button>
            </>
          )}

          {messages.length > 0 && !isGenerating && (
            <Button
              variant="ghost"
              size="icon-sm"
              onClick={handleClearHistory}
              className="text-muted-foreground"
              title="Limpar histórico"
            >
              <RotateCcw className="size-3.5" />
            </Button>
          )}

          <Button
            variant="ghost"
            size="icon-sm"
            onClick={() => setOpen(false)}
            className="text-muted-foreground"
            title="Fechar"
          >
            <X className="size-4" />
          </Button>
        </div>
      </header>

      <MessageScrollerProvider autoScroll>
        <MessageScroller className="min-h-0 flex-1">
          <MessageScrollerViewport>
            <MessageScrollerContent className="gap-4 p-3.5">
              {messages.length === 0 && !isGenerating ? (
                <MessageScrollerItem className="space-y-4 py-2">
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    Descreve a automação que queres montar, ou o que queres mudar
                    neste workflow.
                  </p>

                  <div className="space-y-1.5">
                    <span className="text-[11px] font-medium text-muted-foreground">
                      Sugestões
                    </span>
                    <div className="space-y-1.5">
                      {suggestions.map((suggestion, index) => (
                        <button
                          key={index}
                          type="button"
                          onClick={() => handleSubmit(suggestion.prompt)}
                          disabled={isGenerating}
                          className="w-full space-y-0.5 rounded-lg border border-border bg-muted/30 p-2.5 text-left transition-colors hover:border-primary/40 hover:bg-muted/60 disabled:opacity-50"
                        >
                          <span className="block text-xs font-medium text-foreground">
                            {suggestion.title}
                          </span>
                          <span className="block truncate text-xs text-muted-foreground">
                            {suggestion.prompt}
                          </span>
                        </button>
                      ))}
                    </div>
                  </div>
                </MessageScrollerItem>
              ) : null}

              {messages.map((message, messageIndex) => (
                <MessageScrollerItem
                  key={message.id}
                  messageId={message.id}
                  className="space-y-1.5"
                >
                  {message.role === "user" ? (
                    <Message align="end">
                      <MessageContent className="items-end">
                        <Bubble align="end" variant="secondary">
                          <BubbleContent>{message.content}</BubbleContent>
                        </Bubble>
                        {conversationId && (
                          <button
                            type="button"
                            onClick={() => setRestoreTarget(messageIndex)}
                            className="flex items-center gap-1 pr-1 text-[11px] text-muted-foreground transition-colors hover:text-primary"
                            title="Restaurar o canvas ao estado anterior a este pedido"
                          >
                            <History className="size-3" />
                            Restaurar até aqui
                          </button>
                        )}
                      </MessageContent>
                    </Message>
                  ) : (
                    <Message align="start">
                      <MessageContent className="space-y-2">
                        {message.thinking && (
                          <ThinkingBlock thinking={message.thinking} />
                        )}

                        <MarkdownView content={message.content} />

                        {conversationId && (
                          <div className="flex items-center gap-3">
                            <button
                              type="button"
                              onClick={() => setRestoreTarget(messageIndex)}
                              className="flex items-center gap-1 text-[11px] text-muted-foreground transition-colors hover:text-primary"
                              title="Restaurar o canvas ao estado desta mensagem"
                            >
                              <History className="size-3" />
                              Restaurar até aqui
                            </button>

                            {/* Regenerate is offered on the last answer only: it re-runs the prompt
                                that produced it, reusing the conversation memory. */}
                            {messageIndex === messages.length - 1 && !isGenerating && (
                              <button
                                type="button"
                                onClick={() => {
                                  const previousUser = [...messages]
                                    .slice(0, messageIndex)
                                    .reverse()
                                    .find((item) => item.role === "user");
                                  if (previousUser) handleSubmit(previousUser.content);
                                }}
                                className="flex items-center gap-1 text-[11px] text-muted-foreground transition-colors hover:text-primary"
                                title="Gerar novamente a partir do último pedido"
                              >
                                <RotateCcw className="size-3" />
                                Gerar de novo
                              </button>
                            )}
                          </div>
                        )}
                      </MessageContent>
                    </Message>
                  )}
                </MessageScrollerItem>
              ))}

              {isGenerating && (
                <MessageScrollerItem className="space-y-2">
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Loader2 className="size-3.5 animate-spin text-primary" />
                    <span>{currentStage || "A trabalhar..."}</span>
                  </div>

                  {thinkingText && (
                    <ThinkingBlock thinking={thinkingText} isStreaming={true} />
                  )}

                  {toolActivity.length > 0 && (
                    <div className="space-y-1 border-t border-border pt-2">
                      {toolActivity.slice(-4).map((activity, index) => (
                        <div
                          key={`${activity.tool}-${index}`}
                          className="flex items-center gap-1.5 text-[11px] text-muted-foreground"
                        >
                          {/* O estado é a informação; a ferramenta já está escrita por extenso ao
                              lado. Uma chave-inglesa genérica não dizia nada, e num contentor de
                              largura fixa o rótulo não salta quando o estado muda. */}
                          <span className="flex size-3 shrink-0 items-center justify-center">
                            {activity.status === "error" ? (
                              <AlertCircle className="size-3 text-destructive" />
                            ) : activity.status === "running" ? (
                              <span className="size-1.5 animate-pulse rounded-full bg-primary/70" />
                            ) : (
                              <Check className="size-3" />
                            )}
                          </span>
                          <span className="min-w-0 flex-1 truncate">
                            {activity.summary || activity.tool}
                            {/* O desfecho vem depois da descrição, não no lugar dela. */}
                            {activity.result && (
                              <span
                                className={cn(
                                  "text-muted-foreground/70",
                                  activity.status === "error" && "text-destructive",
                                )}
                              >
                                {" · "}
                                {activity.result}
                              </span>
                            )}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}

                  {/* The raw plan JSON that arrives token by token is deliberately not shown: it is
                      unreadable mid-stream, and the plan itself appears complete one event later. */}
                </MessageScrollerItem>
              )}

              {/* Pending Plan Review Panel */}
              {pendingPlan && !autoApply && (
                <MessageScrollerItem>
                  <PlanReviewPanel
                    // Remounting per plan keeps the panel's local editing state in sync with the
                    // plan it is showing (a new plan must never render stale edits from the
                    // previous one).
                    key={pendingPlan.revision ?? pendingPlan.explanation ?? "plan"}
                    plan={pendingPlan}
                    availableCredentials={availableCredentials}
                    onApply={handleApplyReviewedPlan}
                    onCancel={() => setPendingPlan(null)}
                  />
                </MessageScrollerItem>
              )}
            </MessageScrollerContent>
          </MessageScrollerViewport>
          <MessageScrollerButton />
        </MessageScroller>
      </MessageScrollerProvider>

      {/* Action bar for Canvas Sync */}
      {messages.length > 0 && (
        <div className="flex items-center justify-between border-t border-border px-3 py-1.5 text-[11px]">
          <button
            type="button"
            onClick={history.undo}
            disabled={!history.canUndo}
            className="flex items-center gap-1 text-muted-foreground transition-colors hover:text-foreground disabled:opacity-40"
            title="Desfazer no canvas"
          >
            <Undo2 className="size-3" />
            Desfazer
          </button>

          <button
            type="button"
            onClick={handleSaveCanvas}
            className="flex items-center gap-1 font-medium text-primary transition-colors hover:text-primary/80"
          >
            <Check className="size-3" />
            Guardar alterações
          </button>
        </div>
      )}

      <div className="border-t border-border p-3">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            handleSubmit();
          }}
          className="flex flex-col gap-1.5 rounded-xl border border-border bg-muted/20 p-2 transition-colors focus-within:border-primary/50 focus-within:bg-background focus-within:ring-1 focus-within:ring-primary/20"
        >
          <Textarea
            value={inputPrompt}
            onChange={(e) => setInputPrompt(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                handleSubmit();
              }
            }}
            placeholder="Descreve a automação ou a alteração..."
            rows={2}
            className="max-h-[120px] min-h-[38px] w-full resize-none border-0 bg-transparent p-0 text-xs shadow-none focus-visible:ring-0 placeholder:text-muted-foreground/60"
            disabled={isGenerating}
          />

          <div className="flex items-center justify-between border-t border-border pt-1.5">
            <span className="text-xs text-muted-foreground/70">
              {webSearch ? "Pesquisa web ligada" : "Enter para enviar"}
            </span>

            <Button
              type="submit"
              size="icon-sm"
              disabled={!inputPrompt.trim() || isGenerating}
            >
              {isGenerating ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <ArrowUp className="size-3.5" />
              )}
            </Button>
          </div>
        </form>
      </div>

      {/* Restoring rewinds the thread and the canvas, so it asks before doing either. */}
      <AlertDialog
        open={restoreTarget !== null}
        onOpenChange={(open) => !open && setRestoreTarget(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Restaurar até esta mensagem?</AlertDialogTitle>
            <AlertDialogDescription>
              O canvas volta ao estado desse ponto e as mensagens seguintes são
              removidas da conversa.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                const index = restoreTarget;
                setRestoreTarget(null);
                if (index !== null) handleRestoreToMessage(index);
              }}
            >
              Restaurar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </aside>
  );
}
