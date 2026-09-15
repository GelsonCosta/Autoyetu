import { type NodeProps, Handle, Position, useEdges } from "@xyflow/react";
import { memo, useState, useMemo, useCallback, useEffect } from "react";
import { useAtomValue, useSetAtom } from "jotai";
import { Bot, BrainCircuit, Settings, Plus, Loader2, Check, AlertCircle } from "lucide-react";
import { NodeSettingsPanel } from "../node-settings-panel";
import {
  nodeStreamingStateAtom,
  agentConsoleStateAtom,
  nodesAtom,
  pendingNodeOpenAtom,
} from "../../store/atoms";
import type { NodeDescriptor } from "../../types/node-descriptor.types";
import { cn } from "@/lib/utils";
import {
  isAgentUsedAsTool,
  isCollapsedView,
  toggleCollapsedView,
} from "../../utils/collapsed-view";
import { NodeRunDuration } from "./node-run-duration";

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

  // Opening the panel from outside (the run bar's failure chips) — see GenericNode for the why.
  const pendingOpen = useAtomValue(pendingNodeOpenAtom);
  const setPendingOpen = useSetAtom(pendingNodeOpenAtom);
  useEffect(() => {
    if (pendingOpen !== props.id) return;
    setSettingsOpen(true);
    setPendingOpen(null);
  }, [pendingOpen, props.id, setPendingOpen]);

  const nodeData = (props.data as Record<string, any>) || {};
  // "label" first — it is what the editor writes when a node is renamed. "name" stays as a fallback
  // so agents saved before that convention still show the name they were given.
  const nodeName =
    nodeData.label || nodeData.name || props.descriptor?.displayName || "AI Agent";
  const nodeStatus = (nodeData.status as string) || "initial";

  const subtitle =
    (nodeData.agentType as string) ||
    props.descriptor?.description ||
    "Conversational Agent";

  const edges = useEdges();

  const hasModelConnection = useMemo(
    () =>
      edges.some(
        (e) =>
          (e.target === props.id && e.targetHandle === "model") ||
          (e.source === props.id && e.sourceHandle === "model"),
      ),
    [edges, props.id],
  );

  const hasMemoryConnection = useMemo(
    () =>
      edges.some(
        (e) =>
          (e.target === props.id && e.targetHandle === "memory") ||
          (e.source === props.id && e.sourceHandle === "memory"),
      ),
    [edges, props.id],
  );

  const hasToolConnection = useMemo(
    () =>
      edges.some(
        (e) =>
          (e.target === props.id &&
            (e.targetHandle === "tools" || e.targetHandle === "tool")) ||
          (e.source === props.id &&
            (e.sourceHandle === "tools" || e.sourceHandle === "tool")),
      ),
    [edges, props.id],
  );

  // An agent wired into another agent's tool socket is invoked by that agent, never by the main
  // flow, so it is a leaf: it has neither an entry point nor an exit of its own.
  const usedAsTool = useMemo(
    () => isAgentUsedAsTool(props.id, edges),
    [edges, props.id],
  );

  const handleOpenSettings = () => {
    setSettingsOpen(true);
    props.onOpenSettings?.();
  };

  const setNodes = useSetAtom(nodesAtom);

  // Alt+click folds the agent into its compact tool form and back. Multi-agent is inline, so a
  // specialist is a full agent on this canvas; the compact form is what keeps a team of them from
  // burying the main flow. Nothing is deleted — only hidden until it is expanded again.
  //
  // Only a specialist folds: a supervisor keeps its full shape, because it is where the flow reads
  // from and a folded badge would hide the step the whole workflow hangs on.
  const handleClick = useCallback(
    (event: React.MouseEvent) => {
      if (!event.altKey || !usedAsTool) return;
      event.preventDefault();
      event.stopPropagation();
      setNodes((current) => toggleCollapsedView(current, props.id));
    },
    [props.id, setNodes, usedAsTool],
  );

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

  // Compact form: the squash a tool badge has, so a collapsed specialist reads as what it is when
  // it is wired into another agent — a tool hanging off that agent. Guarded by `usedAsTool` so a
  // flag left on a node that is no longer anybody's tool cannot shrink it.
  if (usedAsTool && isCollapsedView(props)) {
    return (
      <>
        <NodeSettingsPanel
          open={settingsOpen}
          onOpenChange={setSettingsOpen}
          nodeId={props.id}
          descriptor={props.descriptor}
        />

        <div
          onClick={handleClick}
          onDoubleClick={handleOpenSettings}
          className="group relative flex flex-col items-center select-none cursor-pointer"
          title={`${nodeName} — alt+clique para expandir`}
        >
          {/* Same "tool" port as the expanded form, so the delegation link stays attached. */}
          <Handle
            type="source"
            position={Position.Top}
            id="tool"
            isConnectable={true}
            className="!w-2 !h-2 !rounded-full !bg-amber-500 !border-2 !border-background shadow-2xs hover:scale-125 transition-transform cursor-crosshair z-30"
          />

          <div
            className={cn(
              "relative w-10 h-10 rounded-lg bg-card border border-border shadow-xs hover:border-primary/50 hover:shadow-sm transition-all duration-150 flex items-center justify-center",
              isRunning && "border-amber-500/80 ring-1 ring-amber-500/30",
              props.selected && "ring-2 ring-primary/80 border-primary",
            )}
          >
            <Bot className="w-4.5 h-4.5 text-amber-400" strokeWidth={1.75} />

            {(isRunning || nodeStatus === "success" || nodeStatus === "error") && (
              <div
                className={cn(
                  "absolute -bottom-1 -right-1 size-3.5 rounded-full bg-card border border-border flex items-center justify-center shadow-2xs",
                  isRunning
                    ? "text-amber-500"
                    : nodeStatus === "success"
                      ? "text-emerald-500"
                      : "text-destructive",
                )}
              >
                {isRunning ? (
                  <Loader2 className="w-2.5 h-2.5 animate-spin" />
                ) : nodeStatus === "success" ? (
                  <Check className="w-2.5 h-2.5 stroke-[3]" />
                ) : (
                  <AlertCircle className="w-2.5 h-2.5" />
                )}
              </div>
            )}
          </div>

          <span
            className="mt-1 max-w-[110px] text-[10px] font-mono text-center truncate select-none text-muted-foreground group-hover:text-foreground transition-colors"
            title={nodeName}
          >
            {nodeName}
          </span>
        </div>
      </>
    );
  }

  return (
    <>
      <NodeSettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        nodeId={props.id}
        descriptor={props.descriptor}
      />

      <div
        onClick={handleClick}
        onDoubleClick={handleOpenSettings}
        className={cn(
          "group relative w-[220px] h-[68px] rounded-xl border border-border/80 bg-card shadow-xs hover:border-primary/50 hover:shadow-sm transition-all select-none cursor-pointer flex items-center px-4 gap-3",
          props.selected && "ring-2 ring-primary/80 border-primary",
        )}
      >
        {/* Efeito Interno de Execução do AI Agent */}
        {isRunning && (
          <div className="absolute inset-0 rounded-xl overflow-hidden pointer-events-none">
            <div
              className="absolute inset-0 bg-gradient-to-r from-transparent via-primary/10 to-transparent -translate-x-full"
              style={{
                animation: "agentShimmer 2.2s cubic-bezier(0.4, 0, 0.2, 1) infinite",
              }}
            />
            <div className="absolute top-0 left-0 right-0 h-[1.5px] bg-primary/70 pointer-events-none" />

            <style>
              {`
                @keyframes agentShimmer {
                  0% { transform: translateX(-100%); }
                  50%, 100% { transform: translateX(100%); }
                }
              `}
            </style>
          </div>
        )}

        {/* Main Linear Input (Left) — absent while this agent is a tool of another agent */}
        {!usedAsTool && (
          <Handle
            type="target"
            position={Position.Left}
            id="main"
            className="!w-2.5 !h-3 !rounded-[2px] !bg-muted-foreground/60 !border-2 !border-background hover:!bg-primary hover:scale-125 transition-all z-20 before:content-[''] before:absolute before:-inset-2 before:cursor-crosshair"
            title="Entrada Principal"
          />
        )}

        {/* Tool Output Handle (Top) - Allows this Agent to act as a sub-agent tool */}
        <Handle
          type="source"
          position={Position.Top}
          id="tool"
          className="!w-2 !h-2 !rounded-full !bg-amber-500 !border-2 !border-background hover:scale-125 transition-all z-20 cursor-crosshair"
          title="Conectar como Tool de outro Agente"
        />

        {/* Main Linear Output (Right) — absent while this agent is a tool of another agent */}
        {!usedAsTool && (
          <Handle
            type="source"
            position={Position.Right}
            id="main"
            className="!w-2.5 !h-2.5 !rounded-full !bg-muted-foreground/60 !border-2 !border-background hover:!bg-primary hover:scale-125 transition-all z-20 before:content-[''] before:absolute before:-inset-2 before:cursor-crosshair"
            title="Saída Principal"
          />
        )}

        {/* Quick Add Next Step (Right Hover Button) — absent while this agent is a tool, since it
            has no next step of its own to add. */}
        {!usedAsTool && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              (window as any).__editorQuickAddNode?.({
                sourceNodeId: props.id,
                sourceHandle: "main",
                clientX: e.clientX,
                clientY: e.clientY,
              });
            }}
            className="absolute -right-4 top-1/2 -translate-y-1/2 size-4 rounded-full bg-primary text-primary-foreground opacity-0 group-hover:opacity-100 hover:scale-125 transition-all flex items-center justify-center shadow-xs cursor-pointer z-30"
            title="Conectar próximo passo"
          >
            <Plus className="w-2.5 h-2.5 stroke-[3]" />
          </button>
        )}

        {/* Icon Robot (Clean monochrome style like n8n) */}
        <Bot className="w-7 h-7 text-foreground/85 shrink-0 stroke-[1.75]" />

        {/* Content stack (Node Name + Subtitle/Agent Type) */}
        <div className="flex flex-col justify-center min-w-0 flex-1 leading-tight">
          <h4
            className="text-sm font-semibold text-foreground tracking-tight truncate"
            title={nodeName}
          >
            {nodeName}
          </h4>
          <div className="flex items-center gap-1.5 mt-0.5 min-w-0">
            <NodeRunDuration nodeId={props.id} className="text-[11px]" />
            <p
              className="text-[11px] text-muted-foreground truncate"
              title={subtitle}
            >
              {subtitle}
            </p>
          </div>
        </div>

        {/* Top-Right Quick Actions */}
        <div className="absolute top-2 right-2 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
          {hasActivity && (
            <button
              type="button"
              onClick={handleOpenConsole}
              className="p-1 rounded hover:bg-muted text-muted-foreground hover:text-foreground transition-colors"
              title="Abrir Console de Execução"
            >
              <BrainCircuit className="w-3.5 h-3.5" />
            </button>
          )}
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              handleOpenSettings();
            }}
            className="p-1 rounded hover:bg-muted text-muted-foreground hover:text-foreground transition-colors"
            title="Configurações do Agente"
          >
            <Settings className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Sockets de Sub-nós (Borda Inferior, estilo n8n) */}
        {/* Socket 1: Chat Model */}
        <Handle
          type="target"
          position={Position.Bottom}
          id="model"
          isConnectable={!hasModelConnection}
          isConnectableEnd={!hasModelConnection}
          style={{ left: "22%" }}
          className={cn(
            "!w-2.5 !h-2.5 !rotate-45 !rounded-[2px] !border-2 !border-background shadow-xs transition-all cursor-crosshair z-20 before:content-[''] before:absolute before:-inset-2.5 before:cursor-crosshair",
            hasModelConnection
              ? "!bg-primary !border-background"
              : "!bg-muted-foreground/60 hover:!bg-primary",
          )}
          title="Chat Model"
        />

        {/* Socket 2: Memory */}
        <Handle
          type="target"
          position={Position.Bottom}
          id="memory"
          isConnectable={!hasMemoryConnection}
          isConnectableEnd={!hasMemoryConnection}
          style={{ left: "50%" }}
          className={cn(
            "!w-2.5 !h-2.5 !rotate-45 !rounded-[2px] !border-2 !border-background shadow-xs transition-all cursor-crosshair z-20 before:content-[''] before:absolute before:-inset-2.5 before:cursor-crosshair",
            hasMemoryConnection
              ? "!bg-primary !border-background"
              : "!bg-muted-foreground/60 hover:!bg-primary",
          )}
          title="Memory"
        />

        {/* Socket 3: Tools */}
        <Handle
          type="target"
          position={Position.Bottom}
          id="tools"
          isConnectable={true}
          isConnectableStart={true}
          isConnectableEnd={true}
          style={{ left: "78%" }}
          className={cn(
            "!w-2.5 !h-2.5 !rotate-45 !rounded-[2px] !border-2 !border-background shadow-xs transition-all cursor-crosshair z-20 before:content-[''] before:absolute before:-inset-2.5 before:cursor-crosshair",
            hasToolConnection
              ? "!bg-primary !border-background"
              : "!bg-muted-foreground/60 hover:!bg-primary",
          )}
          title="Tools"
        />

        {/* Rótulos e Botões [+] Externos (Inferiores, estilo n8n) */}
        {/* Label & Add 1: Chat Model */}
        <div
          style={{ left: "22%" }}
          className="absolute top-[calc(100%+6px)] -translate-x-1/2 flex flex-col items-center pointer-events-auto select-none group/socket z-10"
        >
          <span className="text-[11px] font-normal text-muted-foreground hover:text-foreground transition-colors whitespace-nowrap leading-none mb-1">
            Chat Model
          </span>
          {!hasModelConnection && (
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                (window as any).__editorQuickAddNode?.({
                  sourceNodeId: props.id,
                  sourceHandle: "model",
                  clientX: e.clientX,
                  clientY: e.clientY + 20,
                });
              }}
              className="size-4.5 rounded-md border border-border/90 bg-card hover:bg-accent hover:border-primary/60 hover:text-primary flex items-center justify-center text-muted-foreground shadow-2xs transition-all cursor-pointer opacity-80 group-hover:opacity-100 hover:scale-110"
              title="Adicionar Chat Model"
            >
              <Plus className="size-2.5 stroke-[2.5]" />
            </button>
          )}
        </div>

        {/* Label & Add 2: Memory */}
        <div
          style={{ left: "50%" }}
          className="absolute top-[calc(100%+6px)] -translate-x-1/2 flex flex-col items-center pointer-events-auto select-none group/socket z-10"
        >
          <span className="text-[11px] font-normal text-muted-foreground hover:text-foreground transition-colors whitespace-nowrap leading-none mb-1">
            Memory
          </span>
          {!hasMemoryConnection && (
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                (window as any).__editorQuickAddNode?.({
                  sourceNodeId: props.id,
                  sourceHandle: "memory",
                  clientX: e.clientX,
                  clientY: e.clientY + 20,
                });
              }}
              className="size-4.5 rounded-md border border-border/90 bg-card hover:bg-accent hover:border-primary/60 hover:text-primary flex items-center justify-center text-muted-foreground shadow-2xs transition-all cursor-pointer opacity-80 group-hover:opacity-100 hover:scale-110"
              title="Adicionar Memory"
            >
              <Plus className="size-2.5 stroke-[2.5]" />
            </button>
          )}
        </div>

        {/* Label & Add 3: Tool */}
        <div
          style={{ left: "78%" }}
          className="absolute top-[calc(100%+6px)] -translate-x-1/2 flex flex-col items-center pointer-events-auto select-none group/socket z-10"
        >
          <span className="text-[11px] font-normal text-muted-foreground hover:text-foreground transition-colors whitespace-nowrap leading-none mb-1">
            Tool
          </span>
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              (window as any).__editorQuickAddNode?.({
                sourceNodeId: props.id,
                sourceHandle: "tools",
                clientX: e.clientX,
                clientY: e.clientY + 20,
              });
            }}
            className="size-4.5 rounded-md border border-border/90 bg-card hover:bg-accent hover:border-primary/60 hover:text-primary flex items-center justify-center text-muted-foreground shadow-2xs transition-all cursor-pointer hover:scale-110"
            title="Adicionar Tool"
          >
            <Plus className="size-2.5 stroke-[2.5]" />
          </button>
        </div>
      </div>
    </>
  );
});

AIAgentNode.displayName = "AIAgentNode";
