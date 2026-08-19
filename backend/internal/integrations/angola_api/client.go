package angola_api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	json "github.com/goccy/go-json"
)

const (
	defaultAngolaAPIBaseURL = "https://angolaapi.onrender.com/api/v1"
	angolaIconDefault       = "https://flagcdn.com/ao.svg"
)

var angolaHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
}

// VariableNameProperty creates a standard Variable Name property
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

// OptionalBaseURLProperty allows configuring custom/self-hosted Angola API instance
var OptionalBaseURLProperty = node_definition.NodeProperty{
	DisplayName: "API Base URL",
	Name:        "baseUrl",
	Type:        "string",
	Default:     defaultAngolaAPIBaseURL,
	Placeholder: defaultAngolaAPIBaseURL,
	Description: "URL base da Angola API (deixe o padrão ou informe seu próprio servidor).",
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok && v != "" {
		return v
	}
	return def
}

// angolaAPIRequest executes an HTTP request to the Angola API endpoint
func angolaAPIRequest(ctx context.Context, baseURL, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	if baseURL == "" {
		baseURL = defaultAngolaAPIBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	fullURL := baseURL + path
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
		return nil, 0, fmt.Errorf("falha ao criar requisição para Angola API: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-Integration/1.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := angolaHTTPClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da Angola API: %w", err)
	}

	return respBytes, resp.StatusCode, nil
}

// Mapeamento oficial de códigos de província presentes no Bilhete de Identidade (BI)
var provinceCodeMap = map[string]string{
	"BO": "Bengo",
	"BG": "Benguela",
	"BI": "Bié",
	"CA": "Cabinda",
	"CC": "Cuando Cubango",
	"CN": "Cuanza Norte",
	"CS": "Cuanza Sul",
	"CU": "Cunene",
	"HA": "Huambo",
	"LA": "Luanda",
	"LN": "Lunda Norte",
	"LS": "Lunda Sul",
	"MA": "Malanje",
	"MO": "Moxico",
	"NA": "Namibe",
	"UE": "Uíge",
	"ZA": "Zaire",
}

// Helper para validar formato de BI angolano (ex: 007261942LA048)
var biRegex = regexp.MustCompile(`^(\d{9})([A-Za-z]{2})(\d{3})$`)

// Helper para validar telefone de Angola (+244 ou 9 dígitos começando com 9)
var phoneRegex = regexp.MustCompile(`^(?:\+?244)?(9\d{8})$`)

// Helper para validar passaporte angolano (ex: N1234567)
var passportRegex = regexp.MustCompile(`^[A-Za-z]\d{7}$`)
