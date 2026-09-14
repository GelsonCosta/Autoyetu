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

export interface AIAssistantMessage {
  id: string;
  role: "user" | "assistant";
  content: string;
  thinking?: string;
  architectureType?: "deterministic" | "agentic" | "multi_agent";
  plan?: any;
  warnings?: string[];
  timestamp: number;
}

/**
 * Open state of the copilot, keyed by workflow id.
 *
 * A single boolean made the drawer open/closed state leak across workflows: leaving it open in one
 * workflow forced it open in every other one. Each workflow now remembers its own state, so opening
 * another workflow starts closed while returning to the previous one restores what it had.
 */
export const aiAssistantOpenByWorkflowAtom = atom<Record<string, boolean>>({});
export const aiAssistantMessagesAtom = atom<AIAssistantMessage[]>([]);
export const aiAssistantGeneratingAtom = atom<boolean>(false);
export const aiAssistantCurrentStageAtom = atom<string>("");
export const aiAssistantModelAtom = atom<string>("deepseek-flash");

// New streaming & review state atoms
export const aiAssistantThinkingAtom = atom<string>("");
export const aiAssistantStreamingTextAtom = atom<string>("");
export const aiAssistantPlanAtom = atom<any | null>(null);
export const aiAssistantWarningsAtom = atom<string[]>([]);
export const aiAssistantAutoApplyAtom = atom<boolean>(false);

/**
 * Opt-in, per conversation, for the copilot discovering documentation on its own.
 *
 * Reading a page the user linked does not need it; it is only about the copilot searching the web
 * by itself. Reset when another workflow is opened, like the rest of the thread.
 */
export const aiAssistantWebSearchAtom = atom<boolean>(false);
export const aiAssistantConversationIdAtom = atom<string | null>(null);
export const aiAssistantToolActivityAtom = atom<{ tool: string; status: string; summary: string }[]>([]);


