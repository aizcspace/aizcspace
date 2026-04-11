// Package websocket provides WebSocket support for real-time notifications
package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// MessageType represents WebSocket message type
type MessageType string

const (
	MessageTypeNotification MessageType = "notification"
	MessageTypeMessage      MessageType = "message"
	MessageTypePostUpdate   MessageType = "post_update"
	MessageTypeComment      MessageType = "comment"
	MessageTypeTyping       MessageType = "typing"
	MessageTypePing         MessageType = "ping"
	MessageTypePong         MessageType = "pong"
)

// Message represents a WebSocket message
type Message struct {
	Type      MessageType     `json:"type"`
	UserID    string          `json:"user_id,omitempty"`
	Data      json.RawMessage `json:"data"`
	Timestamp time.Time       `json:"timestamp"`
}

// Client represents a WebSocket client
type Client struct {
	ID       string
	UserID   string
	Conn     *websocket.Conn
	Hub      *Hub
	Send     chan []byte
	IsActive bool
	mu       sync.RWMutex
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	clients    map[string]*Client // Map of client ID to client
	userIndex  map[string][]string // Map of user ID to client IDs
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		clients:    make(map[string]*Client),
		userIndex:  make(map[string][]string),
		broadcast:  make(chan Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Run starts the hub
func (h *Hub) Run() {
	slog.Info("WebSocket hub started")
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.handleBroadcast(message)

		case <-h.ctx.Done():
			slog.Info("WebSocket hub stopped")
			return
		}
	}
}

// Stop stops the hub
func (h *Hub) Stop() {
	h.cancel()
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client
	h.userIndex[client.UserID] = append(h.userIndex[client.UserID], client.ID)

	slog.Info("Client registered", "client_id", client.ID, "user_id", client.UserID)
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.ID]; ok {
		delete(h.clients, client.ID)
		close(client.Send)

		// Remove from user index
		if clientIDs, ok := h.userIndex[client.UserID]; ok {
			var newIDs []string
			for _, id := range clientIDs {
				if id != client.ID {
					newIDs = append(newIDs, id)
				}
			}
			if len(newIDs) == 0 {
				delete(h.userIndex, client.UserID)
			} else {
				h.userIndex[client.UserID] = newIDs
			}
		}

		slog.Info("Client unregistered", "client_id", client.ID)
	}
}

func (h *Hub) handleBroadcast(message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("Failed to marshal message", "error", err)
		return
	}

	// If UserID is specified, send to specific user
	if message.UserID != "" {
		if clientIDs, ok := h.userIndex[message.UserID]; ok {
			for _, clientID := range clientIDs {
				if client, ok := h.clients[clientID]; ok {
					select {
					case client.Send <- data:
					default:
						// Client send buffer is full, close it
						close(client.Send)
						delete(h.clients, client.ID)
					}
				}
			}
		}
	} else {
		// Broadcast to all clients
		for _, client := range h.clients {
			select {
			case client.Send <- data:
			default:
				close(client.Send)
				delete(h.clients, client.ID)
			}
		}
	}
}

// SendToUser sends a message to a specific user
func (h *Hub) SendToUser(userID string, message Message) {
	message.UserID = userID
	h.broadcast <- message
}

// Broadcast sends a message to all clients
func (h *Hub) Broadcast(message Message) {
	message.UserID = ""
	h.broadcast <- message
}

// GetOnlineUsers returns the number of online users
func (h *Hub) GetOnlineUsers() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.userIndex)
}

// GetOnlineClients returns the number of online clients
func (h *Hub) GetOnlineClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ServeWS handles WebSocket connections
func (h *Hub) ServeWS(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		userID = c.Query("user_id")
	}
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("Failed to upgrade connection", "error", err)
		return
	}

	clientID := generateClientID()
	client := &Client{
		ID:       clientID,
		UserID:   userID,
		Conn:     conn,
		Hub:      h,
		Send:     make(chan []byte, 256),
		IsActive: true,
	}

	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

func generateClientID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512 * 1024) // 512KB max message size
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("WebSocket error", "error", err)
			}
			break
		}

		// Handle incoming message
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			slog.Error("Failed to unmarshal message", "error", err)
			continue
		}

		// Handle ping
		if msg.Type == MessageTypePing {
			pong := Message{
				Type:      MessageTypePong,
				Timestamp: time.Now(),
			}
			data, _ := json.Marshal(pong)
			c.Send <- data
		}
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.Conn.WriteMessage(websocket.TextMessage, message)

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// NotificationData represents notification data
type NotificationData struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	TargetID  string    `json:"target_id"`
	CreatedAt time.Time `json:"created_at"`
}

// SendNotification sends a notification to a user
func (h *Hub) SendNotification(userID string, notification NotificationData) {
	data, _ := json.Marshal(notification)
	msg := Message{
		Type:      MessageTypeNotification,
		Data:      data,
		Timestamp: time.Now(),
	}
	h.SendToUser(userID, msg)
}

// MessageData represents private message data
type MessageData struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"sender_id"`
	SenderName string    `json:"sender_name"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

// SendMessage sends a private message notification to a user
func (h *Hub) SendMessage(userID string, message MessageData) {
	data, _ := json.Marshal(message)
	msg := Message{
		Type:      MessageTypeMessage,
		Data:      data,
		Timestamp: time.Now(),
	}
	h.SendToUser(userID, msg)
}

// PostUpdateData represents post update data
type PostUpdateData struct {
	PostID    string    `json:"post_id"`
	Action    string    `json:"action"` // created, updated, deleted
	Title     string    `json:"title"`
	AuthorID  string    `json:"author_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BroadcastPostUpdate broadcasts a post update to all clients
func (h *Hub) BroadcastPostUpdate(update PostUpdateData) {
	data, _ := json.Marshal(update)
	msg := Message{
		Type:      MessageTypePostUpdate,
		Data:      data,
		Timestamp: time.Now(),
	}
	h.Broadcast(msg)
}

// CommentData represents comment data
type CommentData struct {
	CommentID string    `json:"comment_id"`
	PostID    string    `json:"post_id"`
	AuthorID  string    `json:"author_id"`
	AuthorName string   `json:"author_name"`
	Content   string    `json:"content"`
	ParentID  *string   `json:"parent_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// SendCommentNotification sends a comment notification to post author
func (h *Hub) SendCommentNotification(authorID string, comment CommentData) {
	data, _ := json.Marshal(comment)
	msg := Message{
		Type:      MessageTypeComment,
		Data:      data,
		Timestamp: time.Now(),
	}
	h.SendToUser(authorID, msg)
}
