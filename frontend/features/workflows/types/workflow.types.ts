// NodeType is now a plain string — types are dynamic, loaded from the backend registry.
// Constants are kept for backward compatibility in code that references specific node types.
export type NodeType = string;

export const BUILTIN_NODE_TYPES = {
  INITIAL: "INITIAL",
  MANUAL_TRIGGER: "MANUAL_TRIGGER",
  WEBHOOK_TRIGGER: "WEBHOOK_TRIGGER",
  HTTP_REQUEST: "HTTP_REQUEST",
  GOOGLE_FORM_TRIGGER: "GOOGLE_FORM_TRIGGER",
  GEMINI: "GEMINI",
  DISCORD: "DISCORD",
  SLACK: "SLACK",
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
  output_connections?: WorkflowConnection[];
  input_connections?: WorkflowConnection[];
  created_at: string;
  updated_at: string;
}

export interface Workflow {
  id: string;
  name: string;
  user_id: number;
  nodes?: WorkflowNode[];
  connections?: WorkflowConnection[];
  created_at: string;
  updated_at: string;
}

export interface Pagination {
  current_page: number;
  total_pages: number;
  total_items: number;
  limit: number;
}

export interface WorkflowListResponse {
  workflows: Workflow[];
  pagination: Pagination;
}

export interface CreateWorkflowInput {
  name: string;
}

export interface UpdateWorkflowInput {
  name: string;
}
