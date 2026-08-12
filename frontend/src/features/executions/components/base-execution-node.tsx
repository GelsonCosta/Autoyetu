import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import { BaseHandle } from "@/components/base-handle";
import {
  NodeStatus,
  NodeStatusIndicator,
} from "@/components/node-status-indicator";
import type { PortDef } from "@/features/editor/types/node-descriptor.types";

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
    const maxPorts = Math.max(safeInputs.length, safeOutputs.length);
    const minHeight = maxPorts > 4 ? `${52 + (maxPorts - 4) * 18}px` : undefined;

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
            className="relative group transition-[height,min-height] duration-200"
            style={{ minHeight }}
          >
            <BaseNodeContent className="h-full min-h-[inherit] justify-center items-center">
              {typeof Icon === "string" ? (
                <img src={Icon} alt={name} className="size-5.5 object-contain" />
              ) : (
                <Icon className="size-5.5 text-muted-foreground" />
              )}
              {children}
              {safeInputs.map((input, index) => (
                <BaseHandle
                  key={`input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Left}
                  title={input.name}
                  style={{
                    top:
                      safeInputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (safeInputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {safeOutputs.map((output, index) => {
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
                        safeOutputs.length === 1
                          ? "50%"
                          : `${((index + 1) / (safeOutputs.length + 1)) * 100}%`,
                    }}
                  />
                );
              })}
            </BaseNodeContent>
          </BaseNode>
        </NodeStatusIndicator>
      </WorkflowNode>
    );
  },
);

BaseExecutionNode.displayName = "BaseExecutionNode";
