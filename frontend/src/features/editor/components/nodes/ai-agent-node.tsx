import { type NodeProps, Handle, Position } from "@xyflow/react";
import { memo, useState } from "react";
import { useAtomValue } from "jotai";
import { Bot, Sparkles, Database, Wrench, Settings, ChevronDown, ChevronUp } from "lucide-react";
import { NodeStatusIndicator, NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import { CollapsibleToolCard } from "../collapsible-tool-card";
import { nodeStreamingStateAtom } from "../../store/atoms";
import type { NodeDescriptor } from "../../types/node-descriptor.types";

interface AIAgentNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
  onOpenSettings?: () => void;
  onOpenToolSelector?: () => void;
}

export const AIAgentNode = memo((props: AIAgentNodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [isLiveOpen, setIsLiveOpen] = useState(true);
  const streamingMap = useAtomValue(nodeStreamingStateAtom);
  const streamingData = streamingMap[props.id];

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
          className="group relative min-w-[130px] max-w-[145px] rounded-xl border border-violet-500/60 bg-card/95 backdrop-blur-md p-1.5 shadow-[0_2px_10px_-2px_rgba(139,92,246,0.25)] hover:shadow-[0_4px_16px_-2px_rgba(139,92,246,0.35)] hover:border-violet-400 transition-all duration-200 select-none cursor-pointer"
        >
          {/* Main Linear Input (Left) */}
          <Handle
            type="target"
            position={Position.Left}
            id="main"
            className="!w-2.5 !h-2.5 !bg-violet-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform"
          />

          {/* Main Linear Output (Right) */}
          <Handle
            type="source"
            position={Position.Right}
            id="main"
            className="!w-2.5 !h-2.5 !bg-violet-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform"
          />

          {/* Compact Header */}
          <div className="relative flex items-center justify-between gap-1 pb-1 border-b border-border/40">
            <div className="flex items-center gap-1.5 min-w-0">
              <div className="w-5 h-5 rounded-md bg-gradient-to-tr from-violet-600 to-purple-500 flex items-center justify-center text-white shrink-0 shadow-xs">
                <Bot className="w-3 h-3" />
              </div>
              <div className="min-w-0">
                <h4 className="text-[11px] font-bold text-foreground leading-tight truncate">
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
              className="p-0.5 rounded text-muted-foreground hover:text-foreground hover:bg-secondary/80 transition-colors shrink-0"
              title="Configurações do Agente"
            >
              <Settings className="w-3 h-3" />
            </button>
          </div>

          {/* Bottom Sockets Section (Compact n8n Iconic Ports) */}
          <div className="relative pt-1 flex items-center justify-between px-0.5 text-[8px] font-medium text-muted-foreground">
            {/* Socket 1: Chat Model */}
            <div className="relative flex flex-col items-center group/socket" title="Modelo LLM">
              <div className="flex items-center gap-0.5 text-purple-400 font-semibold mb-0.5">
                <Sparkles className="w-2 h-2" />
                <span className="text-[8px]">Model</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="model"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-2.5 !h-2.5 !bg-purple-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>

            {/* Socket 2: Memory */}
            <div className="relative flex flex-col items-center group/socket" title="Memória">
              <div className="flex items-center gap-0.5 text-blue-400 font-semibold mb-0.5">
                <Database className="w-2 h-2" />
                <span className="text-[8px]">Memory</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="memory"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-2.5 !h-2.5 !bg-blue-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>

            {/* Socket 3: Tools */}
            <div className="relative flex flex-col items-center group/socket" title="Ferramentas">
              <div className="flex items-center gap-0.5 text-amber-400 font-semibold mb-0.5">
                <Wrench className="w-2 h-2" />
                <span className="text-[8px]">Tools</span>
              </div>
              <Handle
                type="target"
                position={Position.Bottom}
                id="tools"
                isConnectable={true}
                className="!relative !bottom-auto !left-auto !transform-none !w-2.5 !h-2.5 !bg-amber-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform cursor-crosshair z-30"
              />
            </div>
          </div>

          {/* Live Streaming Data Display */}
          {streamingData && (streamingData.isStreaming || streamingData.text || streamingData.thought || (streamingData.toolCalls && streamingData.toolCalls.length > 0)) && (
            <div
              onClick={(e) => e.stopPropagation()}
              className="absolute top-full left-0 mt-3 w-72 rounded-xl border border-violet-500/40 bg-card/95 backdrop-blur-md p-2.5 shadow-xl text-[11px] z-50 animate-in fade-in zoom-in-95 cursor-default select-text"
            >
              <div className="flex items-center justify-between pb-1.5 mb-1.5 border-b border-border/50 font-semibold text-violet-500">
                <span className="flex items-center gap-1.5">
                  <Sparkles className="w-3.5 h-3.5 animate-pulse text-violet-400" />
                  {streamingData.isStreaming ? "Streaming em tempo real..." : "Resposta do Agente"}
                </span>
                <div className="flex items-center gap-1">
                  {streamingData.isStreaming && (
                    <span className="relative flex h-2 w-2">
                      <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
                      <span className="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
                    </span>
                  )}
                  <button
                    type="button"
                    onClick={() => setIsLiveOpen(!isLiveOpen)}
                    className="p-0.5 rounded text-muted-foreground hover:text-foreground hover:bg-secondary/60"
                  >
                    {isLiveOpen ? <ChevronUp className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />}
                  </button>
                </div>
              </div>

              {isLiveOpen && (
                <div className="space-y-2">
                  {/* Reasoning / Thought stream */}
                  {streamingData.thought && (
                    <details className="text-muted-foreground rounded-lg bg-secondary/40 p-1.5 border border-border/40" open={streamingData.isStreaming && !streamingData.text}>
                      <summary className="cursor-pointer font-medium hover:text-foreground text-[10px] flex items-center gap-1 text-purple-400">
                        🧠 Pensamento / Raciocínio
                      </summary>
                      <div className="mt-1 max-h-28 overflow-y-auto italic text-[10px] whitespace-pre-wrap leading-tight text-muted-foreground font-mono">
                        {streamingData.thought}
                      </div>
                    </details>
                  )}

                  {/* Tool Calls stream */}
                  {streamingData.toolCalls && streamingData.toolCalls.length > 0 && (
                    <div className="space-y-1.5 w-full">
                      {streamingData.toolCalls.map((tc, idx) => (
                        <CollapsibleToolCard
                          key={idx}
                          toolCall={tc}
                          defaultExpanded={streamingData.isStreaming && idx === streamingData.toolCalls!.length - 1}
                        />
                      ))}
                    </div>
                  )}

                  {/* Answer tokens stream */}
                  {streamingData.text && (
                    <div className="max-h-36 overflow-y-auto font-sans whitespace-pre-wrap text-foreground leading-relaxed text-[11px] bg-background/50 p-1.5 rounded-lg border border-border/40">
                      {streamingData.text}
                      {streamingData.isStreaming && (
                        <span className="inline-block w-1.5 h-3.5 ml-0.5 bg-violet-500 animate-pulse align-middle" />
                      )}
                    </div>
                  )}

                  {/* Token Count Badge */}
                  {streamingData.totalTokens ? (
                    <div className="flex items-center gap-1 text-[9px] font-mono text-muted-foreground pt-0.5">
                      <span>🪙</span>
                      <span>{streamingData.totalTokens.toLocaleString()} tokens</span>
                    </div>
                  ) : null}
                </div>
              )}
            </div>
          )}
        </div>
      </NodeStatusIndicator>
    </>
  );
});


AIAgentNode.displayName = "AIAgentNode";
