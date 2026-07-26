package executors

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// HTTPRequest executes an HTTP request based on the node's data configuration.
// Supports: all HTTP methods, custom headers, query parameters, multiple body formats,
// credential injection, timeout, redirect control, SSL skip, continue-on-fail, and more.
func HTTPRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	// ── Extract core fields ──────────────────────────────────
	method := strings.ToUpper(getStr(data, "method", "GET"))
	rawURL := getStr(data, "url", "")
	// Backward compat: also check "endpoint" key
	if rawURL == "" {
		rawURL = getStr(data, "endpoint", "")
	}
	if rawURL == "" {
		return nil, fmt.Errorf("URL is required")
	}

	variableName := getStr(data, "variableName", "httpRequest")

	// ── Render URL template ──────────────────────────────────
	renderedURL, err := template.Render(rawURL, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
	}

	log.Printf("[HTTP_REQUEST] Node: %s, Method: %s, Executing URL: %s", params.NodeID, method, renderedURL)

	// ── Query Parameters ─────────────────────────────────────
	sendQueryParams := getBool(data, "sendQueryParams")
	if sendQueryParams {
		parsedURL, err := url.Parse(renderedURL)
		if err != nil {
			return nil, fmt.Errorf("invalid URL: %w", err)
		}
		q := parsedURL.Query()
		if kvPairs := getKeyValuePairs(data, "queryParams"); len(kvPairs) > 0 {
			for _, kv := range kvPairs {
				renderedVal, _ := template.Render(kv.Value, params.Context)
				q.Set(kv.Key, renderedVal)
			}
		}
		parsedURL.RawQuery = q.Encode()
		renderedURL = parsedURL.String()
	}

	// ── Body ─────────────────────────────────────────────────
	var bodyReader io.Reader
	var finalRenderedBody string

	sendBody := getBool(data, "sendBody")
	contentType := getStr(data, "contentType", "json")

	if sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
		rawBody := getStr(data, "body", "")
		if rawBody != "" {
			renderedBody, err := template.Render(rawBody, params.Context)
			if err != nil {
				return nil, fmt.Errorf("failed to render body template: %w", err)
			}
			finalRenderedBody = renderedBody

			switch contentType {
			case "json":
				bodyReader = strings.NewReader(renderedBody)
			case "form-urlencoded":
				// Parse JSON-like body into form values
				formData := url.Values{}
				var formMap map[string]any
				if err := json.Unmarshal([]byte(renderedBody), &formMap); err == nil {
					for k, v := range formMap {
						formData.Set(k, fmt.Sprintf("%v", v))
					}
					bodyReader = strings.NewReader(formData.Encode())
				} else {
					bodyReader = strings.NewReader(renderedBody)
				}
			default: // "raw"
				bodyReader = strings.NewReader(renderedBody)
			}
		}
	} else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
		// Backward compat: check legacy "body" field without sendBody toggle
		legacyBody := getStr(data, "body", "")
		if legacyBody != "" {
			renderedBody, _ := template.Render(legacyBody, params.Context)
			finalRenderedBody = renderedBody
			bodyReader = strings.NewReader(renderedBody)
			contentType = "json"
		}
	}

	// ── Advanced Options ─────────────────────────────────────
	options := getMap(data, "options")
	timeout := time.Duration(getFloat(options, "timeout", 30000)) * time.Millisecond
	followRedirects := getBoolDefault(options, "followRedirects", true)
	maxRedirects := int(getFloat(options, "maxRedirects", 5))
	ignoreSslErrors := getBool(options, "ignoreSslErrors")
	responseFormat := getStr(options, "responseFormat", "autodetect")
	includeHeaders := getBool(options, "includeHeaders")
	continueOnFail := getBool(options, "continueOnFail")

	// ── Build Request ────────────────────────────────────────
	req, err := http.NewRequestWithContext(ctx, method, renderedURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Content-Type header
	if sendBody && bodyReader != nil {
		switch contentType {
		case "json":
			req.Header.Set("Content-Type", "application/json")
		case "form-urlencoded":
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	} else if method == "POST" || method == "PUT" || method == "PATCH" {
		// Legacy compat
		if bodyReader != nil {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	// Custom Headers
	sendHeaders := getBool(data, "sendHeaders")
	if sendHeaders {
		if kvPairs := getKeyValuePairs(data, "headers"); len(kvPairs) > 0 {
			for _, kv := range kvPairs {
				renderedVal, _ := template.Render(kv.Value, params.Context)
				req.Header.Set(kv.Key, renderedVal)
			}
		}
	}

	// ── Credential injection ─────────────────────────────────
	credentialID := getStr(data, "credentialId", "")
	if credentialID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.Where("id = ? AND user_id = ?", credentialID, params.UserID).First(&cred).Error; err == nil {
			decryptedValue, err := encryption.Decrypt(cred.Value)
			if err == nil {
				req.Header.Set("Authorization", "Bearer "+decryptedValue)
			}
		}
	}

	// ── HTTP Client with options ─────────────────────────────
	transport := &http.Transport{}
	if ignoreSslErrors {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}

	client := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}

	if !followRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	} else if maxRedirects > 0 {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
			}
			return nil
		}
	}

	// ── Execute Request ──────────────────────────────────────
	resp, err := client.Do(req)
	if err != nil {
		if continueOnFail {
			return buildErrorResult(params.Context, variableName, err), nil
		}
		return nil, fmt.Errorf("HTTP request failed (URL: %s): %w", renderedURL, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		if continueOnFail {
			return buildErrorResult(params.Context, variableName, err), nil
		}
		return nil, fmt.Errorf("failed to read response body from %s: %w", renderedURL, err)
	}

	// ── Parse Response ───────────────────────────────────────
	var responseData any
	switch responseFormat {
	case "json":
		if err := json.Unmarshal(respBody, &responseData); err != nil {
			responseData = string(respBody)
		}
	case "text":
		responseData = string(respBody)
	default: // "autodetect"
		if err := json.Unmarshal(respBody, &responseData); err != nil {
			responseData = string(respBody)
		}
	}

	// ── Build Output ─────────────────────────────────────────
	httpResponse := map[string]any{
		"status":     resp.StatusCode,
		"statusText": resp.Status,
		"data":       responseData,
	}

	if includeHeaders {
		headerMap := make(map[string]string)
		for k, v := range resp.Header {
			headerMap[k] = strings.Join(v, ", ")
		}
		httpResponse["headers"] = headerMap
	}

	// Check for non-2xx status codes with continueOnFail
	if resp.StatusCode >= 400 && continueOnFail {
		httpResponse["error"] = true
	} else if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody))
	}

	result := map[string]any{
		"httpResponse": httpResponse,
	}

	newContext := make(orchestrator.WorkflowContext)
	for k, v := range params.Context {
		newContext[k] = v
	}
	newContext[variableName] = result

	return newContext, nil
}

// ── Helper functions ─────────────────────────────────────────

type keyValuePair struct {
	Key   string
	Value string
}

func getStr(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getBoolDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func getFloat(m map[string]any, key string, fallback float64) float64 {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case json.Number:
			if f, err := n.Float64(); err == nil {
				return f
			}
		}
	}
	return fallback
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]any); ok {
			return subMap
		}
	}
	return nil
}

func getKeyValuePairs(m map[string]any, key string) []keyValuePair {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}

	var pairs []keyValuePair

	// Format 1: array of {key, value} objects
	if arr, ok := v.([]any); ok {
		for _, item := range arr {
			if obj, ok := item.(map[string]any); ok {
				k := getStr(obj, "key", "")
				val := getStr(obj, "value", "")
				if k != "" {
					pairs = append(pairs, keyValuePair{Key: k, Value: val})
				}
			}
		}
	}

	// Format 2: flat map {"key1": "value1", "key2": "value2"}
	if obj, ok := v.(map[string]any); ok {
		for k, val := range obj {
			pairs = append(pairs, keyValuePair{Key: k, Value: fmt.Sprintf("%v", val)})
		}
	}

	return pairs
}

func buildErrorResult(ctx orchestrator.WorkflowContext, variableName string, err error) orchestrator.WorkflowContext {
	result := map[string]any{
		"httpResponse": map[string]any{
			"status":     0,
			"statusText": "Error",
			"data":       nil,
			"error":      true,
			"message":    err.Error(),
		},
	}
	newContext := make(orchestrator.WorkflowContext)
	for k, v := range ctx {
		newContext[k] = v
	}
	newContext[variableName] = result
	return newContext
}
