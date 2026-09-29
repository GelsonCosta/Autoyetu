package google_gmail

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registra os carregadores dinâmicos do Gmail no Registry global
func RegisterResources() {
	node_definition.RegisterResourceFetcher("gmail_labels", fetchGmailLabels)
	node_definition.RegisterResourceFetcher("gmail_drafts", fetchGmailDrafts)
}

// fetchGmailLabels busca todas as labels (pastas) do usuário no Gmail
func fetchGmailLabels(ctx context.Context, db *gorm.DB, credential *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, credential)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token OAuth2: %w", err)
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/labels", nil, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Labels []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, err
	}

	options := make([]node_definition.OptionValue, 0, len(result.Labels))
	for _, label := range result.Labels {
		options = append(options, node_definition.OptionValue{
			Name:  label.Name,
			Value: label.ID,
		})
	}

	return options, nil
}

// fetchGmailDrafts busca os rascunhos (Drafts) do usuário no Gmail
func fetchGmailDrafts(ctx context.Context, db *gorm.DB, credential *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, credential)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token OAuth2: %w", err)
	}

	// Limita a 50 rascunhos para não sobrecarregar o dropdown
	q := url.Values{"maxResults": []string{strconv.Itoa(50)}}

	respBytes, _, err := gmailRequest(ctx, token, "GET", "/drafts", q, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Drafts []struct {
			ID      string `json:"id"`
			Message struct {
				ID       string `json:"id"`
				ThreadID string `json:"threadId"`
			} `json:"message"`
		} `json:"drafts"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, err
	}

	options := make([]node_definition.OptionValue, 0, len(result.Drafts))
	for i, draft := range result.Drafts {
		// Como a API de /drafts não retorna o Subject diretamente na listagem básica, usamos um nome amigável com índice e ID
		shortID := draft.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		name := fmt.Sprintf("Rascunho %d (ID: %s...)", i+1, shortID)
		options = append(options, node_definition.OptionValue{
			Name:  name,
			Value: draft.ID,
		})
	}

	return options, nil
}
