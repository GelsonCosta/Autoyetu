"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { editorAtom, nodesAtom, edgesAtom } from "../store/atoms";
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
import { useNodeDescriptors } from "../hooks/use-node-descriptors";
import SmartEdge from "./smart-edge";

export const EditorLoading = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[300px] w-full gap-2 text-muted-foreground">
      <Loader2Icon className="w-6 h-6 animate-spin" />
      <p className="text-sm">Loading editor...</p>
    </div>
  );
};

export const EditorError = () => {
  return (
    <div className="flex flex-col items-center justify-center h-full min-h-[300px] w-full gap-2 text-destructive">
      <AlertCircleIcon className="w-6 h-6" />
      <p className="text-sm font-medium">Error loading editor</p>
    </div>
  );
};

export const Editor = ({ workflowId }: { workflowId: string }) => {
  const { data: workflow } = useSuspenseWorkflow(workflowId);
  const { data: descriptors } = useNodeDescriptors();
  const setEditor = useSetAtom(editorAtom);
  const editor = useAtomValue(editorAtom);
  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);

  useWorkflowWebSocket();
  useKeyboardShortcuts(workflowId);

  // Build nodeTypes dynamically from descriptors
  const nodeTypes = useMemo(() => {
    if (!descriptors || descriptors.length === 0) return defaultNodeTypes;
    return buildNodeTypes(descriptors);
  }, [descriptors]);

  const loadedWorkflowIdRef = useRef<string | null>(null);

  useEffect(() => {
    if (!workflow) return;
    const newNodes = mapWorkflowNodesToReactFlowNodes(workflow.nodes);
    
    setNodes((prevNodes) => {
      if (!prevNodes || prevNodes.length === 0) return newNodes;
      const statusMap = new Map(prevNodes.map((n) => [n.id, n.data?.status]));
      return newNodes.map((n) => {
        const existingStatus = statusMap.get(n.id);
        if (existingStatus && existingStatus !== "initial") {
          return {
            ...n,
            data: { ...n.data, status: existingStatus },
          };
        }
        return n;
      });
    });

    setEdges(mapWorkflowConnectionsToReactFlowEdges(workflow.connections));
  }, [workflow, setNodes, setEdges]);

  const onInit = useCallback(
    (instance: any) => {
      setEditor(instance);
    },
    [setEditor],
  );

  const onNodesChange = useCallback(
    (changes: NodeChange[]) =>
      setNodes((nodesSnapshot) => applyNodeChanges(changes, nodesSnapshot)),
    [setNodes],
  );
  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) =>
      setEdges((edgesSnapshot) => applyEdgeChanges(changes, edgesSnapshot)),
    [setEdges],
  );
  const onConnect = useCallback(
    (params: Connection) =>
      setEdges((edgesSnapshot) => {
        const edgeStyleConfig = getEdgeLabelConfig(params.sourceHandle);
        const edgeParam = {
          ...params,
          type: "smart",
          ...edgeStyleConfig,
        };
        return addEdge(edgeParam, edgesSnapshot);
      }),
    [setEdges],
  );
  const hasManualTrigger = useMemo(() => {
    return nodes.some((node) => node.type === NodeType.MANUAL_TRIGGER);
  }, [nodes]);

  const onPaneContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent) => {
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleCanvasContextMenu(event);
      }
    },
    [],
  );

  const onNodeContextMenu = useCallback(
    (event: MouseEvent | React.MouseEvent, node: Node) => {
      const ctxMenu = (window as any).__editorContextMenu;
      if (ctxMenu) {
        ctxMenu.handleNodeContextMenu(event, node);
      }
    },
    [],
  );

  const edgeTypes = useMemo(() => ({ smart: SmartEdge }), []);

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        defaultEdgeOptions={{ type: "smart" }}
        onInit={onInit}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onPaneContextMenu={onPaneContextMenu}
        onNodeContextMenu={onNodeContextMenu}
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
        {hasManualTrigger && (
          <Panel position="bottom-center">
            <ExecuteWorkflowButton workflowId={workflowId} />
          </Panel>
        )}
      </ReactFlow>
      <EditorContextMenu />
    </div>
  );
};
