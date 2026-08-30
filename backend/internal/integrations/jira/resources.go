package jira

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Jira in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("jira_projects", fetchProjects)
	node_definition.RegisterResourceFetcher("jira_issue_types", fetchIssueTypes)
	node_definition.RegisterResourceFetcher("jira_priorities", fetchPriorities)
	node_definition.RegisterResourceFetcher("jira_statuses", fetchStatuses)
}

func getJiraAuthFromFetcher(db *gorm.DB, cred *model.Credential, params map[string]any) (*jiraAuth, error) {
	execParams := orchestrator.ExecutorParams{
		DB:      db,
		Data:    params,
		Context: make(map[string]any),
	}
	if cred != nil {
		execParams.Data["credentialId"] = cred.ID
	}
	return resolveJiraAuth(execParams)
}

// fetchProjects fetches accessible projects from Jira Cloud
func fetchProjects(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getJiraAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := jiraRequest(ctx, auth, "GET", "/project", nil, nil)
	if err != nil {
		return nil, err
	}

	var projects []struct {
		ID   string `json:"id"`
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(respBytes, &projects); err != nil {
		return nil, fmt.Errorf("erro ao processar projetos do Jira: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(projects))
	for _, p := range projects {
		options = append(options, node_definition.OptionValue{
			Name:        fmt.Sprintf("%s (%s)", p.Name, p.Key),
			Value:       p.Key,
			Description: fmt.Sprintf("Project Key: %s", p.Key),
		})
	}

	return options, nil
}

// fetchIssueTypes fetches issue types available in a project or globally
func fetchIssueTypes(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getJiraAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := jiraRequest(ctx, auth, "GET", "/issuetype", nil, nil)
	if err != nil {
		return nil, err
	}

	var issueTypes []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Subtask     bool   `json:"subtask"`
	}
	if err := json.Unmarshal(respBytes, &issueTypes); err != nil {
		return nil, fmt.Errorf("erro ao processar tipos de issue do Jira: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(issueTypes))
	for _, it := range issueTypes {
		desc := it.Description
		if it.Subtask {
			desc = "[Sub-tarefa] " + desc
		}
		options = append(options, node_definition.OptionValue{
			Name:        it.Name,
			Value:       it.Name,
			Description: desc,
		})
	}

	return options, nil
}

// fetchPriorities fetches priorities available in Jira
func fetchPriorities(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getJiraAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := jiraRequest(ctx, auth, "GET", "/priority", nil, nil)
	if err != nil {
		return nil, err
	}

	var priorities []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(respBytes, &priorities); err != nil {
		return nil, fmt.Errorf("erro ao processar prioridades do Jira: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(priorities))
	for _, pr := range priorities {
		options = append(options, node_definition.OptionValue{
			Name:  pr.Name,
			Value: pr.Name,
		})
	}

	return options, nil
}

// fetchStatuses fetches global workflow statuses in Jira
func fetchStatuses(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	auth, err := getJiraAuthFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := jiraRequest(ctx, auth, "GET", "/status", nil, nil)
	if err != nil {
		return nil, err
	}

	var statuses []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(respBytes, &statuses); err != nil {
		return nil, fmt.Errorf("erro ao processar status do Jira: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(statuses))
	for _, s := range statuses {
		options = append(options, node_definition.OptionValue{
			Name:        s.Name,
			Value:       s.Name,
			Description: s.Description,
		})
	}

	return options, nil
}
