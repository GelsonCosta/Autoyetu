export interface Execution {
  id: string;
  workflow_id: string;
  user_id: number;
  status: "QUEUED" | "RUNNING" | "PAUSED" | "RETRYING" | "SUCCESS" | "FAILED" | "CANCELLED";
  error?: string | null;
  output?: any;
  started_at: string;
  completed_at?: string | null;
  created_at: string;
  updated_at: string;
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
  level: "INFO" | "WARN" | "ERROR" | "DEBUG";
  message: string;
  details?: any;
  created_at: string;
}

export interface ExecutionListResponse {
  executions: Execution[];
  page?: number;
  limit?: number;
  total?: number;
  totalPages?: number;
}
