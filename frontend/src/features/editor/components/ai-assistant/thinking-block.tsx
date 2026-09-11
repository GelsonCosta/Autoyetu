"use client";

import React, { useState } from "react";
import { ChevronRight, Terminal } from "lucide-react";
import { cn } from "@/lib/utils";

interface ThinkingBlockProps {
  thinking: string;
  isStreaming?: boolean;
}

export const ThinkingBlock: React.FC<ThinkingBlockProps> = ({ thinking, isStreaming }) => {
  const [isOpen, setIsOpen] = useState(isStreaming || false);

  if (!thinking || !thinking.trim()) return null;

  return (
    <div className="my-2 text-xs border border-border/40 rounded-lg overflow-hidden bg-muted/20 backdrop-blur-xs">
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className="w-full flex items-center justify-between px-2.5 py-1.5 text-muted-foreground hover:text-foreground transition-colors select-none text-[11px] font-mono group"
      >
        <div className="flex items-center gap-1.5">
          <ChevronRight
            className={cn(
              "size-3 text-muted-foreground transition-transform duration-200",
              isOpen ? "rotate-90 text-primary" : "group-hover:translate-x-0.5"
            )}
          />
          <span className="flex items-center gap-1.5 text-muted-foreground group-hover:text-foreground">
            <Terminal className={cn("size-3 text-muted-foreground", isStreaming && "animate-pulse text-primary")} />
            <span>{isStreaming ? "Pensando..." : "Processo de Raciocínio"}</span>
          </span>
          {isStreaming && (
            <span className="size-1.5 rounded-full bg-primary animate-ping inline-block ml-1" />
          )}
        </div>
        <span className="text-[10px] text-muted-foreground/60 font-mono">
          {isOpen ? "recolher" : "ver raciocínio"}
        </span>
      </button>

      {isOpen && (
        <div className="px-3 py-2 text-muted-foreground font-mono text-[11px] leading-relaxed border-t border-border/30 bg-background/40 whitespace-pre-wrap max-h-52 overflow-y-auto border-l-2 border-l-primary/50">
          {thinking}
        </div>
      )}
    </div>
  );
};
