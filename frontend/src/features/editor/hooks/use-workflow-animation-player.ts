"use client";

import { useCallback, useRef } from "react";
import { useReactFlow, Node, Edge } from "@xyflow/react";
import { useSetAtom } from "jotai";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { getEdgeLabelConfig } from "../config/node-types";
import { applyAutoLayout } from "../utils/auto-layout";

interface AnimationPlayerOptions {
  workflowId: string;
  onNodePlaced?: (node: Node) => void;
  onEdgePlaced?: (edge: Edge) => void;
  onComplete?: (nodes: Node[], edges: Edge[]) => void;
}

// Only the placeholder itself is dropped; a node without a type is not this function's business.
const isInitialNode = (type?: string | null) => type === "INITIAL" || type === "initial";

/** How long the "this just arrived" ring stays on a node. */
const HIGHLIGHT_MS = 2500;

/** Shapes a planned node the way the canvas expects it. */
function toCanvasNode(planned: any): Node {
  const nodeType = planned.type === "IF_CONDITION" ? "IF" : planned.type || "CUSTOM_NODE";
  const nodeName = planned.name || planned.data?.name || planned.data?.label || nodeType;

  return {
    id: planned.id,
    type: nodeType,
    position: { x: planned.position?.x ?? 100, y: planned.position?.y ?? 240 },
    data: {
      // "label" is the node's name, and the only one written here: "name" belongs to provider
      // fields on several integrations and must not be overwritten with a display name.
      label: nodeName,
      ...planned.data,
      status: "initial",
    },
  };
}

/** Shapes a planned edge, with the labels the canvas uses for branches (TRUE, FALSE, DONE...). */
function toCanvasEdge(planned: any): Edge {
  return {
    id: planned.id || `edge_${planned.source}_${planned.target}`,
    source: planned.source,
    target: planned.target,
    sourceHandle: planned.sourceHandle || "main",
    targetHandle: planned.targetHandle || "main",
    type: "smart",
    ...getEdgeLabelConfig(planned.sourceHandle),
  };
}

/**
 * Reports whether the plan asks for anything different from what the canvas already holds.
 *
 * Only the keys the plan actually sets are compared, and the position is deliberately left out: the
 * plan carries its own layout, and applying one must not undo where the nodes were dragged.
 */
function planChangesNode(current: Node, planned: Node): boolean {
  const currentData = (current.data ?? {}) as Record<string, unknown>;
  const plannedData = (planned.data ?? {}) as Record<string, unknown>;

  for (const [key, value] of Object.entries(plannedData)) {
    // The canvas owns the execution status; the plan always says "initial".
    if (key === "status") continue;
    if (JSON.stringify(currentData[key]) !== JSON.stringify(value)) return true;
  }

  return false;
}

/**
 * Applies a plan to the canvas.
 *
 * The plan describes the whole workflow, not a delta: the canvas becomes exactly what it says, so a
 * node the plan no longer contains — because it was replaced — actually goes away. Keeping it is how
 * a replacement ends up with both nodes side by side.
 *
 * What it does not do is rebuild what did not change. A node the plan leaves untouched is reused as
 * the very same object, so React Flow never sees it move; an edited one is updated in place, keeping
 * the position it was dragged to. The one-by-one assembly animation is reserved for building a
 * workflow on an empty canvas — applying an edit must not move the camera or replay an arrival that
 * is not happening.
 */
export function useWorkflowAnimationPlayer({ workflowId, onNodePlaced, onEdgePlaced, onComplete }: AnimationPlayerOptions) {
  const reactFlow = useReactFlow();
  const setNodes = useSetAtom(nodesAtom);
  const setEdges = useSetAtom(edgesAtom);
  const isPlayingRef = useRef(false);

  const playGraphAssemblyAnimation = useCallback(
    async (plannedNodes: any[], plannedEdges: any[]) => {
      if (isPlayingRef.current) return;
      isPlayingRef.current = true;

      const canvasNodes = reactFlow.getNodes().filter((n) => !isInitialNode(n.type));
      const canvasEdges = reactFlow.getEdges();
      const canvasById = new Map(canvasNodes.map((n) => [n.id, n]));
      const canvasEdgeById = new Map(canvasEdges.map((e) => [e.id, e]));
      const isFreshCanvas = canvasNodes.length === 0;

      const planned = (plannedNodes || [])
        .filter((n) => !isInitialNode(n.type))
        .map(toCanvasNode);
      const plannedEdgesAsCanvas = (plannedEdges || []).map(toCanvasEdge);

      // Nodes the plan keeps are reused; ones it drops are gone; only genuinely new ones are flagged
      // so the user can see what arrived without the viewport moving.
      const nextNodes: Node[] = planned.map((node) => {
        const existing = canvasById.get(node.id);
        if (!existing) {
          return { ...node, data: { ...node.data, isAiHighlight: true } };
        }
        if (!planChangesNode(existing, node)) {
          return existing;
        }
        return { ...node, position: existing.position, data: { ...node.data } };
      });

      const nextEdges: Edge[] = plannedEdgesAsCanvas.map(
        (edge) => canvasEdgeById.get(edge.id) ?? edge
      );

      const addedNodes = nextNodes.filter((node) => !canvasById.has(node.id));
      const addedEdges = nextEdges.filter((edge) => !canvasEdgeById.has(edge.id));

      /** Drops the arrival ring once it has done its job. */
      const scheduleHighlightCleanup = () => {
        if (addedNodes.length === 0) return;
        setTimeout(() => {
          setNodes((current) =>
            current.map((node) => {
              if (!node.data?.isAiHighlight) return node;
              const cleanData = { ...node.data };
              delete cleanData.isAiHighlight;
              return { ...node, data: cleanData };
            })
          );
        }, HIGHLIGHT_MS);
      };

      // Building a workflow from nothing is worth watching; editing one is not.
      if (!isFreshCanvas) {
        setNodes(nextNodes);
        reactFlow.setNodes(nextNodes);
        setEdges(nextEdges);
        reactFlow.setEdges(nextEdges);
        addedNodes.forEach((node) => onNodePlaced?.(node));
        addedEdges.forEach((edge) => onEdgePlaced?.(edge));

        scheduleHighlightCleanup();

        isPlayingRef.current = false;
        onComplete?.(nextNodes, nextEdges);
        return;
      }

      const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));
      const allSameX =
        nextNodes.length > 1 && nextNodes.every((n) => n.position.x === nextNodes[0].position.x);
      const revealOrder = allSameX
        ? applyAutoLayout(nextNodes, nextEdges, { horizontalSpacing: 190, verticalSpacing: 100 })
        : nextNodes;

      let placed: Node[] = [];
      let placedEdges: Edge[] = [];
      setNodes(placed);
      setEdges(placedEdges);
      reactFlow.setNodes(placed);
      reactFlow.setEdges(placedEdges);

      for (const node of revealOrder) {
        placed = [...placed, node];
        setNodes(placed);
        reactFlow.setNodes(placed);
        onNodePlaced?.(node);

        // The camera follows the graph as it appears; this is the one case where it should move.
        reactFlow.setCenter(node.position.x + 80, node.position.y + 40, {
          duration: 450,
          zoom: 1.05,
        });

        // Edges appear as soon as both of their ends are on the canvas.
        const readyEdges = nextEdges.filter(
          (edge) =>
            !placedEdges.some((placed) => placed.id === edge.id) &&
            placed.some((node) => node.id === edge.source) &&
            placed.some((node) => node.id === edge.target)
        );
        if (readyEdges.length > 0) {
          placedEdges = [...placedEdges, ...readyEdges];
          setEdges(placedEdges);
          reactFlow.setEdges(placedEdges);
          readyEdges.forEach((edge) => onEdgePlaced?.(edge));
        }

        await sleep(120);
      }

      await sleep(250);
      reactFlow.fitView({ duration: 800, padding: 0.2 });

      scheduleHighlightCleanup();

      isPlayingRef.current = false;
      onComplete?.(placed, placedEdges);
    },
    [reactFlow, setNodes, setEdges, onNodePlaced, onEdgePlaced, onComplete]
  );

  return {
    playGraphAssemblyAnimation,
    isPlaying: isPlayingRef.current,
  };
}
