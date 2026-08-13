package executors

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
)

// NewCustomCodeExecutor creates an executor for custom nodes of type CODE.
// Accepts executionConfig as a JSON object {"code": "..."} or direct raw JS string.
func NewCustomCodeExecutor(executionConfig []byte) orchestrator.Executor {
	var codeStr string

	// Try unmarshaling as JSON map first
	var config map[string]any
	if err := json.Unmarshal(executionConfig, &config); err == nil {
		if c, ok := config["code"].(string); ok {
			codeStr = c
		}
	}

	// If codeStr is still empty, try unmarshaling as direct string or raw bytes
	if codeStr == "" {
		var s string
		if err := json.Unmarshal(executionConfig, &s); err == nil {
			codeStr = s
		} else {
			codeStr = string(executionConfig)
		}
	}

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["code"]; !ok {
			params.Data["code"] = codeStr
		}

		// Inject Credentials into $credentials for QuickJS sandbox
		credID := getStr(params.Data, "credentialId", "")
		if credID != "" && params.DB != nil {
			var cred model.Credential
			if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credID, params.WorkspaceID).First(&cred).Error; err == nil {
				credentialsMap := make(map[string]any)
				
				if cred.Type == "oauth2" {
					token, err := oauthmanager.GetValidToken(params.DB, &cred)
					if err == nil {
						// Inject the token with predictable keys so the JS code can easily access it
						credentialsMap["access_token"] = token
						credentialsMap["token"] = token
						credentialsMap[cred.Provider] = token
						credentialsMap[cred.Name] = token
					} else {
						fmt.Printf("[CUSTOM_CODE] Falha ao obter token OAuth2: %v\n", err)
					}
				} else {
					if dec, err := encryption.Decrypt(cred.Value); err == nil {
						var credJSON map[string]any
						if err := json.Unmarshal([]byte(dec), &credJSON); err == nil {
							credentialsMap[cred.Name] = credJSON
							// Inject all JSON properties into the root for easier access
							for k, v := range credJSON {
								credentialsMap[k] = v
							}
						} else {
							credentialsMap[cred.Name] = dec
						}
					}
				}
				params.Context["$credentials"] = credentialsMap
			}
		}

		// Inject Node UI Parameters into $params for QuickJS sandbox
		// We exclude "code" and "credentialId" to keep it clean, but include everything else.
		cleanParams := make(map[string]any)
		for k, v := range params.Data {
			if k != "code" && k != "credentialId" {
				cleanParams[k] = v
			}
		}
		params.Context["$params"] = cleanParams

		return CodeExecutor(ctx, params)
	}
}
