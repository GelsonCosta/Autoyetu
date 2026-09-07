// NodeType is now a plain string — types are dynamic, loaded from the backend registry.
// Constants are kept for backward compatibility in code that references specific node types.
export type NodeType = string;

export const BUILTIN_NODE_TYPES = {
  INITIAL: "INITIAL",
  MANUAL_TRIGGER: "MANUAL_TRIGGER",
  WEBHOOK_TRIGGER: "WEBHOOK_TRIGGER",
  POLLING_TRIGGER: "POLLING_TRIGGER",
  CRON_TRIGGER: "CRON_TRIGGER",
  CHAT_TRIGGER: "CHAT_TRIGGER",
  HTTP_REQUEST: "HTTP_REQUEST",
  GOOGLE_FORM_TRIGGER: "GOOGLE_FORM_TRIGGER",
  GEMINI: "GEMINI",
  DISCORD: "DISCORD",
  SLACK: "SLACK",
  CALL_WORKFLOW: "CALL_WORKFLOW",
  WAIT_APPROVAL: "WAIT_APPROVAL",
  WAIT: "WAIT",
  EDIT_FIELDS: "EDIT_FIELDS",
  FILTER: "FILTER",
  AGGREGATE: "AGGREGATE",
  SORT: "SORT",
  LIMIT: "LIMIT",
  REMOVE_DUPLICATES: "REMOVE_DUPLICATES",
  DATE_TIME: "DATE_TIME",
} as const;

// Re-export as "NodeType" object for backward compat with code using NodeType.MANUAL_TRIGGER etc.
// eslint-disable-next-line @typescript-eslint/no-redeclare
export const NodeType = BUILTIN_NODE_TYPES;

export interface Position {
  x: number;
  y: number;
}

export interface WorkflowConnection {
  id: string;
  workflow_id: string;
  from_node_id: string;
  from_node?: WorkflowNode;
  to_node_id: string;
  to_node?: WorkflowNode;
  from_output: string;
  to_input: string;
  version?: number;
  created_at: string;
  updated_at: string;
}

export interface WorkflowNode {
  id: string;
  workflow_id: string;
  name: string;
  type: NodeType;
  position?: Position;
  position_x?: number;
  position_y?: number;
  data: Record<string, any>;
  credential_id?: string | null;
  version?: number;
  output_connections?: WorkflowConnection[];
  input_connections?: WorkflowConnection[];
  created_at: string;
  updated_at: string;
}

export interface Workflow {
  id: string;
  name: string;
  user_id: number;
  workspace_id?: string;
  folder_id?: string | null;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
  webhook_secret?: string;
  active_version: number;
  draft_version: number;
  created_at: string;
  updated_at: string;
}

export interface WorkflowListResponse {
  workflows: Workflow[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
  folder_paths?: Record<string, string>;
}

export interface CreateWorkflowInput {
  name: string;
  folder_id?: string | null;
}

export interface UpdateWorkflowInput {
  name?: string;
  folder_id?: string | null;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
}

export interface WorkflowVersion {
  id: string;
  workflow_id: string;
  version: number;
  author_id: number;
  message: string;
  snapshot: WorkflowSnapshot;
  created_at: string;
}

export interface WorkflowSnapshot {
  nodes: WorkflowNode[];
  connections: WorkflowConnection[];
}
