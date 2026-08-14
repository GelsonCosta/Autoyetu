"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useReactFlow, type Node } from "@xyflow/react";
import { NodeType } from "@/features/workflows/types/workflow.types";
import {
  GlobeIcon,
  WebhookIcon,
  MousePointerIcon,
  PencilIcon,
  TrashIcon,
  CopyIcon,
  ClipboardIcon,
  GitBranchIcon,
  GitCommitIcon,
  RepeatIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  Workflow,
  type LucideIcon,
} from "lucide-react";
import { toast } from "sonner";
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import type { NodeDescriptor } from "../types/node-descriptor.types";
import { generateUniqueVariableName } from "../utils/naming";
import { NodeIcon } from "./node-icon-helper";

type MenuType = "canvas" | "node" | "edge" | null;

const ICON_MAP: Record<string, LucideIcon> = {
  globe: GlobeIcon,
  "mouse-pointer": MousePointerIcon,
  webhook: WebhookIcon,
  "git-branch": GitBranchIcon,
  "git-commit": GitCommitIcon,
  repeat: RepeatIcon,
  "git-merge": GitMergeIcon,
  "git-pull-request": GitPullRequestIcon,
  workflow: Workflow,
};

export const EditorContextMenu = () => {
  const [menuType, setMenuType] = useState<MenuType>(null);
  const [position, setPosition] = useState({ x: 0, y: 0 });
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [edgeData, setEdgeData] = useState<any>(null);
  const [isRenaming, setIsRenaming] = useState(false);
  const [newName, setNewName] = useState("");
  const menuRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const { getNodes, setNodes, addNodes, deleteElements, setEdges, screenToFlowPosition, flowToScreenPosition } =
    useReactFlow();
  const { data: descriptors } = useNodeDescriptors();

  // Only show non-comingSoon nodes in context menu
  const availableDescriptors = useMemo(
    () => (descriptors ?? []).filter((d) => !d.comingSoon),
    [descriptors],
  );

  const handleClose = useCallback(() => {
    setMenuType(null);
    setSelectedNode(null);
    setEdgeData(null);
    setIsRenaming(false);
  }, []);

  const handleCanvasContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      event.preventDefault();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(null);
      setMenuType("canvas");
    },
    []
  );

  const handleNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      event.preventDefault();
      event.stopPropagation();
      setPosition({ x: event.clientX, y: event.clientY });
      setSelectedNode(node);
      setMenuType("node");
    },
    []
  );

  const handleEdgeContextMenu = useCallback(
    (edgeInfo: any) => {
      const screenPos = flowToScreenPosition(edgeInfo.position);
      setPosition({ x: screenPos.x, y: screenPos.y });
      setEdgeData(edgeInfo);
      setMenuType("edge");
    },
    [flowToScreenPosition]
  );

  useEffect(() => {
    (window as any).__editorContextMenu = {
      handleCanvasContextMenu,
      handleNodeContextMenu,
    };
    (window as any).__editorAddNodeAtEdge = handleEdgeContextMenu;
    return () => {
      delete (window as any).__editorContextMenu;
      delete (window as any).__editorAddNodeAtEdge;
    };
  }, [handleCanvasContextMenu, handleNodeContextMenu, handleEdgeContextMenu]);

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Element)) {
        handleClose();
      }
    };

    if (menuType) {
      document.addEventListener("mousedown", handleClickOutside);
      return () => document.removeEventListener("mousedown", handleClickOutside);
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
    }
  }, [isRenaming]);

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

      // Populate default property values from descriptor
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
    [position, screenToFlowPosition, addNodes, setNodes, getNodes, descriptors, handleClose]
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

      // Populate default property values from descriptor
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
    [edgeData, getNodes, addNodes, setEdges, handleClose]
  );

  // Node actions
  const handleRename = useCallback(() => {
    if (!selectedNode) return;
    const currentName =
      (selectedNode.data?.name as string) ||
      (selectedNode.data?.label as string) ||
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
            return { ...n, data: { ...n.data, name: newName.trim() } };
          }
          return n;
        })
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
        x: selectedNode.position.x + 50,
        y: selectedNode.position.y + 50,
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

  if (!menuType) return null;

  return (
    <div
      ref={menuRef}
      className="fixed z-50 min-w-[180px] bg-popover border border-border rounded-lg shadow-lg py-1"
      style={{ left: position.x, top: position.y }}
    >
      {(menuType === "canvas" || menuType === "edge") && (
        <>
          <div className="px-3 py-1.5 text-xs font-medium text-muted-foreground">
            Adicionar node
          </div>
          {availableDescriptors.map((desc) => {
            return (
              <button
                key={desc.type}
                onClick={() => menuType === "canvas" ? addNodeToCanvas(desc) : handleAddNodeFromEdge(desc)}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <NodeIcon icon={desc.icon} className="size-4" alt={desc.displayName} />
                {desc.displayName}
              </button>
            );
          })}
        </>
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
            <>
              <button
                onClick={handleRename}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <PencilIcon className="size-4" />
                Renomear
              </button>
              <button
                onClick={handleDuplicate}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <ClipboardIcon className="size-4" />
                Duplicar
              </button>
              <button
                onClick={handleCopy}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-accent transition-colors cursor-pointer"
              >
                <CopyIcon className="size-4" />
                Copiar
              </button>
              <div className="my-1 border-t border-border" />
              <button
                onClick={handleDelete}
                className="w-full flex items-center gap-2 px-3 py-2 text-sm text-destructive hover:bg-destructive/10 transition-colors cursor-pointer"
              >
                <TrashIcon className="size-4" />
                Remover
              </button>
            </>
          )}
        </>
      )}
    </div>
  );
};
