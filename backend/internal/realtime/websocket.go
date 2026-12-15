package realtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

type Event struct {
	Type        string `json:"type"`
	ExecutionID string `json:"executionId,omitempty"`
	NodeID      string `json:"nodeId,omitempty"`
	Status      string `json:"status,omitempty"`
	Step        string `json:"step,omitempty"`
	Retry       int    `json:"retry,omitempty"`
	Message     string `json:"message,omitempty"`
	Output      any    `json:"output,omitempty"`
	Data        any    `json:"data,omitempty"`

	// DurationMs and ErrorMessage carry a node's run facts to the canvas, and the run's total on the
	// terminal execution-completed event. Without them the editor can only show a coloured ring: the
	// timings and the failure reason live in execution_logs, which is only reachable by leaving the
	// editor for the executions page.
	DurationMs   int64  `json:"durationMs,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// Estrutura usada para enviar mensagens via Redis entre processos
type WsRedisPayload struct {
	UserID uint            `json:"user_id"`
	Data   json.RawMessage `json:"data"`
}

type Client struct {
	ID     string
	UserID uint
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	clients         map[*Client]bool
	userClients     map[uint]map[*Client]bool
	broadcast       chan []byte
	register        chan *Client
	unregister      chan *Client
	mu              sync.RWMutex
	upgrader        websocket.Upgrader
	db              *gorm.DB
	requireVerified bool
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 512
)

// NewHub cria o hub com a lista de origens autorizadas a abrir a ligação.
//
// O CORS não cobre o handshake de WebSocket: o browser liga sem fazer preflight, por isso a
// verificação tem de ser feita aqui. Sem ela o `websocket` aceita qualquer origem, e um site
// aberto noutro separador podia abrir a ligação autenticada da pessoa — o mesmo ataque que o
// middleware de CORS passa a bloquear, por um caminho que ele não vê.
func NewHub(allowedOrigins []string, db *gorm.DB, requireVerified bool) *Hub {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}

	return &Hub{
		clients:         make(map[*Client]bool),
		userClients:     make(map[uint]map[*Client]bool), // NOVO
		broadcast:       make(chan []byte, 256),
		register:        make(chan *Client),
		unregister:      make(chan *Client),
		db:              db,
		requireVerified: requireVerified,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" {
					// Sem Origin não é um browser — a autorização dele é o token, não a origem.
					// Os browsers enviam sempre este cabeçalho no handshake.
					return true
				}
				if _, ok := allowed[origin]; ok {
					return true
				}
				// Em produção o SPA e a API partilham a mesma origem (mesmo host/porta).
				// Aceitar pedidos WebSocket da própria origem evita 403 quando se acede por
				// IP, localhost:8080 ou domínio sem listar cada endereço em CORS_ALLOWED_ORIGINS.
				if u, err := url.Parse(origin); err == nil && u.Host != "" {
					reqHost := r.Header.Get("X-Forwarded-Host")
					if reqHost == "" {
						reqHost = r.Host
					}
					if i := strings.IndexByte(reqHost, ','); i >= 0 {
						reqHost = strings.TrimSpace(reqHost[:i])
					}
					if strings.EqualFold(u.Host, strings.TrimSpace(reqHost)) {
						return true
					}
				}
				return false
			},
		},
	}
}

func (h *Hub) Run() {
	// Inicia um assinante Redis para receber eventos de outros processos (ex: Workers)
	if redis.Client != nil {
		go h.subscribeRedis()
	}

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			// Adiciona ao índice de usuário
			if h.userClients[client.UserID] == nil {
				h.userClients[client.UserID] = make(map[*Client]bool)
			}
			h.userClients[client.UserID][client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				// Remove do índice de usuário
				if clients, ok := h.userClients[client.UserID]; ok {
					delete(clients, client)
					if len(clients) == 0 {
						delete(h.userClients, client.UserID)
					}
				}
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.localBroadcast(message)
		}
	}
}

// subscribeRedis lê eventos publicados pelos Workers e envia para os clientes WebSocket locais
func (h *Hub) subscribeRedis() {
	pubsub := redis.Client.Subscribe(context.Background(), "ws:events")
	defer pubsub.Close()

	for {
		msg, err := pubsub.ReceiveMessage(context.Background())
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}

		var payload WsRedisPayload
		if json.Unmarshal([]byte(msg.Payload), &payload) == nil {
			if payload.UserID == 0 {
				h.localBroadcast(payload.Data)
			} else {
				h.localBroadcastToUser(payload.UserID, payload.Data)
			}
		}
	}
}

func (h *Hub) localBroadcast(data []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		select {
		case client.Send <- data:
		default:
			log.Printf("⚠️ WebSocket buffer cheio, fechando client %s", client.ID)
			h.unregister <- client
		}
	}
}

func (h *Hub) localBroadcastToUser(userID uint, data []byte) {
	h.mu.RLock()
	var targets []*Client
	if clients, ok := h.userClients[userID]; ok {
		targets = make([]*Client, 0, len(clients))
		for client := range clients {
			targets = append(targets, client)
		}
	}
	h.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.Send <- data:
		default:
			log.Printf("⚠️ WebSocket buffer cheio para user %d", userID)
		}
	}
}

// Broadcast publica no Redis para todos os processos
func (h *Hub) Broadcast(event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	if redis.Client != nil {
		payload, _ := json.Marshal(WsRedisPayload{UserID: 0, Data: data})
		redis.PublishEvent(context.Background(), "ws:events", payload)
		return
	}
	h.broadcast <- data
}

// BroadcastToUser publica no Redis direcionado a um usuário
func (h *Hub) BroadcastToUser(userID uint, event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	if redis.Client != nil {
		payload, _ := json.Marshal(WsRedisPayload{UserID: userID, Data: data})
		redis.PublishEvent(context.Background(), "ws:events", payload)
		return
	}
	h.localBroadcastToUser(userID, data)
}

// HandleWebSocket faz upgrade HTTP→WebSocket, autentica o token e regista o cliente no Hub.
func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
	// O cookie é o caminho normal: o SPA e a API estão na mesma origem, por isso o browser
	// acompanha o handshake com ele. O `Authorization` continua a ser aceite para clientes que não
	// sejam browsers; o `?token=` saiu, porque um JWT de 24 horas na query string acaba em logs de
	// acesso, histórico e Referer.
	token := ""
	if authHeader := c.GetHeader("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}
	if token == "" {
		if cookie, err := c.Request.Cookie("token"); err == nil {
			token = cookie.Value
		}
	}

	if token == "" {
		c.AbortWithStatusJSON(401, gin.H{"error": "não autenticado"})
		return
	}

	claims, err := jwt.ValidateToken(token, jwtSecret)
	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{"error": "token inválido"})
		return
	}

	// As mesmas duas verificações do middleware HTTP: a conta tem de estar confirmada, e um token
	// emitido antes da última revogação não vale. Sem isto, um utilizador por verificar — ou um
	// expulso por troca de senha — continuava a receber a execução em directo por aqui.
	if h.db != nil {
		var user model.User
		if err := h.db.First(&user, claims.UserID).Error; err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "sessão inválida"})
			return
		}
		if h.requireVerified && !user.EmailVerified {
			c.AbortWithStatusJSON(403, gin.H{"error": "confirme o seu email para aceder ao painel"})
			return
		}
		if user.TokenValidAfter != nil {
			if claims.IssuedAt == nil || claims.IssuedAt.Time.Before(*user.TokenValidAfter) {
				c.AbortWithStatusJSON(401, gin.H{"error": "a sessão foi terminada"})
				return
			}
		}
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &Client{
		ID:     generateID(),
		UserID: claims.UserID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	// IMPORTANTE: usar o channel register para que o Run() adicione ao userClients também
	h.register <- client

	log.Printf("[WS Hub] Cliente %s registado para user %d", client.ID, client.UserID)

	go h.writePump(client)
	go h.readPump(client)
}

func (h *Hub) writePump(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		h.unregister <- client
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) readPump(client *Client) {
	defer func() {
		h.unregister <- client
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
