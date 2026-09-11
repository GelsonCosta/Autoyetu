"use client";

import { useAtomValue } from "jotai";
import { aiAssistantGeneratingAtom } from "../../store/atoms";
import { useAssistantOpen } from "../../hooks/use-assistant-open";
import { Bot, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function AIAssistantButton({ workflowId }: { workflowId: string }) {
  const { isOpen, toggle } = useAssistantOpen(workflowId);
  const isGenerating = useAtomValue(aiAssistantGeneratingAtom);

  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      onClick={toggle}
      className={cn(
        "h-8 px-2.5 gap-2 text-xs font-medium rounded-lg transition-colors border shadow-xs",
        isOpen
          ? "bg-secondary text-secondary-foreground border-border"
          : "bg-background hover:bg-muted text-muted-foreground hover:text-foreground border-border",
      )}
      title="Autoyetu AI Copilot"
    >
      {isGenerating ? (
        <Loader2 className="size-3.5 animate-spin text-muted-foreground" />
      ) : (
        <Bot className="size-3.5 text-muted-foreground" />
      )}
      <span className="font-medium tracking-tight">AI Copilot</span>
    </Button>
  );
}
