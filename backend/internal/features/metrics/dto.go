package metrics

type AdminMetricsResponse struct {
	Role                string  `json:"role"`
	Workers             int     `json:"workers"`
	QueueUsed           int     `json:"queue_used"`
	QueueSize           int     `json:"queue_size"`
	QueueWaiting        int64   `json:"queue_waiting"`
	QueueProcessing     int64   `json:"queue_processing"`
	QueueTotal          int64   `json:"queue_total"`
	ExecutionsPerSecond float64 `json:"executions_per_sec"`
	LoadPercentage      float64 `json:"load_percentage"`
	LoadPerWorker       float64 `json:"load_per_worker"`
	TotalUsers          int64   `json:"total_users"`
	TotalWorkflows      int64   `json:"total_workflows"`
	TotalExecutions     int64   `json:"total_executions"`
	NodesExecuted       int64   `json:"nodes_executed"`
	WorkflowsExecuted   int64   `json:"workflows_executed"`
}

type UserMetricsResponse struct {
	Role                string  `json:"role"`
	UserWorkflows       int64   `json:"user_workflows"`
	UserExecutions      int64   `json:"user_executions"`
	SuccessExecutions   int64   `json:"success_executions"`
	FailedExecutions    int64   `json:"failed_executions"`
	QueueWaiting        int64   `json:"queue_waiting"`
	QueueProcessing     int64   `json:"queue_processing"`
	QueueTotal          int64   `json:"queue_total"`
	ExecutionsPerSecond float64 `json:"executions_per_sec"`
	Workers             int     `json:"workers"`
	LoadPercentage      float64 `json:"load_percentage,omitempty"`
}
