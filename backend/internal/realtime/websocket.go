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
    Type        string `json:"type"`
    ExecutionID string `json:"executionId,omitempty"`
    NodeID      string `json:"nodeId,omitempty"`
    Status      string `json:"status,omitempty"`
    Step        string `json:"step,omitempty"`
    Retry       int    `json:"retry,omitempty"`
    Message     string `json:"message,omitempty"`
    Output      any    `json:"output,omitempty"`
    Data        any    `json:"data,omitempty"`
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

const (
    writeWait      = 10 * time.Second
    pongWait       = 60 * time.Second
    pingPeriod     = 30 * time.Second
    maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true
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
            log.Printf("WebSocket client conectado via canal: %s (user: %d)", client.ID, client.UserID)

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
                    log.Printf("⚠️ Buffer cheio no broadcast global, desconectando cliente lento: %s", client.ID)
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

    clientCount := 0
    for client := range h.clients {
        if client.UserID == userID {
            clientCount++
            select {
            case client.Send <- data:
                // Evento enviado com sucesso para o canal do cliente
            default:
                log.Printf("⚠️ WebSocket buffer cheio para user %d, evento %s descartado", userID, event.Type)
            }
        }
    }
    if clientCount == 0 {
        log.Printf("⚠️ Nenhum cliente WebSocket conectado para o user %d para receber o evento %s", userID, event.Type)
    }
}

func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("Erro ao fazer upgrade WebSocket: %v", err)
        return
    }

    _ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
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

    client := &Client{
        ID:     generateID(),
        UserID: claims.UserID,
        Conn:   conn,
        Send:   make(chan []byte, 256),
    }

    // REGISTRO SÍNCRONO
    h.mu.Lock()
    h.clients[client] = true
    h.mu.Unlock()
    log.Printf("WebSocket client conectado e registrado sincronamente: %s (user: %d)", client.ID, client.UserID)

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
    
    // CORREÇÃO: time.Now().Add(pongWait) em vez de apenas pongWait
    _ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
    
    client.Conn.SetPongHandler(func(string) error {
        _ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })

    for {
        _, _, err := client.Conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
                log.Printf("WebSocket erro de leitura: %v", err)
            }
            break
        }
    }
}

func generateID() string {
    b := make([]byte, 16)
    _, _ = rand.Read(b)
    return hex.EncodeToString(b)
}