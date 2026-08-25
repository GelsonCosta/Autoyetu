package credential

type CreateCredentialRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=100"`
	Type  string `json:"type" binding:"required"`
	Value string `json:"value" binding:"required"`
}

type UpdateCredentialRequest struct {
	Name  *string `json:"name"`
	Value *string `json:"value"`
	Type  *string `json:"type"`
}

type CreateCredentialInput struct {
	Name        string
	Type        string
	Value       string
	WorkspaceID string
	UserID      uint
}

type UpdateCredentialInput struct {
	Name  *string
	Value *string
	Type  *string
}

type DeleteResult struct {
	Archived   bool
	UsageCount int64
}
