package google_drive

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Google Drive in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("google_drive_files", fetchFiles)
	node_definition.RegisterResourceFetcher("google_drive_folders", fetchFolders)
	node_definition.RegisterResourceFetcher("google_drive_shared_drives", fetchSharedDrives)
}

// fetchFiles fetches non-folder files from Google Drive
func fetchFiles(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	queryParams := url.Values{}
	queryParams.Set("q", "mimeType != 'application/vnd.google-apps.folder' and trashed = false")
	queryParams.Set("fields", "files(id, name, mimeType)")
	queryParams.Set("pageSize", "100")
	queryParams.Set("orderBy", "modifiedTime desc")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var driveResp struct {
		Files []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			MimeType string `json:"mimeType"`
		} `json:"files"`
	}
	if err := json.Unmarshal(respBytes, &driveResp); err != nil {
		return nil, fmt.Errorf("erro ao processar ficheiros do Drive: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(driveResp.Files))
	for _, f := range driveResp.Files {
		options = append(options, node_definition.OptionValue{
			Name:        f.Name,
			Value:       f.ID,
			Description: f.MimeType,
		})
	}

	return options, nil
}

// fetchFolders fetches folders from Google Drive
func fetchFolders(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	queryParams := url.Values{}
	queryParams.Set("q", "mimeType = 'application/vnd.google-apps.folder' and trashed = false")
	queryParams.Set("fields", "files(id, name)")
	queryParams.Set("pageSize", "100")
	queryParams.Set("orderBy", "name")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var driveResp struct {
		Files []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"files"`
	}
	if err := json.Unmarshal(respBytes, &driveResp); err != nil {
		return nil, fmt.Errorf("erro ao processar pastas do Drive: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(driveResp.Files)+1)
	// Option for Root folder
	options = append(options, node_definition.OptionValue{
		Name:        "Root (Meu Drive)",
		Value:       "root",
		Description: "Pasta principal do Google Drive",
	})

	for _, f := range driveResp.Files {
		options = append(options, node_definition.OptionValue{
			Name:  f.Name,
			Value: f.ID,
		})
	}

	return options, nil
}

// fetchSharedDrives fetches shared drives from Google Drive
func fetchSharedDrives(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	queryParams := url.Values{}
	queryParams.Set("pageSize", "100")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/drives", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var drivesResp struct {
		Drives []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"drives"`
	}
	if err := json.Unmarshal(respBytes, &drivesResp); err != nil {
		return nil, fmt.Errorf("erro ao processar drives partilhados: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(drivesResp.Drives))
	for _, d := range drivesResp.Drives {
		options = append(options, node_definition.OptionValue{
			Name:  d.Name,
			Value: d.ID,
		})
	}

	return options, nil
}
