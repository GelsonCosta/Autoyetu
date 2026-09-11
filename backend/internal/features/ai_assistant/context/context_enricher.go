package context

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"gorm.io/gorm"
)

type ContextEnricher struct {
	db              *gorm.DB
	catalogProvider domain.ICatalogProvider
}

var _ domain.IContextEnricher = (*ContextEnricher)(nil)

func NewContextEnricher(db *gorm.DB, catalogProvider domain.ICatalogProvider) *ContextEnricher {
	return &ContextEnricher{
		db:              db,
		catalogProvider: catalogProvider,
	}
}

// GetWorkspaceCredentials retrieves sanitized credential summaries for a workspace
func (ce *ContextEnricher) GetWorkspaceCredentials(ctx context.Context, workspaceID string) ([]domain.WorkspaceCredentialSummary, error) {
	if ce.db == nil || workspaceID == "" {
		return []domain.WorkspaceCredentialSummary{}, nil
	}

	var creds []model.Credential
	if err := ce.db.WithContext(ctx).
		Select("id, name, type, provider, created_at").
		Where("workspace_id = ?", workspaceID).
		Find(&creds).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch workspace credentials: %w", err)
	}

	summaries := make([]domain.WorkspaceCredentialSummary, len(creds))
	for i, c := range creds {
		summaries[i] = domain.WorkspaceCredentialSummary{
			ID:        c.ID,
			Name:      c.Name,
			Type:      c.Type,
			Provider:  c.Provider,
			CreatedAt: c.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}
	return summaries, nil
}

// BuildEnrichedContext dynamically retrieves relevant nodes, property schemas, credentials, and canvas state
func (ce *ContextEnricher) BuildEnrichedContext(ctx context.Context, req domain.AssistantChatRequest) (*domain.EnrichedContext, error) {
	// 1. Retrieve dynamically filtered relevant catalog
	catalogSummary, selectedDescriptors, err := ce.catalogProvider.GetRelevantCatalog(req.WorkspaceID, req.Prompt)
	if err != nil || len(selectedDescriptors) == 0 {
		catalogSummary, _ = ce.catalogProvider.GetSummarizedCatalog(req.WorkspaceID)
		selectedDescriptors = node_definition.GetGlobalRegistryDescriptors(req.WorkspaceID)
	}

	// 2. Workspace Credentials
	creds, err := ce.GetWorkspaceCredentials(ctx, req.WorkspaceID)
	if err != nil {
		creds = []domain.WorkspaceCredentialSummary{}
	}

	var credsBuilder strings.Builder
	if len(creds) == 0 {
		credsBuilder.WriteString("No credentials configured in this workspace. If external services (Slack, Google, Notion, etc.) are used, add the node normally and remind the user to configure credentials in settings.\n")
	} else {
		credsBuilder.WriteString("Credentials available in the user's workspace:\n")
		for _, c := range creds {
			prov := c.Provider
			if prov == "" {
				prov = c.Type
			}
			credsBuilder.WriteString(fmt.Sprintf("- Name: \"%s\" | Type: %s | Provider: %s | ID: %s\n", c.Name, c.Type, prov, c.ID))
		}
		credsBuilder.WriteString("\nIMPORTANT: When creating nodes requiring credentials matching the list above, ALWAYS populate 'data.credentialId' with the exact matching credential ID.\n")
	}

	// 3. Node property schemas for selected relevant nodes only
	nodeSchemas := ce.buildNodePropertySchemasForDescriptors(selectedDescriptors)

	// 4. Current canvas state
	var canvasBuilder strings.Builder
	if len(req.CurrentNodes) == 0 {
		canvasBuilder.WriteString("The editor canvas is currently empty. Design a complete workflow from scratch.\n")
	} else {
		canvasBuilder.WriteString(fmt.Sprintf("The editor canvas currently contains %d node(s) and %d connection(s):\n", len(req.CurrentNodes), len(req.CurrentEdges)))
		for _, n := range req.CurrentNodes {
			canvasBuilder.WriteString(fmt.Sprintf("- Node ID: %s | Type: %s | Name: %s\n", n.ID, n.Type, n.Name))
		}
		for _, e := range req.CurrentEdges {
			canvasBuilder.WriteString(fmt.Sprintf("- Connection: %s (%s) -> %s (%s)\n", e.Source, e.SourceHandle, e.Target, e.TargetHandle))
		}
		canvasBuilder.WriteString("If modifying or expanding an existing workflow, preserve existing nodes coherently.\n")
	}

	return &domain.EnrichedContext{
		CatalogSummary:       catalogSummary,
		CredentialsSummary:   credsBuilder.String(),
		AvailableCredentials: creds,
		NodePropertySchemas:  nodeSchemas,
		CurrentCanvasState:   canvasBuilder.String(),
	}, nil
}

// buildNodePropertySchemasForDescriptors generates compact schemas for selected relevant descriptors only
func (ce *ContextEnricher) buildNodePropertySchemasForDescriptors(descriptors []node_definition.NodeDescriptor) string {
	var sb strings.Builder
	sb.WriteString("### FUNCTIONAL NODE PROPERTY SCHEMAS (Populate 'data' with these keys):\n\n")

	for _, d := range descriptors {
		if d.ComingSoon {
			continue
		}

		var importantProps []string
		for _, p := range d.Properties {
			if p.Name == "variableName" || p.Name == "aiDescription" {
				continue
			}
			optStr := ""
			if p.Type == "options" && len(p.Options) > 0 {
				opts := make([]string, 0, len(p.Options))
				for _, o := range p.Options {
					opts = append(opts, fmt.Sprintf("%v", o.Value))
				}
				optStr = fmt.Sprintf(" [%s]", strings.Join(opts, "|"))
			}

			reqMark := ""
			if p.Required {
				reqMark = " (REQUIRED)"
			}

			defVal := ""
			if p.Default != nil {
				defBytes, _ := json.Marshal(p.Default)
				defVal = fmt.Sprintf(" default=%s", string(defBytes))
			}

			importantProps = append(importantProps, fmt.Sprintf("%s (%s%s%s%s)", p.Name, p.Type, optStr, reqMark, defVal))
		}

		var credTypes []string
		for _, c := range d.Credentials {
			credTypes = append(credTypes, c.Name)
		}

		if len(importantProps) > 0 || len(credTypes) > 0 {
			sb.WriteString(fmt.Sprintf("- **%s** (`%s`):\n", d.DisplayName, d.Type))
			if len(credTypes) > 0 {
				sb.WriteString(fmt.Sprintf("  * Accepted credentials: [%s]\n", strings.Join(credTypes, ", ")))
			}
			if len(importantProps) > 0 {
				sb.WriteString(fmt.Sprintf("  * 'data' fields: %s\n", strings.Join(importantProps, "; ")))
			}
		}
	}

	return sb.String()
}
