package trello

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Trello in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("trello_boards", fetchBoards)
	node_definition.RegisterResourceFetcher("trello_lists", fetchLists)
	node_definition.RegisterResourceFetcher("trello_labels", fetchLabels)
}

func getTrelloAuthFromFetcher(db *gorm.DB, cred *model.Credential, params map[string]any) (*trelloAuth, error) {
	execParams := orchestrator.ExecutorParams{
		DB:      db,
		Data:    params,
		Context: make(map[string]any),
	}
	if cred != nil {
		execParams.Data["credentialId"] = cred.ID
	}
	return resolveTrelloAuth(execParams)
}

// fetchBoards fetches boards accessible by the user
func fetchBoards(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getTrelloAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := trelloRequest(ctx, auth, "GET", "/members/me/boards", nil, nil)
	if err != nil {
		return nil, err
	}

	var boards []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Closed bool   `json:"closed"`
	}
	if err := json.Unmarshal(respBytes, &boards); err != nil {
		return nil, fmt.Errorf("erro ao processar quadros do Trello: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(boards))
	for _, b := range boards {
		if b.Closed {
			continue
		}
		options = append(options, node_definition.OptionValue{
			Name:        b.Name,
			Value:       b.ID,
			Description: fmt.Sprintf("Board ID: %s", b.ID),
		})
	}

	return options, nil
}

// fetchLists fetches lists in a specific board
func fetchLists(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getTrelloAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	boardID, _ := params["boardId"].(string)
	boardID = strings.TrimSpace(boardID)
	if boardID == "" {
		return []node_definition.OptionValue{}, nil
	}

	endpoint := fmt.Sprintf("/boards/%s/lists", boardID)
	respBytes, _, err := trelloRequest(ctx, auth, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var lists []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Closed bool   `json:"closed"`
	}
	if err := json.Unmarshal(respBytes, &lists); err != nil {
		return nil, fmt.Errorf("erro ao processar listas do Trello: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(lists))
	for _, l := range lists {
		if l.Closed {
			continue
		}
		options = append(options, node_definition.OptionValue{
			Name:        l.Name,
			Value:       l.ID,
			Description: fmt.Sprintf("List ID: %s", l.ID),
		})
	}

	return options, nil
}

// fetchLabels fetches labels in a board
func fetchLabels(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getTrelloAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	boardID, _ := params["boardId"].(string)
	boardID = strings.TrimSpace(boardID)
	if boardID == "" {
		return []node_definition.OptionValue{}, nil
	}

	endpoint := fmt.Sprintf("/boards/%s/labels", boardID)
	respBytes, _, err := trelloRequest(ctx, auth, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var labels []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.Unmarshal(respBytes, &labels); err != nil {
		return nil, fmt.Errorf("erro ao processar etiquetas do Trello: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(labels))
	for _, lb := range labels {
		displayName := lb.Name
		if displayName == "" {
			displayName = fmt.Sprintf("[%s]", lb.Color)
		}
		options = append(options, node_definition.OptionValue{
			Name:        displayName,
			Value:       lb.ID,
			Description: fmt.Sprintf("Color: %s", lb.Color),
		})
	}

	return options, nil
}
