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

export interface NodeStreamingData {
  text: string;
  thought?: string;
  toolCalls?: Array<{
    name: string;
    args?: any;
    result?: any;
  }>;
  isStreaming: boolean;
  timestamp?: number;
}

/** Per-node streaming data (tokens, thoughts, tools) from running executions */
export const nodeStreamingStateAtom = atom<Record<string, NodeStreamingData>>({});

