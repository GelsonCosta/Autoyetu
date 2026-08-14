package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/golang-jwt/jwt/v5"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type WebhookNodeSettings struct {
	NodeID            string `json:"node_id"`
	HTTPMethod        string `json:"http_method"`
	WebhookPath       string `json:"webhook_path"`
	Authentication    string `json:"authentication"` // "none", "basicAuth", "headerAuth", "jwtAuth"
	BasicAuthUser     string `json:"basic_auth_user"`
	BasicAuthPassword string `json:"basic_auth_password"`
	HeaderAuthName    string `json:"header_auth_name"`
	HeaderAuthValue   string `json:"header_auth_value"`
	JWTSecret         string `json:"jwt_secret"`
	RespondMode       string `json:"respond_mode"` // "immediately", "lastNode", "respondNode"
	ResponseCode      int    `json:"response_code"`
	ResponseMessage   string `json:"response_message"`
	RequireSignature  bool   `json:"require_signature"`
}

type WebhookConfig struct {
	ActiveVersion    int                            `json:"active_version"`
	WebhookSecret    string                         `json:"webhook_secret"`
	RequireSignature bool                           `json:"require_signature"`
	HasRespondNode   bool                           `json:"has_respond_node"`
	UserID           uint                           `json:"created_by_user_id"`
	WorkspaceID      string                         `json:"workspace_id"`
	WebhookPaths     map[string]string              `json:"webhook_paths,omitempty"`
	WebhookMethods   map[string]string              `json:"webhook_methods,omitempty"`
	NodesSettings    map[string]WebhookNodeSettings `json:"nodes_settings,omitempty"`
}

type WebhookService struct {
	db       *gorm.DB
	engine   *orchestrator.Engine
	pool     *orchestrator.WorkerPool
	wsHub    *realtime.Hub
	registry *node_definition.NodeRegistry
}

func NewWebhookService(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub, registry *node_definition.NodeRegistry) *WebhookService {
	return &WebhookService{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		registry: registry,
	}
}

func (s *WebhookService) GetWebhookConfig(ctx context.Context, workflowID string) (*WebhookConfig, error) {
	var wfCfg WebhookConfig
	redisKey := fmt.Sprintf("wf:webhookcfg:%s", workflowID)

	if redis.Client != nil {
		raw, err := redis.Client.Get(ctx, redisKey).Bytes()
		if err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &wfCfg); err == nil && wfCfg.ActiveVersion > 0 {
				return &wfCfg, nil
			}
		}
	}

	var workflow model.Workflow
	if err := s.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
		return nil, fmt.Errorf("workflow não encontrado: %w", err)
	}
	if workflow.ActiveVersion == 0 {
		return nil, fmt.Errorf("workflow não está publicado")
	}

	var wv model.WorkflowVersion
	if err := s.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
		return nil, fmt.Errorf("versão do workflow não encontrada: %w", err)
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		return nil, fmt.Errorf("snapshot inválido: %w", err)
	}

	paths, methods, settings, requireSig, hasRespondNode := s.ExtractWebhookConfig(snapshot.Nodes)
	wfCfg = WebhookConfig{
		ActiveVersion:    workflow.ActiveVersion,
		WebhookSecret:    workflow.WebhookSecret,
		RequireSignature: requireSig,
		HasRespondNode:   hasRespondNode,
		UserID:           workflow.CreatedByUserID,
		WorkspaceID:      workflow.WorkspaceID,
		WebhookPaths:     paths,
		WebhookMethods:   methods,
		NodesSettings:    settings,
	}

	if redis.Client != nil {
		b, _ := json.Marshal(wfCfg)
		redis.Client.Set(ctx, redisKey, b, 0)
	}

	return &wfCfg, nil
}

func (s *WebhookService) VerifyAuthentication(headers http.Header, method string, authUser, authPass string, settings WebhookNodeSettings, body []byte, wfSecret string) error {
	// 1. HMAC Signature check
	if settings.RequireSignature && wfSecret != "" {
		sig := headers.Get("X-Autoyetu-Signature")
		if sig == "" {
			return fmt.Errorf("header X-Autoyetu-Signature em falta")
		}
		mac := hmac.New(sha256.New, []byte(wfSecret))
		mac.Write(body)
		expectedSig := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return fmt.Errorf("assinatura HMAC inválida")
		}
	}

	// 2. Auth methods
	switch settings.Authentication {
	case "basicAuth":
		if authUser != settings.BasicAuthUser || authPass != settings.BasicAuthPassword {
			return fmt.Errorf("credenciais Basic Auth inválidas")
		}
	case "headerAuth":
		hdrName := settings.HeaderAuthName
		if hdrName == "" {
			hdrName = "X-API-Key"
		}
		val := headers.Get(hdrName)
		if val == "" {
			return fmt.Errorf("header de autenticação '%s' em falta", hdrName)
		}
		if val != settings.HeaderAuthValue {
			return fmt.Errorf("valor de autenticação para '%s' inválido", hdrName)
		}
	case "jwtAuth":
		authHeader := headers.Get("Authorization")
		tokenStr := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if strings.HasPrefix(authHeader, "bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "bearer ")
		} else {
			tokenStr = authHeader
		}
		if tokenStr == "" {
			return fmt.Errorf("token JWT em falta no header Authorization")
		}
		if settings.JWTSecret == "" {
			return fmt.Errorf("chave secreta JWT não configurada no nó")
		}
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
			}
			return []byte(settings.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			return fmt.Errorf("token JWT inválido ou expirado: %v", err)
		}
	}

	return nil
}

func (s *WebhookService) ExtractWebhookConfig(nodes []model.Node) (map[string]string, map[string]string, map[string]WebhookNodeSettings, bool, bool) {
	paths := make(map[string]string)
	methods := make(map[string]string)
	settings := make(map[string]WebhookNodeSettings)
	requireSig := false
	hasRespondNode := false

	for _, n := range nodes {
		if s.IsWebhookTriggerNode(n) {
			st := WebhookNodeSettings{
				NodeID:          n.ID,
				HTTPMethod:      "POST",
				Authentication:  "none",
				RespondMode:     "immediately",
				ResponseCode:    200,
				ResponseMessage: "Workflow got started",
			}
			if method, ok := n.Data["httpMethod"].(string); ok && method != "" {
				st.HTTPMethod = strings.ToUpper(method)
			}
			if path, ok := n.Data["webhookPath"].(string); ok && path != "" {
				st.WebhookPath = path
				paths[path] = n.ID
			}
			if auth, ok := n.Data["authentication"].(string); ok && auth != "" {
				st.Authentication = auth
			}
			if u, ok := n.Data["basicAuthUser"].(string); ok {
				st.BasicAuthUser = u
			}
			if p, ok := n.Data["basicAuthPassword"].(string); ok {
				st.BasicAuthPassword = p
			}
			if hn, ok := n.Data["headerAuthName"].(string); ok && hn != "" {
				st.HeaderAuthName = hn
			} else {
				st.HeaderAuthName = "X-API-Key"
			}
			if hv, ok := n.Data["headerAuthValue"].(string); ok {
				st.HeaderAuthValue = hv
			}
			if jwtSec, ok := n.Data["jwtSecret"].(string); ok {
				st.JWTSecret = jwtSec
			}
			if rm, ok := n.Data["respondMode"].(string); ok && rm != "" {
				st.RespondMode = rm
			}
			if code, ok := n.Data["responseCode"].(float64); ok && code > 0 {
				st.ResponseCode = int(code)
			}
			if msg, ok := n.Data["responseData"].(string); ok && msg != "" {
				st.ResponseMessage = msg
			} else if msg, ok := n.Data["responseMessage"].(string); ok && msg != "" {
				st.ResponseMessage = msg
			}
			if reqSig, ok := n.Data["requireSignature"].(bool); ok {
				st.RequireSignature = reqSig
				if reqSig {
					requireSig = true
				}
			}
			methods[n.ID] = st.HTTPMethod
			settings[n.ID] = st
		}
		if s.IsRespondToWebhookNode(n) {
			hasRespondNode = true
		}
	}
	return paths, methods, settings, requireSig, hasRespondNode
}

func (s *WebhookService) IsWebhookTriggerNode(n model.Node) bool {
	if n.Type == "WEBHOOK_TRIGGER" {
		return true
	}
	if s.registry != nil {
		if desc, ok := s.registry.GetDescriptor(n.Type); ok {
			return desc.IsTrigger && desc.TriggerType == "webhook"
		}
	}
	return false
}

func (s *WebhookService) IsRespondToWebhookNode(n model.Node) bool {
	return n.Type == "RESPOND_TO_WEBHOOK"
}

func (s *WebhookService) SubmitWebhookJob(job orchestrator.Job) bool {
	if s.pool == nil {
		return false
	}
	return s.pool.Submit(job)
}
