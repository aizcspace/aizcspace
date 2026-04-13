package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"golang.org/x/exp/slog"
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
	// TODO: validate JWT from cookie before upgrade
	userID := c.GetString("userID")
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

	// TODO: validate token and extract userID
	userID := validateTokenAndGetUser(string(tokenBytes))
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

func validateTokenAndGetUser(token string) string {
	// TODO: implement JWT validation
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
