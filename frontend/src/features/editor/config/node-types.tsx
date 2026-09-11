import { Node, Edge, NodeTypes } from "@xyflow/react";
import {
  WorkflowNode,
  WorkflowConnection,
  NodeType,
} from "@/features/workflows/types/workflow.types";
import { InitialNode } from "../components/nodes/initial-node";
import { GenericNode } from "../components/nodes/generic-node";
import { StickyNoteNode } from "../components/nodes/sticky-note-node";
import type { NodeDescriptor } from "../types/node-descriptor.types";

export function buildNodeTypes(
  descriptors: NodeDescriptor[],
  nodes: Node[] = [],
  _edges: Edge[] = [],
): NodeTypes {
  const types: Record<string, React.ComponentType<any>> = {
    INITIAL: InitialNode,
    AI_AGENT: GenericNode,
    STICKY_NOTE: StickyNoteNode,
    NOTE: StickyNoteNode,
  };

  // 1. Register all descriptors from API to GenericNode
  for (const desc of descriptors) {
    types[desc.type] = GenericNode;
  }

  // 2. Register fallback components for nodes present on canvas but missing from descriptors
  for (const node of nodes) {
    const nodeType = node.type;
    if (nodeType && nodeType !== "INITIAL" && !types[nodeType]) {
      types[nodeType] = GenericNode;
    }
  }

  return types;
}

/**
 * Default nodeTypes — used as fallback before descriptors are loaded.
 */
export const defaultNodeTypes: NodeTypes = {
  INITIAL: InitialNode,
  AI_AGENT: GenericNode,
  STICKY_NOTE: StickyNoteNode,
  NOTE: StickyNoteNode,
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
const CONDITIONAL_BRANCH_COLORS: Record<string, string> = {
  true: "#16a34a",
  done: "#16a34a",
  false: "#dc2626",
  loop: "#dc2626",
};

export function getEdgeLabelConfig(sourceHandle?: string | null) {
  if (!sourceHandle) return {};

  const name = sourceHandle.toLowerCase();
  const bgColor = CONDITIONAL_BRANCH_COLORS[name];
  if (!bgColor) return {};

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
  idMap?: Map<string, string>,
): WorkflowNode[] {
  return nodes
    .filter((n) => n.type !== "INITIAL" && (n.type as any) !== NodeType.INITIAL)
    .map((n) => {
      let nodeId = n.id;
      if (!UUID_REGEX.test(nodeId)) {
        const generated = crypto.randomUUID();
        idMap?.set(nodeId, generated);
        nodeId = generated;
      } else {
        idMap?.set(nodeId, nodeId);
      }

      return {
        id: nodeId,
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
      };
    });
}

/**
 * Converts React Flow Edges back into DB WorkflowConnections for saving to backend.
 */
export function mapReactFlowEdgesToDBConnections(
  edges: Edge[],
  workflowId: string,
  idMap?: Map<string, string>,
): WorkflowConnection[] {
  return edges.map((e) => {
    const fromId = idMap?.get(e.source) || e.source;
    const toId = idMap?.get(e.target) || e.target;

    return {
      id: ensureUUID(e.id),
      workflow_id: workflowId,
      from_node_id: fromId,
      to_node_id: toId,
      from_output: e.sourceHandle || "main",
      to_input: e.targetHandle || "main",
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    };
  });
}
