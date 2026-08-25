package orchestrator

// Node execution step statuses
const (
	NodeStatusInitial   = "initial"
	NodeStatusLoading   = "loading"
	NodeStatusRunning   = "running"
	NodeStatusSuccess   = "success"
	NodeStatusError     = "error"
	NodeStatusPaused    = "paused"
	NodeStatusCompleted = "completed"
)

// Standard Port Types
const (
	PortMain        = "main"
	PortError       = "error"
	PortAIModel     = "ai_languageModel"
	PortAITool      = "ai_tool"
	PortAIMemory    = "ai_memory"
	PortAIEmbedding = "ai_embedding"
	PortAIDocument  = "ai_document"
	PortAIVector    = "ai_vector"
)

// Workflow Execution Modes
const (
	ModeSequential = "sequential"
	ModeSingle     = "single"
	ModeTest       = "test"
	ModeProduction = "production"
)

// Persistence Modes
const (
	PersistencePostgres = "postgres"
	PersistenceInMemory = "in_memory"
	PersistenceRedis    = "redis"
)
