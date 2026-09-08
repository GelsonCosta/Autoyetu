import { type NodeProps, Handle, Position } from "@xyflow/react";
import { memo, useState } from "react";
import { useAtomValue, useSetAtom } from "jotai";
import { Bot, Sparkles, Database, Wrench, Settings } from "lucide-react";
import type { NodeStatus } from "@/components/node-status-indicator";
import { NodeSettingsPanel } from "../node-settings-panel";
import { nodeStreamingStateAtom, agentConsoleStateAtom } from "../../store/atoms";
import type { NodeDescriptor } from "../../types/node-descriptor.types";

interface AIAgentNodeProps extends NodeProps {
  descriptor: NodeDescriptor;
  onOpenSettings?: () => void;
  onOpenToolSelector?: () => void;
}

export const AIAgentNode = memo((props: AIAgentNodeProps) => {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const setAgentConsole = useSetAtom(agentConsoleStateAtom);
  const streamingMap = useAtomValue(nodeStreamingStateAtom);
  const streamingData = streamingMap[props.id];

  const nodeData = (props.data as Record<string, any>) || {};
  const nodeName = nodeData.name || props.descriptor?.displayName || "AI Agent";
  const nodeStatus = (nodeData.status as NodeStatus) || "initial";

  const handleOpenSettings = () => {
    setSettingsOpen(true);
    props.onOpenSettings?.();
  };

  const handleOpenConsole = (e: React.MouseEvent) => {
    e.stopPropagation();
    setAgentConsole((prev) => ({
      ...prev,
      open: true,
      minimized: false,
      activeNodeId: props.id,
    }));
  };

  const hasActivity =
    streamingData &&
    (streamingData.isStreaming ||
      streamingData.text ||
      streamingData.thought ||
      (streamingData.toolCalls && streamingData.toolCalls.length > 0));

  const isRunning = nodeStatus === "loading" || (streamingData?.isStreaming ?? false);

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
        className="group relative min-w-[130px] max-w-[145px] rounded-xl border border-violet-500/60 bg-card/95 backdrop-blur-md p-1.5 shadow-[0_2px_10px_-2px_rgba(139,92,246,0.25)] hover:shadow-[0_4px_16px_-2px_rgba(139,92,246,0.35)] hover:border-violet-400 transition-all duration-200 select-none cursor-pointer overflow-hidden"
      >
        {/* Efeito Único Interno de Execução do AI Agent (Borda permanece CONSTANTE!) */}
        {isRunning && (
          <>
            {/* Feixe de luz de varredura interna (Cognitive Sweep Shimmer) */}
            <div className="absolute inset-0 pointer-events-none overflow-hidden rounded-xl">
              <div
                className="absolute inset-0 bg-gradient-to-r from-transparent via-violet-500/20 to-transparent -translate-x-full"
                style={{
                  animation: "agentShimmer 2.2s cubic-bezier(0.4, 0, 0.2, 1) infinite",
                }}
              />
            </div>

            {/* Pulso respiratório no interior do card */}
            <div
              className="absolute inset-0 rounded-xl pointer-events-none"
              style={{
                boxShadow: "inset 0 0 14px rgba(139, 92, 246, 0.35)",
                animation: "agentPulse 2s ease-in-out infinite",
              }}
            />

            {/* Linha de feixe neural superior ultrafina */}
            <div className="absolute top-0 left-0 right-0 h-[1.5px] bg-gradient-to-r from-violet-500 via-fuchsia-400 to-violet-500 opacity-80 animate-pulse pointer-events-none" />

            <style>
              {`
                @keyframes agentShimmer {
                  0% { transform: translateX(-100%); }
                  50%, 100% { transform: translateX(100%); }
                }
                @keyframes agentPulse {
                  0%, 100% { opacity: 0.3; }
                  50% { opacity: 0.85; }
                }
              `}
            </style>
          </>
        )}

        {/* Main Linear Input (Left) */}
        <Handle
          type="target"
          position={Position.Left}
          id="main"
          className="!w-2.5 !h-2.5 !bg-violet-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform z-30"
        />

        {/* Main Linear Output (Right) */}
        <Handle
          type="source"
          position={Position.Right}
          id="main"
          className="!w-2.5 !h-2.5 !bg-violet-500 !border-2 !border-background shadow-xs hover:scale-125 transition-transform z-30"
        />

        {/* Compact Header */}
        <div className="relative flex items-center justify-between gap-1 pb-1 border-b border-border/40">
          <div className="flex items-center gap-1.5 min-w-0">
            {/* Bot Avatar Icon com Animação Única do Núcleo do Agente */}
            <div
              className={`relative w-5 h-5 rounded-md bg-gradient-to-tr from-violet-600 to-purple-500 flex items-center justify-center text-white shrink-0 shadow-xs transition-shadow ${
                isRunning ? "shadow-[0_0_10px_rgba(168,85,247,0.7)]" : ""
              }`}
            >
              {isRunning && (
                <span className="absolute -inset-0.5 rounded-md bg-violet-500/50 blur-xs animate-pulse" />
              )}
              <Bot className={`relative z-10 w-3 h-3 ${isRunning ? "animate-pulse" : ""}`} />

              {/* Indicador de pulso neural exclusivo do robô */}
              {isRunning && (
                <span
                  className="absolute -top-1 -right-1 w-2 h-2 rounded-full border border-card bg-amber-400 flex items-center justify-center shadow-xs"
                  title="Agente em processamento cognitivo"
                >
                  <span className="w-1 h-1 rounded-full bg-amber-600 animate-ping" />
                </span>
              )}
            </div>

            <div className="min-w-0 flex items-center gap-1">
              <h4 className="text-[11px] font-bold text-foreground leading-tight truncate">
                {nodeName}
              </h4>
            </div>
          </div>

          <div className="flex items-center gap-0.5 shrink-0">
            {hasActivity && (
              <button
                type="button"
                onClick={handleOpenConsole}
                className="p-0.5 rounded text-purple-400 hover:text-purple-300 hover:bg-purple-500/20 transition-colors shrink-0"
                title="Abrir Console de Execução (Raciocínio & Ferramentas)"
              >
                <Sparkles className="w-3 h-3 animate-pulse" />
              </button>
            )}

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
      </div>
    </>
  );
});

AIAgentNode.displayName = "AIAgentNode";

