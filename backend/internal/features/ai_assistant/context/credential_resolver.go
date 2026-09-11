package context

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"gorm.io/gorm"
)

type CredentialResolver struct {
	db *gorm.DB
}

var _ domain.ICredentialResolver = (*CredentialResolver)(nil)

func NewCredentialResolver(db *gorm.DB) *CredentialResolver {
	return &CredentialResolver{
		db: db,
	}
}

// ResolveAndBindCredentials scans all generated nodes and auto-binds valid workspace credentials when missing
func (cr *CredentialResolver) ResolveAndBindCredentials(
	ctx context.Context,
	workspaceID string,
	graph *domain.GeneratedWorkflowGraph,
) ([]string, error) {
	if graph == nil || len(graph.Nodes) == 0 {
		return nil, nil
	}

	warnings := make([]string, 0)

	var workspaceCreds []model.Credential
	if workspaceID != "" && cr.db != nil {
		_ = cr.db.WithContext(ctx).
			Where("workspace_id = ?", workspaceID).
			Find(&workspaceCreds).Error
	}

	// Index credentials by type and provider
	credsByType := make(map[string][]model.Credential)
	for _, c := range workspaceCreds {
		normType := strings.ToLower(strings.TrimSpace(c.Type))
		credsByType[normType] = append(credsByType[normType], c)

		if c.Provider != "" {
			normProv := strings.ToLower(strings.TrimSpace(c.Provider))
			if normProv != normType {
				credsByType[normProv] = append(credsByType[normProv], c)
			}
		}
	}

	for i := range graph.Nodes {
		node := &graph.Nodes[i]
		if node.Data == nil {
			node.Data = make(map[string]any)
		}

		desc, exists := node_definition.GetGlobalDescriptor(node.Type)
		if !exists {
			continue
		}

		if len(desc.Credentials) == 0 {
			continue
		}

		// Check if credentialId is already present
		existingCredID, hasCred := node.Data["credentialId"].(string)
		if hasCred && existingCredID != "" {
			// Verify if the credential exists in the workspace
			valid := false
			for _, c := range workspaceCreds {
				if c.ID == existingCredID {
					valid = true
					break
				}
			}
			if !valid && len(workspaceCreds) > 0 {
				warnings = append(warnings, fmt.Sprintf("Nó '%s': a credencial sugerida pela IA ('%s') não foi encontrada no workspace.", node.Name, existingCredID))
			}
			continue
		}

		// Try to resolve matching credential
		resolved := false
		for _, credRef := range desc.Credentials {
			targetType := strings.ToLower(strings.TrimSpace(credRef.Name))

			// Check direct match or loose prefix match
			matched := findMatchingCredential(credsByType, targetType)
			if matched != nil {
				node.Data["credentialId"] = matched.ID
				resolved = true
				break
			}
		}

		if !resolved {
			firstReq := desc.Credentials[0]
			warnings = append(warnings, fmt.Sprintf("Nó '%s' (%s) precisa de credencial do tipo '%s'. Nenhuma credencial compatível encontrada no seu workspace.", node.Name, desc.DisplayName, firstReq.Name))
		}
	}

	graph.Warnings = append(graph.Warnings, warnings...)
	return warnings, nil
}

func findMatchingCredential(credsByType map[string][]model.Credential, targetType string) *model.Credential {
	if list, ok := credsByType[targetType]; ok && len(list) > 0 {
		return &list[0]
	}

	// Loose matching: e.g. "google_sheets" matches "google", "slack" matches "slack_oauth"
	for k, list := range credsByType {
		if strings.Contains(k, targetType) || strings.Contains(targetType, k) {
			if len(list) > 0 {
				return &list[0]
			}
		}
	}
	return nil
}
