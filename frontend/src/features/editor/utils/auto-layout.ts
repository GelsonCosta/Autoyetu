import type { Node, Edge } from "@xyflow/react";

interface LayoutOptions {
  horizontalSpacing?: number;
  verticalSpacing?: number;
}

/**
 * Deterministic Hierarchical Left-to-Right (LR) Auto-Layout Algorithm
 * Groups nodes into topological columns/ranks and aligns branches vertically,
 * creating clean, readable n8n-style workflow structures with zero external dependencies.
 */
export function getAutoLayoutedElements(
  nodes: Node[],
  edges: Edge[],
  options: LayoutOptions = {}
): { nodes: Node[]; edges: Edge[] } {
  if (nodes.length === 0) {
    return { nodes, edges };
  }

  const horizontalSpacing = options.horizontalSpacing ?? 190;
  const verticalSpacing = options.verticalSpacing ?? 100;

  // Separate sticky notes from execution DAG
  const stickyNotes = nodes.filter(
    (n) => n.type === "STICKY_NOTE" || n.type === "NOTE"
  );
  const flowNodes = nodes.filter(
    (n) => n.type !== "STICKY_NOTE" && n.type !== "NOTE"
  );

  const nodeMap = new Map<string, Node>();
  flowNodes.forEach((n) => nodeMap.set(n.id, n));

  // Build adjacency graph
  const adj = new Map<string, string[]>();
  const inDegree = new Map<string, number>();

  flowNodes.forEach((n) => {
    adj.set(n.id, []);
    inDegree.set(n.id, 0);
  });

  edges.forEach((e) => {
    if (nodeMap.has(e.source) && nodeMap.has(e.target)) {
      // Don't treat loop back-edges as forward dependencies
      const targetType = nodeMap.get(e.target)?.type;
      const isLoopBack =
        (targetType === "LOOP" || targetType === "LOOP_OVER_ITEMS") &&
        adj.get(e.target)?.includes(e.source);

      if (!isLoopBack) {
        adj.get(e.source)?.push(e.target);
        inDegree.set(e.target, (inDegree.get(e.target) || 0) + 1);
      }
    }
  });

  // Assign layers (Ranks) using topological BFS
  const layers = new Map<string, number>();
  const visited = new Set<string>();

  // Root nodes: triggers or in-degree 0
  const roots = flowNodes.filter((n) => {
    const isTrigger =
      n.type?.includes("TRIGGER") ||
      n.type === "INITIAL" ||
      (inDegree.get(n.id) || 0) === 0;
    return isTrigger;
  });

  const queue: { id: string; layer: number }[] = [];
  roots.forEach((r) => {
    queue.push({ id: r.id, layer: 0 });
    layers.set(r.id, 0);
  });

  while (queue.length > 0) {
    const { id, layer } = queue.shift()!;
    if (visited.has(id)) continue;
    visited.add(id);

    const children = adj.get(id) || [];
    for (const childId of children) {
      const nextLayer = Math.max(layers.get(childId) || 0, layer + 1);
      layers.set(childId, nextLayer);
      queue.push({ id: childId, layer: nextLayer });
    }
  }

  // Handle orphan / disconnected nodes
  flowNodes.forEach((n) => {
    if (!layers.has(n.id)) {
      layers.set(n.id, 0);
    }
  });

  // Group nodes by layer
  const layerGroups = new Map<number, Node[]>();
  flowNodes.forEach((n) => {
    const l = layers.get(n.id) || 0;
    if (!layerGroups.has(l)) {
      layerGroups.set(l, []);
    }
    layerGroups.get(l)!.push(n);
  });

  // Calculate new positions
  const newPositions = new Map<string, { x: number; y: number }>();
  const sortedLayers = Array.from(layerGroups.keys()).sort((a, b) => a - b);

  sortedLayers.forEach((layerIdx) => {
    const nodesInLayer = layerGroups.get(layerIdx)!;
    const totalInLayer = nodesInLayer.length;
    const x = layerIdx * horizontalSpacing + 100;

    nodesInLayer.forEach((node, idx) => {
      const y = (idx - (totalInLayer - 1) / 2) * verticalSpacing + 300;
      newPositions.set(node.id, { x, y });
    });
  });

  // Reposition sticky notes above the flow or keep relative
  const layoutedNodes: Node[] = nodes.map((node) => {
    if (newPositions.has(node.id)) {
      const pos = newPositions.get(node.id)!;
      return {
        ...node,
        position: pos,
      };
    }
    return node;
  });

  return {
    nodes: layoutedNodes,
    edges,
  };
}

export function applyAutoLayout(
  nodes: Node[],
  edges: Edge[],
  options: LayoutOptions = {}
): Node[] {
  return getAutoLayoutedElements(nodes, edges, options).nodes;
}

