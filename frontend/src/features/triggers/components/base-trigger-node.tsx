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
import { NodeIcon } from "@/features/editor/components/node-icon-helper";

interface BaseTriggerNodeProps extends NodeProps {
  icon: LucideIcon | string;
  name: string;
  description?: string;
  children?: ReactNode;
  status?: NodeStatus;
  outputs?: PortDef[];
  onSettings?: () => void;
  onDoubleClick?: () => void;
  hasWarning?: boolean;
}

export const BaseTriggerNode = memo(
  ({
    id,
    icon: Icon,
    name,
    description,
    children,
    status = "initial",
    outputs = [],
    onSettings,
    onDoubleClick,
    hasWarning,
    selected,
  }: BaseTriggerNodeProps) => {
    const { setNodes, setEdges } = useReactFlow();

    const handleDelete = useCallback(() => {
      setNodes((nodes) => nodes.filter((node) => node.id !== id));
      setEdges((edges) =>
        edges.filter((edge) => edge.source !== id && edge.target !== id),
      );
    }, [id, setNodes, setEdges]);

    const maxPorts = (outputs || []).length;
    const minHeight = maxPorts > 4 ? `${52 + (maxPorts - 4) * 18}px` : undefined;


    return (
      <WorkflowNode
        nodeId={id}
        name={name}
        description={description}
        onDelete={handleDelete}
        onSettings={onSettings}
      >
        <NodeStatusIndicator
          status={status}
          variant="border"
          className="rounded-lg"
        >
          <BaseNode
            status={status}
            hasWarning={hasWarning}
            selected={selected}
            onDoubleClick={onDoubleClick}
            className="w-[54px] h-[54px] min-w-[54px] rounded-lg border-l-3 border-l-primary relative group transition-[height,min-height] duration-200"
            style={{ minHeight }}
          >
            <BaseNodeContent className="size-full justify-center items-center p-0">
              {typeof Icon === "string" ? (
                <NodeIcon icon={Icon} alt={name} className="size-6 object-contain" />
              ) : (
                <Icon className="size-6 text-foreground/85" />
              )}
              {children}
              {outputs.map((output, index) => (
                <BaseHandle
                  key={`output-${output.name}`}
                  id={output.name}
                  type="source"
                  position={Position.Right}
                  title={output.name}
                  style={{
                    top:
                      outputs.length === 1
                        ? "50%"
                        : `${((index + 1) / (outputs.length + 1)) * 100}%`,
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

BaseTriggerNode.displayName = "BaseTriggerNode";
