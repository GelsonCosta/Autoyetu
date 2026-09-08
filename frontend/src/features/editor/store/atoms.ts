import { atom } from "jotai";
import { Node, Edge } from "@xyflow/react";

export interface EditorInstance {
  getNodes: () => Node[];
  getEdges: () => Edge[];
  screenToFlowPosition?: (position: { x: number; y: number }) => { x: number; y: number };
  [key: string]: any;
}

export const editorAtom = atom<EditorInstance | null>(null);
export const nodesAtom = atom<Node[]>([]);
export const edgesAtom = atom<Edge[]>([]);

export type EditorMode = "EDIT_MODE" | "EXECUTION_MODE" | "READ_ONLY_MODE" | "WEBHOOK_LISTENING";

export const editorModeAtom = atom<EditorMode>("EDIT_MODE");
export const activeExecutionIdAtom = atom<string | null>(null);

/** Per-node I/O data from the last execution, keyed by nodeId */
export const nodeIODataAtom = atom<
  Record<string, { input: any; output: any }>
>({});

export interface ToolCallTrace {
  id?: string;
  name: string;
  tool?: string;
  iteration?: number;
  args?: any;
  result?: any;
  durationMs?: number;
  duration?: string;
  success?: boolean;
  error?: string;
  status?: "running" | "success" | "error";
  timestamp?: number;
}

export interface NodeStreamingData {
  text: string;
  thought?: string;
  toolCalls?: ToolCallTrace[];
  isStreaming: boolean;
  timestamp?: number;
  totalTokens?: number;
}

/** Per-node streaming data (tokens, thoughts, tools) from running executions */
export const nodeStreamingStateAtom = atom<Record<string, NodeStreamingData>>({});

export interface AgentConsoleState {
  open: boolean;
  minimized: boolean;
  mode: "bottom" | "side";
  activeTab: "thought" | "tools" | "output";
  activeNodeId?: string | null;
}

export const agentConsoleStateAtom = atom<AgentConsoleState>({
  open: false,
  minimized: false,
  mode: "bottom",
  activeTab: "thought",
  activeNodeId: null,
});

