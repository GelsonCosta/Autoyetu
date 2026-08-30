package trello

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. TRELLO CREATE LIST ===

func GetCreateListDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_CREATE_LIST",
		DisplayName:    "Trello - Criar Lista / Coluna",
		Description:    "Cria uma nova coluna ou lista em um quadro do Trello.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_lists",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BoardProperty,
			{
				DisplayName: "Nome da Lista",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Em Revisão ou {{ $json.list_name }}",
				Description: "Título da nova lista/coluna.",
			},
			{
				DisplayName: "Posição no Quadro",
				Name:        "pos",
				Type:        "options",
				Default:     "bottom",
				Options: []node_definition.OptionValue{
					{Name: "No final (bottom)", Value: "bottom"},
					{Name: "No início (top)", Value: "top"},
				},
				Description: "Posição da coluna no quadro.",
			},
			VariableNameProperty("trelloCreateList"),
		},
	}
}

func ExecuteCreateList(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	boardIDRaw, _ := params.Data["boardId"].(string)
	boardID, _ := template.Render(boardIDRaw, params.Context)
	boardID = strings.TrimSpace(boardID)

	nameRaw, _ := params.Data["name"].(string)
	name, _ := template.Render(nameRaw, params.Context)
	name = strings.TrimSpace(name)

	if boardID == "" || name == "" {
		return nil, fmt.Errorf("boardId e name são obrigatórios")
	}

	pos, _ := params.Data["pos"].(string)
	if pos == "" {
		pos = "bottom"
	}

	queryParams := url.Values{}
	queryParams.Set("name", name)
	queryParams.Set("pos", pos)

	endpoint := fmt.Sprintf("/boards/%s/lists", boardID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "POST", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloCreateList"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. TRELLO ARCHIVE LIST ===

func GetArchiveListDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_ARCHIVE_LIST",
		DisplayName:    "Trello - Arquivar Lista",
		Description:    "Arquiva ou desarquiva uma lista / coluna inteira no Trello.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_lists",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID da Lista (List ID)",
				Name:        "listId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60b... ou {{ $json.id }}",
				Description: "ID único da lista a ser arquivada.",
			},
			{
				DisplayName: "Arquivar? (closed)",
				Name:        "closed",
				Type:        "boolean",
				Default:     true,
				Description: "true para arquivar ou false para desarquivar.",
			},
			VariableNameProperty("trelloArchiveList"),
		},
	}
}

func ExecuteArchiveList(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	listIDRaw, _ := params.Data["listId"].(string)
	listID, _ := template.Render(listIDRaw, params.Context)
	listID = strings.TrimSpace(listID)
	if listID == "" {
		return nil, fmt.Errorf("listId é obrigatório")
	}

	closed := true
	if c, ok := params.Data["closed"].(bool); ok {
		closed = c
	}

	queryParams := url.Values{}
	queryParams.Set("value", fmt.Sprintf("%t", closed))

	endpoint := fmt.Sprintf("/lists/%s/closed", listID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "PUT", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloArchiveList"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
