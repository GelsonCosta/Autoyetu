package whatsapp

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Delete Media Action
// -----------------------------------------------------------------------------

func GetDeleteMediaDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_DELETE_MEDIA",
		DisplayName:    "WhatsApp: Delete Media",
		Description:    "Exclui permanentemente um arquivo de mídia previamente enviado para o WhatsApp Cloud API.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_media",
		Tags:           []string{"whatsapp", "media", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Media ID",
				Name:        "mediaId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 192847291829102 ou {{ $json.media_id }}",
				Description: "ID único da mídia a eliminar.",
			},
			VariableNameProperty("deleteMedia"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Delete Media Action
// -----------------------------------------------------------------------------

func ExecuteDeleteMedia(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	mediaID, _ := template.Render(getString(params.Data, "mediaId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteMedia")

	if mediaID == "" {
		return nil, fmt.Errorf("mediaId é obrigatório")
	}

	respBytes, err := whatsappRequest(ctx, token, "DELETE", fmt.Sprintf("/%s", mediaID), nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
