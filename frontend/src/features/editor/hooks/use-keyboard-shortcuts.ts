"use client";

import { useEffect, useCallback } from "react";
import { useAtomValue } from "jotai";
import { useReactFlow } from "@xyflow/react";
import { nodesAtom, edgesAtom } from "../store/atoms";
import { useUpdateWorkflow } from "@/features/workflows/hooks/use-workflows";
import { toast } from "sonner";
import { generateUniqueVariableName } from "../utils/naming";

export function useKeyboardShortcuts(
  workflowId: string,
  history?: { undo: () => void; redo: () => void }
) {
  const { getNodes, getEdges, setNodes, addNodes, addEdges, deleteElements, fitView } =
    useReactFlow();
  const nodes = useAtomValue(nodesAtom);
  const edges = useAtomValue(edgesAtom);
  const saveWorkflow = useUpdateWorkflow();

  // Ctrl+D - Duplicate selected nodes directly with offset
  const handleDuplicate = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    if (selectedNodes.length === 0) return;

    const currentNodes = getNodes();
    const accumNodes = [...currentNodes];

    // Deselect current nodes
    setNodes((nodes) => nodes.map((n) => ({ ...n, selected: false })));

    const newNodes = selectedNodes.map((node) => {
      const nodeData = { ...(node.data || {}) };
      if (nodeData.variableName && node.type) {
        nodeData.variableName = generateUniqueVariableName(node.type, accumNodes);
      }
      const cloned = {
        ...node,
        id: crypto.randomUUID(),
        position: {
          x: node.position.x + 40,
          y: node.position.y + 40,
        },
        data: nodeData,
        selected: true,
      };
      accumNodes.push(cloned);
      return cloned;
    });

    addNodes(newNodes);
    toast.success(`${newNodes.length} node(s) duplicado(s)`);
  }, [getNodes, setNodes, addNodes]);

  // D - Toggle active/disabled status of selected nodes
  const handleToggleDisabled = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    if (selectedNodes.length === 0) return;

    const anyEnabled = selectedNodes.some((n) => !(n.data as any)?.disabled);
    setNodes((nodes) =>
      nodes.map((node) => {
        if (!node.selected) return node;
        return {
          ...node,
          data: {
            ...node.data,
            disabled: anyEnabled,
          },
        };
      })
    );
    toast.info(anyEnabled ? "Node(s) desativado(s)" : "Node(s) reativado(s)");
  }, [getNodes, setNodes]);

  // F - Focus selected node(s) or fit whole view
  const handleFitView = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    if (selectedNodes.length > 0) {
      fitView({
        nodes: selectedNodes,
        duration: 400,
        padding: 0.3,
      });
    } else {
      fitView({ duration: 400, padding: 0.2 });
    }
  }, [getNodes, fitView]);

  // Ctrl+S - Save
  const handleSave = useCallback(async () => {
    const currentNodes = getNodes();
    const currentEdges = getEdges();

    try {
      await saveWorkflow.mutateAsync({
        id: workflowId,
        nodes: currentNodes,
        edges: currentEdges,
      });
      toast.success("Workflow salvo!");
    } catch {
      toast.error("Erro ao salvar workflow");
    }
  }, [getNodes, getEdges, workflowId, saveWorkflow]);

  // Ctrl+C - Copy selected nodes
  const handleCopy = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    const selectedEdges = getEdges().filter((e) => e.selected);

    if (selectedNodes.length === 0) {
      toast.info("Nenhum node selecionado");
      return;
    }

    const clipboardData = {
      nodes: selectedNodes,
      edges: selectedEdges,
    };

    navigator.clipboard.writeText(JSON.stringify(clipboardData));
    toast.success(`${selectedNodes.length} node(s) copiado(s)`);
  }, [getNodes, getEdges]);

  // Ctrl+V - Paste nodes
  const handlePaste = useCallback(async () => {
    try {
      const text = await navigator.clipboard.readText();
      const clipboardData = JSON.parse(text);

      if (!clipboardData.nodes || !Array.isArray(clipboardData.nodes)) {
        return;
      }

      const currentNodes = getNodes();
      const accumNodes = [...currentNodes];

      const newNodes = clipboardData.nodes.map((node: any) => {
        const nodeData = { ...(node.data || {}) };
        if (nodeData.variableName && node.type) {
          nodeData.variableName = generateUniqueVariableName(node.type, accumNodes);
        }
        const createdNode = {
          ...node,
          id: crypto.randomUUID(),
          position: {
            x: node.position.x + 50,
            y: node.position.y + 50,
          },
          data: nodeData,
          selected: false,
        };
        accumNodes.push(createdNode);
        return createdNode;
      });

      const newEdges = (clipboardData.edges || []).map((edge: any) => ({
        ...edge,
        id: crypto.randomUUID(),
      }));

      addNodes(newNodes);
      if (newEdges.length > 0) {
        addEdges(newEdges);
      }

      toast.success(`${newNodes.length} node(s) colado(s)`);
    } catch {
      // Clipboard doesn't contain valid JSON or not accessible
    }
  }, [addNodes, addEdges, getNodes]);

  // Ctrl+A - Select all
  const handleSelectAll = useCallback(() => {
    const allNodes = getNodes();
    setNodes(allNodes.map((n) => ({ ...n, selected: true })));
  }, [getNodes, setNodes]);

  // Delete - Delete selected
  const handleDelete = useCallback(() => {
    const selectedNodes = getNodes().filter((n) => n.selected);
    const selectedEdges = getEdges().filter((e) => e.selected);

    if (selectedNodes.length === 0 && selectedEdges.length === 0) return;

    deleteElements({
      nodes: selectedNodes,
      edges: selectedEdges,
    });

    toast.success(`${selectedNodes.length} node(s) removido(s)`);
  }, [getNodes, getEdges, deleteElements]);

  useEffect(() => {
    const shouldIgnoreCanvasShortcut = (e: KeyboardEvent): boolean => {
      const target = e.target as HTMLElement | null;
      if (!target) return false;

      const tagName = target.tagName;
      const isInputOrTextArea =
        tagName === "INPUT" ||
        tagName === "TEXTAREA" ||
        tagName === "SELECT" ||
        target.isContentEditable ||
        target.getAttribute("contenteditable") === "true";

      if (isInputOrTextArea) return true;

      // Ignorar se o foco estiver dentro do Editor Monaco, Modais/Dialogs do Radix, Formulários ou Sidebars
      const isInsideInteractiveOverlay =
        target.closest(".monaco-editor") !== null ||
        target.closest("[role='dialog']") !== null ||
        target.closest("[data-radix-portal]") !== null ||
        target.closest("form") !== null ||
        target.closest("aside") !== null;

      if (isInsideInteractiveOverlay) return true;

      // Se houver texto selecionado no ecrã (ex: copiando Node ID ou um texto qualquer)
      const selection = window.getSelection();
      if (selection && selection.toString().length > 0) {
        const isCtrl = e.ctrlKey || e.metaKey;
        const key = e.key.toLowerCase();
        if (isCtrl && (key === "c" || key === "x")) {
          return true; // Deixa o browser copiar/cortar o texto nativamente!
        }
      }

      return false;
    };

    const handleKeyDown = (e: KeyboardEvent) => {
      const isCtrl = e.ctrlKey || e.metaKey;

      // Ctrl+S (Salvar) funciona sempre, independentemente do foco
      if (isCtrl && e.key.toLowerCase() === "s") {
        e.preventDefault();
        handleSave();
        return;
      }

      // Para todos os outros atalhos do canvas (Copiar, Colar, Selecionar Tudo, Apagar), ignora se estiver em inputs/modais
      if (shouldIgnoreCanvasShortcut(e)) {
        return;
      }

      if (isCtrl && e.key.toLowerCase() === "f") {
        e.preventDefault();
        window.dispatchEvent(new CustomEvent("editor:toggle-search"));
      } else if (e.shiftKey && e.altKey && e.key.toLowerCase() === "f") {
        e.preventDefault();
        window.dispatchEvent(new CustomEvent("editor:auto-layout"));
      } else if (isCtrl && e.key.toLowerCase() === "d") {
        e.preventDefault();
        handleDuplicate();
      } else if (!isCtrl && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "d") {
        e.preventDefault();
        handleToggleDisabled();
      } else if (!isCtrl && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "f") {
        e.preventDefault();
        handleFitView();
      } else if (isCtrl && e.key.toLowerCase() === "z") {
        e.preventDefault();
        if (e.shiftKey) {
          history?.redo();
        } else {
          history?.undo();
        }
      } else if (isCtrl && e.key.toLowerCase() === "y") {
        e.preventDefault();
        history?.redo();
      } else if (isCtrl && e.key.toLowerCase() === "c") {
        e.preventDefault();
        handleCopy();
      } else if (isCtrl && e.key.toLowerCase() === "v") {
        e.preventDefault();
        handlePaste();
      } else if (isCtrl && e.key.toLowerCase() === "a") {
        e.preventDefault();
        handleSelectAll();
      } else if (e.key === "Delete" || e.key === "Backspace") {
        e.preventDefault();
        handleDelete();
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [
    handleSave,
    handleCopy,
    handlePaste,
    handleSelectAll,
    handleDelete,
    handleDuplicate,
    handleToggleDisabled,
    handleFitView,
    history,
  ]);
}
