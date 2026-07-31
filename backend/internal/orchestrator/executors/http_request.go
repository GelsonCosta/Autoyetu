package executors

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

// HTTPRequest executes an HTTP request based on the node's data configuration.
func HTTPRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    data := params.Data

    // ── Credential Pre-processing ────────────────────────────
    credentialID := getStr(data, "credentialId", "")
    authType := getStr(data, "authType", "bearer")
    var decryptedCred string

    if credentialID != "" && params.DB != nil {
        var cred model.Credential
        // Busca a credencial para verificar o tipo
       // Usamos Unscoped para ignorar o Soft Delete, caso a credencial tenha sido arquivada mas uma versão antiga publicada a esteja a usar
       if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credentialID, params.WorkspaceID).First(&cred).Error; err == nil {
            
            if cred.Type == "oauth2" {
                // ── Fluxo OAuth2 ──
                // Chama o gerenciador que valida a expiração e usa o refresh_token se necessário
                token, err := oauthmanager.GetValidToken(params.DB, params.UserID, credentialID)
                if err == nil {
                    decryptedCred = token
                    // Injeta informações básicas no contexto (sem expor o token diretamente)
                    params.Context["$credential"] = map[string]any{
                        "type":     "oauth2",
                        "provider": cred.Provider,
                    }
                    // OAuth2 na grande maioria das vezes usa Bearer
                    authType = "bearer" 
                }
            } else {
                // ── Fluxo Padrão (API Key / Bearer / Basic) ──
                if dec, err := encryption.Decrypt(cred.Value); err == nil {
                    decryptedCred = dec
                    var credMap map[string]any
                    if err := json.Unmarshal([]byte(dec), &credMap); err == nil {
                        params.Context["$credential"] = credMap
                    } else {
                        params.Context["$credential"] = map[string]any{"value": dec}
                    }
                }
            }
        }
    }
    defer delete(params.Context, "$credential")

    // ── Pagination Setup ─────────────────────────────────────
    paginationOpts := getMap(data, "pagination")
    paginationStrategy := getStr(paginationOpts, "strategy", "")
    if paginationStrategy == "" {
        paginationStrategy = getStr(data, "paginationStrategy", "none")
    }
    maxPages := int(getFloat(paginationOpts, "maxPages", getFloat(data, "maxPages", 5)))
    if maxPages <= 0 || maxPages > 100 {
        maxPages = 100
    }
    tokenPath := getStr(paginationOpts, "tokenPath", "")
    if tokenPath == "" {
        tokenPath = getStr(data, "tokenPath", "")
    }

    var allData []any
    var lastHttpResponse map[string]any
    currentPage := 1

    variableName := getStr(data, "variableName", "httpRequest")

    for {
        // ── Extract core fields ──────────────────────────────────
        method := strings.ToUpper(getStr(data, "method", "GET"))
        rawURL := getStr(data, "url", "")
        if rawURL == "" {
            rawURL = getStr(data, "endpoint", "")
        }
        if rawURL == "" {
            return nil, fmt.Errorf("URL is required")
        }

        // ── Render URL template ──────────────────────────────────
        renderedURL, err := template.Render(rawURL, params.Context)
        if err != nil {
            return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
        }

        log.Printf("[HTTP_REQUEST] Node: %s, Method: %s, Executing URL: %s", params.NodeID, method, renderedURL)

        // ── Circuit Breaker Check ────────────────────────────────
        if params.CircuitBreaker != nil {
            if !params.CircuitBreaker.AllowRequest(renderedURL) {
                return nil, fmt.Errorf("circuit breaker aberto para a URL %s (API possivelmente em baixo)", renderedURL)
            }
        }

        // ── Query Parameters ─────────────────────────────────────
        sendQueryParams := getBool(data, "sendQueryParams")
        if sendQueryParams {
            parsedURL, err := url.Parse(renderedURL)
            if err != nil {
                return nil, fmt.Errorf("invalid URL: %w", err)
            }
            q := parsedURL.Query()
            kvPairs := getKeyValuePairs(data, "queryParams")
            if len(kvPairs) == 0 {
                kvPairs = getKeyValuePairs(data, "queryParameters")
            }
            if len(kvPairs) > 0 {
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
                case "multipart/form-data":
                    var b bytes.Buffer
                    writer := multipart.NewWriter(&b)
                    if mFields := getMultipartFields(data, "multipartFields"); len(mFields) > 0 {
                        for _, mf := range mFields {
                            renderedVal, _ := template.Render(mf.Value, params.Context)
                            if mf.Type == "file" {
                                file, err := os.Open(renderedVal)
                                if err == nil {
                                    part, err := writer.CreateFormFile(mf.Name, filepath.Base(renderedVal))
                                    if err == nil {
                                        _, _ = io.Copy(part, file)
                                    }
                                    file.Close()
                                }
                            } else {
                                _ = writer.WriteField(mf.Name, renderedVal)
                            }
                        }
                    }
                    writer.Close()
                    bodyReader = &b
                    contentType = writer.FormDataContentType()
                default:
                    bodyReader = strings.NewReader(renderedBody)
                }
            }
        } else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
            legacyBody := getStr(data, "body", "")
            if legacyBody != "" {
                renderedBody, _ := template.Render(legacyBody, params.Context)
                finalRenderedBody = renderedBody
                bodyReader = strings.NewReader(renderedBody)
                contentType = "json"
            }
        }

        // ── Advanced Options ─────────────────────────────────────
        timeout := time.Duration(getFloat(data, "timeout", 30000)) * time.Millisecond
        followRedirects := getBoolDefault(data, "followRedirects", true)
        maxRedirects := int(getFloat(data, "maxRedirects", 5))
        ignoreSslErrors := getBool(data, "ignoreSslErrors")
        responseFormat := getStr(data, "responseFormat", "autodetect")
        includeHeaders := getBool(data, "includeHeaders")
        continueOnFail := getBool(data, "continueOnFail")

        // ── Build Request ────────────────────────────────────────
        req, err := http.NewRequestWithContext(ctx, method, renderedURL, bodyReader)
        if err != nil {
            return nil, fmt.Errorf("failed to create HTTP request: %w", err)
        }

        if sendBody && bodyReader != nil {
            switch contentType {
            case "json":
                req.Header.Set("Content-Type", "application/json")
            case "form-urlencoded":
                req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
            }
        } else if method == "POST" || method == "PUT" || method == "PATCH" {
            if bodyReader != nil {
                req.Header.Set("Content-Type", "application/json")
            }
        }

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
        if decryptedCred != "" {
            if authType == "bearer" {
                req.Header.Set("Authorization", "Bearer "+decryptedCred)
            } else if authType == "basic" {
                var credMap map[string]any
                if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
                    user := getStr(credMap, "username", "")
                    pass := getStr(credMap, "password", "")
                    req.SetBasicAuth(user, pass)
                } else {
                    parts := strings.SplitN(decryptedCred, ":", 2)
                    if len(parts) == 2 {
                        req.SetBasicAuth(parts[0], parts[1])
                    } else {
                        req.SetBasicAuth(decryptedCred, "")
                    }
                }
            }
        }

        // ── HTTP Client ──────────────────────────────────────────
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
            // Record failure for circuit breaker
            if params.CircuitBreaker != nil {
                params.CircuitBreaker.RecordFailure(renderedURL)
            }
            
            if continueOnFail {
                return buildErrorResult(params.Context, variableName, err), nil
            }
            return nil, fmt.Errorf("HTTP request failed (URL: %s): %w", renderedURL, err)
        }
        defer resp.Body.Close()

        // ── Record Success/Failure for Circuit Breaker ───────────
        if params.CircuitBreaker != nil {
            if resp.StatusCode >= 500 {
                params.CircuitBreaker.RecordFailure(renderedURL)
            } else {
                params.CircuitBreaker.RecordSuccess(renderedURL)
            }
        }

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
        default:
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

        if resp.StatusCode >= 400 && continueOnFail {
            httpResponse["error"] = true
        } else if resp.StatusCode >= 400 {
            return nil, fmt.Errorf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody))
        }

        lastHttpResponse = httpResponse

        // ── Pagination Aggregation & Next Token ──────────────────
        if paginationStrategy == "cursor" && tokenPath != "" {
            if arr, ok := responseData.([]any); ok {
                allData = append(allData, arr...)
            } else {
                allData = append(allData, responseData)
            }

            jsonBytes, _ := json.Marshal(responseData)
            tokenRes := gjson.GetBytes(jsonBytes, tokenPath)
            if !tokenRes.Exists() || tokenRes.String() == "" {
                break
            }
            if currentPage >= maxPages {
                break
            }

            params.Context["$paginationToken"] = tokenRes.String()
            currentPage++
        } else {
            break
        }
    }

    if paginationStrategy == "cursor" && tokenPath != "" {
        lastHttpResponse["data"] = allData
    }

    result := map[string]any{
        "httpResponse": lastHttpResponse,
    }

    newContext := make(orchestrator.WorkflowContext)
    for k, v := range params.Context {
        newContext[k] = v
    }
    delete(newContext, "$paginationToken")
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

type multipartField struct {
    Name  string
    Value string
    Type  string
}

func getMultipartFields(m map[string]any, key string) []multipartField {
    if m == nil {
        return nil
    }
    v, ok := m[key]
    if !ok {
        return nil
    }
    var fields []multipartField
    if arr, ok := v.([]any); ok {
        for _, item := range arr {
            if obj, ok := item.(map[string]any); ok {
                name := getStr(obj, "name", "")
                val := getStr(obj, "value", "")
                fType := getStr(obj, "type", "text")
                if name != "" {
                    fields = append(fields, multipartField{Name: name, Value: val, Type: fType})
                }
            }
        }
    }
    return fields
}