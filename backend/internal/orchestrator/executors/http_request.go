package executors

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func isPrivateOrMetadataIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func newSecureDialer(allowPrivateNetwork bool) *net.Dialer {
	return &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			if allowPrivateNetwork {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				host = address
			}
			if host == "169.254.169.254" || host == "metadata.google.internal" || host == "localhost" {
				return fmt.Errorf("SSRF guard: connection to metadata or local address blocked (%s)", host)
			}
			if ip := net.ParseIP(host); ip != nil {
				if isPrivateOrMetadataIP(ip) {
					return fmt.Errorf("SSRF guard: connection to private IP blocked (%s)", host)
				}
			}
			return nil
		},
	}
}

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
				token, err := oauthmanager.GetValidToken(params.DB, &cred) // <--- MUDADO AQUI
				if err == nil {
					decryptedCred = token
					// Injeta informações básicas no contexto (sem expor o token diretamente)
					params.Context["__credential"] = map[string]any{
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
						params.Context["__credential"] = credMap
					} else {
						params.Context["__credential"] = map[string]any{"value": dec}
					}
				}
			}
		}
	}
	defer delete(params.Context, "__credential")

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
	var binaryResult map[string]any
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

		renderedURL, err := template.Render(rawURL, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
		}
		renderedURL = strings.TrimSpace(renderedURL)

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
			switch contentType {
			case "binary":
				propName := getStr(data, "binaryPropertyToSend", "data")
				binObj, found := getBinaryObjectFromContext(params.Context, propName)
				if found && binObj.StoragePath != "" {
					stream, err := storage.ReadStream(ctx, binObj.StoragePath)
					if err != nil {
						return nil, fmt.Errorf("failed to open binary stream from $binary.%s: %w", propName, err)
					}
					bodyReader = stream
					if binObj.MimeType != "" {
						contentType = binObj.MimeType
					} else {
						contentType = "application/octet-stream"
					}
				} else {
					return nil, fmt.Errorf("binary property $binary.%s not found in workflow context", propName)
				}
			case "multipart/form-data":
				var b bytes.Buffer
				writer := multipart.NewWriter(&b)
				if mFields := getMultipartFields(data, "multipartFields"); len(mFields) > 0 {
					for _, mf := range mFields {
						renderedVal, _ := template.Render(mf.Value, params.Context)
						if mf.Type == "file" {
							// Check if renderedVal references a $binary property
							trimmedVal := strings.TrimPrefix(renderedVal, "$binary.")
							if binObj, found := getBinaryObjectFromContext(params.Context, trimmedVal); found && binObj.StoragePath != "" {
								binStream, err := storage.ReadStream(ctx, binObj.StoragePath)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, binObj.FileName)
									if err == nil {
										_, _ = io.Copy(part, binStream)
									}
									binStream.Close()
								}
							} else {
								file, err := os.Open(renderedVal)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, filepath.Base(renderedVal))
									if err == nil {
										_, _ = io.Copy(part, file)
									}
									file.Close()
								}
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
					default:
						bodyReader = strings.NewReader(renderedBody)
					}
				}
			}
		} else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") && data["body"] != nil {
			var legacyBody string
			if str, ok := data["body"].(string); ok {
				legacyBody = str
			} else if b, err := json.Marshal(data["body"]); err == nil {
				legacyBody = string(b)
			}
			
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
			default:
				if contentType != "" {
					req.Header.Set("Content-Type", contentType)
				}
			}
		} else if (method == "POST" || method == "PUT" || method == "PATCH") && bodyReader != nil {
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			} else {
				req.Header.Set("Content-Type", "application/json")
			}
		}

		sendHeaders := getBool(data, "sendHeaders")
		if !sendHeaders && data["headers"] != nil {
			sendHeaders = true // Allow passing headers without explicitly setting sendHeaders=true (for $http sandbox)
		}
		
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
			switch authType {
			case "bearer":
				req.Header.Set("Authorization", "Bearer "+decryptedCred)
			case "basic":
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
			case "apiKey":
				var credMap map[string]any
				if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
					keyName := getStr(credMap, "key", "X-API-Key")
					keyValue := getStr(credMap, "value", "")
					in := getStr(credMap, "in", "header")
					if in == "header" {
						req.Header.Set(keyName, keyValue)
					}
				}
			}
		}

		// ── HTTP Client (Com Secure Dialer Anti-SSRF e Keep-Alive) ────────
		allowPrivateNetwork := getBool(data, "allowPrivateNetwork")
		transport := &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			DialContext:         newSecureDialer(allowPrivateNetwork).DialContext,
		}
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
		} else {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if maxRedirects > 0 && len(via) >= maxRedirects {
					return fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
				}
				if !allowPrivateNetwork {
					h := req.URL.Hostname()
					if h == "169.254.169.254" || h == "metadata.google.internal" || h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" {
						return fmt.Errorf("SSRF guard: redirect to metadata or local address blocked (%s)", h)
					}
					if ip := net.ParseIP(h); ip != nil && isPrivateOrMetadataIP(ip) {
						return fmt.Errorf("SSRF guard: redirect to private IP blocked (%s)", h)
					}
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

		respContentType := resp.Header.Get("Content-Type")
		isBinaryFormat := responseFormat == "binary" || (responseFormat == "autodetect" && isBinaryContentType(respContentType))

		var responseData any

		if isBinaryFormat && resp.StatusCode < 400 {
			// Stream response directly to Blob Storage (zero RAM overhead, 64KB chunks)
			execID := getStr(params.Context, "__executionId", "exec_direct")
			fileName := extractFileName(resp, renderedURL)
			binPropName := getStr(data, "binaryPropertyName", "data")

			binObj, err := storage.SaveStream(ctx, execID, fileName, respContentType, resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to stream binary response to storage: %w", err)
			}

			binaryResult = map[string]any{
				binPropName: binObj,
			}
			responseData = fmt.Sprintf("[Binary File: %s (%d bytes)]", binObj.FileName, binObj.FileSize)
		} else {
			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to read response body from %s: %w", renderedURL, err)
			}

			// ── Parse Response ───────────────────────────────────────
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

			if resp.StatusCode >= 400 {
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
				return nil, &orchestrator.WorkflowError{
					Message: fmt.Sprintf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody)),
					Output: orchestrator.WorkflowContext{
						"httpResponse": httpResponse,
					},
				}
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

		lastHttpResponse = httpResponse

		// ── Pagination Aggregation & Next Token ──────────────────
		if paginationStrategy == "cursor" && tokenPath != "" {
			// Tenta extrair o array de items para agregar (procura por 'items', 'data', ou usa o próprio objeto)
			var itemsToAggregate []any
			if arr, ok := responseData.([]any); ok {
				itemsToAggregate = arr
			} else if obj, ok := responseData.(map[string]any); ok {
				// Auto-detecta arrays comuns dentro do objeto
				if arr, ok := obj["items"].([]any); ok {
					itemsToAggregate = arr
				} else if arr, ok := obj["data"].([]any); ok {
					itemsToAggregate = arr
				} else {
					itemsToAggregate = []any{obj}
				}
			} else {
				itemsToAggregate = []any{responseData}
			}
			allData = append(allData, itemsToAggregate...)

			jsonBytes, _ := json.Marshal(responseData)
			tokenRes := gjson.GetBytes(jsonBytes, tokenPath)

			if !tokenRes.Exists() || tokenRes.String() == "" {
				break // Não há mais páginas
			}
			if currentPage >= maxPages {
				break // Atingiu o limite
			}

			tokenStr := tokenRes.String()
			params.Context["__paginationToken"] = tokenStr

			// Se o token for uma URL completa, substitui a URL do node
			if strings.HasPrefix(tokenStr, "http") {
				data["url"] = tokenStr
			} else if !strings.Contains(rawURL, "__paginationToken") {
				// Se o usuário não usou {{ $paginationToken }} na URL, injeta automaticamente como Query Param
				parsedURL, err := url.Parse(renderedURL)
				if err == nil {
					q := parsedURL.Query()
					if q.Has("cursor") {
						q.Set("cursor", tokenStr)
					} else {
						q.Add("cursor", tokenStr)
					}
					parsedURL.RawQuery = q.Encode()
					data["url"] = parsedURL.String() // Atualiza a URL para a próxima iteração do loop
				}
			}
			currentPage++
		} else {
			break
		}
	}

	if paginationStrategy == "cursor" && tokenPath != "" {
		lastHttpResponse["data"] = allData
	}

	resultContext := orchestrator.WorkflowContext{
		"httpResponse": lastHttpResponse,
	}
	if binaryResult != nil {
		resultContext["$binary"] = binaryResult
	}

	return resultContext, nil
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
				val := obj["value"]
				if k != "" {
					pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
				}
			}
		}
	}

	if obj, ok := v.(map[string]any); ok {
		for k, val := range obj {
			pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
		}
	}

	return pairs
}

// safeString evita o stack overflow do fmt.Sprintf com maps/slices
func safeString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case float64, int, int64, bool:
		return fmt.Sprintf("%v", v) // Tipos primitivos são seguros
	default:
		bytes, err := json.Marshal(val)
		if err == nil {
			return string(bytes)
		}
		return ""
	}
}

func buildErrorResult(_ orchestrator.WorkflowContext, _ string, err error) orchestrator.WorkflowContext {
	return orchestrator.WorkflowContext{
		"httpResponse": map[string]any{
			"status":     0,
			"statusText": "Error",
			"data":       nil,
			"error":      true,
			"message":    err.Error(),
		},
	}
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

func isBinaryContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if ct == "" {
		return false
	}
	// Binary media types that should stream directly to storage
	if strings.HasPrefix(ct, "image/") ||
		strings.HasPrefix(ct, "video/") ||
		strings.HasPrefix(ct, "audio/") ||
		strings.HasPrefix(ct, "application/pdf") ||
		strings.HasPrefix(ct, "application/zip") ||
		strings.HasPrefix(ct, "application/x-zip") ||
		strings.HasPrefix(ct, "application/gzip") ||
		strings.HasPrefix(ct, "application/octet-stream") ||
		strings.HasPrefix(ct, "application/vnd.") ||
		strings.HasPrefix(ct, "application/msword") {
		return true
	}
	return false
}

func extractFileName(resp *http.Response, targetURL string) string {
	cd := resp.Header.Get("Content-Disposition")
	if cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil {
			if filename, ok := params["filename*"]; ok && filename != "" {
				parts := strings.SplitN(filename, "''", 2)
				if len(parts) == 2 {
					return parts[1]
				}
				return filename
			}
			if filename, ok := params["filename"]; ok && filename != "" {
				return filename
			}
		}
	}

	parsed, err := url.Parse(targetURL)
	if err == nil && parsed.Path != "" && parsed.Path != "/" {
		base := filepath.Base(parsed.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}

	ext := ".bin"
	ct := resp.Header.Get("Content-Type")
	if exts, err := mime.ExtensionsByType(ct); err == nil && len(exts) > 0 {
		ext = exts[0]
	}
	return "download" + ext
}

func getBinaryObjectFromContext(ctx orchestrator.WorkflowContext, propName string) (storage.BinaryObject, bool) {
	if ctx == nil {
		return storage.BinaryObject{}, false
	}

	// 1. Look directly in root $binary
	if binMap, ok := ctx["$binary"].(map[string]any); ok {
		if rawObj, exists := binMap[propName]; exists {
			return parseBinaryObject(rawObj)
		}
	}

	// 2. Look in nested node contexts (e.g. context[nodeName]["$binary"][propName])
	for _, v := range ctx {
		if subMap, ok := v.(map[string]any); ok {
			if binMap, ok := subMap["$binary"].(map[string]any); ok {
				if rawObj, exists := binMap[propName]; exists {
					return parseBinaryObject(rawObj)
				}
			}
		}
	}

	return storage.BinaryObject{}, false
}

func parseBinaryObject(raw any) (storage.BinaryObject, bool) {
	if raw == nil {
		return storage.BinaryObject{}, false
	}
	if b, ok := raw.(storage.BinaryObject); ok {
		return b, true
	}
	if m, ok := raw.(map[string]any); ok {
		bJSON, err := json.Marshal(m)
		if err == nil {
			var obj storage.BinaryObject
			if err := json.Unmarshal(bJSON, &obj); err == nil && obj.StoragePath != "" {
				return obj, true
			}
		}
	}
	return storage.BinaryObject{}, false
}
