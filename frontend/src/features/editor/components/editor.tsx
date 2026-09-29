"use client";

import "@xyflow/react/dist/style.css";
import { useSuspenseWorkflow } from "@/features/workflows/hooks/use-workflows";
import { Loader2Icon, AlertCircleIcon, Undo2Icon, Redo2Icon, LayoutGridIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import {
  editorAtom,
  nodesAtom,
  edgesAtom,
  editorModeAtom,
  nodeRunMetricsAtom,
  workflowRunSummaryAtom,
} from "../store/atoms";
import { useCanvasHistory } from "../hooks/use-canvas-history";
import { applyAutoLayout } from "../utils/auto-layout";
import { CanvasSearchBar } from "./canvas-search-bar";
import {
  type Node,
  type NodeChange,
  type EdgeChange,
  type Connection,
  type Edge,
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
  canvasNodeTypeKey,
  defaultNodeTypes,
  mapWorkflowNodesToReactFlowNodes,
  mapWorkflowConnectionsToReactFlowEdges,
  getEdgeLabelConfig,
} from "@/features/editor/config/node-types";
import { AddNodeButton } from "./add-new-node";
import { NodeType } from "@/features/workflows/types/workflow.types";
import { ExecuteWorkflowButton } from "./execute-workflow-button";
import { useWorkflowWebSocket } from "../hooks/use-workflow-websocket";
import { useExecutionRunReport } from "../hooks/use-execution-run-report";
import { useKeyboardShortcuts } from "../hooks/use-keyboard-shortcuts";
import { WorkflowImportExport } from "./workflow-import-export";
import { EditorContextMenu } from "./editor-context-menu";
import { AgentExecutionConsole } from "./agent-execution-console";
import { AIAssistantButton } from "./ai-assistant/ai-assistant-button";
import { AIAssistantDrawer } from "./ai-assistant/ai-assistant-drawer";
import { agentConsoleStateAtom } from "../store/atoms";
import { useNodeDescriptors, findDescriptor } from "../hooks/use-node-descriptors";
import { generateUniqueVariableName } from "../utils/naming";
import { applyCollapsedView, isAgentUsedAsTool } from "../utils/collapsed-view";
import { toast } from "sonner";
import { cn } from "@/lib/utils";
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
  const setNodeRunMetrics = useSetAtom(nodeRunMetricsAtom);
  const setWorkflowRunSummary = useSetAtom(workflowRunSummaryAtom);
  const [nodes, setNodes] = useAtom(nodesAtom);
  const [edges, setEdges] = useAtom(edgesAtom);
  const editorMode = useAtomValue(editorModeAtom);
  const isEditingAllowed = editorMode === "EDIT_MODE";

  const history = useCanvasHistory();
  const consoleState = useAtomValue(agentConsoleStateAtom);
  const isBottomConsoleOpen = consoleState.open && !consoleState.minimized && consoleState.mode === "bottom";

  useWorkflowWebSocket();
  useExecutionRunReport();
  useKeyboardShortcuts(workflowId, history);

  // Build nodeTypes dynamically from descriptors, with fallback for deleted/custom canvas nodes.
  // Keyed on the set of node types rather than on the nodes themselves: the registry only depends on
  // which types exist, and React Flow re-renders the whole canvas when this object's identity
  // changes — which, keyed on `nodes`, meant every drag re-rendered every node.
  const canvasTypes = useMemo(() => canvasNodeTypeKey(nodes), [nodes]);
  const nodeTypes = useMemo(() => {
    return buildNodeTypes(descriptors || [], canvasTypes ? canvasTypes.split("|") : []);
  }, [descriptors, canvasTypes]);

  const loadedWorkflowIdRef = useRef<string | null>(null);

  useEffect(() => {
    if (!workflow || !descriptors || descriptors.length === 0) return;

    // Apenas carrega os nós do backend se mudarmos de workflow (ou primeira carga após descriptors carregados)
    if (loadedWorkflowIdRef.current !== workflow.id) {
      loadedWorkflowIdRef.current = workflow.id;
      setNodes(mapWorkflowNodesToReactFlowNodes(workflow.nodes));
      setEdges(
        mapWorkflowConnectionsToReactFlowEdges(
          workflow.connections,
          workflow.nodes,
        ),
      );
      // The run facts are keyed by node id, which is unique per workflow, so none of them would
      // match here — but the run bar counts them, and would report the previous workflow's run.
      setNodeRunMetrics({});
      setWorkflowRunSummary(null);
    }
  }, [workflow, descriptors, setNodes, setEdges, setNodeRunMetrics, setWorkflowRunSummary]);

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
  const isValidConnection = useCallback(
    (connection: Connection | Edge) => {
      if (connection.source === connection.target) return false;

      const sourceNode = nodes.find((n) => n.id === connection.source);
      const targetNode = nodes.find((n) => n.id === connection.target);

      const isSourceMCP =
        sourceNode?.type?.startsWith("AI_TOOL_MCP_") ||
        sourceNode?.data?.isMCPTool === true;

      const isTargetMCP =
        targetNode?.type?.startsWith("AI_TOOL_MCP_") ||
        targetNode?.data?.isMCPTool === true;

      const isAgentLike = (t?: string) => t === "AI_AGENT";

      // A specialist is a tool of another agent: it is invoked through that link and holds no place
      // in the main flow. Its main sockets are hidden for exactly this reason, and the rule is
      // enforced here too so a dragged or reconnected edge cannot slip past the missing handle.
      const isSubAgent = (node?: Node) =>
        !!node && isAgentUsedAsTool(node.id, edges);
      if (isSubAgent(sourceNode) && connection.sourceHandle === "main") return false;
      if (isSubAgent(targetNode) && connection.targetHandle === "main") return false;

      // The same invariant, from the other side: an agent that already holds a place in the flow
      // cannot become a tool of another agent, or it would keep main edges it can no longer show.
      const isToolLink =
        isAgentLike(sourceNode?.type) &&
        (connection.targetHandle === "tools" || connection.targetHandle === "tool");
      const holdsPlaceInFlow = (nodeId?: string) =>
        !!nodeId &&
        edges.some(
          (e) =>
            (e.source === nodeId && (e.sourceHandle === "main" || !e.sourceHandle)) ||
            (e.target === nodeId && (e.targetHandle === "main" || !e.targetHandle)),
        );
      if (isToolLink && holdsPlaceInFlow(connection.source)) return false;

      // MCP Tools are strictly exclusive to the AI Agent node's tools socket
      if (isSourceMCP) {
        if (
          !isAgentLike(targetNode?.type) ||
          (connection.targetHandle !== "tools" && connection.targetHandle !== "tool")
        ) {
          return false;
        }
      }

      if (isTargetMCP) {
        if (
          !isAgentLike(sourceNode?.type) ||
          (connection.sourceHandle !== "tools" && connection.sourceHandle !== "tool")
        ) {
          return false;
        }
      }

      // 1:1 relationship: model and memory can have at most 1 connection
      const isTargetSingle = connection.targetHandle === "model" || connection.targetHandle === "memory";
      const isSourceSingle = connection.sourceHandle === "model" || connection.sourceHandle === "memory";

      if (isTargetSingle) {
        const hasExisting = edges.some(
          (e) =>
            e.target === connection.target &&
            e.targetHandle === connection.targetHandle &&
            e.id !== (connection as Edge).id,
        );
        if (hasExisting) return false;
      }

      if (isSourceSingle) {
        const hasExisting = edges.some(
          (e) =>
            e.source === connection.source &&
            e.sourceHandle === connection.sourceHandle &&
            e.id !== (connection as Edge).id,
        );
        if (hasExisting) return false;
      }

      return true;
    },
    [edges, nodes],
  );

  const onConnect = useCallback(
    (params: Connection) => {
      if (!isEditingAllowed) return;
      setEdges((edgesSnapshot) => {
        // Enforce 1:1 relationship for model and memory handles by replacing any prior edge
        let cleanedEdges = edgesSnapshot;
        if (params.targetHandle === "model" || params.targetHandle === "memory") {
          cleanedEdges = cleanedEdges.filter(
            (e) => !(e.target === params.target && e.targetHandle === params.targetHandle),
          );
        }
        if (params.sourceHandle === "model" || params.sourceHandle === "memory") {
          cleanedEdges = cleanedEdges.filter(
            (e) => !(e.source === params.source && e.sourceHandle === params.sourceHandle),
          );
        }

        const edgeStyleConfig = getEdgeLabelConfig(params.sourceHandle);
        const edgeParam = {
          ...params,
          type: "smart",
          ...edgeStyleConfig,
        };
        return addEdge(edgeParam, cleanedEdges);
      });
    },
    [setEdges, isEditingAllowed],
  );

  const onConnectEnd = useCallback(
    (event: MouseEvent | TouchEvent, connectionState: any) => {
      if (!isEditingAllowed) return;
      if (!connectionState?.isValid && connectionState?.fromNode) {
        const clientX =
          "clientX" in event
            ? event.clientX
            : (event as TouchEvent).touches?.[0]?.clientX || 0;
        const clientY =
          "clientY" in event
            ? event.clientY
            : (event as TouchEvent).touches?.[0]?.clientY || 0;

        (window as any).__editorQuickAddNode?.({
          sourceNodeId: connectionState.fromNode.id,
          sourceHandle: connectionState.fromHandle?.id || "main",
          clientX,
          clientY,
        });
      }
    },
    [isEditingAllowed],
  );

  const handleRunAutoLayout = useCallback(() => {
    if (!isEditingAllowed || nodes.length === 0) return;
    const newNodes = applyAutoLayout(nodes, edges, {
      horizontalSpacing: 190,
      verticalSpacing: 100,
    });
    setNodes(newNodes);
    toast.success("Workflow auto-organizado!");
    setTimeout(() => {
      editor?.fitView({ duration: 400, padding: 0.2 });
    }, 50);
  }, [nodes, edges, isEditingAllowed, setNodes, editor]);

  useEffect(() => {
    const onAutoLayoutEvent = () => handleRunAutoLayout();
    window.addEventListener("editor:auto-layout", onAutoLayoutEvent);
    return () => window.removeEventListener("editor:auto-layout", onAutoLayoutEvent);
  }, [handleRunAutoLayout]);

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
        // "label" is the node's name. Writing it under "name" collided with the provider fields
        // several integrations declare with that key, and the saved node ended up named after one.
        label: descriptor.displayName,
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

  const onPaneClick = useCallback(() => {
    (window as any).__editorContextMenu?.handleClose?.();
  }, []);

  const onNodeClick = useCallback(() => {
    (window as any).__editorContextMenu?.handleClose?.();
  }, []);

  const onEdgeClick = useCallback(() => {
    (window as any).__editorContextMenu?.handleClose?.();
  }, []);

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

  // Collapsed agents fold their own wiring away. The nodes and edges stay in the canvas — they are
  // only flagged as hidden — so saving, exporting and running are unaffected either way.
  const collapsedCanvas = useMemo(
    () => applyCollapsedView(nodesWithWarnings, edges),
    [nodesWithWarnings, edges],
  );

  if (isDescriptorsLoading || !descriptors || descriptors.length === 0) {
    return <EditorLoading />;
  }

  return (
    <div className="w-full h-full flex-1 relative bg-slate-50/80 dark:bg-slate-950/80">
      <ReactFlow
        nodes={collapsedCanvas.nodes}
        edges={collapsedCanvas.edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        defaultEdgeOptions={{ type: "smart" }}
        onInit={onInit}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onConnectEnd={onConnectEnd}
        isValidConnection={isValidConnection}
        onDragOver={onDragOver}
        onDrop={onDrop}
        onPaneClick={onPaneClick}
        onNodeClick={onNodeClick}
        onEdgeClick={onEdgeClick}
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
        <Panel position="top-left" className="m-3">
          <div className="flex items-center gap-1 bg-background/95 backdrop-blur-xs border border-border/80 p-1 rounded-lg shadow-xs">
            <Button
              variant="ghost"
              size="icon"
              className="h-7 w-7 text-muted-foreground hover:text-foreground disabled:opacity-40"
              disabled={!history.canUndo || !isEditingAllowed}
              onClick={history.undo}
              title="Desfazer (Ctrl+Z)"
            >
              <Undo2Icon className="w-3.5 h-3.5" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              className="h-7 w-7 text-muted-foreground hover:text-foreground disabled:opacity-40"
              disabled={!history.canRedo || !isEditingAllowed}
              onClick={history.redo}
              title="Refazer (Ctrl+Y)"
            >
              <Redo2Icon className="w-3.5 h-3.5" />
            </Button>
            <div className="h-4 w-px bg-border/60 mx-0.5" />
            <Button
              variant="ghost"
              size="icon"
              className="h-7 w-7 text-muted-foreground hover:text-foreground disabled:opacity-40"
              disabled={!isEditingAllowed || nodes.length === 0}
              onClick={handleRunAutoLayout}
              title="Organizar Workflow Automaticamente (Shift+Alt+F)"
            >
              <LayoutGridIcon className="w-3.5 h-3.5 text-primary" />
            </Button>
          </div>
        </Panel>
        <Panel position="top-right">
          <div className="flex items-center gap-2">
            <AIAssistantButton workflowId={workflowId} />
            <WorkflowImportExport workflowId={workflowId} />
            <AddNodeButton />
          </div>
        </Panel>
        {hasTrigger && (
          <Panel
            position="bottom-center"
            className={cn(
              "transition-all duration-200",
              isBottomConsoleOpen ? "mb-74" : ""
            )}
          >
            <ExecuteWorkflowButton workflowId={workflowId} />
          </Panel>
        )}
      </ReactFlow>
      <CanvasSearchBar />
      <EditorContextMenu />
      <AgentExecutionConsole />
      <AIAssistantDrawer workflowId={workflowId} />
    </div>
  );
};
