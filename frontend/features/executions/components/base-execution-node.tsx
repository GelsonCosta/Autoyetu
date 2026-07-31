import { NodeProps, Position, useReactFlow } from "@xyflow/react";
import { LucideIcon } from "lucide-react";
import { memo, ReactNode, useCallback } from "react";
import { WorkflowNode } from "@/features/editor/components/nodes/node_wrapper";
import { BaseNode, BaseNodeContent } from "@/components/base-node";
import Image from "next/image";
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
            className="relative group"
          >
            <BaseNodeContent>
              {typeof Icon === "string" ? (
                <Image src={Icon} alt={name} width={16} height={16} />
              ) : (
                <Icon className="size-4 text-muted-foreground" />
              )}
              {children}
              {inputs.map((input, index) => (
                <BaseHandle
                  key={`input-${input.name}`}
                  id={input.name}
                  type="target"
                  position={Position.Left}
                  style={{
                    top:
                      inputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (inputs.length + 1)) * 100}%`,
                  }}
                />
              ))}

              {outputs.map((output, index) => {
                const isError = output.name.toLowerCase() === "error";
                return (
                  <BaseHandle
                    key={`output-${output.name}`}
                    id={output.name}
                    type="source"
                    position={Position.Right}
                    className={isError ? "!bg-destructive border-destructive" : ""}
                    style={{
                      top:
                        outputs.length === 1
                          ? "50%"
                          : `${((index + 1) / (outputs.length + 1)) * 100}%`,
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
