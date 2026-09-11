"use client";

import { useState, useRef, useEffect } from "react";
import { useAtom, useAtomValue } from "jotai";
import {
  aiAssistantOpenAtom,
  aiAssistantMessagesAtom,
  aiAssistantGeneratingAtom,
  aiAssistantCurrentStageAtom,
  aiAssistantModelAtom,
  aiAssistantThinkingAtom,
  aiAssistantStreamingTextAtom,
  aiAssistantPlanAtom,
  aiAssistantAutoApplyAtom,
  nodesAtom,
  edgesAtom,
} from "../../store/atoms";
import { useAIWorkflowStream } from "../../hooks/use-ai-workflow-stream";
import { useWorkflowAnimationPlayer } from "../../hooks/use-workflow-animation-player";
import { useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import {
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
} from "../../config/node-types";
import {
  X,
  Send,
  Loader2,
  ExternalLink,
  Layers,
  Undo2,
  CheckCircle2,
  RotateCcw,
  SlidersHorizontal,
  ChevronDown,
  Terminal,
  ArrowUp,
  Workflow,
  Bot,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { toast } from "sonner";
import { cn } from "@/lib/utils";
import { fetchApi } from "@/lib/api";
import { ThinkingBlock } from "./thinking-block";
import { PlanReviewPanel } from "./plan-review-panel";
import { MarkdownMessage } from "./markdown-message";
import { WorkspaceCredentialItem } from "./credential-binding-dropdown";
import { useCanvasHistory } from "../../hooks/use-canvas-history";

interface AIAssistantDrawerProps {
  workflowId: string;
}

const AVAILABLE_MODELS = [
  {
    id: "deepseek-v4-flash",
    label: "DeepSeek V4 Flash",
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

export function AIAssistantDrawer({ workflowId }: AIAssistantDrawerProps) {
  const [isOpen, setIsOpen] = useAtom(aiAssistantOpenAtom);
  const [messages, setMessages] = useAtom(aiAssistantMessagesAtom);
  const isGenerating = useAtomValue(aiAssistantGeneratingAtom);
  const currentStage = useAtomValue(aiAssistantCurrentStageAtom);
  const [selectedModel, setSelectedModel] = useAtom(aiAssistantModelAtom);

  const thinkingText = useAtomValue(aiAssistantThinkingAtom);
  const streamingText = useAtomValue(aiAssistantStreamingTextAtom);
  const [pendingPlan, setPendingPlan] = useAtom(aiAssistantPlanAtom);
  const [autoApply, setAutoApply] = useAtom(aiAssistantAutoApplyAtom);

  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);

  const [inputPrompt, setInputPrompt] = useState("");
  const [availableCredentials, setAvailableCredentials] = useState<
    WorkspaceCredentialItem[]
  >([]);
  const [suggestedPrompts, setSuggestedPrompts] = useState<any[]>([]);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const history = useCanvasHistory();
  const saveWorkflow = useUpdateWorkflow();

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
          setNodes(mapWorkflowNodesToReactFlowNodes(savedWf.nodes));
          setEdges(mapWorkflowConnectionsToReactFlowEdges(savedWf.connections));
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

  const { sendPrompt, applyPlan } = useAIWorkflowStream(workflowId);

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

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages, currentStage, thinkingText, streamingText, pendingPlan]);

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
            {
              preserveExisting: false,
              delayMs: 120,
            },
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
          {
            preserveExisting: false,
            delayMs: 120,
          },
        );
      },
    });
  };

  const handleClearHistory = () => {
    setMessages([]);
    setPendingPlan(null);
    toast.info("Histórico da sessão limpo.");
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

  return (
    <aside className="absolute top-0 right-0 bottom-0 w-[420px] max-w-[90vw] border-l border-border bg-card/95 backdrop-blur-md flex flex-col h-full z-50 shadow-2xl transition-all duration-200">
      {/* Sleek Top Chrome Bar */}
      <div className="h-12 border-b border-border/60 px-3.5 flex items-center justify-between shrink-0 bg-background/80">
        <div className="flex items-center gap-2">
          <div className="size-5 rounded-md  flex items-center justify-center text-primary">
            <Bot className="size-3.5 text-muted-foreground" />
          </div>
          <span className="font-semibold text-xs text-foreground tracking-tight">
            Copilot
          </span>

          {/* Model selector dropdown */}
          <select
            value={selectedModel}
            onChange={(e) => setSelectedModel(e.target.value)}
            className="text-[11px] font-mono bg-muted/60 hover:bg-muted border border-border/60 rounded px-1.5 py-0.5 text-muted-foreground hover:text-foreground transition-colors focus:outline-none cursor-pointer"
          >
            {AVAILABLE_MODELS.map((m) => (
              <option key={m.id} value={m.id}>
                {m.shortLabel} ({m.tag})
              </option>
            ))}
          </select>
        </div>

        <div className="flex items-center gap-1">
          {/* Review mode toggle */}
          <button
            type="button"
            onClick={() => {
              setAutoApply(!autoApply);
              toast.info(
                !autoApply
                  ? "Modo Auto ativado (aplica direto no canvas)"
                  : "Modo Revisar ativado (revisa nós antes de aplicar)",
              );
            }}
            className={cn(
              "px-2 py-0.5 text-[10.5px] font-mono rounded border transition-colors flex items-center gap-1",
              autoApply
                ? "bg-primary/10 text-primary border-primary/30 font-medium"
                : "bg-muted/40 text-muted-foreground border-border/50 hover:text-foreground",
            )}
            title={autoApply ? "Modo direto ativo" : "Modo com revisão ativo"}
          >
            <SlidersHorizontal className="size-2.5" />
            <span>{autoApply ? "Auto" : "Revisar"}</span>
          </button>

          {messages.length > 0 && (
            <Button
              variant="ghost"
              size="icon"
              onClick={handleClearHistory}
              className="size-7 text-muted-foreground hover:text-foreground"
              title="Limpar histórico"
            >
              <RotateCcw className="size-3" />
            </Button>
          )}

          <Button
            variant="ghost"
            size="icon"
            onClick={() => setIsOpen(false)}
            className="size-7 text-muted-foreground hover:text-foreground"
          >
            <X className="size-3.5" />
          </Button>
        </div>
      </div>

      {/* Messages Scroll Area */}
      <div className="flex-1 overflow-y-auto p-3.5 space-y-3.5">
        {messages.length === 0 ? (
          <div className="space-y-4 py-3">
            {/* Minimalist Professional Welcome */}
            <div className="space-y-1.5 px-1">
              <div className="flex items-center gap-1.5 text-muted-foreground text-[11px] font-mono">
                <Terminal className="size-3 text-primary" />
                <span>workspace context ready</span>
              </div>
              <p className="text-xs text-muted-foreground leading-relaxed">
                Descreva a arquitetura de automação ou as alterações desejadas
                para o seu canvas.
              </p>
            </div>

            {/* Clean Prompt Chips */}
            <div className="space-y-1.5 pt-1">
              <span className="text-[10px] font-mono uppercase tracking-wider text-muted-foreground/70 px-1">
                Sugestões Rápidas
              </span>
              <div className="space-y-1.5">
                {(suggestedPrompts.length > 0
                  ? suggestedPrompts
                  : [
                      {
                        title: "Webhook para Google Sheets com Validação",
                        prompt:
                          "Crie um workflow com Webhook POST que valide se o payload contém email, salve na planilha Google Sheets e retorne sucesso.",
                      },
                      {
                        title: "Monitoramento HTTP com Notificação no Slack",
                        prompt:
                          "Crie um workflow agendado a cada 15 minutos com nó HTTP Request que verifique uma API e, se o status não for 200, envie mensagem no Slack.",
                      },
                      {
                        title: "AI Agent com Ferramentas MCP e Memória",
                        prompt:
                          "Monte um Agente de IA com modelo DeepSeek/Gemini, memória de conversação e ferramentas conectadas para responder a solicitações.",
                      },
                    ]
                ).map((sp, idx) => (
                  <button
                    key={idx}
                    type="button"
                    onClick={() => handleSubmit(sp.prompt)}
                    disabled={isGenerating}
                    className="w-full text-left p-2.5 rounded-lg border border-border/50 hover:border-primary/40 bg-muted/20 hover:bg-muted/50 transition-all text-xs group space-y-0.5"
                  >
                    <div className="font-medium text-foreground text-[11.5px] group-hover:text-primary transition-colors flex items-center justify-between">
                      <span>{sp.title}</span>
                      <span className="text-muted-foreground/40 text-[10px] font-mono group-hover:text-primary transition-colors">
                        ↵
                      </span>
                    </div>
                    <div className="text-[10.5px] text-muted-foreground truncate leading-relaxed">
                      {sp.prompt}
                    </div>
                  </button>
                ))}
              </div>
            </div>
          </div>
        ) : (
          messages.map((m) => (
            <div key={m.id} className="space-y-1.5">
              {m.role === "user" ? (
                /* User Prompt Card: Sleek command block */
                <div className="flex items-start gap-2 max-w-[95%] ml-auto justify-end">
                  <div className="bg-muted/70 border border-border/70 rounded-xl px-3 py-2 text-xs text-foreground leading-relaxed font-medium shadow-2xs">
                    {m.content}
                  </div>
                </div>
              ) : (
                /* Assistant Turn: Clean document-like layout */
                <div className="space-y-2 mr-auto max-w-[98%] pt-1">
                  {/* Thinking Process if present */}
                  {m.thinking && <ThinkingBlock thinking={m.thinking} />}

                  {/* Clean Markdown Response */}
                  <div className="p-3 rounded-xl bg-background/60 border border-border/40 shadow-2xs">
                    <MarkdownMessage content={m.content} />
                  </div>

                  {/* Created Sub-Workflows Links (if applicable) */}
                  {m.subWorkflows && m.subWorkflows.length > 0 && (
                    <div className="p-2.5 rounded-lg bg-muted/30 border border-border/50 space-y-1.5">
                      <div className="text-[10.5px] font-medium text-muted-foreground flex items-center gap-1.5">
                        <Layers className="size-3" />
                        <span>Sub-workflows gerados:</span>
                      </div>
                      {m.subWorkflows.map((sw) => (
                        <div
                          key={sw.id}
                          className="flex items-center justify-between p-1.5 rounded bg-background border border-border/60 text-[11px]"
                        >
                          <span
                            className="font-medium truncate pr-2 text-foreground"
                            title={sw.name}
                          >
                            {sw.name}
                          </span>
                          <Button
                            type="button"
                            variant="ghost"
                            size="xs"
                            className="h-5 text-[10px] gap-1 text-primary hover:text-primary/80"
                            onClick={() =>
                              window.open(`/workflows/${sw.id}`, "_blank")
                            }
                          >
                            <ExternalLink className="size-2.5" />
                            Abrir ↗
                          </Button>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          ))
        )}

        {/* Live Streaming Progress Card */}
        {isGenerating && (
          <div className="p-3 rounded-xl bg-background/80 border border-primary/30 shadow-md space-y-2 mr-auto max-w-[98%]">
            <div className="flex items-center gap-2 text-xs font-mono text-primary">
              <Loader2 className="size-3 animate-spin" />
              <span>{currentStage || "processando requisição..."}</span>
            </div>

            {thinkingText && (
              <ThinkingBlock thinking={thinkingText} isStreaming={true} />
            )}

            {streamingText && (
              <div className="text-xs text-muted-foreground font-mono leading-relaxed bg-muted/30 p-2 rounded border border-border/30 whitespace-pre-wrap max-h-36 overflow-y-auto">
                {streamingText}
              </div>
            )}
          </div>
        )}

        {/* Pending Plan Review Panel */}
        {pendingPlan && !autoApply && (
          <PlanReviewPanel
            plan={pendingPlan}
            availableCredentials={availableCredentials}
            onApply={handleApplyReviewedPlan}
            onCancel={() => setPendingPlan(null)}
          />
        )}

        <div ref={messagesEndRef} />
      </div>

      {/* Action bar for Canvas Sync */}
      {messages.length > 0 && (
        <div className="px-3 py-1.5 border-t border-border/50 bg-background/60 flex items-center justify-between text-[11px]">
          <button
            type="button"
            onClick={history.undo}
            disabled={!history.canUndo}
            className="flex items-center gap-1 text-muted-foreground hover:text-foreground disabled:opacity-40 transition-colors"
            title="Desfazer no canvas"
          >
            <Undo2 className="size-3" />
            <span>Desfazer</span>
          </button>

          <button
            type="button"
            onClick={handleSaveCanvas}
            className="flex items-center gap-1 text-primary hover:text-primary/80 font-medium transition-colors"
          >
            <CheckCircle2 className="size-3 text-emerald-500" />
            <span>Guardar alterações</span>
          </button>
        </div>
      )}

      {/* Input Form Area (Developer Command Line Style) */}
      <div className="p-3 border-t border-border/60 bg-background/80">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            handleSubmit();
          }}
          className="relative rounded-xl border border-border bg-muted/20 focus-within:bg-background focus-within:border-primary/50 focus-within:ring-1 focus-within:ring-primary/20 transition-all p-2 flex flex-col gap-1.5 shadow-2xs"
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
            placeholder="Descreva a automação ou alteração..."
            rows={2}
            className="w-full resize-none border-0 bg-transparent p-0 text-xs shadow-none focus-visible:ring-0 placeholder:text-muted-foreground/60 min-h-[38px] max-h-[120px]"
            disabled={isGenerating}
          />

          <div className="flex items-center justify-between pt-1 border-t border-border/30">
            <span className="text-[10px] font-mono text-muted-foreground/60">
              Enter ↵ para gerar
            </span>

            <Button
              type="submit"
              size="icon"
              disabled={!inputPrompt.trim() || isGenerating}
              className="size-6 rounded-md bg-primary text-primary-foreground hover:bg-primary/90 transition-opacity"
            >
              {isGenerating ? (
                <Loader2 className="size-3 animate-spin" />
              ) : (
                <ArrowUp className="size-3" />
              )}
            </Button>
          </div>
        </form>
      </div>
    </aside>
  );
}
