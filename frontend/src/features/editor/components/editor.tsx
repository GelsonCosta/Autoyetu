"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom, editorModeAtom } from "../store/atoms";
import {
  type Node,
  type NodeChange,
  type EdgeChange,
  type Connection,
  applyNodeChanges,
  applyEdgeChanges,
  addEdge,
  ReactFlow,
  Background,
  Controls,
  BackgroundVariant,
  MiniMap,
  Panel,
} from "@xyflow/react";
import {
  buildNodeTypes,
  defaultNodeTypes,
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
  getEdgeLabelConfig,
} from "@/features/editor/config/node-types";
import { AddNodeButton } from "./add-new-node";
import { NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";
import { useWorkflowWebSocket } from "../hooks/use-workflow-websocket";
import { useKeyboardShortcuts } from "../hooks/use-keyboard-shortcuts";
import { WorkflowImportExport } from "./workflow-import-export";
import { EditorContextMenu } from "./editor-context-menu";
import { useNodeDescriptors, findDescriptor } from "../hooks/use-node-descriptors";
import { generateUniqueVariableName } from "../utils/naming";
import { toast } from "sonner";
import SmartEdge from "./smart-edge";

export const EditorLoading = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-75 w-full gap-2 text-muted-foreground">
      <Loader2Icon className="w-6 h-6 animate-spin" />
      <p className="text-sm">Loading editor...</p>
    </div>
  );
};

export const EditorError = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-75 w-full gap-2 text-destructive">
      <AlertCircleIcon className="w-6 h-6" />
      <p className="text-sm font-medium">Error loading editor</p>
    </div>
  );
};

export const Editor = ({ workflowId }: { workflowId: string }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId);
  const { data: descriptors, isLoading: isDescriptorsLoading } = useNodeDescriptors();
  const setEditor = useSetAtom(editorAtom);
  const editor = useAtomValue(editorAtom);
  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);
  const editorMode = useAtomValue(editorModeAtom);
  const isEditingAllowed = editorMode === "EDIT_MODE";

  useWorkflowWebSocket();
  useKeyboardShortcuts(workflowId);

  // Build nodeTypes dynamically from descriptors, with fallback for deleted/custom canvas nodes
  const nodeTypes = useMemo(() => {
    return buildNodeTypes(descriptors || [], nodes, edges);
  }, [descriptors, nodes, edges]);

  const loadedWorkflowIdRef = useRef<string | null>(null);

  useEffect(() => {
    if (!workflow || !descriptors || descriptors.length === 0) return;

    // Apenas carrega os nós do backend se mudarmos de workflow (ou primeira carga após descriptors carregados)
    if (loadedWorkflowIdRef.current !== workflow.id) {
      loadedWorkflowIdRef.current = workflow.id;
      setNodes(mapWorkflowNodesToReactFlowNodes(workflow.nodes));
      setEdges(mapWorkflowConnectionsToReactFlowEdges(workflow.connections));
    }
  }, [workflow, descriptors, setNodes, setEdges]);

  const onInit = useCallback(
    (instance: any) => {
      setEditor(instance);
    },
    [setEditor],
  );

  const onNodesChange = useCallback(
    (changes: NodeChange[]) => {
      if (!isEditingAllowed) return;
      setNodes((nodesSnapshot) => applyNodeChanges(changes, nodesSnapshot));
    },
    [setNodes, isEditingAllowed],
  );
  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) => {
      if (!isEditingAllowed) return;
      setEdges((edgesSnapshot) => applyEdgeChanges(changes, edgesSnapshot));
    },
    [setEdges, isEditingAllowed],
  );
  const onConnect = useCallback(
    (params: Connection) => {
      if (!isEditingAllowed) return;
      setEdges((edgesSnapshot) => {
        const edgeStyleConfig = getEdgeLabelConfig(params.sourceHandle);
        const edgeParam = {
          ...params,
          type: "smart",
          ...edgeStyleConfig,
        };
        return addEdge(edgeParam, edgesSnapshot);
      });
    },
    [setEdges, isEditingAllowed],
  );

  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
  }, []);

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();
      if (!isEditingAllowed) return;
      const type = event.dataTransfer.getData("application/reactflow");
      if (!type || !descriptors) return;

      const descriptor = findDescriptor(descriptors, type);
      if (!descriptor || descriptor.comingSoon) return;

      if (descriptor.type === NodeType.MANUAL_TRIGGER) {
        if (nodes.some((n: Node) => n.type === NodeType.MANUAL_TRIGGER)) {
          toast.error("Apenas 1 Manual Trigger é permitido por workflow");
          return;
        }
      }

      const position = editor?.screenToFlowPosition
        ? editor.screenToFlowPosition({ x: event.clientX, y: event.clientY })
        : { x: event.clientX, y: event.clientY };

      const hasVariableName = descriptor.properties?.some(
        (p) => p.name === "variableName",
      );

      const isTool =
        event.dataTransfer.getData("application/reactflow-istool") === "true" ||
        descriptor.type.startsWith("AI_TOOL_") ||
        descriptor.integrationId === "ai_tools" ||
        descriptor.rootCategoryId === "ai_tool";

      const nodeData: Record<string, any> = {
        name: descriptor.displayName,
        version: descriptor.version || 1,
        isTool,
      };

      // Populate default property values from descriptor
      descriptor.properties?.forEach((prop) => {
        if (prop.default !== undefined && !(prop.name in nodeData)) {
          nodeData[prop.name] = prop.default;
        }
      });

      if (hasVariableName) {
        const hasInitialTrigger = nodes.some(
          (node: Node) => node.type === NodeType.INITIAL,
        );
        const effectiveNodes = hasInitialTrigger
          ? nodes.filter((n: Node) => n.type !== NodeType.INITIAL)
          : nodes;
        nodeData.variableName = generateUniqueVariableName(
          descriptor.type,
          effectiveNodes,
        );
      }

      const newNode = {
        id: crypto.randomUUID(),
        data: nodeData,
        position,
        type: descriptor.type,
      };

      setNodes((prevNodes: Node[]) => {
        const hasInitialTrigger = prevNodes.some(
          (node: Node) => node.type === NodeType.INITIAL,
        );
        if (hasInitialTrigger) return [newNode];
        return [...prevNodes, newNode];
      });
    },
    [descriptors, isEditingAllowed, nodes, editor, setNodes],
  );
  const hasTrigger = useMemo(() => {
    return nodes.some(
      (node) =>
        node.type === NodeType.MANUAL_TRIGGER ||
        node.type === NodeType.WEBHOOK_TRIGGER ||
        node.type === NodeType.POLLING_TRIGGER ||
        node.type === NodeType.CRON_TRIGGER ||
        (node.type && node.type.includes("TRIGGER")),
    );
  }, [nodes]);

  const onPaneContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      if (!isEditingAllowed) return;
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleCanvasContextMenu(event);
      }
    },
    [isEditingAllowed],
  );

  const onNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      if (!isEditingAllowed) return;
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleNodeContextMenu(event, node);
      }
    },
    [isEditingAllowed],
  );

  const edgeTypes = useMemo(() => ({ smart: SmartEdge }), []);

  const nodesWithWarnings = useMemo(() => {
    const nameCounts = new Map<string, number>();
    nodes.forEach(n => {
      const varName = n.data?.variableName as string;
      if (varName && varName.trim()) {
        nameCounts.set(varName, (nameCounts.get(varName) || 0) + 1);
      }
    });

    return nodes.map(n => {
      const varName = n.data?.variableName as string;
      const hasWarning = varName ? nameCounts.get(varName)! > 1 : false;
      
      // Only create a new object if hasWarning actually changed compared to what's already in data
      if (n.data?.hasWarning !== hasWarning) {
        return {
          ...n,
          data: {
            ...n.data,
            hasWarning
          }
        };
      }
      return n;
    });
  }, [nodes]);

  if (isDescriptorsLoading || !descriptors || descriptors.length === 0) {
    return <EditorLoading />;
  }

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={nodesWithWarnings}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        defaultEdgeOptions={{ type: "smart" }}
        onInit={onInit}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onDragOver={onDragOver}
        onDrop={onDrop}
        onPaneContextMenu={onPaneContextMenu}
        onNodeContextMenu={onNodeContextMenu}
        nodesDraggable={isEditingAllowed}
        nodesConnectable={isEditingAllowed}
        elementsSelectable={isEditingAllowed}
        fitView
        snapGrid={[10, 10]}
        snapToGrid
        panOnDrag={[0]}
        panOnScroll
        selectionOnDrag={false}
        selectionKeyCode="Shift"
        multiSelectionKeyCode="Shift"
        deleteKeyCode="Delete"
        proOptions={{ hideAttribution: true }}
      >
        <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
        <Controls />
        <MiniMap />
        <Panel position="top-right">
          <div className="flex items-center gap-2">
            <WorkflowImportExport workflowId={workflowId} />
            <AddNodeButton />
          </div>
        </Panel>
        {hasTrigger && (
          <Panel position="bottom-center">
            <ExecuteWorkflowButton workflowId={workflowId} />
          </Panel>
        )}
      </ReactFlow>
      <EditorContextMenu />
    </div>
  );
};
