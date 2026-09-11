"use client";

import { useCallback, useRef } from "react";
import { useReactFlow, Node, Edge } from "@xyflow/react";
import { useSetAtom } from "jotai";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { mapReactFlowNodesToDBNodes, mapReactFlowEdgesToDBConnections, getEdgeLabelConfig } from "../config/node-types";
import { applyAutoLayout } from "../utils/auto-layout";

interface AnimationPlayerOptions {
  workflowId: string;
  onNodePlaced?: (node: Node) => void;
  onEdgePlaced?: (edge: Edge) => void;
  onComplete?: (nodes: Node[], edges: Edge[]) => void;
}

export function useWorkflowAnimationPlayer({ workflowId, onNodePlaced, onEdgePlaced, onComplete }: AnimationPlayerOptions) {
  const reactFlow = useReactFlow();
  const setNodes = useSetAtom(nodesAtom);
  const setEdges = useSetAtom(edgesAtom);
  const isPlayingRef = useRef(false);

  const playGraphAssemblyAnimation = useCallback(
    async (
      plannedNodes: any[],
      plannedEdges: any[],
      options?: { preserveExisting?: boolean; delayMs?: number }
    ) => {
      if (isPlayingRef.current) return;
      isPlayingRef.current = true;

      const delay = options?.delayMs ?? 160;
      const preserveExisting = options?.preserveExisting ?? false;

      // Existing elements (filter out any INITIAL placeholder)
      const currentNodes = preserveExisting
        ? reactFlow.getNodes().filter((n) => n.type !== "INITIAL" && (n.type as any) !== "initial")
        : [];
      const currentEdges = preserveExisting ? reactFlow.getEdges() : [];

      const existingNodeIds = new Set(currentNodes.map((n) => n.id));
      const existingEdgeIds = new Set(currentEdges.map((e) => e.id));

      // Filter out any INITIAL placeholder from planned nodes
      const validPlannedNodes = plannedNodes.filter(
        (n) => n.type !== "INITIAL" && (n.type as any) !== "initial"
      );

      const newNodesToPlace = validPlannedNodes.filter((n) => !existingNodeIds.has(n.id));
      const newEdgesToPlace = plannedEdges.filter((e) => !existingEdgeIds.has(e.id));

      let activeNodes: Node[] = [...currentNodes];
      let activeEdges: Edge[] = [...currentEdges];

      // Convert planned nodes to ReactFlow nodes
      const rawNewNodes: Node[] = newNodesToPlace.map((pn) => {
        const nodeType = pn.type === "IF_CONDITION" ? "IF" : (pn.type || "CUSTOM_NODE");
        const nodeName = pn.name || pn.data?.name || pn.data?.label || nodeType;
        return {
          id: pn.id,
          type: nodeType,
          position: { x: pn.position?.x ?? 100, y: pn.position?.y ?? 240 },
          data: {
            name: nodeName,
            label: nodeName,
            ...pn.data,
            status: "initial",
            isAiHighlight: true,
          },
        };
      });

      // Convert planned edges to ReactFlow edges with Autoyetu edge labels (TRUE, FALSE, DONE, etc.)
      const formattedNewEdges: Edge[] = newEdgesToPlace.map((pe) => {
        const edgeStyleConfig = getEdgeLabelConfig(pe.sourceHandle);
        return {
          id: pe.id || `edge_${pe.source}_${pe.target}`,
          source: pe.source,
          target: pe.target,
          sourceHandle: pe.sourceHandle || "main",
          targetHandle: pe.targetHandle || "main",
          type: "smart",
          animated: true,
          ...edgeStyleConfig,
        };
      });

      // Harmonize layout: if nodes lack horizontal variance, recompute natural LR layout
      const allSameX = rawNewNodes.length > 1 && rawNewNodes.every((n) => n.position.x === rawNewNodes[0].position.x);
      const formattedNewNodes = allSameX
        ? applyAutoLayout(rawNewNodes, formattedNewEdges, { horizontalSpacing: 190, verticalSpacing: 100 })
        : rawNewNodes;

      // If we are replacing from scratch, set initial empty or base
      if (!preserveExisting) {
        setNodes([]);
        setEdges([]);
        reactFlow.setNodes([]);
        reactFlow.setEdges([]);
        activeNodes = [];
        activeEdges = [];
      }

      const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

      // 1. Progressively place nodes with smooth camera pan
      for (const node of formattedNewNodes) {
        activeNodes = [...activeNodes, node];
        setNodes(activeNodes);
        reactFlow.setNodes(activeNodes);
        onNodePlaced?.(node);

        // Smooth camera follow to new node
        reactFlow.setCenter(node.position.x + 80, node.position.y + 40, {
          duration: 450,
          zoom: 1.05,
        });

        // Add any edges where BOTH source and target are now on canvas
        const readyEdges = formattedNewEdges.filter(
          (e) =>
            !activeEdges.some((ae) => ae.id === e.id) &&
            activeNodes.some((an) => an.id === e.source) &&
            activeNodes.some((an) => an.id === e.target)
        );

        if (readyEdges.length > 0) {
          activeEdges = [...activeEdges, ...readyEdges];
          setEdges(activeEdges);
          reactFlow.setEdges(activeEdges);
          readyEdges.forEach((re) => onEdgePlaced?.(re));
        }

        await sleep(delay);
      }

      // Add any remaining edges
      if (activeEdges.length < currentEdges.length + formattedNewEdges.length) {
        activeEdges = [...currentEdges, ...formattedNewEdges];
        setEdges(activeEdges);
        reactFlow.setEdges(activeEdges);
      }

      // 2. Final layout settle & smooth fitView
      await sleep(250);
      reactFlow.fitView({
        duration: 800,
        padding: 0.2,
      });

      // 3. Clear temporary AI highlight after 2.5s
      setTimeout(() => {
        setNodes((nds) =>
          nds.map((n) => {
            if (n.data?.isAiHighlight) {
              const cleanData = { ...n.data };
              delete cleanData.isAiHighlight;
              return { ...n, data: cleanData };
            }
            return n;
          })
        );
      }, 2500);

      isPlayingRef.current = false;
      onComplete?.(activeNodes, activeEdges);
    },
    [reactFlow, setNodes, setEdges, onNodePlaced, onEdgePlaced, onComplete]
  );

  return {
    playGraphAssemblyAnimation,
    isPlaying: isPlayingRef.current,
  };
}
