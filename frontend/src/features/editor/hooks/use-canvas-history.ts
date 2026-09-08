"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { type Node, type Edge, useReactFlow } from "@xyflow/react";
import { useAtom } from "jotai";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { toast } from "sonner";

interface CanvasSnapshot {
  nodes: Node[];
  edges: Edge[];
}

const MAX_HISTORY = 30;

function serializeCanvas(nodes: Node[], edges: Edge[]): string {
  return JSON.stringify({
    n: nodes.map((node) => ({
      id: node.id,
      type: node.type,
      x: Math.round(node.position?.x ?? 0),
      y: Math.round(node.position?.y ?? 0),
      d: node.data,
    })),
    e: edges.map((edge) => ({
      id: edge.id,
      s: edge.source,
      t: edge.target,
      sh: edge.sourceHandle,
      th: edge.targetHandle,
    })),
  });
}

export function useCanvasHistory() {
  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);
  const { setNodes: rfSetNodes, setEdges: rfSetEdges } = useReactFlow();

  const pastRef = useRef<CanvasSnapshot[]>([]);
  const futureRef = useRef<CanvasSnapshot[]>([]);
  const isUndoRedoRef = useRef<boolean>(false);
  const lastSerializedRef = useRef<string>("");
  const lastStateRef = useRef<CanvasSnapshot>({ nodes: [], edges: [] });

  const [canUndo, setCanUndo] = useState(false);
  const [canRedo, setCanRedo] = useState(false);

  const updateStatus = useCallback(() => {
    setCanUndo(pastRef.current.length > 0);
    setCanRedo(futureRef.current.length > 0);
  }, []);

  // Initialize or track canvas state changes with debounce
  useEffect(() => {
    if (!nodes || nodes.length === 0) return;

    if (isUndoRedoRef.current) {
      isUndoRedoRef.current = false;
      lastStateRef.current = { nodes, edges };
      lastSerializedRef.current = serializeCanvas(nodes, edges);
      return;
    }

    const timer = setTimeout(() => {
      const currentSerialized = serializeCanvas(nodes, edges);

      // First run: just set initial reference
      if (!lastSerializedRef.current) {
        lastSerializedRef.current = currentSerialized;
        lastStateRef.current = { nodes, edges };
        return;
      }

      if (currentSerialized !== lastSerializedRef.current) {
        // Push the previous stable state to past
        pastRef.current.push(lastStateRef.current);
        if (pastRef.current.length > MAX_HISTORY) {
          pastRef.current.shift();
        }

        // Clear redo stack on new user action
        futureRef.current = [];

        lastSerializedRef.current = currentSerialized;
        lastStateRef.current = { nodes, edges };
        updateStatus();
      }
    }, 350);

    return () => clearTimeout(timer);
  }, [nodes, edges, updateStatus]);

  const undo = useCallback(() => {
    if (pastRef.current.length === 0) {
      toast.info("Nada mais para desfazer");
      return;
    }

    isUndoRedoRef.current = true;

    // Save current state to future
    futureRef.current.push({ nodes, edges });

    // Pop previous state
    const previous = pastRef.current.pop()!;
    rfSetNodes(previous.nodes);
    rfSetEdges(previous.edges);
    setNodes(previous.nodes);
    setEdges(previous.edges);

    lastStateRef.current = previous;
    lastSerializedRef.current = serializeCanvas(previous.nodes, previous.edges);
    updateStatus();

    toast.info("Ação desfeita (Undo)");
  }, [nodes, edges, rfSetNodes, rfSetEdges, setNodes, setEdges, updateStatus]);

  const redo = useCallback(() => {
    if (futureRef.current.length === 0) {
      toast.info("Nada mais para refazer");
      return;
    }

    isUndoRedoRef.current = true;

    // Save current state to past
    pastRef.current.push({ nodes, edges });

    // Pop future state
    const next = futureRef.current.pop()!;
    rfSetNodes(next.nodes);
    rfSetEdges(next.edges);
    setNodes(next.nodes);
    setEdges(next.edges);

    lastStateRef.current = next;
    lastSerializedRef.current = serializeCanvas(next.nodes, next.edges);
    updateStatus();

    toast.info("Ação refeita (Redo)");
  }, [nodes, edges, rfSetNodes, rfSetEdges, setNodes, setEdges, updateStatus]);

  return {
    undo,
    redo,
    canUndo,
    canRedo,
  };
}
