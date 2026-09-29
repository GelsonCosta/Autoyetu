"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  AlertCircleIcon,
  BotIcon,
  CheckIcon,
  HistoryIcon,
  Loader2Icon,
  PlusIcon,
  SendIcon,
  SquareIcon,
  Undo2Icon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { cn } from "@/lib/utils";
import { clientFetchApi } from "@/lib/client-api";
import { MarkdownView } from "@/components/markdown/markdown-view";
import { AVAILABLE_MODELS } from "@/features/editor/components/ai-assistant/ai-assistant-drawer";
import type { NodeDescriptor } from "@/features/editor/types/node-descriptor.types";
import { useNodeAssistant, type NodeDraft } from "../hooks/use-node-assistant";

interface NodeAssistantPanelProps {
  nodeType: string;
  descriptor: NodeDescriptor;
  executionConfig: any;
  /** What the user typed into the test tab, when they typed anything. */
  sampleInput?: any;
  /** The node being authored. Threads can only be kept for a node that has been saved. */
  customNodeId?: string;
  /** Applies a draft into the editor's own tabs, so it is reviewed where it will be edited. */
  onApply: (draft: NodeDraft) => void;
  /** Puts back whatever was there before the last apply. */
  onUndo?: () => void;
  canUndo?: boolean;
}

/**
 * Writes the node: the descriptor and the code together.
 *
 * The answer is not offered as a JSON blob to accept — applying a draft writes into the visual
 * builder and the code tab, so it is reviewed in the two places it will be edited. That is also why
 * there is an undo: a wrong draft should cost one click to discard, not a manual revert.
 */
export function NodeAssistantPanel({
  nodeType,
  descriptor,
  executionConfig,
  sampleInput,
  customNodeId,
  onApply,
  onUndo,
  canUndo,
}: NodeAssistantPanelProps) {
  const [prompt, setPrompt] = useState("");
  const [runCode, setRunCode] = useState(false);
  const [allowWebSearch, setAllowWebSearch] = useState(false);
  const [model, setModel] = useState("deepseek-flash");
  const [credentialId] = useState<string | undefined>(undefined);
  const assistant = useNodeAssistant();

  // Whether searching is even possible here — the toggle is hidden rather than offered and refused.
  const { data: capabilities } = useQuery({
    queryKey: ["node-assistant", "capabilities"],
    queryFn: () => clientFetchApi("/node-assistant/capabilities"),
    staleTime: Infinity,
  });
  const canSearch = capabilities?.canSearch === true;

  // Past threads for this node. Only meaningful once the node exists.
  const { data: history } = useQuery({
    queryKey: ["node-assistant", "conversations", customNodeId],
    queryFn: () =>
      clientFetchApi(`/node-assistant/conversations?nodeId=${encodeURIComponent(customNodeId!)}`),
    enabled: Boolean(customNodeId),
    staleTime: 30_000,
  });
  const conversations: { id: string; title: string }[] = history?.conversations ?? [];

  const submit = () => {
    const text = prompt.trim();
    if (!text || assistant.isGenerating) return;
    setPrompt("");
    void assistant.send({
      prompt: text,
      nodeType,
      descriptor,
      executionConfig,
      sampleInput,
      model,
      runCode,
      credentialId,
      allowWebSearch,
      customNodeId,
      onDraft: onApply,
    });
  };

  const showEmptyState = assistant.messages.length === 0 && !assistant.isGenerating;

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center gap-2 pb-3">
        <Select
          value={model}
          onValueChange={(value) => setModel(value ?? "deepseek-flash")}
          disabled={assistant.isGenerating}
        >
          <SelectTrigger size="sm" className="h-7 flex-1 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {AVAILABLE_MODELS.map((option) => (
              <SelectItem key={option.id} value={option.id} className="text-xs">
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {customNodeId && conversations.length > 0 && (
          <Select
            value={assistant.conversationId ?? "current"}
            onValueChange={(value) => {
              if (value && value !== "current") void assistant.loadConversation(value);
            }}
          >
            <SelectTrigger size="sm" className="h-7 w-9 justify-center px-0" title="Conversas anteriores">
              <HistoryIcon className="size-3.5" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="current" className="text-xs">
                Conversa atual
              </SelectItem>
              {conversations.map((conversation) => (
                <SelectItem key={conversation.id} value={conversation.id} className="text-xs">
                  <span className="block max-w-56 truncate">{conversation.title}</span>
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}

        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => void assistant.reset()}
          disabled={assistant.isGenerating || assistant.messages.length === 0}
          title="Começar uma conversa nova (a atual é apagada)"
          className="h-7 shrink-0 gap-1 px-2 text-[11px]"
        >
          <PlusIcon className="size-3" />
          Nova
        </Button>
      </div>

      <div className="flex-1 overflow-y-auto space-y-3 pr-1">
        {showEmptyState && (
          <div className="space-y-2 py-2">
            <p className="text-xs text-muted-foreground leading-relaxed">
              Descreve o nó que queres. O copilot escreve os campos do formulário e o código que os
              lê, coerentes um com o outro.
            </p>
            {SUGGESTIONS.map((suggestion) => (
              <button
                key={suggestion.title}
                type="button"
                onClick={() => setPrompt(suggestion.prompt)}
                className="w-full space-y-0.5 rounded-lg border border-border bg-muted/30 p-2.5 text-left transition-colors hover:border-primary/40 hover:bg-muted/60"
              >
                <span className="block text-xs font-medium text-foreground">{suggestion.title}</span>
                <span className="block truncate text-xs text-muted-foreground">{suggestion.prompt}</span>
              </button>
            ))}
          </div>
        )}

        {assistant.messages.map((message) => (
          <div
            key={message.id}
            className={cn(
              "rounded-lg px-3 py-2 text-xs leading-relaxed",
              message.role === "user"
                ? "bg-primary/10 text-foreground ml-6"
                : "bg-muted/40 text-foreground/90 mr-2",
            )}
          >
            {message.role === "assistant" ? (
              <MarkdownView content={message.content} />
            ) : (
              <span className="whitespace-pre-wrap">{message.content}</span>
            )}
          </div>
        ))}

        {assistant.thinking && (
          <Collapsible defaultOpen={false} className="rounded-lg border border-border bg-muted/20">
            <CollapsibleTrigger className="flex w-full select-none items-center gap-2 px-3 py-2 text-[11px] text-muted-foreground transition-colors hover:text-foreground">
              <BotIcon className="size-3" />
              Raciocínio
            </CollapsibleTrigger>
            <CollapsibleContent>
              <p className="border-t border-border px-3 py-2 text-xs whitespace-pre-wrap text-muted-foreground leading-relaxed">
                {assistant.thinking}
              </p>
            </CollapsibleContent>
          </Collapsible>
        )}

        {assistant.toolActivity.length > 0 && (
          <div className="space-y-1">
            {assistant.toolActivity.map((activity, index) => (
              <div
                key={`${activity.tool}-${index}`}
                className="flex items-start gap-1.5 text-[11px] text-muted-foreground"
              >
                {/* O estado é a informação; a ferramenta já está escrita por extenso ao lado. */}
                <span className="mt-0.5 flex size-3 shrink-0 items-center justify-center">
                  {activity.status === "error" ? (
                    <AlertCircleIcon className="size-3 text-destructive" />
                  ) : activity.status === "running" ? (
                    <span className="size-1.5 animate-pulse rounded-full bg-primary/70" />
                  ) : (
                    <CheckIcon className="size-3" />
                  )}
                </span>
                <span className="font-mono">{activity.tool}</span>
                {activity.status !== "running" && (
                  <span className="truncate">{activity.summary}</span>
                )}
              </div>
            ))}
          </div>
        )}

        {assistant.streamingText && (
          <div className="mr-2 rounded-lg bg-muted/40 px-3 py-2 text-xs">
            <MarkdownView content={assistant.streamingText} isStreaming />
          </div>
        )}

        {assistant.warnings.length > 0 && (
          <div className="space-y-1 rounded-lg border border-amber-500/25 bg-amber-500/10 px-3 py-2">
            {assistant.warnings.map((warning, index) => (
              <p key={index} className="text-xs text-amber-700 dark:text-amber-400 leading-relaxed">
                {warning}
              </p>
            ))}
          </div>
        )}
      </div>

      <div className="mt-3 shrink-0 space-y-2 border-t border-border pt-3">
        <textarea
          value={prompt}
          onChange={(event) => setPrompt(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter" && !event.shiftKey) {
              event.preventDefault();
              submit();
            }
          }}
          rows={2}
          disabled={assistant.isGenerating}
          placeholder="Descreve o nó ou a alteração..."
          className="w-full resize-none rounded-md border border-input/80 bg-background/90 p-2 text-xs focus-visible:ring-1 focus-visible:ring-primary/50 focus-visible:border-primary placeholder:text-muted-foreground/60"
        />

        <div className="space-y-1.5">
          {/* Off by default and never inferred. With it on, the copilot runs the node while writing
              it — against the real credential, with the real side effects. */}
          <div className="flex items-start gap-2">
            <Switch
              id="node-assistant-runcode"
              checked={runCode}
              onCheckedChange={setRunCode}
              disabled={assistant.isGenerating}
              className="mt-0.5"
            />
            <Label
              htmlFor="node-assistant-runcode"
              className="cursor-pointer text-[11px] leading-relaxed text-muted-foreground"
            >
              Deixar o copilot executar o código para o testar
              {runCode && (
                <span className="mt-0.5 block text-amber-700 dark:text-amber-400">
                  Executa a sério, com credenciais reais. Um nó que envia algo, envia.
                </span>
              )}
            </Label>
          </div>

          {/* Shown even when searching is impossible, disabled and with the reason. A switch that is
              simply absent is indistinguishable from a feature that does not exist — which is
              exactly how this was read the first time it was used. */}
          <div className="flex items-start gap-2">
            <Switch
              id="node-assistant-websearch"
              checked={allowWebSearch && canSearch}
              onCheckedChange={setAllowWebSearch}
              disabled={assistant.isGenerating || !canSearch}
              className="mt-0.5"
            />
            <Label
              htmlFor="node-assistant-websearch"
              className={cn(
                "text-[11px] leading-relaxed",
                canSearch ? "cursor-pointer text-muted-foreground" : "text-muted-foreground/60",
              )}
            >
              Procurar documentação na web
              {!canSearch && (
                <span className="mt-0.5 block">
                  Sem motor de pesquisa configurado neste servidor (SEARXNG_URL).
                </span>
              )}
            </Label>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            size="sm"
            onClick={submit}
            disabled={!prompt.trim() || assistant.isGenerating}
            className="h-8 flex-1 gap-1.5 text-xs"
          >
            {assistant.isGenerating ? (
              <Loader2Icon className="size-3.5 animate-spin" />
            ) : (
              <SendIcon className="size-3.5" />
            )}
            Gerar
          </Button>
          {assistant.isGenerating && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={assistant.cancel}
              className="h-8 gap-1.5 text-xs"
            >
              <SquareIcon className="size-3 fill-current" />
              Parar
            </Button>
          )}
          {canUndo && !assistant.isGenerating && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={onUndo}
              title="Repor a definição anterior"
              className="h-8 gap-1.5 text-xs"
            >
              <Undo2Icon className="size-3.5" />
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}

const SUGGESTIONS = [
  {
    title: "Chamar uma API",
    prompt:
      "Um nó que chama a API de faturação e devolve o estado da fatura. Precisa de credencial e do id da fatura.",
  },
  {
    title: "Transformar dados",
    prompt:
      "Um nó que recebe uma lista de encomendas e devolve só as que passam dos 1000 kwanzas, com o total somado.",
  },
  {
    title: "Criar sem repetir",
    prompt:
      "Um nó que remove duplicados de uma lista de clientes, comparando pelo NIF.",
  },
];
