package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log"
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

type Service struct {
	db       *gorm.DB
	engine   *orchestrator.Engine
	pool     *orchestrator.WorkerPool
	wsHub    *realtime.Hub
	registry *node_definition.NodeRegistry
}

func NewService(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub, registry *node_definition.NodeRegistry) *Service {
	return &Service{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		registry: registry,
	}
}

func (s *Service) GetWebhookConfig(ctx context.Context, workflowID string) (*WebhookConfig, error) {
	var wfCfg WebhookConfig
	// O `v2:` não é decorativo.
	//
	// Esta cache é escrita com TTL 0 (sem expiração) e só é apagada quando o workflow é
	// republicado. A configuração passou a incluir um caminho derivado para cada nó de webhook, e
	// uma entrada gravada antes disso não tem esses caminhos — continuaria a servir o
	// comportamento antigo, em que o URL sem caminho escolhia um nó ao acaso, indefinidamente.
	// Mudar a chave é o que faz as entradas velhas deixarem de ser lidas; sem isto, uma
	// instalação só veria a correcção depois de republicar todos os workflows.
	redisKey := fmt.Sprintf("wf:webhookcfg:v2:%s", workflowID)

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
		ChatSettings:     s.ExtractChatSettings(snapshot.Nodes),
	}

	if redis.Client != nil {
		b, _ := json.Marshal(wfCfg)
		redis.Client.Set(ctx, redisKey, b, 0)
	}

	return &wfCfg, nil
}

func (s *Service) VerifyAuthentication(headers http.Header, method string, authUser, authPass string, settings WebhookNodeSettings, body []byte, wfSecret string) error {
	// 1. HMAC Signature check
	//
	// A condição era `RequireSignature && wfSecret != ""`, e o segundo termo tornava-a fail-open:
	// um nó com "exigir assinatura" ligado e sem segredo nenhum saltava a verificação em silêncio.
	// O utilizador ficava convencido de que estava protegido, e nada lhe dizia o contrário — um
	// controlo que mente é pior do que um controlo ausente, porque ninguém o vai verificar.
	if settings.RequireSignature {
		if wfSecret == "" {
			return fmt.Errorf("o webhook exige assinatura mas o workflow não tem segredo configurado — regenere o segredo do webhook ou desligue a exigência de assinatura")
		}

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
	//
	// As comparações passam por ConstantTimeCompare. Com `!=` o tempo de resposta depende de
	// quantos caracteres iniciais estão certos, e quem possa medir isso descobre a credencial
	// caractere a caractere. Continua a haver uma fuga pelo comprimento — a comparação devolve 0
	// de imediato se os tamanhos diferirem — mas deixa de ser possível extrair o valor.
	switch settings.Authentication {
	case "basicAuth":
		userOK := subtle.ConstantTimeCompare([]byte(authUser), []byte(settings.BasicAuthUser)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(authPass), []byte(settings.BasicAuthPassword)) == 1
		if !userOK || !passOK {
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
		if subtle.ConstantTimeCompare([]byte(val), []byte(settings.HeaderAuthValue)) != 1 {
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

// buildNodeSettings lê a configuração de autenticação e de resposta que um nó de trigger carrega.
//
// É partilhado entre os triggers de webhook e o de chat. O nó de chat tem exactamente os mesmos
// campos e não passava por aqui — era por isso que configurar autenticação num nó de chat não
// verificava nada, e o nó ficava a mostrar uma protecção que não existia.
func buildNodeSettings(n model.Node) WebhookNodeSettings {
	st := WebhookNodeSettings{
		NodeID:          n.ID,
		HTTPMethod:      "POST",
		Authentication:  "none",
		RespondMode:     "immediately",
		ResponseCode:    200,
		ResponseMessage: "Workflow got started",
	}

	// Telegram e WhatsApp ganham caminho automático: cada bot tem o seu URL sem configuração.
	// Antes da leitura de "webhookPath" para que um caminho escrito à mão continue a ganhar.
	switch n.Type {
	case "TELEGRAM_ON_MESSAGE_WEBHOOK":
		st.WebhookPath = "tg-" + n.ID
	case "WHATSAPP_ON_MESSAGES":
		st.WebhookPath = "wa-" + n.ID
	}

	if vt, ok := n.Data["verifyToken"].(string); ok && vt != "" {
		st.VerifyToken = vt
	}
	if method, ok := n.Data["httpMethod"].(string); ok && method != "" {
		st.HTTPMethod = strings.ToUpper(method)
	}
	if path, ok := n.Data["webhookPath"].(string); ok && path != "" {
		st.WebhookPath = path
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
	}

	return st
}

// IsChatTriggerNode diz se o nó é um trigger de chat.
func (s *Service) IsChatTriggerNode(n model.Node) bool {
	if n.Type == "CHAT_TRIGGER" {
		return true
	}
	if s.registry != nil {
		if desc, ok := s.registry.GetDescriptor(n.Type); ok {
			return desc.IsTrigger && desc.TriggerType == "chat"
		}
	}
	return false
}

// ExtractChatSettings devolve a configuração do nó de chat do workflow, quando existe.
//
// Não entra em NodesSettings: o trigger de chat tem TriggerType "chat" e não "webhook", e o
// handler de webhooks percorre aquele mapa às cegas quando não encontra o caminho pedido — um nó
// de chat lá dentro podia ser escolhido como settings de um webhook.
func (s *Service) ExtractChatSettings(nodes []model.Node) *WebhookNodeSettings {
	for _, n := range nodes {
		if s.IsChatTriggerNode(n) {
			st := buildNodeSettings(n)
			return &st
		}
	}
	return nil
}

func (s *Service) ExtractWebhookConfig(nodes []model.Node) (map[string]string, map[string]string, map[string]WebhookNodeSettings, bool, bool) {
	paths := make(map[string]string)
	methods := make(map[string]string)
	settings := make(map[string]WebhookNodeSettings)
	requireSig := false
	hasRespondNode := false

	for _, n := range nodes {
		if s.IsWebhookTriggerNode(n) {
			st := buildNodeSettings(n)

			// Todo o nó de webhook passa a ter endereço próprio.
			//
			// Antes, um nó sem caminho declarado ficava de fora do mapa `paths` e só era
			// alcançável pelo URL nu do workflow — que é partilhado. Com dois nós nesse estado, o
			// pedido era resolvido pela primeira entrada de `settings`, um map Go cuja ordem de
			// iteração é aleatorizada: o mesmo POST validava o método contra um nó, autenticava
			// contra outro e arrancava um terceiro. Derivar do ID dá a cada nó um endereço
			// estável, e é o mesmo princípio que os nós de Telegram e WhatsApp já seguiam com
			// `tg-{id}` e `wa-{id}`.
			//
			// Fica aqui e não no buildNodeSettings de propósito: aquela função também serve o nó
			// de chat, que tem TriggerType "chat" e não é alcançável por um URL de webhook.
			if st.WebhookPath == "" {
				st.WebhookPath = n.ID
			}

			if existing, taken := paths[st.WebhookPath]; taken && existing != n.ID {
				// Só acontece se um caminho escrito à mão colidir com o ID de outro nó. O
				// primeiro da lista fica com ele — a ordem dos nós no snapshot é estável, por
				// isso o resultado é sempre o mesmo — mas quem configurar o segundo merece saber
				// que o endereço dele não é atingível.
				log.Printf("Webhook: o caminho %q está pedido por dois nós (%s e %s); fica com ele o %s",
					st.WebhookPath, existing, n.ID, existing)
			} else {
				paths[st.WebhookPath] = n.ID
			}

			if st.RequireSignature {
				requireSig = true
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

func (s *Service) IsWebhookTriggerNode(n model.Node) bool {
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

func (s *Service) IsRespondToWebhookNode(n model.Node) bool {
	return n.Type == "RESPOND_TO_WEBHOOK"
}

func (s *Service) SubmitWebhookJob(job orchestrator.Job) bool {
	if s.pool == nil {
		return false
	}
	return s.pool.Submit(job)
}
