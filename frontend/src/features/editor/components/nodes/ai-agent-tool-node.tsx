"use client";

import { type NodeProps, Handle, Position } from "@xyflow/react";
import { memo, useState, useMemo } from "react";
import { Bot, ExternalLink, Settings, Wrench, Sparkles, Layers, Cpu, Database } from "lucide-react";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor } from "../../types/node-descriptor.types";
import { useWorkflows } from "@/features/workflows/hooks/use-workflows";
import { cn } from "@/lib/utils";

interface AIAgentToolNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
}

export const AIAgentToolNode = memo((props: AIAgentToolNodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const nodeData = (props.data as Record<string, any>) || {};
  const nodeName = nodeData.name || props.descriptor?.displayName || "Sub-Agente";
  const mode = nodeData.mode || "subworkflow";
  const workflowId = nodeData.workflowId;

  const { data: workflowsData } = useWorkflows({ page: 1, limit: 100, all: true });
  const matchedWorkflow = useMemo(() => {
    if (!workflowId || !workflowsData?.workflows) return null;
    return workflowsData.workflows.find((w: any) => w.id === workflowId);
  }, [workflowId, workflowsData]);

  const handleOpenSettings = () => {
    setSettingsOpen(true);
  };

  const handleOpenWorkflowEditor = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (workflowId) {
      window.open(`/workflows/${workflowId}`, "_blank");
    } else {
      setSettingsOpen(true);
    }
  };

  const isInline = mode === "inline";

  return (
    <>
      <NodeSettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        nodeId={props.id}
        descriptor={props.descriptor}
      />

      <div
        onDoubleClick={handleOpenSettings}
        className={cn(
          "group relative w-[220px] rounded-xl border border-border/80 bg-card shadow-xs hover:border-primary/50 hover:shadow-sm transition-all select-none cursor-pointer flex flex-col p-3 gap-2",
          props.selected && "ring-2 ring-primary/80 border-primary",
        )}
      >
        {/* Top Handle connected to Supervisor AI Agent's 'tools' socket */}
        <Handle
          type="source"
          position={Position.Top}
          id="tool"
          isConnectable={true}
          className="!w-2.5 !h-2.5 !bg-amber-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform cursor-crosshair z-30"
          title="Conectar ao socket 'tools' do Agente Supervisor"
        />

        {/* Header Row: Icon, Title, and Settings */}
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <div className="w-7 h-7 rounded-lg bg-amber-500/10 border border-amber-500/30 flex items-center justify-center shrink-0 text-amber-500 shadow-2xs">
              <Bot className="w-4 h-4 stroke-[2]" />
            </div>
            <div className="flex flex-col min-w-0 leading-tight">
              <span className="text-[12.5px] font-semibold text-foreground truncate" title={nodeName}>
                {nodeName}
              </span>
              <span className="text-[10px] font-mono text-muted-foreground flex items-center gap-1">
                <Sparkles className="w-2.5 h-2.5 text-amber-500" />
                {isInline ? "Agente Inline" : "Sub-Workflow"}
              </span>
            </div>
          </div>

          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              handleOpenSettings();
            }}
            className="p-1 rounded hover:bg-muted text-muted-foreground hover:text-foreground transition-colors shrink-0"
            title="Configurações do Sub-Agente"
          >
            <Settings className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Sub-workflow Clean UI Card / Action Button */}
        {!isInline && (
          <div className="pt-1">
            {workflowId ? (
              <button
                type="button"
                onClick={handleOpenWorkflowEditor}
                className="w-full flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-muted/40 hover:bg-muted/80 border border-border/60 hover:border-primary/40 text-[11px] font-medium text-foreground transition-all group/btn"
                title="Abrir este sub-agente em um editor de workflow separado"
              >
                <div className="flex items-center gap-1.5 truncate pr-1">
                  <Layers className="w-3 h-3 text-primary shrink-0" />
                  <span className="truncate">
                    {matchedWorkflow?.name || "Abrir Sub-Agente"}
                  </span>
                </div>
                <ExternalLink className="w-3 h-3 text-muted-foreground group-hover/btn:text-primary shrink-0 transition-colors" />
              </button>
            ) : (
              <button
                type="button"
                onClick={handleOpenSettings}
                className="w-full flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-amber-500/10 hover:bg-amber-500/20 border border-amber-500/30 text-[11px] font-medium text-amber-600 dark:text-amber-400 transition-colors"
                title="Vincular Workflow para este Sub-Agente"
              >
                <span>Vincular Workflow ⚙️</span>
              </button>
            )}
          </div>
        )}

        {/* Inline mode sockets handles (if configured as inline) */}
        {isInline && (
          <div className="relative pt-2 mt-1 border-t border-border/40 flex items-center justify-around text-[10px] text-muted-foreground font-mono">
            <div className="flex items-center gap-1" title="Socket de Modelo">
              <Cpu className="w-3 h-3 text-purple-500" />
              <span>Model</span>
            </div>
            <div className="flex items-center gap-1" title="Socket de Memória">
              <Database className="w-3 h-3 text-blue-500" />
              <span>Mem</span>
            </div>
            <div className="flex items-center gap-1" title="Socket de Tools">
              <Wrench className="w-3 h-3 text-amber-500" />
              <span>Tools</span>
            </div>

            {/* Bottom handles for inline mode */}
            <Handle
              type="target"
              position={Position.Bottom}
              id="model"
              style={{ left: "22%" }}
              className="!w-2 !h-2 !bg-purple-500 !border-2 !border-background shadow-xs hover:scale-125 transition-all cursor-crosshair"
              title="Chat Model"
            />
            <Handle
              type="target"
              position={Position.Bottom}
              id="memory"
              style={{ left: "50%" }}
              className="!w-2 !h-2 !bg-blue-500 !border-2 !border-background shadow-xs hover:scale-125 transition-all cursor-crosshair"
              title="Memory"
            />
            <Handle
              type="target"
              position={Position.Bottom}
              id="tools"
              style={{ left: "78%" }}
              className="!w-2 !h-2 !bg-amber-500 !border-2 !border-background shadow-xs hover:scale-125 transition-all cursor-crosshair"
              title="Tools"
            />
          </div>
        )}
      </div>
    </>
  );
});

AIAgentToolNode.displayName = "AIAgentToolNode";
