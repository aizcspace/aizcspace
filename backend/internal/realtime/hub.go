package realtime

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"log/slog"

	"gaas-platform/backend/internal/auth/jwt"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Client represents a single WebSocket connection
type Client struct {
	hub         *Hub
	conn        *websocket.Conn
	send        chan []byte
	workspaceID string
	userID      string
	authMethod  string // "cookie" | "token"
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	rooms      map[string]map[*Client]bool // workspaceID -> clients
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
	validator  *jwt.Validator
}

// NewHub creates a new Hub instance
func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// NewHubWithJWT creates a new Hub instance with JWT validation
func NewHubWithJWT(validator *jwt.Validator) *Hub {
	h := NewHub()
	h.validator = validator
	return h
}

// SetValidator sets the JWT validator for the hub
func (h *Hub) SetValidator(validator *jwt.Validator) {
	h.validator = validator
}

// Run starts the Hub event loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case message := <-h.broadcast:
			h.broadcastToAll(message)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[client.workspaceID] == nil {
		h.rooms[client.workspaceID] = make(map[*Client]bool)
	}
	h.rooms[client.workspaceID][client] = true

	slog.Info("client registered to workspace",
		"workspace_id", client.workspaceID,
		"user_id", client.userID,
		"auth_method", client.authMethod,
	)
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients, ok := h.rooms[client.workspaceID]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)
			close(client.send)
			if len(clients) == 0 {
				delete(h.rooms, client.workspaceID)
			}
		}
	}

	slog.Info("client unregistered from workspace",
		"workspace_id", client.workspaceID,
		"user_id", client.userID,
	)
}

func (h *Hub) broadcastToAll(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for workspaceID, clients := range h.rooms {
		for client := range clients {
			select {
			case client.send <- message:
			default:
				// Client send buffer is full, close it
				slog.Warn("client send buffer full, closing",
					"workspace_id", workspaceID,
					"user_id", client.userID,
				)
				close(client.send)
				delete(clients, client)
			}
		}
	}
}

// BroadcastToWorkspace sends a message to all clients in a workspace
func (h *Hub) BroadcastToWorkspace(workspaceID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.rooms[workspaceID]
	if !ok {
		return
	}

	for client := range clients {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(clients, client)
		}
	}
}

// BroadcastJSONToWorkspace sends a JSON message to all clients in a workspace
func (h *Hub) BroadcastJSONToWorkspace(workspaceID string, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	h.BroadcastToWorkspace(workspaceID, data)
	return nil
}

// HandleWebSocket handles WebSocket connections with cookie auth (web clients)
func (h *Hub) HandleWebSocket(c *gin.Context, workspaceID string) {
	userID := h.extractUserIDFromRequest(c)
	if userID == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err)
		return
	}

	client := &Client{
		hub:         h,
		conn:        conn,
		send:        make(chan []byte, 256),
		workspaceID: workspaceID,
		userID:      userID,
		authMethod:  "cookie",
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

// HandleTokenAuthWebSocket handles WebSocket connections with first-message token auth (desktop/CLI)
func (h *Hub) HandleTokenAuthWebSocket(c *gin.Context, workspaceID string) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err)
		return
	}

	// Wait for first message containing auth token
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, tokenBytes, err := conn.ReadMessage()
	if err != nil {
		slog.Error("failed to read auth token", "error", err)
		conn.Close()
		return
	}
	conn.SetReadDeadline(time.Time{})

	userID := h.validateTokenAndGetUser(string(tokenBytes))
	if userID == "" {
		conn.WriteMessage(websocket.TextMessage, []byte(`{"error":"unauthorized"}`))
		conn.Close()
		return
	}

	client := &Client{
		hub:         h,
		conn:        conn,
		send:        make(chan []byte, 256),
		workspaceID: workspaceID,
		userID:      userID,
		authMethod:  "token",
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (h *Hub) extractUserIDFromRequest(c *gin.Context) string {
	// 1. Try to get user_id from Gin context (set by middleware)
	if uid := c.GetString("user_id"); uid != "" {
		return uid
	}
	if uid := c.GetString("userID"); uid != "" {
		return uid
	}

	if h.validator == nil {
		return ""
	}

	// 2. Try to get token from Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			claims, err := h.validator.Validate(parts[1])
			if err == nil {
				return claims.UserID
			}
		}
	}

	// 3. Try to get token from cookie
	if cookie, err := c.Cookie("access_token"); err == nil && cookie != "" {
		claims, err := h.validator.Validate(cookie)
		if err == nil {
			return claims.UserID
		}
	}
	if cookie, err := c.Cookie("jwt"); err == nil && cookie != "" {
		claims, err := h.validator.Validate(cookie)
		if err == nil {
			return claims.UserID
		}
	}

	return ""
}

func (h *Hub) validateTokenAndGetUser(tokenMsg string) string {
	if h.validator == nil {
		return ""
	}

	// Try to parse as JSON {"token":"..."}
	var payload struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(tokenMsg), &payload); err == nil && payload.Token != "" {
		claims, err := h.validator.Validate(payload.Token)
		if err == nil {
			return claims.UserID
		}
	}

	// Try raw token string (strip Bearer prefix if present)
	token := strings.TrimSpace(tokenMsg)
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		parts := strings.SplitN(token, " ", 2)
		if len(parts) == 2 {
			token = parts[1]
		}
	}

	claims, err := h.validator.Validate(token)
	if err == nil {
		return claims.UserID
	}

	return ""
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("websocket read error", "error", err)
			}
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
