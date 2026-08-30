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

// === 1. TRELLO CREATE CARD ===

func GetCreateCardDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_CREATE_CARD",
		DisplayName:    "Trello - Criar Cartão",
		Description:    "Cria um novo cartão (card) em uma lista do quadro do Trello.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BoardProperty,
			ListProperty,
			{
				DisplayName: "Título do Cartão (Name)",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Revisar contrato ou {{ $json.task_name }}",
				Description: "Título do novo cartão.",
			},
			{
				DisplayName: "Descrição (Description)",
				Name:        "desc",
				Type:        "string",
				Required:    false,
				Placeholder: "Detalhes do cartão...",
				Description: "Descrição em Markdown do cartão.",
			},
			{
				DisplayName: "Posição na Lista (Pos)",
				Name:        "pos",
				Type:        "options",
				Default:     "bottom",
				Options: []node_definition.OptionValue{
					{Name: "No final da lista (bottom)", Value: "bottom"},
					{Name: "No topo da lista (top)", Value: "top"},
				},
				Description: "Onde o cartão será inserido na lista.",
			},
			{
				DisplayName: "Data de Entrega (Due Date - ISO)",
				Name:        "due",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: 2026-12-31T18:00:00.000Z",
				Description: "Prazo para conclusão da tarefa.",
			},
			VariableNameProperty("trelloCreateCard"),
		},
	}
}

func ExecuteCreateCard(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	listIDRaw, _ := params.Data["listId"].(string)
	listID, _ := template.Render(listIDRaw, params.Context)
	listID = strings.TrimSpace(listID)

	nameRaw, _ := params.Data["name"].(string)
	name, _ := template.Render(nameRaw, params.Context)
	name = strings.TrimSpace(name)

	if listID == "" || name == "" {
		return nil, fmt.Errorf("listId e name são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("idList", listID)
	queryParams.Set("name", name)

	if descRaw, ok := params.Data["desc"].(string); ok && strings.TrimSpace(descRaw) != "" {
		desc, _ := template.Render(descRaw, params.Context)
		if desc != "" {
			queryParams.Set("desc", desc)
		}
	}

	pos, _ := params.Data["pos"].(string)
	if pos == "" {
		pos = "bottom"
	}
	queryParams.Set("pos", pos)

	if dueRaw, ok := params.Data["due"].(string); ok && strings.TrimSpace(dueRaw) != "" {
		due, _ := template.Render(dueRaw, params.Context)
		if due != "" {
			queryParams.Set("due", strings.TrimSpace(due))
		}
	}

	respBytes, statusCode, err := trelloRequest(ctx, auth, "POST", "/cards", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloCreateCard"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. TRELLO UPDATE CARD ===

func GetUpdateCardDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_UPDATE_CARD",
		DisplayName:    "Trello - Atualizar Cartão",
		Description:    "Atualiza título, descrição ou prazo de um cartão no Trello por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Cartão (Card ID)",
				Name:        "cardId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60a... ou {{ $json.id }}",
				Description: "ID único do cartão a ser atualizado.",
			},
			{
				DisplayName: "Novo Título (Opcional)",
				Name:        "name",
				Type:        "string",
				Required:    false,
				Placeholder: "Novo título...",
				Description: "Novo nome do cartão.",
			},
			{
				DisplayName: "Nova Descrição (Opcional)",
				Name:        "desc",
				Type:        "string",
				Required:    false,
				Placeholder: "Nova descrição...",
				Description: "Novo texto do cartão.",
			},
			{
				DisplayName: "Concluído? (dueComplete)",
				Name:        "dueComplete",
				Type:        "boolean",
				Required:    false,
				Description: "Marca a data de entrega como concluída.",
			},
			VariableNameProperty("trelloUpdateCard"),
		},
	}
}

func ExecuteUpdateCard(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	cardIDRaw, _ := params.Data["cardId"].(string)
	cardID, _ := template.Render(cardIDRaw, params.Context)
	cardID = strings.TrimSpace(cardID)
	if cardID == "" {
		return nil, fmt.Errorf("cardId é obrigatório")
	}

	queryParams := url.Values{}

	if nameRaw, ok := params.Data["name"].(string); ok && strings.TrimSpace(nameRaw) != "" {
		name, _ := template.Render(nameRaw, params.Context)
		if name != "" {
			queryParams.Set("name", strings.TrimSpace(name))
		}
	}

	if descRaw, ok := params.Data["desc"].(string); ok && strings.TrimSpace(descRaw) != "" {
		desc, _ := template.Render(descRaw, params.Context)
		if desc != "" {
			queryParams.Set("desc", desc)
		}
	}

	if dueComp, ok := params.Data["dueComplete"].(bool); ok {
		queryParams.Set("dueComplete", fmt.Sprintf("%t", dueComp))
	}

	endpoint := fmt.Sprintf("/cards/%s", cardID)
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
		varName = "trelloUpdateCard"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. TRELLO MOVE CARD ===

func GetMoveCardDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_MOVE_CARD",
		DisplayName:    "Trello - Mover Cartão de Lista",
		Description:    "Move um cartão existente para outra lista ou quadro.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Cartão (Card ID)",
				Name:        "cardId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60a... ou {{ $json.id }}",
				Description: "ID único do cartão a ser transferido.",
			},
			{
				DisplayName: "ID da Nova Lista (Destination List ID)",
				Name:        "idList",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60b... ou {{ $json.target_list_id }}",
				Description: "ID da lista de destino onde o cartão será movido.",
			},
			VariableNameProperty("trelloMoveCard"),
		},
	}
}

func ExecuteMoveCard(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	cardIDRaw, _ := params.Data["cardId"].(string)
	cardID, _ := template.Render(cardIDRaw, params.Context)
	cardID = strings.TrimSpace(cardID)

	targetListRaw, _ := params.Data["idList"].(string)
	targetListID, _ := template.Render(targetListRaw, params.Context)
	targetListID = strings.TrimSpace(targetListID)

	if cardID == "" || targetListID == "" {
		return nil, fmt.Errorf("cardId e idList são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("idList", targetListID)

	endpoint := fmt.Sprintf("/cards/%s", cardID)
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
		varName = "trelloMoveCard"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. TRELLO GET CARD ===

func GetGetCardDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_GET_CARD",
		DisplayName:    "Trello - Obter Cartão",
		Description:    "Obtém informações detalhadas de um cartão no Trello.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Cartão (Card ID)",
				Name:        "cardId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60a... ou {{ $json.id }}",
				Description: "ID único do cartão.",
			},
			VariableNameProperty("trelloGetCard"),
		},
	}
}

func ExecuteGetCard(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	cardIDRaw, _ := params.Data["cardId"].(string)
	cardID, _ := template.Render(cardIDRaw, params.Context)
	cardID = strings.TrimSpace(cardID)
	if cardID == "" {
		return nil, fmt.Errorf("cardId é obrigatório")
	}

	endpoint := fmt.Sprintf("/cards/%s", cardID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloGetCard"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 5. TRELLO DELETE CARD ===

func GetDeleteCardDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_DELETE_CARD",
		DisplayName:    "Trello - Excluir Cartão",
		Description:    "Exclui permanentemente um cartão do Trello por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Cartão (Card ID)",
				Name:        "cardId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60a... ou {{ $json.id }}",
				Description: "ID do cartão a ser deletado.",
			},
			VariableNameProperty("trelloDeleteCard"),
		},
	}
}

func ExecuteDeleteCard(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	cardIDRaw, _ := params.Data["cardId"].(string)
	cardID, _ := template.Render(cardIDRaw, params.Context)
	cardID = strings.TrimSpace(cardID)
	if cardID == "" {
		return nil, fmt.Errorf("cardId é obrigatório")
	}

	endpoint := fmt.Sprintf("/cards/%s", cardID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "DELETE", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{"success": true, "deleted_id": cardID}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloDeleteCard"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 6. TRELLO ADD COMMENT ===

func GetAddCommentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_ADD_COMMENT",
		DisplayName:    "Trello - Adicionar Comentário",
		Description:    "Adiciona um novo comentário em um cartão do Trello.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "trello",
		GroupID:        "trello_cards",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Cartão (Card ID)",
				Name:        "cardId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 60a... ou {{ $json.id }}",
				Description: "ID do cartão que receberá o comentário.",
			},
			{
				DisplayName: "Texto do Comentário",
				Name:        "text",
				Type:        "string",
				Required:    true,
				Placeholder: "Comentário ou atualização...",
				Description: "Conteúdo do comentário.",
			},
			VariableNameProperty("trelloAddComment"),
		},
	}
}

func ExecuteAddComment(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	cardIDRaw, _ := params.Data["cardId"].(string)
	cardID, _ := template.Render(cardIDRaw, params.Context)
	cardID = strings.TrimSpace(cardID)

	textRaw, _ := params.Data["text"].(string)
	text, _ := template.Render(textRaw, params.Context)
	text = strings.TrimSpace(text)

	if cardID == "" || text == "" {
		return nil, fmt.Errorf("cardId e text são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("text", text)

	endpoint := fmt.Sprintf("/cards/%s/actions/comments", cardID)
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
		varName = "trelloAddComment"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
