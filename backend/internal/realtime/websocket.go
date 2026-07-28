package realtime

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Event struct {
    Type    string `json:"type"`
    NodeID  string `json:"nodeId,omitempty"`
    Status  string `json:"status,omitempty"`
    Step    string `json:"step,omitempty"`
    Retry   int    `json:"retry,omitempty"`
    Message string `json:"message,omitempty"`
    Output  any    `json:"output,omitempty"`
    Data    any    `json:"data,omitempty"`
}

type Client struct {
    ID     string
    UserID uint
    Conn   *websocket.Conn
    Send   chan []byte
}

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Em produção, isto deve verificar a origem permitida
    },
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
            log.Printf("WebSocket client conectado: %s (user: %d)", client.ID, client.UserID)

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.Send)
            }
            h.mu.Unlock()
            log.Printf("WebSocket client desconectado: %s", client.ID)

        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.Send <- message:
                default:
                    close(client.Send)
                    delete(h.clients, client)
                }
            }
            h.mu.RUnlock()
        }
    }
}

func (h *Hub) Broadcast(event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        log.Printf("Erro ao serializar evento WebSocket: %v", err)
        return
    }
    h.broadcast <- data
}

func (h *Hub) BroadcastToUser(userID uint, event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        return
    }
    h.mu.RLock()
    defer h.mu.RUnlock()
    for client := range h.clients {
        if client.UserID == userID {
            select {
            case client.Send <- data:
            default:
            }
        }
    }
}

func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
    // Faz o upgrade da conexão HTTP para WebSocket anonimamente
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("Erro ao fazer upgrade WebSocket: %v", err)
        return
    }

    // Define um prazo curto para o cliente enviar o token de autenticação
    _ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
    
    // Lê a primeira mensagem (espera-se que seja o token JWT)
    _, message, err := conn.ReadMessage()
    if err != nil {
        log.Printf("Erro ao ler mensagem de auth do WebSocket: %v", err)
        conn.Close()
        return
    }

    token := string(message)
    claims, err := jwt.ValidateToken(token, jwtSecret)
    if err != nil {
        log.Printf("Token JWT inválido no WebSocket: %v", err)
        _ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "token inválido"))
        conn.Close()
        return
    }

    // Autenticação bem sucedida, regista o cliente
    client := &Client{
        ID:     generateID(),
        UserID: claims.UserID,
        Conn:   conn,
        Send:   make(chan []byte, 256),
    }

    // Restaura o deadline normal (sem limite para manter a conexão viva)
    _ = conn.SetReadDeadline(time.Time{})

    h.register <- client

    go h.writePump(client)
    go h.readPump(client)
}

func (h *Hub) writePump(client *Client) {
    defer func() {
        h.unregister <- client
        client.Conn.Close()
    }()

    for message := range client.Send {
        if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
            return
        }
    }
}

func (h *Hub) readPump(client *Client) {
    defer func() {
        h.unregister <- client
        client.Conn.Close()
    }()

    client.Conn.SetReadLimit(512) // O cliente só precisa de enviar pings/pongs, não recebemos mais dados dele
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