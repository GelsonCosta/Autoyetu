import { Node, Edge, NodeTypes, type NodeProps } from "@xyflow/react";
import {
  WorkflowNode,
  WorkflowConnection,
  NodeType,
} from "@/features/workflows/types/workflow.types";
import { InitialNode } from "../components/nodes/initial-node";
import { HttpRequestNode } from "@/features/executions/components/http-request/node";
import { ManualTriggerNode } from "@/features/triggers/components/manual-trigger/node";
import { WebhookTriggerNode } from "@/features/triggers/components/webhook-trigger/node";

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
  WEBHOOK_TRIGGER: WebhookTriggerNode,
};

export const nodeTypes: NodeTypes = nodeComponents;

const UUID_REGEX =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function ensureUUID(id?: string): string {
  if (id && UUID_REGEX.test(id)) {
    return id;
  }
  return crypto.randomUUID();
}

/**
 * Converts a DB WorkflowNode into a React Flow Node object.
 */
export function mapWorkflowNodeToReactFlowNode(n: WorkflowNode): Node {
  const nodeType = n.type || "INITIAL";
  const posX = n.position_x ?? n.position?.x ?? 0;
  const posY = n.position_y ?? n.position?.y ?? 0;
  return {
    id: n.id,
    position: { x: posX, y: posY },
    data: { label: n.name || n.type, ...n.data, status: "initial" },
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
        id: crypto.randomUUID(),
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

/**
 * Converts React Flow Nodes back into DB WorkflowNodes for saving to backend.
 */
export function mapReactFlowNodesToDBNodes(
  nodes: Node[],
  workflowId: string,
): WorkflowNode[] {
  return nodes.map((n) => ({
    id: ensureUUID(n.id),
    workflow_id: workflowId,
    name:
      (n.data?.label as string) ||
      (n.data?.name as string) ||
      (n.type as string) ||
      "Node",
    type: (n.type as NodeType) || NodeType.INITIAL,
    position_x: n.position.x,
    position_y: n.position.y,
    position: { x: n.position.x, y: n.position.y },
    data: n.data || {},
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }));
}

/**
 * Converts React Flow Edges back into DB WorkflowConnections for saving to backend.
 */
export function mapReactFlowEdgesToDBConnections(
  edges: Edge[],
  workflowId: string,
): WorkflowConnection[] {
  return edges.map((e) => ({
    id: ensureUUID(e.id),
    workflow_id: workflowId,
    from_node_id: e.source,
    to_node_id: e.target,
    from_output: e.sourceHandle || "main",
    to_input: e.targetHandle || "main",
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }));
}
