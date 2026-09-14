import type { Edge, Node } from "@xyflow/react";

/**
 * Collapsed view of an AI agent.
 *
 * Multi-agent is inline: a specialist is an ordinary AI agent wired into another agent's tool
 * socket, so the canvas carries the whole team. Alt+click folds an agent into the compact badge an
 * agent-tool would have, and everything it owns — its model, its memory, its own tools and any
 * nested specialist — is folded away with it.
 *
 * This is only visual sugar. The folded nodes and edges stay in the canvas exactly as they are and
 * are merely flagged as hidden for rendering, so saving, exporting and running the workflow are
 * unaffected — filtering them out of the node list would silently drop them from all three.
 */
export const COLLAPSED_VIEW_KEY = "collapsedView";

/** Ports of the delegation link that turns an AI agent into another agent's tool. */
const DELEGATION_SOURCE_HANDLE = "tool";
const DELEGATION_TARGET_HANDLE = "tools";

/** Sockets an agent's attached sub-nodes plug into. */
const SATELLITE_TARGET_HANDLES = new Set([
  "model",
  "memory",
  "tool",
  "tools",
  "vectorstore",
  "embedding",
  "document",
]);

/** Accepts a canvas node or a React Flow node component's props: both expose `data`. */
export function isCollapsedView(node: { data?: Record<string, unknown> }): boolean {
  return node.data?.[COLLAPSED_VIEW_KEY] === true;
}

/**
 * True for the link between a specialist and the agent that calls it as a tool.
 *
 * It is the one edge a collapsed agent keeps: without it the badge would float unattached, and the
 * whole point of the compact form is to read as a tool hanging off its agent.
 */
export function isDelegationEdge(edge: Edge): boolean {
  return (
    edge.sourceHandle === DELEGATION_SOURCE_HANDLE &&
    edge.targetHandle === DELEGATION_TARGET_HANDLE
  );
}

/** True for an agent that is wired into another agent's tool socket. */
export function isAgentUsedAsTool(nodeId: string, edges: Edge[]): boolean {
  return edges.some(
    (edge) =>
      edge.source === nodeId &&
      (edge.sourceHandle === DELEGATION_SOURCE_HANDLE ||
        edge.sourceHandle === DELEGATION_TARGET_HANDLE),
  );
}

function isSatelliteSocket(handle: string | null | undefined): boolean {
  return SATELLITE_TARGET_HANDLES.has(String(handle ?? "").toLowerCase());
}

export interface CollapsedView {
  /** Agents drawn in their compact form. */
  collapsed: Set<string>;
  /** Sub-nodes folded away with them. */
  hidden: Set<string>;
}

/**
 * Resolves which agents are collapsed and which sub-nodes are folded with them.
 *
 * The walk follows the agents' own sockets — never the main flow — so a collapsed agent folds its
 * team away while the flow it belongs to stays readable. A specialist is itself a sub-node of the
 * agent it serves, so the walk keeps going through whatever it swallows.
 */
function collapsedView(nodes: Node[], edges: Edge[]): CollapsedView {
  // Only an agent acting as another agent's tool has a compact form to fold into. A supervisor
  // keeps its full shape: it is where the flow reads from, so it is never folded away — not even
  // by a flag left behind on a node that stopped being a tool.
  const collapsed = new Set(
    nodes
      .filter((node) => isCollapsedView(node) && isAgentUsedAsTool(node.id, edges))
      .map((node) => node.id),
  );
  const hidden = new Set<string>();
  if (collapsed.size === 0) return { collapsed, hidden };

  const queue = [...collapsed];
  while (queue.length > 0) {
    const owner = queue.shift() as string;

    for (const edge of edges) {
      // Only a socket of the agent's own folds: what it points at is its team, whereas the socket
      // it arrives through (a "tool" link to its supervisor, the main flow) is where it hangs from.
      // Following the edge in both directions would walk a model back into its agent and fold the
      // agent away with it.
      if (edge.target !== owner || !isSatelliteSocket(edge.targetHandle)) continue;

      if (hidden.has(edge.source)) continue;
      hidden.add(edge.source);
      queue.push(edge.source);
    }
  }

  return { collapsed, hidden };
}

/**
 * Flags the nodes and edges a collapsed agent folds away.
 *
 * Both arrays are returned untouched when nothing is collapsed, which keeps React Flow from
 * re-rendering the whole canvas on unrelated updates.
 */
export function applyCollapsedView(
  nodes: Node[],
  edges: Edge[],
): { nodes: Node[]; edges: Edge[] } {
  const { collapsed, hidden } = collapsedView(nodes, edges);
  if (collapsed.size === 0) return { nodes, edges };

  let nodesChanged = false;
  const nextNodes = nodes.map((node) => {
    const shouldHide = hidden.has(node.id);
    if (Boolean(node.hidden) === shouldHide) return node;
    nodesChanged = true;
    return { ...node, hidden: shouldHide };
  });

  // An edge goes away with the node it belongs to, and nothing else: the collapsed agent keeps its
  // place in the flow, and the delegation link keeps it hanging off its supervisor.
  let edgesChanged = false;
  const nextEdges = edges.map((edge) => {
    const shouldHide = hidden.has(edge.source) || hidden.has(edge.target);
    if (Boolean(edge.hidden) === shouldHide) return edge;
    edgesChanged = true;
    return { ...edge, hidden: shouldHide };
  });

  return {
    nodes: nodesChanged ? nextNodes : nodes,
    edges: edgesChanged ? nextEdges : edges,
  };
}

/** Flips the collapsed flag of a node, leaving every other node untouched. */
export function toggleCollapsedView(nodes: Node[], nodeId: string): Node[] {
  return nodes.map((node) =>
    node.id === nodeId
      ? {
          ...node,
          data: { ...node.data, [COLLAPSED_VIEW_KEY]: !isCollapsedView(node) },
        }
      : node,
  );
}
