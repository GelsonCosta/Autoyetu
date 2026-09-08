import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon, PauseCircleIcon, EyeOffIcon, PlusIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import { BaseHandle } from "@/components/base-handle";
import {
  NodeStatus,
  NodeStatusIndicator,
} from "@/components/node-status-indicator";
import type { PortDef } from "@/features/editor/types/node-descriptor.types";
import { cn } from "@/lib/utils";

interface BaseExecutionNodeProps extends NodeProps {
  icon: LucideIcon | string;
  name: string;
  description?: string;
  children?: ReactNode;
  status?: NodeStatus;
  inputs?: PortDef[];
  outputs?: PortDef[];
  onSettings?: () => void;
  onDoubleClick?: () => void;
  hasWarning?: boolean;
}

export const BaseExecutionNode = memo(
  ({
    id,
    icon: Icon,
    name,
    description,
    children,
    status = "initial",
    inputs = [],
    outputs = [],
    onSettings,
    onDoubleClick,
    hasWarning,
    data,
  }: BaseExecutionNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

    const safeInputs = inputs ?? [];
    const safeOutputs = outputs ?? [];

    // Separate main ports from AI sub-node ports
    const aiPortNames = ["model", "tools", "tool", "memory", "embedding", "vectorStore", "document"];
    const mainInputs = safeInputs.filter(
      (p) => !aiPortNames.includes(p.name) && !p.type.startsWith("ai_"),
    );
    const subInputs = safeInputs.filter(
      (p) => aiPortNames.includes(p.name) || p.type.startsWith("ai_"),
    );

    const mainOutputs = safeOutputs.filter((p) => !p.type.startsWith("ai_") && !aiPortNames.includes(p.name));
    const subOutputs = safeOutputs.filter((p) => p.type.startsWith("ai_") || (aiPortNames.includes(p.name) && p.name !== "main"));

    const maxPorts = Math.max(mainInputs.length, mainOutputs.length);
    const minHeight = maxPorts > 4 ? `${52 + (maxPorts - 4) * 18}px` : undefined;

    const getSubPortColor = (name: string, type: string) => {
      if (name === "model" || type === "ai_languageModel") return "!bg-purple-500 border-purple-600";
      if (name === "tools" || name === "tool" || type === "ai_tool") return "!bg-amber-500 border-amber-600";
      if (name === "memory" || type === "ai_memory") return "!bg-blue-500 border-blue-600";
      if (name === "embedding" || type === "ai_embedding") return "!bg-emerald-500 border-emerald-600";
      if (name === "vectorStore" || type === "ai_vectorStore") return "!bg-cyan-500 border-cyan-600";
      if (name === "document" || type === "ai_document") return "!bg-pink-500 border-pink-600";
      return "!bg-emerald-500 border-emerald-600";
    };


    return (
      <WorkflowNode
        name={name}
        description={description}
        onDelete={handleDelete}
        onSettings={onSettings}
      >
        <NodeStatusIndicator status={status} variant="border">
          <BaseNode
            status={status}
            hasWarning={hasWarning}
            onDoubleClick={onDoubleClick}
            className={cn(
              "relative group transition-[height,min-height] duration-200",
              (data as any)?.disabled && "opacity-55 grayscale-[40%] border-dashed"
            )}
            style={{ minHeight }}
          >
            {(data as any)?.disabled && (
              <div
                className="absolute -top-2 -left-2 z-20 bg-muted-foreground text-background rounded-full p-0.5 shadow-xs border border-background"
                title="Nó desativado: ignorará processamento e repassará dados"
              >
                <EyeOffIcon className="w-3.5 h-3.5" />
              </div>
            )}
            {(data as any)?.pauseBeforeExecution && (
              <div
                className="absolute -top-2 -right-2 z-20 bg-amber-500 text-white rounded-full p-0.5 shadow-xs border border-background"
                title="Ponto de verificação: pausa antes deste nó"
              >
                <PauseCircleIcon className="w-3.5 h-3.5" />
              </div>
            )}
            <BaseNodeContent className="h-full min-h-[inherit] justify-center items-center">
              {typeof Icon === "string" ? (
                <img src={Icon} alt={name} className="size-5.5 object-contain" />
              ) : (
                <Icon className="size-5.5 text-muted-foreground" />
              )}
              {children}

              {/* Main Inputs (Left) */}
              {mainInputs.map((input, index) => (
                <BaseHandle
                  key={`input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Left}
                  title={input.name}
                  style={{
                    top:
                      mainInputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (mainInputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {/* AI Sub-Inputs (Bottom) */}
              {subInputs.map((input, index) => (
                <BaseHandle
                  key={`sub-input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Bottom}
                  title={input.name}
                  className={getSubPortColor(input.name, input.type)}
                  style={{
                    left: `${((index + 1) / (subInputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {/* Main Outputs (Right) */}
              {mainOutputs.map((output, index) => {
                const isError = output.name.toLowerCase() === "error";
                const topPos =
                  mainOutputs.length === 1
                    ? "50%"
                    : `${((index + 1) / (mainOutputs.length + 1)) * 100}%`;
                return (
                  <div key={`output-container-${output.name}`}>
                    <BaseHandle
                      id={output.name}
                      type="source"
                      position={Position.Right}
                      title={output.name}
                      className={isError ? "!bg-destructive border-destructive" : ""}
                      style={{ top: topPos }}
                    />
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        (window as any).__editorQuickAddNode?.({
                          sourceNodeId: id,
                          sourceHandle: output.name,
                          clientX: e.clientX,
                          clientY: e.clientY,
                        });
                      }}
                      className="absolute -right-3.5 size-3.5 rounded-full bg-primary text-primary-foreground opacity-0 group-hover:opacity-70 hover:!opacity-100 hover:scale-125 transition-all flex items-center justify-center shadow-xs cursor-pointer z-30"
                      style={{
                        top: topPos,
                        transform: "translateY(-50%)",
                      }}
                      title={`Conectar a partir de '${output.name}'`}
                    >
                      <PlusIcon className="w-2.5 h-2.5 stroke-[3]" />
                    </button>
                  </div>
                );
              })}

              {/* AI Sub-Outputs (Top) */}
              {subOutputs.map((output, index) => (
                <BaseHandle
                  key={`sub-output-${output.name}`}
                  id={output.name}
                  type="source"
                  position={Position.Top}
                  title={output.name}
                  className={getSubPortColor(output.name, output.type)}
                  style={{
                    left: `${((index + 1) / (subOutputs.length + 1)) * 100}%`,
                  }}
                />
              ))}
            </BaseNodeContent>
          </BaseNode>
        </NodeStatusIndicator>
      </WorkflowNode>
    );

  },
);

BaseExecutionNode.displayName = "BaseExecutionNode";
