package banzami

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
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
	// A chave de API da Banzami determina o ambiente: bz_test_... -> sandbox, bz_live_... -> produção.
	banzamiSandboxKeyPrefix = "bz_test_"
	banzamiLiveKeyPrefix    = "bz_live_"

	banzamiSandboxBaseURL = "https://sandbox-api.banzami.com"
	banzamiLiveBaseURL    = "https://api.banzami.com"

	// banzamiAPIPrefix é acrescentado pelo cliente a qualquer base URL configurada.
	banzamiAPIPrefix = "/v1"

	banzamiIconDefault = "https://banzami.com/favicon.ico"
)

var banzamiHTTPClient = &http.Client{
	Timeout: 45 * time.Second,
}

// CredentialProperty é o seletor padrão da credencial Banzami (chave de API).
// A chave define o ambiente automaticamente pelo prefixo: bz_test_... aponta para
// https://sandbox-api.banzami.com e bz_live_... aponta para https://api.banzami.com.
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Credencial Banzami",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial com a chave de API da Banzami. O ambiente é escolhido pelo prefixo da chave: bz_test_... usa o sandbox (sandbox-api.banzami.com) e bz_live_... usa a produção (api.banzami.com).",
}

// BaseURLProperty permite sobrepor a URL base derivada da chave (sandbox próprio, proxy ou testes).
var BaseURLProperty = node_definition.NodeProperty{
	DisplayName: "Base URL da API",
	Name:        "baseUrl",
	Type:        "string",
	Placeholder: banzamiSandboxBaseURL,
	Description: "Opcional. Deixe vazio para usar o ambiente indicado pelo prefixo da chave. O cliente acrescenta o prefixo /v1.",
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

// parseParamAmount devolve o valor em Kwanzas do parâmetro e se ele foi informado.
func parseParamAmount(data map[string]any, key string, ctx orchestrator.WorkflowContext) (float64, bool) {
	val, exists := data[key]
	if !exists || val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, false
		}
		rendered, _ := template.Render(v, ctx)
		rendered = strings.TrimSpace(rendered)
		if rendered == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(rendered, 64)
		if err != nil {
			return 0, false
		}
		return f, true
	}
	return 0, false
}

// kwanzasToCents converte um valor em Kwanzas (AOA) para a unidade menor usada pela Banzami.
//
// ATENÇÃO — esta é a fonte de erro número um da integração: a API da Banzami recebe
// montantes em unidades menores (cêntimos), ou seja 1 Kz = 100 cêntimos. A interface do
// nó recebe SEMPRE Kwanzas e a conversão é feita aqui. Exemplo: 15000 Kz -> 1500000.
// Enviar Kwanzas directamente debitaria 100x menos do que o pretendido.
func kwanzasToCents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

// centsToKwanzas faz a operação inversa, para apresentar valores nas respostas.
func centsToKwanzas(cents int64) float64 {
	return float64(cents) / 100
}

// banzamiEnvironmentForKey devolve o ambiente e a URL base implícitos no prefixo da chave.
// Chaves sem prefixo reconhecido são tratadas como sandbox.
func banzamiEnvironmentForKey(apiKey string) (environment, baseURL string) {
	switch {
	case strings.HasPrefix(apiKey, banzamiLiveKeyPrefix):
		return "live", banzamiLiveBaseURL
	case strings.HasPrefix(apiKey, banzamiSandboxKeyPrefix):
		return "sandbox", banzamiSandboxBaseURL
	default:
		return "sandbox", banzamiSandboxBaseURL
	}
}

type banzamiConfig struct {
	APIKey  string
	Env     string
	BaseURL string // já inclui o prefixo /v1
}

// resolveBanzamiConfig resolve a chave de API, o ambiente (pelo prefixo) e a URL base final.
func resolveBanzamiConfig(params orchestrator.ExecutorParams) (*banzamiConfig, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("chave de API da Banzami não encontrada na credencial selecionada (esperado bz_test_... ou bz_live_...)")
	}

	env, baseURL := banzamiEnvironmentForKey(apiKey)

	if override := parseParamString(params.Data, "baseUrl", params.Context, ""); override != "" {
		baseURL = override
	}

	cfg := &banzamiConfig{
		APIKey:  apiKey,
		Env:     env,
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
	}

	// O cliente acrescenta sempre o prefixo /v1 (sem duplicar quando já vem na URL).
	if !strings.HasSuffix(cfg.BaseURL, banzamiAPIPrefix) {
		cfg.BaseURL += banzamiAPIPrefix
	}

	return cfg, nil
}

// resolveApiKey obtém a chave de API da Banzami a partir dos parâmetros diretos ou da credencial.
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
						for _, field := range []string{"apiKey", "key", "token", "secretKey", "api_key"} {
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

// buildIdempotencyKey gera uma chave de idempotência estável a partir do pedido:
// a mesma operação com os mesmos dados produz sempre a mesma chave, pelo que uma
// repetição (retry) do mesmo nó não cria transações duplicadas na Banzami.
func buildIdempotencyKey(operation string, parts ...string) string {
	h := sha256.New()
	h.Write([]byte(operation))
	for _, p := range parts {
		h.Write([]byte("|"))
		h.Write([]byte(p))
	}
	return "auteu-" + hex.EncodeToString(h.Sum(nil))[:40]
}

// banzamiRequest executa um pedido autenticado à API da Banzami.
// Todos os POSTs levam o cabeçalho Idempotency-Key.
func banzamiRequest(ctx context.Context, cfg *banzamiConfig, method, path string, queryParams url.Values, bodyPayload any, idempotencyKey string) ([]byte, int, error) {
	fullURL := strings.TrimRight(cfg.BaseURL, "/") + path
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
		return nil, 0, fmt.Errorf("falha ao criar requisição para a Banzami: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-Integration/1.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if method == http.MethodPost && idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := banzamiHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("chamada à API da Banzami falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da Banzami: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("erro da API Banzami (%d): %s", resp.StatusCode, string(respBytes))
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

// extractTransactionID lê o identificador da transação de várias formas possíveis da resposta.
func extractTransactionID(raw map[string]any) string {
	for _, field := range []string{"id", "transactionId", "transaction_id", "reference"} {
		if v, ok := raw[field].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// extractAmountCents lê o montante (em cêntimos) devolvido pela API, quando presente.
func extractAmountCents(raw map[string]any) (int64, bool) {
	for _, field := range []string{"amount", "amountCents", "amount_cents"} {
		if v, ok := raw[field]; ok {
			switch n := v.(type) {
			case float64:
				return int64(math.Round(n)), true
			case int:
				return int64(n), true
			case int64:
				return n, true
			}
		}
	}
	return 0, false
}
