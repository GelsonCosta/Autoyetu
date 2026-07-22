import { Node, Edge, NodeTypes } from "@xyflow/react";
import {
  WorkflowNode,
  WorkflowConnection,
} from "@/features/workflows/types/workflow.types";
import { InitialNode } from "../components/nodes/initial-node";
import { HttpRequestNode } from "@/features/executions/components/http-request/node";
import { ManualTriggerNode } from "@/features/executions/components/manual-trigger/node";

/**
 * Registry mapping DB NodeTypes to React Flow Node Components.
 * To add a new node type:
 * 1. Create the node component in features/editor/components/nodes/
 * 2. Register it below in nodeComponents
 */
export const nodeComponents: Record<string, React.ComponentType<any>> = {
  INITIAL: InitialNode,
  HTTP_REQUEST: HttpRequestNode,
  MANUAL_TRIGGER: ManualTriggerNode,
};

export const nodeTypes: NodeTypes = nodeComponents;

/**
 * Converts a DB WorkflowNode into a React Flow Node object.
 */
export function mapWorkflowNodeToReactFlowNode(n: WorkflowNode): Node {
  const nodeType = n.type || "INITIAL";
  return {
    id: n.id,
    position: { x: n.position?.x ?? 0, y: n.position?.y ?? 0 },
    data: { label: n.name || n.type, ...n.data },
    type: nodeType,
  };
}

/**
 * Converts an array of DB WorkflowNodes into React Flow Nodes.
 */
export function mapWorkflowNodesToReactFlowNodes(
  nodes?: WorkflowNode[],
): Node[] {
  if (!nodes || nodes.length === 0) {
    return [
      {
        id: "n1",
        position: { x: 0, y: 0 },
        data: { label: "Initial Node" },
        type: "INITIAL",
      },
    ];
  }
  return nodes.map(mapWorkflowNodeToReactFlowNode);
}

/**
 * Converts an array of DB WorkflowConnections into React Flow Edges.
 */
export function mapWorkflowConnectionsToReactFlowEdges(
  connections?: WorkflowConnection[],
): Edge[] {
  if (!connections || connections.length === 0) return [];
  return connections.map((c) => ({
    id: c.id,
    source: c.from_node_id,
    target: c.to_node_id,
    sourceHandle: c.from_output,
    targetHandle: c.to_input,
  }));
}
