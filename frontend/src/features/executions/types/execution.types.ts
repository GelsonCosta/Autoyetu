export interface Execution {
  id: string;
  workflow_id: string;
  user_id: number;
  status: "QUEUED" | "RUNNING" | "PAUSED" | "RETRYING" | "SUCCESS" | "FAILED" | "CANCELLED";
  error?: string | null;
  output?: any;
  started_at: string;
  completed_at?: string | null;
  duration_ms?: number;
  created_at: string;
  updated_at: string;
  
  // Human-in-the-loop fields
  paused_node_id?: string | null;
  resume_approved?: boolean;
  
  // Sub-workflow fields
  parent_execution_id?: string | null;
  parent_workflow_id?: string | null;
  parent_node_id?: string | null;
  child_execution_id?: string | null;
  
  workflow?: {
    id: string;
    name: string;
  };
}

export interface ExecutionLog {
  id: string;
  execution_id: string;
  node_id: string;
  node_type: string;
  node_name: string;
  step_order: number;
  status: "pending" | "running" | "success" | "error" | "skipped";
  level: "INFO" | "WARN" | "ERROR" | "SUCCESS";
  message: string;
  duration_ms?: number;
  details?: any;
  retry_count?: number;
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
}

export interface ExecutionListResponse {
  executions: Execution[];
  page?: number;
  limit?: number;
  total?: number;
  totalPages?: number;
}
