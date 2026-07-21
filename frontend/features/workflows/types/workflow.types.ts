export interface Workflow {
  id: string;
  name: string;
  user_id: number;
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
