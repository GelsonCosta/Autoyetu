"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useReactFlow, type Node } from "@xyflow/react";
import { NodeType } from "@/features/workflows/types/workflow.types";
import {
  PencilIcon,
  TrashIcon,
  CopyIcon,
  ClipboardIcon,
  SearchIcon,
  LayoutGridIcon,
  Maximize2Icon,
  StickyNoteIcon,
  EyeOffIcon,
  EyeIcon,
  PlayIcon,
  PlusIcon,
} from "lucide-react";
import { toast } from "sonner";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";
import { NodeIcon } from "./node-icon-helper";

type MenuType = "canvas" | "node" | "edge" | "connect" | null;

export const EditorContextMenu = () => {
  const [menuType, setMenuType] = useState<MenuType>(null);
  const [position, setPosition] = useState({ x: 0, y: 0 });
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [edgeData, setEdgeData] = useState<any>(null);
  const [connectSource, setConnectSource] = useState<{ sourceNodeId: string; sourceHandle?: string } | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [isRenaming, setIsRenaming] = useState(false);
  const [newName, setNewName] = useState("");

  const menuRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);

  const {
    getNodes,
    setNodes,
    addNodes,
    deleteElements,
    setEdges,
    screenToFlowPosition,
    flowToScreenPosition,
    fitView,
  } = useReactFlow();

  const { data: descriptors } = useNodeDescriptors();

  // Only show non-comingSoon nodes in context menu
  const availableDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => !d.comingSoon),
    [descriptors],
  );

  const filteredDescriptors = useMemo(() => {
    return availableDescriptors.filter((d) => {
      const isMCP = d.type.startsWith("AI_TOOL_MCP_") || Boolean(d.groupId && d.groupId.startsWith("mcp_"));
      const isAITool = d.type.startsWith("AI_TOOL_");
      const isSubNode =
        d.type.endsWith("_CHAT_MODEL") ||
        d.type.startsWith("AI_MODEL_") ||
        d.type.startsWith("AI_MEMORY_") ||
        d.type.startsWith("AI_TOOL_") ||
        d.type.startsWith("AI_VECTOR_STORE_") ||
        d.type.startsWith("AI_EMBEDDINGS_") ||
        d.type.startsWith("AI_DOCUMENT_LOADER_");

      if (menuType === "edge") {
        if (isSubNode || isMCP) return false;
      }

      if (menuType === "connect") {
        if (connectSource?.sourceHandle === "tools") {
          if (!isAITool && !isMCP && d.rootCategoryId !== "ai_tools") return false;
        } else if (connectSource?.sourceHandle === "model") {
          if (!d.type.endsWith("_CHAT_MODEL") && !d.type.startsWith("AI_MODEL_")) return false;
        } else if (connectSource?.sourceHandle === "memory") {
          if (!d.type.startsWith("AI_MEMORY_")) return false;
        } else {
          // Regular flow socket (source -> target): cannot connect MCP or sub-nodes
          if (isMCP || isSubNode) return false;
        }
      }

      if (menuType === "canvas") {
        // Hide exclusive MCP tools on general canvas right-click
        if (isMCP) return false;
      }

      const matchesCategory =
        selectedCategory === "all" ||
        (selectedCategory === "trigger" && (d.category === "trigger" || d.type.includes("TRIGGER"))) ||
        (selectedCategory === "ai" && (d.rootCategoryId === "ai" || d.integrationId?.includes("ai") || d.type.startsWith("AI_"))) ||
        (selectedCategory === "core" && (d.rootCategoryId === "core" || d.category === "action" || d.category === "transform"));

      if (!matchesCategory) return false;

      if (!searchQuery.trim()) return true;
      const q = searchQuery.toLowerCase();
      return (
        d.displayName.toLowerCase().includes(q) ||
        d.type.toLowerCase().includes(q) ||
        (d.description || "").toLowerCase().includes(q)
      );
    });
  }, [availableDescriptors, selectedCategory, searchQuery, menuType, connectSource]);

  const handleClose = useCallback(() => {
    setMenuType(null);
    setSelectedNode(null);
    setEdgeData(null);
    setConnectSource(null);
    setSearchQuery("");
    setSelectedCategory("all");
    setIsRenaming(false);
  }, []);

  const handleCanvasContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      event.preventDefault();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(null);
      setConnectSource(null);
      setSearchQuery("");
      setSelectedCategory("all");
      setMenuType("canvas");
    },
    [],
  );

  const handleNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      event.preventDefault();
      event.stopPropagation();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(node);
      setMenuType("node");
    },
    [],
  );

  const handleEdgeContextMenu = useCallback(
    (edgeInfo: any) => {
      const screenPos = flowToScreenPosition(edgeInfo.position);
      setPosition({ x: screenPos.x, y: screenPos.y });
      setEdgeData(edgeInfo);
      setSearchQuery("");
      setSelectedCategory("all");
      setMenuType("edge");
    },
    [flowToScreenPosition],
  );

  const handleQuickAddFromHandle = useCallback(
    (info: { sourceNodeId: string; sourceHandle?: string; clientX: number; clientY: number }) => {
      setPosition({ x: info.clientX + 10, y: info.clientY });
      setConnectSource({ sourceNodeId: info.sourceNodeId, sourceHandle: info.sourceHandle });
      setSearchQuery("");
      if (
        info.sourceHandle === "model" ||
        info.sourceHandle === "memory" ||
        info.sourceHandle === "tools" ||
        info.sourceHandle === "tool"
      ) {
        setSelectedCategory("ai");
      } else {
        setSelectedCategory("all");
      }
      setMenuType("connect");
    },
    [],
  );

  useEffect(() => {
    (window as any).__editorContextMenu = {
      handleCanvasContextMenu,
      handleNodeContextMenu,
      handleClose,
    };
    (window as any).__editorAddNodeAtEdge = handleEdgeContextMenu;
    (window as any).__editorQuickAddNode = handleQuickAddFromHandle;

    return () => {
      delete (window as any).__editorContextMenu;
      delete (window as any).__editorAddNodeAtEdge;
      delete (window as any).__editorQuickAddNode;
    };
  }, [handleCanvasContextMenu, handleNodeContextMenu, handleEdgeContextMenu, handleQuickAddFromHandle, handleClose]);

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent | PointerEvent) => {
      // Don't close on right-click so subsequent context menu requests can handle it
      if (e.button === 2) return;
      if (menuRef.current && !menuRef.current.contains(e.target as Element)) {
        handleClose();
      }
    };

    if (menuType) {
      // Use capture phase so ReactFlow's internal stopPropagation on canvas does not prevent closing
      document.addEventListener("pointerdown", handleClickOutside, true);
      document.addEventListener("mousedown", handleClickOutside, true);
      return () => {
        document.removeEventListener("pointerdown", handleClickOutside, true);
        document.removeEventListener("mousedown", handleClickOutside, true);
      };
    }
  }, [menuType, handleClose]);

  useEffect(() => {
    const handleEscape = (e: KeyboardEvent) => {
      if (e.key === "Escape") handleClose();
    };

    if (menuType) {
      document.addEventListener("keydown", handleEscape);
      return () => document.removeEventListener("keydown", handleEscape);
    }
  }, [menuType, handleClose]);

  useEffect(() => {
    if (isRenaming && inputRef.current) {
      inputRef.current.focus();
      inputRef.current.select();
    } else if ((menuType === "canvas" || menuType === "connect" || menuType === "edge") && searchInputRef.current) {
      searchInputRef.current.focus();
    }
  }, [isRenaming, menuType]);

  const addNodeToCanvas = useCallback(
    (descriptor: NodeDescriptor) => {
      const flowPosition = screenToFlowPosition({
        x: position.x,
        y: position.y,
      });

      const currentNodes = getNodes();

      if (descriptor.category === "trigger") {
        const triggerTypes = (descriptors ?? [])
          .filter((d) => d.category === "trigger")
          .map((d) => d.type);
        const hasTrigger = currentNodes.some(
          (n) => triggerTypes.includes(n.type as string) && n.type !== "INITIAL" && n.type !== NodeType.INITIAL,
        );
        if (hasTrigger) {
          toast.error("Já existe um trigger neste workflow");
          handleClose();
          return;
        }
      }

      const hasVariableName = descriptor.properties?.some((p) => p.name === "variableName");

      const nodeData: Record<string, any> = {
        name: descriptor.displayName,
        version: descriptor.version || 1,
      };

      descriptor.properties?.forEach((prop) => {
        if (prop.default !== undefined && !(prop.name in nodeData)) {
          nodeData[prop.name] = prop.default;
        }
      });

      if (hasVariableName) {
        const effectiveNodes = currentNodes.filter(
          (n) => n.type !== "INITIAL" && n.type !== NodeType.INITIAL,
        );
        nodeData.variableName = generateUniqueVariableName(descriptor.type, effectiveNodes);
      }

      const newNode: Node = {
        id: crypto.randomUUID(),
        type: descriptor.type,
        position: flowPosition,
        data: nodeData,
      };

      const hasInitialTrigger = currentNodes.some(
        (n) => n.type === "INITIAL" || n.type === NodeType.INITIAL,
      );

      if (hasInitialTrigger) {
        setNodes([newNode]);
      } else {
        addNodes(newNode);
      }

      handleClose();
    },
    [position, screenToFlowPosition, addNodes, setNodes, getNodes, descriptors, handleClose],
  );

  const handleAddNodeFromEdge = useCallback(
    (descriptor: NodeDescriptor) => {
      if (!edgeData) return;

      const newNodeId = crypto.randomUUID();
      const nodeData: Record<string, any> = {
        name: descriptor.displayName,
        version: descriptor.version || 1,
        status: "initial",
      };

      descriptor.properties?.forEach((prop) => {
        if (prop.default !== undefined && !(prop.name in nodeData)) {
          nodeData[prop.name] = prop.default;
        }
      });

      if (descriptor.properties?.some((p) => p.name === "variableName")) {
        const allNodes = getNodes();
        nodeData.variableName = generateUniqueVariableName(descriptor.type, allNodes);
      }

      const newNode: Node = {
        id: newNodeId,
        type: descriptor.type,
        position: edgeData.position,
        data: nodeData,
      };

      setEdges((edges) => {
        const filtered = edges.filter((e) => e.id !== edgeData.edgeId);
        return [
          ...filtered,
          {
            id: `edge-${edgeData.source}-${newNodeId}`,
            source: edgeData.source,
            sourceHandle: edgeData.sourceHandle,
            target: newNodeId,
            targetHandle: "target",
            type: "smart",
          },
          {
            id: `edge-${newNodeId}-${edgeData.target}`,
            source: newNodeId,
            sourceHandle: "source",
            target: edgeData.target,
            targetHandle: edgeData.targetHandle,
            type: "smart",
          },
        ];
      });

      addNodes(newNode);
      handleClose();
    },
    [edgeData, getNodes, addNodes, setEdges, handleClose],
  );

  const handleAddNodeFromConnect = useCallback(
    (descriptor: NodeDescriptor) => {
      if (!connectSource) return;

      const flowPosition = screenToFlowPosition({
        x: position.x,
        y: position.y,
      });

      const currentNodes = getNodes();
      const hasVariableName = descriptor.properties?.some((p) => p.name === "variableName");

      const nodeData: Record<string, any> = {
        name: descriptor.displayName,
        version: descriptor.version || 1,
        status: "initial",
      };

      descriptor.properties?.forEach((prop) => {
        if (prop.default !== undefined && !(prop.name in nodeData)) {
          nodeData[prop.name] = prop.default;
        }
      });

      if (hasVariableName) {
        nodeData.variableName = generateUniqueVariableName(descriptor.type, currentNodes);
      }

      const newNodeId = crypto.randomUUID();
      const newNode: Node = {
        id: newNodeId,
        type: descriptor.type,
        position: flowPosition,
        data: nodeData,
      };

      addNodes(newNode);

      // Check if this connection is between an AI Agent and an AI Sub-node
      const isSubSocket =
        connectSource.sourceHandle === "model" ||
        connectSource.sourceHandle === "memory" ||
        connectSource.sourceHandle === "tools" ||
        connectSource.sourceHandle === "tool";

      const isSubNode =
        descriptor.type.endsWith("_CHAT_MODEL") ||
        descriptor.type.startsWith("AI_MODEL_") ||
        descriptor.type.startsWith("AI_MEMORY_") ||
        descriptor.type.startsWith("AI_TOOL_") ||
        descriptor.type.startsWith("AI_VECTOR_STORE_") ||
        descriptor.type.startsWith("AI_EMBEDDINGS_") ||
        descriptor.type.startsWith("AI_DOCUMENT_LOADER_") ||
        descriptor.rootCategoryId === "ai_models" ||
        descriptor.rootCategoryId === "ai_memory" ||
        descriptor.rootCategoryId === "ai_tool" ||
        descriptor.rootCategoryId === "ai_tools" ||
        descriptor.integrationId === "ai_models" ||
        descriptor.integrationId === "ai_memory" ||
        descriptor.integrationId === "ai_tools";

      let subHandleId = "tool";
      if (
        descriptor.type.endsWith("_CHAT_MODEL") ||
        descriptor.type.startsWith("AI_MODEL_") ||
        descriptor.rootCategoryId === "ai_models" ||
        descriptor.integrationId === "ai_models"
      ) {
        subHandleId = "model";
      } else if (
        descriptor.type.startsWith("AI_MEMORY_") ||
        descriptor.rootCategoryId === "ai_memory" ||
        descriptor.integrationId === "ai_memory"
      ) {
        subHandleId = "memory";
      } else if (
        descriptor.type.startsWith("AI_VECTOR_STORE_") ||
        descriptor.rootCategoryId === "ai_vector_stores" ||
        descriptor.integrationId === "ai_vector_stores"
      ) {
        subHandleId = "vectorStore";
      } else if (
        descriptor.type.startsWith("AI_EMBEDDINGS_") ||
        descriptor.rootCategoryId === "ai_embeddings" ||
        descriptor.integrationId === "ai_embeddings"
      ) {
        subHandleId = "embedding";
      } else if (
        descriptor.type.startsWith("AI_DOCUMENT_LOADER_") ||
        descriptor.rootCategoryId === "ai_documents" ||
        descriptor.integrationId === "ai_documents"
      ) {
        subHandleId = "document";
      }

      setEdges((edges) => {
        if (isSubSocket || isSubNode) {
          const agentTargetHandle =
            connectSource.sourceHandle === "model" ||
            connectSource.sourceHandle === "memory" ||
            connectSource.sourceHandle === "tools"
              ? connectSource.sourceHandle
              : subHandleId === "model"
              ? "model"
              : subHandleId === "memory"
              ? "memory"
              : "tools";

          const baseEdges =
            agentTargetHandle === "model" || agentTargetHandle === "memory"
              ? edges.filter(
                  (e) =>
                    !(
                      e.target === connectSource.sourceNodeId &&
                      e.targetHandle === agentTargetHandle
                    ),
                )
              : edges;

          return [
            ...baseEdges,
            {
              id: `edge-${newNodeId}-${connectSource.sourceNodeId}`,
              source: newNodeId,
              sourceHandle: subHandleId,
              target: connectSource.sourceNodeId,
              targetHandle: agentTargetHandle,
              type: "smart",
            },
          ];
        }

        return [
          ...edges,
          {
            id: `edge-${connectSource.sourceNodeId}-${newNodeId}`,
            source: connectSource.sourceNodeId,
            sourceHandle: connectSource.sourceHandle || "main",
            target: newNodeId,
            targetHandle: "main",
            type: "smart",
          },
        ];
      });

      toast.success(`Nó '${descriptor.displayName}' conectado!`);
      handleClose();
    },
    [connectSource, position, screenToFlowPosition, getNodes, addNodes, setEdges, handleClose],
  );

  const handleAddStickyNote = useCallback(() => {
    const flowPosition = screenToFlowPosition({
      x: position.x,
      y: position.y,
    });
    const newSticky: Node = {
      id: crypto.randomUUID(),
      type: "STICKY_NOTE",
      position: flowPosition,
      data: {
        title: "Nota Adesiva",
        content: "",
        color: "yellow",
      },
    };
    addNodes(newSticky);
    toast.success("Nota adesiva adicionada!");
    handleClose();
  }, [position, screenToFlowPosition, addNodes, handleClose]);

  const handleAutoLayout = useCallback(() => {
    window.dispatchEvent(new CustomEvent("editor:auto-layout"));
    handleClose();
  }, [handleClose]);

  const handleFitCanvas = useCallback(() => {
    fitView({ duration: 400, padding: 0.2 });
    handleClose();
  }, [fitView, handleClose]);

  // Node actions
  const handleRename = useCallback(() => {
    if (!selectedNode) return;
    const currentName =
      (selectedNode.data?.label as string) ||
      (selectedNode.data?.name as string) ||
      selectedNode.type ||
      "";
    setNewName(currentName);
    setIsRenaming(true);
  }, [selectedNode]);

  const confirmRename = useCallback(() => {
    if (newName.trim() && selectedNode) {
      setNodes((nodes) =>
        nodes.map((n) => {
          if (n.id === selectedNode.id) {
            // Renaming writes the label: writing "name" left the label stale, so the review panel
            // and the validator kept showing the previous name.
            return { ...n, data: { ...n.data, label: newName.trim() } };
          }
          return n;
        }),
      );
      toast.success("Node renomeado");
    }
    handleClose();
  }, [newName, selectedNode, setNodes, handleClose]);

  const handleDelete = useCallback(() => {
    if (!selectedNode) return;
    deleteElements({ nodes: [selectedNode] });
    toast.success("Node removido");
    handleClose();
  }, [selectedNode, deleteElements, handleClose]);

  const handleDuplicate = useCallback(() => {
    if (!selectedNode) return;
    const nodeData = { ...selectedNode.data };
    if (nodeData.variableName && selectedNode.type) {
      nodeData.variableName = generateUniqueVariableName(
        selectedNode.type,
        getNodes(),
      );
    }
    const newNode = {
      ...selectedNode,
      id: crypto.randomUUID(),
      position: {
        x: selectedNode.position.x + 40,
        y: selectedNode.position.y + 40,
      },
      data: nodeData,
      selected: false,
    };
    addNodes(newNode);
    toast.success("Node duplicado");
    handleClose();
  }, [selectedNode, addNodes, getNodes, handleClose]);

  const handleCopy = useCallback(() => {
    if (!selectedNode) return;
    navigator.clipboard.writeText(JSON.stringify(selectedNode));
    toast.success("Node copiado");
    handleClose();
  }, [selectedNode, handleClose]);

  const handleToggleDisabled = useCallback(() => {
    if (!selectedNode) return;
    const currentDisabled = !!(selectedNode.data as any)?.disabled;
    setNodes((nodes) =>
      nodes.map((n) =>
        n.id === selectedNode.id
          ? { ...n, data: { ...n.data, disabled: !currentDisabled } }
          : n,
      ),
    );
    toast.info(!currentDisabled ? "Nó desativado" : "Nó reativado");
    handleClose();
  }, [selectedNode, setNodes, handleClose]);

  const handleCopyTag = useCallback(() => {
    if (!selectedNode) return;
    const varName =
      (selectedNode.data?.variableName as string) ||
      (selectedNode.data?.name as string) ||
      "node";
    const tag = `{{ $('${varName}').item.json }}`;
    navigator.clipboard.writeText(tag);
    toast.success(`Tag copiada: ${tag}`);
    handleClose();
  }, [selectedNode, handleClose]);

  if (!menuType) return null;

  // Keep menu inside screen boundaries
  const adjustedLeft = typeof window !== "undefined" ? Math.min(position.x, window.innerWidth - 300) : position.x;
  const adjustedTop = typeof window !== "undefined" ? Math.min(position.y, window.innerHeight - 420) : position.y;

  return (
    <div
      ref={menuRef}
      className="fixed z-50 w-72 bg-popover/95 backdrop-blur-md border border-border/80 rounded-xl shadow-xl py-1 text-popover-foreground transition-all duration-100"
      style={{ left: adjustedLeft, top: adjustedTop }}
    >
      {(menuType === "canvas" || menuType === "edge" || menuType === "connect") && (
        <div className="flex flex-col">
          {menuType === "canvas" && (
            <>
              {/* Canvas Quick Actions Bar */}
              <div className="px-2 pt-1.5 pb-2 border-b border-border/60">
                <div className="text-[11px] font-semibold text-muted-foreground uppercase tracking-wider px-1 pb-1">
                  Ações do Canvas
                </div>
                <div className="grid grid-cols-3 gap-1">
                  <button
                    type="button"
                    onClick={handleAutoLayout}
                    className="flex flex-col items-center justify-center p-1.5 rounded-lg text-xs hover:bg-accent/80 hover:text-accent-foreground transition-colors cursor-pointer"
                    title="Organizar Workflow Automaticamente (Shift+Alt+F)"
                  >
                    <LayoutGridIcon className="size-4 text-primary mb-1" />
                    <span className="text-[10px] leading-none">Auto-Layout</span>
                  </button>
                  <button
                    type="button"
                    onClick={handleFitCanvas}
                    className="flex flex-col items-center justify-center p-1.5 rounded-lg text-xs hover:bg-accent/80 hover:text-accent-foreground transition-colors cursor-pointer"
                    title="Enquadrar tela inteira (F)"
                  >
                    <Maximize2Icon className="size-4 text-primary mb-1" />
                    <span className="text-[10px] leading-none">Enquadrar</span>
                  </button>
                  <button
                    type="button"
                    onClick={handleAddStickyNote}
                    className="flex flex-col items-center justify-center p-1.5 rounded-lg text-xs hover:bg-accent/80 hover:text-accent-foreground transition-colors cursor-pointer"
                    title="Adicionar Nota Adesiva (Anotações)"
                  >
                    <StickyNoteIcon className="size-4 text-amber-500 mb-1" />
                    <span className="text-[10px] leading-none">Nota</span>
                  </button>
                </div>
              </div>
            </>
          )}

          {/* Connect Mode Banner */}
          {menuType === "connect" && (
            <div className="px-3 py-1.5 bg-primary/10 border-b border-primary/20 text-xs font-medium text-primary flex items-center gap-1.5">
              <PlusIcon className="size-3.5" />
              <span>Conectar novo passo a partir da saída</span>
            </div>
          )}

          {/* Search Header */}
          <div className="p-2 border-b border-border/60">
            <div className="relative">
              <SearchIcon className="absolute left-2.5 top-1/2 -translate-y-1/2 size-3.5 text-muted-foreground" />
              <input
                ref={searchInputRef}
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Pesquisar nó..."
                className="w-full pl-8 pr-2 py-1.5 text-xs rounded-lg border border-border/60 bg-muted/30 focus:outline-none focus:ring-1 focus:ring-primary focus:bg-background"
              />
            </div>
            {/* Category tabs */}
            <div className="flex items-center gap-1 mt-1.5 overflow-x-auto no-scrollbar">
              {[
                { id: "all", label: "Todos" },
                { id: "core", label: "Core" },
                { id: "ai", label: "IA" },
                { id: "trigger", label: "Gatilhos" },
              ].map((tab) => (
                <button
                  key={tab.id}
                  type="button"
                  onClick={() => setSelectedCategory(tab.id)}
                  className={`px-2 py-0.5 rounded text-[10px] font-medium transition-colors cursor-pointer ${
                    selectedCategory === tab.id
                      ? "bg-primary text-primary-foreground"
                      : "text-muted-foreground hover:bg-accent hover:text-foreground"
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </div>
          </div>

          {/* Nodes List */}
          <div className="max-h-60 overflow-y-auto py-1">
            {filteredDescriptors.length === 0 ? (
              <div className="px-3 py-4 text-center text-xs text-muted-foreground">
                Nenhum nó encontrado
              </div>
            ) : (
              filteredDescriptors.map((desc) => (
                <button
                  key={desc.type}
                  type="button"
                  onClick={() => {
                    if (menuType === "canvas") addNodeToCanvas(desc);
                    else if (menuType === "edge") handleAddNodeFromEdge(desc);
                    else if (menuType === "connect") handleAddNodeFromConnect(desc);
                  }}
                  className="w-full flex items-center gap-2.5 px-3 py-1.5 text-xs hover:bg-accent/80 hover:text-accent-foreground transition-colors cursor-pointer text-left"
                >
                  <NodeIcon icon={desc.icon} className="size-4 shrink-0" alt={desc.displayName} />
                  <div className="flex flex-col min-w-0 flex-1">
                    <span className="font-medium truncate">{desc.displayName}</span>
                    {desc.description && (
                      <span className="text-[10px] text-muted-foreground truncate">
                        {desc.description}
                      </span>
                    )}
                  </div>
                </button>
              ))
            )}
          </div>
        </div>
      )}

      {menuType === "node" && selectedNode && (
        <>
          {isRenaming ? (
            <div className="px-3 py-2">
              <input
                ref={inputRef}
                type="text"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") confirmRename();
                  if (e.key === "Escape") handleClose();
                }}
                onBlur={confirmRename}
                className="w-full px-2 py-1 text-sm border rounded bg-background focus:outline-none focus:ring-2 focus:ring-primary/50"
              />
            </div>
          ) : (
            <div className="py-1">
              <div className="px-3 py-1.5 border-b border-border/60 flex items-center justify-between">
                <span className="text-xs font-semibold truncate max-w-40 text-foreground">
                  {(selectedNode.data?.name as string) || selectedNode.type}
                </span>
                <span className="text-[10px] font-mono text-muted-foreground">
                  {(selectedNode.data?.variableName as string) || ""}
                </span>
              </div>

              {/* Toggle Disabled */}
              <button
                type="button"
                onClick={handleToggleDisabled}
                className="w-full flex items-center justify-between px-3 py-1.5 text-xs hover:bg-accent transition-colors cursor-pointer"
              >
                <div className="flex items-center gap-2">
                  {(selectedNode.data as any)?.disabled ? (
                    <EyeIcon className="size-3.5 text-emerald-500" />
                  ) : (
                    <EyeOffIcon className="size-3.5 text-muted-foreground" />
                  )}
                  <span>
                    {(selectedNode.data as any)?.disabled ? "Reativar Nó" : "Desativar Nó"}
                  </span>
                </div>
                <span className="text-[10px] text-muted-foreground font-mono">D</span>
              </button>

              {/* Copy Tag */}
              <button
                type="button"
                onClick={handleCopyTag}
                className="w-full flex items-center justify-between px-3 py-1.5 text-xs hover:bg-accent transition-colors cursor-pointer"
                title="Copiar expressão de referência JSON deste nó"
              >
                <div className="flex items-center gap-2">
                  <CopyIcon className="size-3.5 text-primary" />
                  <span>Copiar Expressão</span>
                </div>
                <span className="text-[10px] text-muted-foreground font-mono">{"{{ $json }}"}</span>
              </button>

              <div className="my-1 border-t border-border/60" />

              {/* Rename */}
              <button
                type="button"
                onClick={handleRename}
                className="w-full flex items-center gap-2 px-3 py-1.5 text-xs hover:bg-accent transition-colors cursor-pointer"
              >
                <PencilIcon className="size-3.5" />
                <span>Renomear</span>
              </button>

              {/* Duplicate */}
              <button
                type="button"
                onClick={handleDuplicate}
                className="w-full flex items-center justify-between px-3 py-1.5 text-xs hover:bg-accent transition-colors cursor-pointer"
              >
                <div className="flex items-center gap-2">
                  <ClipboardIcon className="size-3.5" />
                  <span>Duplicar</span>
                </div>
                <span className="text-[10px] text-muted-foreground font-mono">Ctrl+D</span>
              </button>

              {/* Copy */}
              <button
                type="button"
                onClick={handleCopy}
                className="w-full flex items-center justify-between px-3 py-1.5 text-xs hover:bg-accent transition-colors cursor-pointer"
              >
                <div className="flex items-center gap-2">
                  <CopyIcon className="size-3.5" />
                  <span>Copiar Definição</span>
                </div>
                <span className="text-[10px] text-muted-foreground font-mono">Ctrl+C</span>
              </button>

              <div className="my-1 border-t border-border/60" />

              {/* Delete */}
              <button
                type="button"
                onClick={handleDelete}
                className="w-full flex items-center justify-between px-3 py-1.5 text-xs text-destructive hover:bg-destructive/10 transition-colors cursor-pointer"
              >
                <div className="flex items-center gap-2">
                  <TrashIcon className="size-3.5" />
                  <span>Remover</span>
                </div>
                <span className="text-[10px] text-destructive/70 font-mono">Del</span>
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
};
