import { atom } from "jotai";
import { Node, Edge } from "@xyflow/react";
import type { NodeStatus } from "@/components/node-status-indicator";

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

/**
 * What each node did in the current run: how long it took, whether it failed and why.
 *
 * This lives outside the node's own `data` on purpose. Node data is written through `setNodes`,
 * which gives every consumer of the nodes array a new array to consider; the run facts change on
 * every node transition and would drag the whole canvas along with them. The one exception is the
 * error message, which the node's settings panel reads from `data.error` — that one is written
 * there directly, and only when a node actually fails.
 */
export interface NodeRunMetric {
  status: NodeStatus;
  /** Client clock at the moment the node started, used to tick while it runs. */
  startedAt?: number;
  /** Authoritative once the node (or its log) reports it. */
  durationMs?: number;
  error?: string;
  /** Attempt in progress, from the node-retry events. */
  retry?: number;
  /** How many times this node has run — loops run the same node repeatedly. */
  runs: number;
}

export const nodeRunMetricsAtom = atom<Record<string, NodeRunMetric>>({});

export interface WorkflowRunSummary {
  executionId: string;
  status: "running" | "success" | "failed" | "paused";
  startedAt: number;
  /** Total run time; filled by the terminal event once the run ends. */
  durationMs?: number;
}

/**
 * The run in progress or just finished, or null when there is nothing to report.
 *
 * Counts and the failure list are deliberately not stored here: they are derived from
 * `nodeRunMetricsAtom` and the canvas nodes, so the two can never disagree.
 */
export const workflowRunSummaryAtom = atom<WorkflowRunSummary | null>(null);

/**
 * Asks a node to open its own settings panel.
 *
 * The panel's open state is local to each node component, so nothing outside the node can open it.
 * The run bar sets this when the user clicks a failure chip, and the node clears it once it has
 * opened — a one-shot handoff rather than shared state.
 */
export const pendingNodeOpenAtom = atom<string | null>(null);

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
// summary: o que a ferramenta está a fazer, escrito na abertura da chamada.
// result:  o desfecho, escrito no fecho. São coisas diferentes e a linha mostra as duas — o
//          desfecho sozinho dizia "concluído" sem dizer de quê.
export const aiAssistantToolActivityAtom = atom<
  { tool: string; status: string; summary: string; result?: string }[]
>([]);


