"use client";

import React, { useCallback, type ReactNode } from "react";
import {
  useReactFlow,
  useNodeId,
  Handle,
  Position,
  type NodeProps,
} from "@xyflow/react";

import { BaseNode } from "@/components/base-node";

export type PlaceholderNodeProps = Partial<NodeProps> & {
  children?: ReactNode;
  onClick?: (e: React.MouseEvent) => void;
};

export function PlaceholderNode({ children, onClick }: PlaceholderNodeProps) {
  const id = useNodeId();
  const { setEdges } = useReactFlow();

  const handleClick = useCallback(
    (e: React.MouseEvent) => {
      if (onClick) {
        onClick(e);
        return;
      }

      if (!id) return;

      setEdges((edges) =>
        edges.map((edge) =>
          edge.target === id ? { ...edge, animated: false } : edge,
        ),
      );
    },
    [id, onClick, setEdges],
  );

  return (
    <BaseNode
      className="bg-card w-auto h-auto border-dashed border-gray-500 p-4 text-center text-gray-400 shadow-none hover:border-primary hover:bg-gray-50 transition-colors cursor-pointer"
      onClick={handleClick}
    >
      {children}
      <Handle
        type="target"
        style={{ visibility: "hidden" }}
        position={Position.Top}
        isConnectable={false}
      />
      <Handle
        type="source"
        style={{ visibility: "hidden" }}
        position={Position.Bottom}
        isConnectable={false}
      />
    </BaseNode>
  );
}
