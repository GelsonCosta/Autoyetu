package orchestrator

// WorkflowError permite que os executores retornem um erro que contém
// dados de contexto (payload) para serem injetados na rota de erro.
type WorkflowError struct {
	Message string
	Output  WorkflowContext
}

func (e *WorkflowError) Error() string {
	return e.Message
}
