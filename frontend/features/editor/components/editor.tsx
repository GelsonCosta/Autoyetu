"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon } from "lucide-react";
import { useCallback, useState, useEffect } from "react";
import {
  type Node,
  type Edge,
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
  Position,
} from "@xyflow/react";
import {
  nodeTypes,
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
} from "@/features/editor/config/node-types";
import { AddNodeButton } from "./add-new-node";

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

  const [nodes, setNodes] = useState<Node[]>(() =>
    mapWorkflowNodesToReactFlowNodes(workflow?.nodes),
  );
  const [edges, setEdges] = useState<Edge[]>(() =>
    mapWorkflowConnectionsToReactFlowEdges(workflow?.connections),
  );

  useEffect(() => {
    setNodes(mapWorkflowNodesToReactFlowNodes(workflow?.nodes));
    setEdges(mapWorkflowConnectionsToReactFlowEdges(workflow?.connections));
  }, [workflow?.nodes, workflow?.connections]);

  const onNodesChange = useCallback(
    (changes: NodeChange[]) =>
      setNodes((nodesSnapshot) => applyNodeChanges(changes, nodesSnapshot)),
    [],
  );
  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) =>
      setEdges((edgesSnapshot) => applyEdgeChanges(changes, edgesSnapshot)),
    [],
  );
  const onConnect = useCallback(
    (params: Connection) =>
      setEdges((edgesSnapshot) => addEdge(params, edgesSnapshot)),
    [],
  );

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        fitView
        proOptions={{ hideAttribution: true }}
      >
        <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
        <Controls />
        <MiniMap />
        <Panel position="top-right">
          <AddNodeButton />
        </Panel>
      </ReactFlow>
    </div>
  );
};
