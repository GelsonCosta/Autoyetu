package executors

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

type HttpRequestData struct {
	Endpoint     string `json:"endpoint"`
	Method       string `json:"method"`
	Body         string `json:"body"`
	VariableName string `json:"variableName"`
	CredentialID string `json:"credentialId"`
}

func HTTPRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	dataBytes, err := json.Marshal(params.Data)
	if err != nil {
		return nil, fmt.Errorf("falha ao converter data do node: %w", err)
	}

	var data HttpRequestData
	if err := json.Unmarshal(dataBytes, &data); err != nil {
		return nil, fmt.Errorf("configuração do HTTP Request inválida: %w", err)
	}

	if data.Endpoint == "" {
		return nil, fmt.Errorf("endpoint é obrigatório")
	}
	if data.VariableName == "" {
		data.VariableName = "httpRequest"
	}

	// Render endpoint template
	endpoint, err := template.Render(data.Endpoint, params.Context)
	if err != nil {
		return nil, fmt.Errorf("falha ao renderizar template do endpoint: %w", err)
	}

	method := strings.ToUpper(data.Method)
	if method == "" {
		method = "GET"
	}

	var bodyReader io.Reader
	if method == "POST" || method == "PUT" || method == "PATCH" {
		if data.Body != "" {
			renderedBody, err := template.Render(data.Body, params.Context)
			if err != nil {
				return nil, fmt.Errorf("falha ao renderizar body: %w", err)
			}
			bodyReader = bytes.NewBufferString(renderedBody)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição HTTP: %w", err)
	}

	if method == "POST" || method == "PUT" || method == "PATCH" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Decrypt and attach credential if supplied
	if data.CredentialID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.Where("id = ? AND user_id = ?", data.CredentialID, params.UserID).First(&cred).Error; err == nil {
			decryptedValue, err := encryption.Decrypt(cred.Value)
			if err == nil {
				req.Header.Set("Authorization", "Bearer "+decryptedValue)
			}
		}
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao executar requisição HTTP: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler corpo da resposta HTTP: %w", err)
	}

	var responseData any
	if err := json.Unmarshal(respBody, &responseData); err != nil {
		responseData = string(respBody)
	}

	result := map[string]any{
		"httpResponse": map[string]any{
			"status":     resp.StatusCode,
			"statusText": resp.Status,
			"data":       responseData,
		},
	}

	newContext := make(orchestrator.WorkflowContext)
	for k, v := range params.Context {
		newContext[k] = v
	}
	newContext[data.VariableName] = result

	return newContext, nil
}
