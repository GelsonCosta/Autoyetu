import { Node, Edge, NodeTypes } from "@xyflow/react";
import {
  WorkflowNode,
  WorkflowConnection,
  NodeType,
} from "@/features/workflows/types/workflow.types";
import { InitialNode } from "../components/nodes/initial-node";
import { createGenericNode } from "../components/nodes/generic-node";
import type { NodeDescriptor } from "../types/node-descriptor.types";

/**
 * buildNodeTypes — Dynamically builds the React Flow nodeTypes map from descriptors.
 * INITIAL node is always included (it's the placeholder for empty workflows).
 * All other nodes are created via createGenericNode from their descriptor.
 */
const genericNodeComponentCache = new Map<string, React.ComponentType<any>>();

function createFallbackDescriptorForNode(
  node: Node,
  edges: Edge[] = [],
): NodeDescriptor {
  const nodeType = (node.type as string) || "CUSTOM_DELETED";
  const label =
    (node.data?.label as string) ||
    (node.data?.name as string) ||
    nodeType;

  // Collect ports from node data and connected edges
  const inputPortNames = new Set<string>(["main"]);
  const outputPortNames = new Set<string>(["main"]);

  if (Array.isArray(node.data?.inputs)) {
    (node.data.inputs as any[]).forEach(
      (p) => p?.name && inputPortNames.add(p.name),
    );
  }
  if (Array.isArray(node.data?.outputs)) {
    (node.data.outputs as any[]).forEach(
      (p) => p?.name && outputPortNames.add(p.name),
    );
  }

  for (const edge of edges) {
    if (edge.target === node.id && edge.targetHandle) {
      inputPortNames.add(edge.targetHandle);
    }
    if (edge.source === node.id && edge.sourceHandle) {
      outputPortNames.add(edge.sourceHandle);
    }
  }

  const inputs = Array.from(inputPortNames).map((name) => ({
    name,
    type: "main",
  }));
  const outputs = Array.from(outputPortNames).map((name) => ({
    name,
    type: "main",
  }));

  return {
    type: nodeType,
    displayName: label,
    description: "Nó personalizado desativado/removido do catálogo.",
    icon: "code",
    category: "action",
    rootCategoryId: "custom",
    integrationId: "custom_deleted",
    groupId: "custom_deleted",
    version: 1,
    isCustom: true,
    inputs,
    outputs,
    properties: [],
    defaults: {},
  };
}

export function buildNodeTypes(
  descriptors: NodeDescriptor[],
  nodes: Node[] = [],
  edges: Edge[] = [],
): NodeTypes {
  const types: Record<string, React.ComponentType<any>> = {
    INITIAL: InitialNode,
  };

  // 1. Register all descriptors from API
  for (const desc of descriptors) {
    if (!genericNodeComponentCache.has(desc.type)) {
      genericNodeComponentCache.set(desc.type, createGenericNode(desc));
    }
    types[desc.type] = genericNodeComponentCache.get(desc.type)!;
  }

  // 2. Register fallback components for nodes present on canvas but missing from descriptors
  for (const node of nodes) {
    const nodeType = node.type;
    if (nodeType && nodeType !== "INITIAL" && !types[nodeType]) {
      const fallbackKey = `fallback_${nodeType}_${node.id}`;
      if (!genericNodeComponentCache.has(fallbackKey)) {
        const fallbackDesc = createFallbackDescriptorForNode(node, edges);
        genericNodeComponentCache.set(
          fallbackKey,
          createGenericNode(fallbackDesc),
        );
      }
      types[nodeType] = genericNodeComponentCache.get(fallbackKey)!;
    }
  }

  return types;
}

/**
 * Default nodeTypes — used as fallback before descriptors are loaded.
 * Only contains the INITIAL placeholder node.
 */
export const defaultNodeTypes: NodeTypes = {
  INITIAL: InitialNode,
};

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
 * Generates custom EdgeText label configuration with distinct color themes:
 * - Green (#16a34a) for TRUE and DONE
 * - Red (#dc2626) for FALSE and LOOP
 * - Slate/Indigo (#6366f1) for other branches
 */
export function getEdgeLabelConfig(sourceHandle?: string | null) {
  if (!sourceHandle || sourceHandle === "main") return {};

  const name = sourceHandle.toLowerCase();
  let bgColor = "#6366f1"; // Default indigo/slate for other branches

  if (name === "true" || name === "done") {
    bgColor = "#16a34a"; // Green
  } else if (name === "false" || name === "loop") {
    bgColor = "#dc2626"; // Red
  }

  return {
    label: sourceHandle.toUpperCase(),
    labelShowBg: true,
    labelStyle: {
      fill: "#ffffff",
      fontWeight: 600,
      fontSize: 9,
      fontFamily: "Inter, system-ui, sans-serif",
      letterSpacing: "0.04em",
    },
    labelBgStyle: {
      fill: bgColor,
      fillOpacity: 0.9,
      rx: 3,
      ry: 3,
    },
    labelBgPadding: [4, 2] as [number, number],
    labelBgBorderRadius: 3,
  };
}

/**
 * Converts an array of DB WorkflowConnections into React Flow Edges.
 */
export function mapWorkflowConnectionsToReactFlowEdges(
  connections?: WorkflowConnection[],
): Edge[] {
  if (!connections || connections.length === 0) return [];
  return connections.map((c) => {
    const edgeStyleConfig = getEdgeLabelConfig(c.from_output);
    return {
      id: c.id,
      source: c.from_node_id,
      target: c.to_node_id,
      sourceHandle: c.from_output,
      targetHandle: c.to_input,
      type: "smart",
      ...edgeStyleConfig,
    };
  });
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
    type: (n.type as NodeType) || "INITIAL",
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
