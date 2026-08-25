package slack

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Slack in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("slack_channels", fetchChannels)
	node_definition.RegisterResourceFetcher("slack_users", fetchUsers)
}

// resolveSlackTokenFromCred extracts token from model.Credential
func resolveSlackTokenFromCred(db *gorm.DB, cred *model.Credential) (string, error) {
	if cred == nil {
		return "", fmt.Errorf("credencial inválida")
	}

	if cred.Type == "oauth2" || cred.OAuthAppID != nil {
		token, err := oauthmanager.GetValidToken(db, cred)
		if err == nil && token != "" {
			return strings.TrimSpace(token), nil
		}
	}

	if cred.AccessToken != nil && *cred.AccessToken != "" {
		decrypted, err := encryption.Decrypt(*cred.AccessToken)
		if err == nil && decrypted != "" {
			return strings.TrimSpace(decrypted), nil
		}
	}

	if cred.Value != "" {
		decrypted, err := encryption.Decrypt(cred.Value)
		if err == nil && decrypted != "" {
			var credData map[string]any
			if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
				for _, k := range []string{"botToken", "token", "accessToken", "apiKey", "userToken"} {
					if val, ok := credData[k].(string); ok && val != "" {
						return strings.TrimSpace(val), nil
					}
				}
			}
			return strings.TrimSpace(decrypted), nil
		}
	}

	return "", fmt.Errorf("token não encontrado na credencial")
}

// fetchChannels fetches public and private channels in the workspace
func fetchChannels(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveSlackTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	queryParams := url.Values{}
	queryParams.Set("types", "public_channel,private_channel")
	queryParams.Set("exclude_archived", "true")
	queryParams.Set("limit", "100")

	respBytes, err := slackRequest(ctx, token, "/conversations.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var chanResp struct {
		Channels []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			IsPrivate bool   `json:"is_private"`
		} `json:"channels"`
	}
	if err := json.Unmarshal(respBytes, &chanResp); err != nil {
		return nil, fmt.Errorf("erro ao processar canais do Slack: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(chanResp.Channels))
	for _, ch := range chanResp.Channels {
		prefix := "#"
		if ch.IsPrivate {
			prefix = "🔒 "
		}
		options = append(options, node_definition.OptionValue{
			Name:        prefix + ch.Name,
			Value:       ch.ID,
			Description: fmt.Sprintf("Channel ID: %s", ch.ID),
		})
	}

	return options, nil
}

// fetchUsers fetches active members in the workspace
func fetchUsers(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveSlackTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	queryParams := url.Values{}
	queryParams.Set("limit", "100")

	respBytes, err := slackRequest(ctx, token, "/users.list", true, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var userResp struct {
		Members []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Deleted bool   `json:"deleted"`
			IsBot   bool   `json:"is_bot"`
			Profile struct {
				RealName string `json:"real_name"`
				Email    string `json:"email"`
			} `json:"profile"`
		} `json:"members"`
	}
	if err := json.Unmarshal(respBytes, &userResp); err != nil {
		return nil, fmt.Errorf("erro ao processar usuários do Slack: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(userResp.Members))
	for _, m := range userResp.Members {
		if m.Deleted {
			continue
		}
		displayName := m.Profile.RealName
		if displayName == "" {
			displayName = m.Name
		}
		desc := "@" + m.Name
		if m.Profile.Email != "" {
			desc += " • " + m.Profile.Email
		}
		if m.IsBot {
			desc += " [BOT]"
		}
		options = append(options, node_definition.OptionValue{
			Name:        displayName,
			Value:       m.ID,
			Description: desc,
		})
	}

	return options, nil
}
