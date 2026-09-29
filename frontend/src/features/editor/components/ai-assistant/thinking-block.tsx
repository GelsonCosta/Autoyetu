"use client";

import React, { useState } from "react";
import { ChevronRight } from "lucide-react";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { cn } from "@/lib/utils";

interface ThinkingBlockProps {
  thinking: string;
  isStreaming?: boolean;
}

/**
 * The model's reasoning, folded away by default and open while it is still being written.
 *
 * It stays quiet on purpose: reasoning is context for whoever wants to check the work, not the
 * answer, so it reads as a note rather than a panel.
 */
export const ThinkingBlock: React.FC<ThinkingBlockProps> = ({ thinking, isStreaming }) => {
  const [isOpen, setIsOpen] = useState(Boolean(isStreaming));

  if (!thinking || !thinking.trim()) return null;

  return (
    <Collapsible open={isOpen} onOpenChange={setIsOpen}>
      <div className="rounded-lg border border-border bg-muted/30">
        <CollapsibleTrigger className="flex w-full select-none items-center gap-2 px-2.5 py-1.5 text-[11px] text-muted-foreground transition-colors hover:text-foreground">
          <ChevronRight
            className={cn("size-3 transition-transform duration-200", isOpen && "rotate-90")}
          />
          {/* Sem glifo de cérebro: a seta já é a affordance e o rótulo diz o que é. O ponto marca
              que ainda está a ser escrito, e desaparece quando acaba. */}
          <span>{isStreaming ? "A pensar" : "Raciocínio"}</span>
          {isStreaming && (
            <span className="size-1.5 animate-pulse rounded-full bg-primary/70" />
          )}
        </CollapsibleTrigger>

        <CollapsibleContent>
          <div className="max-h-52 overflow-y-auto border-t border-border px-3 py-2 text-xs leading-relaxed text-muted-foreground whitespace-pre-wrap">
            {thinking}
          </div>
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
};
