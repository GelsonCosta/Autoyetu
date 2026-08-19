"use client";

import { type NodeProps, Handle, Position } from "@xyflow/react";
import { memo, useState } from "react";
import { Bot, Sparkles, Database, Wrench, Settings, Trash2 } from "lucide-react";
import { NodeStatusIndicator, NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import type { NodeDescriptor } from "../../types/node-descriptor.types";

interface AIAgentNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
  onOpenSettings?: () => void;
  onOpenToolSelector?: () => void;
}

export const AIAgentNode = memo((props: AIAgentNodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const nodeData = (props.data as Record<string, any>) || {};
  const nodeName = nodeData.name || props.descriptor?.displayName || "AI Agent";
  const nodeStatus = (nodeData.status as NodeStatus) || "initial";
  const promptPreview = (nodeData.systemMessage as string) || "Autonomous Reasoning & Decision Loop";

  const handleOpenSettings = () => {
    setSettingsOpen(true);
    props.onOpenSettings?.();
  };

  return (
    <>
      <NodeSettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        nodeId={props.id}
        descriptor={props.descriptor}
      />

      <NodeStatusIndicator status={nodeStatus} variant="border">
        <div
          onDoubleClick={handleOpenSettings}
          className="group relative min-w-[210px] max-w-[230px] rounded-xl border border-violet-500/50 bg-card/95 backdrop-blur-md p-2.5 shadow-[0_2px_14px_-2px_rgba(139,92,246,0.25)] hover:shadow-[0_4px_20px_-2px_rgba(139,92,246,0.35)] hover:border-violet-400 transition-all duration-200 select-none cursor-pointer"
        >
          {/* Main Linear Input (Left) */}
          <Handle
            type="target"
            position={Position.Left}
            id="main"
            className="!w-3 !h-3 !bg-violet-500 !border-2 !border-background shadow-sm hover:scale-125 transition-transform"
          />

          {/* Main Linear Output (Right) */}
          <Handle
            type="source"
            position={Position.Right}
            id="main"
            className="!w-3 !h-3 !bg-violet-500 !border-2 !border-background shadow-sm hover:scale-125 transition-transform"
          />

          {/* Compact Header */}
          <div className="relative flex items-center justify-between gap-1.5 pb-2 border-b border-border/50">
            <div className="flex items-center gap-1.5 min-w-0">
              <div className="w-6 h-6 rounded-lg bg-gradient-to-tr from-violet-600 to-purple-500 flex items-center justify-center text-white shrink-0 shadow-sm">
                <Bot className="w-3.5 h-3.5" />
              </div>
              <div className="min-w-0">
                <h4 className="text-xs font-bold text-foreground leading-tight truncate">
                  {nodeName}
                </h4>
              </div>
            </div>

            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                handleOpenSettings();
              }}
              className="p-1 rounded-md text-muted-foreground hover:text-foreground hover:bg-secondary/80 transition-colors shrink-0"
              title="Configurações do Agente"
            >
              <Settings className="w-3.5 h-3.5" />
            </button>
          </div>

          {/* Bottom Sockets Section (n8n Iconic Ports) */}
          <div className="relative pt-2.5 flex items-center justify-around gap-1 text-[9px] font-medium text-muted-foreground border-t border-border/40">
            {/* Socket 1: Chat Model */}
            <div className="relative flex flex-col items-center gap-1 group/socket">
              <div className="flex items-center gap-0.5 text-purple-400 font-semibold">
                <Sparkles className="w-2.5 h-2.5" />
                <span>Model</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="model"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-3.5 !h-3.5 !bg-purple-500 !border-2 !border-background shadow-md hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>

            {/* Socket 2: Memory */}
            <div className="relative flex flex-col items-center gap-1 group/socket">
              <div className="flex items-center gap-0.5 text-blue-400 font-semibold">
                <Database className="w-2.5 h-2.5" />
                <span>Memory</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="memory"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-3.5 !h-3.5 !bg-blue-500 !border-2 !border-background shadow-md hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>

            {/* Socket 3: Tools */}
            <div className="relative flex flex-col items-center gap-1 group/socket">
              <div className="flex items-center gap-0.5 text-amber-400 font-semibold">
                <Wrench className="w-2.5 h-2.5" />
                <span>Tools</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="tools"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-3.5 !h-3.5 !bg-amber-500 !border-2 !border-background shadow-md hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>
          </div>
        </div>
      </NodeStatusIndicator>
    </>
  );
});

AIAgentNode.displayName = "AIAgentNode";
