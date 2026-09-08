"use client";

import { memo, useState, useCallback } from "react";
import { NodeProps, NodeResizer, useReactFlow } from "@xyflow/react";
import { Trash2Icon, PaletteIcon } from "lucide-react";

type NoteColor = "yellow" | "blue" | "green" | "pink" | "gray";

const COLOR_THEMES: Record<
  NoteColor,
  {
    bg: string;
    border: string;
    text: string;
    header: string;
    dot: string;
  }
> = {
  yellow: {
    bg: "bg-amber-50/95 dark:bg-amber-950/40",
    border: "border-amber-300/80 dark:border-amber-700/50",
    text: "text-amber-950 dark:text-amber-100 placeholder:text-amber-800/40 dark:placeholder:text-amber-300/30",
    header: "text-amber-900 dark:text-amber-200",
    dot: "bg-amber-400",
  },
  blue: {
    bg: "bg-sky-50/95 dark:bg-sky-950/40",
    border: "border-sky-300/80 dark:border-sky-700/50",
    text: "text-sky-950 dark:text-sky-100 placeholder:text-sky-800/40 dark:placeholder:text-sky-300/30",
    header: "text-sky-900 dark:text-sky-200",
    dot: "bg-sky-400",
  },
  green: {
    bg: "bg-emerald-50/95 dark:bg-emerald-950/40",
    border: "border-emerald-300/80 dark:border-emerald-700/50",
    text: "text-emerald-950 dark:text-emerald-100 placeholder:text-emerald-800/40 dark:placeholder:text-emerald-300/30",
    header: "text-emerald-900 dark:text-emerald-200",
    dot: "bg-emerald-400",
  },
  pink: {
    bg: "bg-rose-50/95 dark:bg-rose-950/40",
    border: "border-rose-300/80 dark:border-rose-700/50",
    text: "text-rose-950 dark:text-rose-100 placeholder:text-rose-800/40 dark:placeholder:text-rose-300/30",
    header: "text-rose-900 dark:text-rose-200",
    dot: "bg-rose-400",
  },
  gray: {
    bg: "bg-slate-50/95 dark:bg-slate-900/60",
    border: "border-slate-300/80 dark:border-slate-700/50",
    text: "text-slate-900 dark:text-slate-100 placeholder:text-slate-500/40",
    header: "text-slate-800 dark:text-slate-200",
    dot: "bg-slate-400",
  },
};

export const StickyNoteNode = memo(({ id, data, selected }: NodeProps) => {
  const { setNodes, deleteElements } = useReactFlow();

  const color: NoteColor = (data?.color as NoteColor) || "yellow";
  const title = (data?.title as string) || "";
  const content = (data?.content as string) || "";

  const theme = COLOR_THEMES[color] || COLOR_THEMES.yellow;
  const [showColorPicker, setShowColorPicker] = useState(false);

  const updateData = useCallback(
    (updates: Record<string, any>) => {
      setNodes((nodes) =>
        nodes.map((node) => {
          if (node.id === id) {
            return {
              ...node,
              data: {
                ...node.data,
                ...updates,
              },
            };
          }
          return node;
        })
      );
    },
    [id, setNodes]
  );

  const handleDelete = useCallback(() => {
    deleteElements({ nodes: [{ id }] });
  }, [id, deleteElements]);

  return (
    <div
      className={`group relative rounded-xl border-2 shadow-xs transition-shadow duration-150 flex flex-col min-w-40 min-h-25 h-full ${theme.bg} ${theme.border} ${
        selected ? "ring-2 ring-primary/60 shadow-md" : "hover:shadow-sm"
      }`}
    >
      <NodeResizer
        minWidth={160}
        minHeight={100}
        isVisible={Boolean(selected)}
        lineClassName="border-primary/50"
        handleClassName="h-2.5 w-2.5 bg-background border-2 border-primary rounded-xs"
      />

      {/* Floating Toolbar (Colors + Delete) */}
      <div className="absolute -top-8 right-1 hidden group-hover:flex items-center gap-1 bg-background/90 backdrop-blur-xs border border-border/80 p-1 rounded-md shadow-xs z-30">
        <button
          type="button"
          onClick={() => setShowColorPicker(!showColorPicker)}
          className="p-1 rounded text-muted-foreground hover:text-foreground hover:bg-muted/50 cursor-pointer"
          title="Mudar cor"
        >
          <PaletteIcon className="w-3.5 h-3.5" />
        </button>

        {showColorPicker && (
          <div className="flex items-center gap-1 px-1 border-r border-border/60 mr-1">
            {(Object.keys(COLOR_THEMES) as NoteColor[]).map((c) => (
              <button
                key={c}
                type="button"
                onClick={() => {
                  updateData({ color: c });
                  setShowColorPicker(false);
                }}
                className={`w-3.5 h-3.5 rounded-full ${COLOR_THEMES[c].dot} hover:scale-125 transition-transform ${
                  color === c ? "ring-1.5 ring-offset-1 ring-primary" : ""
                }`}
              />
            ))}
          </div>
        )}

        <button
          type="button"
          onClick={handleDelete}
          className="p-1 rounded text-muted-foreground hover:text-destructive hover:bg-destructive/10 cursor-pointer"
          title="Excluir anotação"
        >
          <Trash2Icon className="w-3.5 h-3.5" />
        </button>
      </div>

      {/* Note Header / Title */}
      <div className="px-3 pt-2.5 pb-1 flex items-center gap-2">
        <div className={`w-2 h-2 rounded-full shrink-0 ${theme.dot}`} />
        <input
          type="text"
          value={title}
          onChange={(e) => updateData({ title: e.target.value })}
          placeholder="Título da anotação..."
          className={`w-full bg-transparent font-semibold text-xs focus:outline-none ${theme.header} ${theme.text}`}
          onKeyDown={(e) => e.stopPropagation()}
        />
      </div>

      {/* Note Body Textarea */}
      <div className="flex-1 px-3 pb-3 pt-1">
        <textarea
          value={content}
          onChange={(e) => updateData({ content: e.target.value })}
          placeholder="Escreva anotações, detalhes ou documentação para a equipa..."
          className={`w-full h-full bg-transparent resize-none text-xs leading-relaxed focus:outline-none ${theme.text}`}
          onKeyDown={(e) => e.stopPropagation()}
        />
      </div>
    </div>
  );
});

StickyNoteNode.displayName = "StickyNoteNode";
