package esms

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

const (
	// defaultESMSBaseURL é a URL base do ambiente de produção da eSMS Africa.
	// Os caminhos (/v1/...) são acrescentados por cada nó.
	defaultESMSBaseURL = "https://api.esmsafrica.io"

	esmsIconDefault = "https://esmsafrica.io/favicon.ico"

	// esmsMaxBulkRecipients é o limite documentado de destinatários por pedido em massa.
	esmsMaxBulkRecipients = 1000
)

var esmsHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

// CredentialProperty é o seletor padrão da credencial eSMS Africa (chave de API).
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Credencial eSMS Africa",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial com a chave de API da eSMS Africa. A chave é enviada nos cabeçalhos X-API-Key e Authorization de cada pedido.",
}

// BaseURLProperty permite apontar os nós para um ambiente sandbox ou servidor próprio.
var BaseURLProperty = node_definition.NodeProperty{
	DisplayName: "Base URL da API",
	Name:        "baseUrl",
	Type:        "string",
	Default:     defaultESMSBaseURL,
	Placeholder: defaultESMSBaseURL,
	Description: "URL base da API eSMS Africa (os caminhos /v1/... são acrescentados automaticamente). Altere apenas para sandbox ou servidores próprios.",
}

// VariableNameProperty cria a propriedade padrão de Variable Name.
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Referencie o resultado deste nó em nós subsequentes: {{%s.data}}", defaultName),
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok && v != "" {
		return v
	}
	return def
}

// parseParamString lê um parâmetro, renderiza templates {{ ... }} e devolve o valor limpo.
func parseParamString(data map[string]any, key string, ctx orchestrator.WorkflowContext, def string) string {
	val, exists := data[key]
	if !exists || val == nil {
		return def
	}
	s, ok := val.(string)
	if !ok {
		s = fmt.Sprintf("%v", val)
	}
	rendered, _ := template.Render(s, ctx)
	return strings.TrimSpace(rendered)
}

// resolveApiKey obtém a chave de API da eSMS a partir dos parâmetros diretos ou da credencial.
func resolveApiKey(params orchestrator.ExecutorParams) string {
	if apiKey, ok := params.Data["apiKey"].(string); ok && apiKey != "" {
		return strings.TrimSpace(apiKey)
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				if decrypted, err := encryption.Decrypt(*cred.AccessToken); err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				if decrypted, err := encryption.Decrypt(cred.Value); err == nil {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, field := range []string{"apiKey", "key", "token", "api_key"} {
							if k, ok := credData[field].(string); ok && k != "" {
								return strings.TrimSpace(k)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}

	return ""
}

// resolveBaseURL devolve a base URL configurada no nó ou o padrão de produção.
func resolveBaseURL(params orchestrator.ExecutorParams) string {
	baseURL := parseParamString(params.Data, "baseUrl", params.Context, "")
	if baseURL == "" {
		baseURL = defaultESMSBaseURL
	}
	return strings.TrimRight(baseURL, "/")
}

// normalizeAngolaNumber converte qualquer variante local (923000000, 244923000000, 00244923000000)
// para o formato internacional +244, tal como exigido pela eSMS Africa.
func normalizeAngolaNumber(raw string) string {
	clean := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(raw))
	if clean == "" {
		return ""
	}
	if strings.HasPrefix(clean, "+") {
		return clean
	}
	if strings.HasPrefix(clean, "00") {
		return "+" + strings.TrimPrefix(clean, "00")
	}
	if strings.HasPrefix(clean, "244") {
		return "+" + clean
	}
	return "+244" + clean
}

// parseRecipientList aceita números separados por vírgula, ponto e vírgula ou quebra de linha.
func parseRecipientList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	})

	numbers := make([]string, 0, len(parts))
	for _, p := range parts {
		normalized := normalizeAngolaNumber(p)
		if normalized != "" && normalized != "+244" {
			numbers = append(numbers, normalized)
		}
	}
	return numbers
}

// esmsRequest executa um pedido HTTP autenticado à API eSMS Africa.
func esmsRequest(ctx context.Context, apiKey, baseURL, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	if baseURL == "" {
		baseURL = defaultESMSBaseURL
	}
	fullURL := strings.TrimRight(baseURL, "/") + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}

	var bodyReader io.Reader
	if bodyPayload != nil {
		switch v := bodyPayload.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição para a eSMS Africa: %w", err)
	}

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-Integration/1.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := esmsHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("chamada à API eSMS Africa falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da eSMS Africa: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("erro da API eSMS Africa (%d): %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, resp.StatusCode, nil
}

// decodeResponse decodifica o corpo JSON da resposta, caindo para o texto bruto quando não é JSON.
func decodeResponse(respBytes []byte, statusCode int) map[string]any {
	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil || respData == nil {
		return map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
		}
	}
	return respData
}

// mergeRaw copia campos devolvidos pela API que ainda não existam no resultado normalizado.
func mergeRaw(result, raw map[string]any) map[string]any {
	for k, v := range raw {
		if _, exists := result[k]; !exists {
			result[k] = v
		}
	}
	return result
}
