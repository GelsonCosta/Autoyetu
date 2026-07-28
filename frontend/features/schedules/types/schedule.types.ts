export interface ScheduledWorkflow {
  id: string;
  workflow_id: string;
  cron_expr: string;
  enabled: boolean;
  last_run: string | null;
  next_run: string | null;
  created_at: string;
  updated_at: string;
  workflow?: {
    id: string;
    name: string;
  };
}

export interface ScheduleListResponse {
  schedules: ScheduledWorkflow[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}
