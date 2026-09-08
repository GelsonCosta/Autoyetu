"use client";

import { useState, useEffect, useRef, useCallback } from "react";
import { useReactFlow, type Node } from "@xyflow/react";
import { SearchIcon, ChevronUpIcon, ChevronDownIcon, XIcon } from "lucide-react";

interface CanvasSearchBarProps {
  open?: boolean;
  onClose?: () => void;
}

export function CanvasSearchBar({
  open: controlledOpen,
  onClose: controlledOnClose,
}: CanvasSearchBarProps = {}) {
  const [internalOpen, setInternalOpen] = useState(false);
  const isOpen = controlledOpen !== undefined ? controlledOpen : internalOpen;
  const handleClose = controlledOnClose || (() => setInternalOpen(false));

  const [query, setQuery] = useState("");
  const [matchIndex, setMatchIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  const { getNodes, setNodes, fitView } = useReactFlow();

  useEffect(() => {
    const handleToggle = () => {
      setInternalOpen((prev) => !prev);
    };
    const handleOpen = () => {
      setInternalOpen(true);
    };
    window.addEventListener("editor:toggle-search", handleToggle);
    window.addEventListener("editor:open-search", handleOpen);
    return () => {
      window.removeEventListener("editor:toggle-search", handleToggle);
      window.removeEventListener("editor:open-search", handleOpen);
    };
  }, []);

  const nodes = getNodes();

  // Find matches
  const matches = query.trim()
    ? nodes.filter((node: Node) => {
        const q = query.toLowerCase().trim();
        const name = String(node.data?.name || node.data?.label || "").toLowerCase();
        const varName = String(node.data?.variableName || "").toLowerCase();
        const type = String(node.type || "").toLowerCase();
        return name.includes(q) || varName.includes(q) || type.includes(q);
      })
    : [];

  useEffect(() => {
    setMatchIndex(0);
  }, [query]);

  const focusMatch = useCallback(
    (index: number) => {
      if (matches.length === 0) return;
      const target = matches[index];
      if (!target) return;

      // Select the node
      setNodes((nds) =>
        nds.map((n) => ({
          ...n,
          selected: n.id === target.id,
        }))
      );

      // Pan & Zoom to node
      fitView({
        nodes: [{ id: target.id }],
        duration: 350,
        maxZoom: 1.2,
        padding: 0.5,
      });
    },
    [matches, setNodes, fitView]
  );

  useEffect(() => {
    if (matches.length > 0) {
      focusMatch(matchIndex);
    }
  }, [matchIndex, matches.length, focusMatch]);

  const handleNext = () => {
    if (matches.length === 0) return;
    setMatchIndex((prev) => (prev + 1) % matches.length);
  };

  const handlePrev = () => {
    if (matches.length === 0) return;
    setMatchIndex((prev) => (prev - 1 + matches.length) % matches.length);
  };

  useEffect(() => {
    if (isOpen) {
      setTimeout(() => {
        inputRef.current?.focus();
        inputRef.current?.select();
      }, 50);
    } else {
      setQuery("");
    }
  }, [isOpen]);

  if (!isOpen) return null;

  return (
    <div className="absolute top-4 left-1/2 -translate-x-1/2 z-50 flex items-center gap-1.5 bg-background/95 backdrop-blur-md border border-border/80 rounded-xl shadow-lg px-3 py-1.5 min-w-72 max-w-96 text-xs transition-all animate-in fade-in slide-in-from-top-2 duration-150">
      <SearchIcon className="w-3.5 h-3.5 text-muted-foreground shrink-0" />
      <input
        ref={inputRef}
        type="text"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={(e) => {
          e.stopPropagation();
          if (e.key === "Enter") {
            if (e.shiftKey) handlePrev();
            else handleNext();
          } else if (e.key === "Escape") {
            handleClose();
          }
        }}
        placeholder="Localizar nós no fluxo..."
        className="w-full bg-transparent focus:outline-none text-foreground placeholder:text-muted-foreground/60 text-xs"
      />

      {query.trim() && (
        <span className="text-[10px] font-mono text-muted-foreground shrink-0 px-1">
          {matches.length > 0 ? `${matchIndex + 1}/${matches.length}` : "0/0"}
        </span>
      )}

      <div className="flex items-center gap-0.5 border-l border-border/50 pl-1 shrink-0">
        <button
          type="button"
          onClick={handlePrev}
          disabled={matches.length <= 1}
          className="p-1 rounded text-muted-foreground hover:text-foreground hover:bg-muted/50 disabled:opacity-30 cursor-pointer"
          title="Anterior (Shift+Enter)"
        >
          <ChevronUpIcon className="w-3.5 h-3.5" />
        </button>
        <button
          type="button"
          onClick={handleNext}
          disabled={matches.length <= 1}
          className="p-1 rounded text-muted-foreground hover:text-foreground hover:bg-muted/50 disabled:opacity-30 cursor-pointer"
          title="Próximo (Enter)"
        >
          <ChevronDownIcon className="w-3.5 h-3.5" />
        </button>
        <button
          type="button"
          onClick={handleClose}
          className="p-1 rounded text-muted-foreground hover:text-foreground hover:bg-muted/50 cursor-pointer"
          title="Fechar (Esc)"
        >
          <XIcon className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}
