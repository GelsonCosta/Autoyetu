import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon, PauseCircleIcon, EyeOffIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import { BaseHandle } from "@/components/base-handle";
import {
  NodeStatus,
  NodeStatusIndicator,
} from "@/components/node-status-indicator";
import type { PortDef } from "@/features/editor/types/node-descriptor.types";
import { NodeIcon } from "@/features/editor/components/node-icon-helper";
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
    selected,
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
        nodeId={id}
        name={name}
        description={description}
        onDelete={handleDelete}
        onSettings={onSettings}
      >
        <NodeStatusIndicator status={status} variant="border" className="rounded-xl">
          <BaseNode
            status={status}
            hasWarning={hasWarning}
            selected={selected}
            onDoubleClick={onDoubleClick}
            className={cn(
              "w-[54px] h-[54px] min-w-[54px] rounded-xl relative group transition-[height,min-height] duration-200",
              (data as any)?.disabled && "opacity-55 grayscale-[40%] border-dashed"
            )}
            style={{ minHeight }}
          >
            {(data as any)?.disabled && (
              <div
                className="absolute -top-1.5 -left-1.5 z-20 bg-muted-foreground text-background rounded p-0.5 shadow-xs border border-background"
                title="Nó desativado: ignorará processamento e repassará dados"
              >
                <EyeOffIcon className="w-3.5 h-3.5" />
              </div>
            )}
            {(data as any)?.pauseBeforeExecution && (
              <div
                className="absolute -top-1.5 -right-1.5 z-20 bg-amber-500 text-white rounded p-0.5 shadow-xs border border-background"
                title="Ponto de verificação: pausa antes deste nó"
              >
                <PauseCircleIcon className="w-3.5 h-3.5" />
              </div>
            )}
            <BaseNodeContent className="size-full justify-center items-center p-0">
              {typeof Icon === "string" ? (
                <NodeIcon icon={Icon} alt={name} className="size-6 object-contain" />
              ) : (
                <Icon className="size-6 text-foreground/85" />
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
                return (
                  <BaseHandle
                    key={`output-${output.name}`}
                    id={output.name}
                    type="source"
                    position={Position.Right}
                    title={output.name}
                    className={isError ? "!bg-destructive border-destructive" : ""}
                    style={{
                      top:
                        mainOutputs.length === 1
                          ? "50%"
                          : `${((index + 1) / (mainOutputs.length + 1)) * 100}%`,
                    }}
                  />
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
