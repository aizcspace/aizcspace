// Package websocket provides WebSocket support for real-time DEX data
package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"gaas-platform/backend/internal/dex/types"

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

// Client represents a WebSocket client
type Client struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan []byte
	Hub      *Hub
	Channels map[string]bool // Subscribed channels
	mu       sync.RWMutex
}

// NewClient creates a new WebSocket client
func NewClient(id string, conn *websocket.Conn, hub *Hub) *Client {
	return &Client{
		ID:       id,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      hub,
		Channels: make(map[string]bool),
	}
}

// Subscribe subscribes to a channel
func (c *Client) Subscribe(channel string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Channels[channel] = true
}

// Unsubscribe unsubscribes from a channel
func (c *Client) Unsubscribe(channel string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.Channels, channel)
}

// IsSubscribed checks if client is subscribed to a channel
func (c *Client) IsSubscribed(channel string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Channels[channel]
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.Hub.Logger.Error("websocket error", "error", err)
			}
			break
		}

		// Handle incoming message
		c.handleMessage(message)
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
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

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current WebSocket message
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage handles incoming WebSocket messages
func (c *Client) handleMessage(message []byte) {
	var msg struct {
		Type    string `json:"type"`
		Channel string `json:"channel"`
		Pair    string `json:"pair,omitempty"`
	}

	if err := json.Unmarshal(message, &msg); err != nil {
		c.sendError("invalid message format")
		return
	}

	switch msg.Type {
	case "subscribe":
		channel := msg.Channel
		if msg.Pair != "" {
			channel = msg.Channel + ":" + msg.Pair
		}
		c.Subscribe(channel)
		c.sendMessage(map[string]interface{}{
			"type":    "subscribed",
			"channel": msg.Channel,
			"pair":    msg.Pair,
		})

	case "unsubscribe":
		channel := msg.Channel
		if msg.Pair != "" {
			channel = msg.Channel + ":" + msg.Pair
		}
		c.Unsubscribe(channel)
		c.sendMessage(map[string]interface{}{
			"type":    "unsubscribed",
			"channel": msg.Channel,
			"pair":    msg.Pair,
		})

	default:
		c.sendError("unknown message type: " + msg.Type)
	}
}

// sendMessage sends a message to the client
func (c *Client) sendMessage(data interface{}) {
	message, err := json.Marshal(data)
	if err != nil {
		return
	}

	select {
	case c.Send <- message:
	default:
		// Channel is full, drop message
	}
}

// sendError sends an error message to the client
func (c *Client) sendError(errMsg string) {
	c.sendMessage(map[string]interface{}{
		"type":  "error",
		"error": errMsg,
	})
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	Clients    map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *BroadcastMessage
	Logger     *slog.Logger
	mu         sync.RWMutex
}

// BroadcastMessage represents a message to be broadcasted
type BroadcastMessage struct {
	Channel string
	Data    interface{}
}

// NewHub creates a new WebSocket hub
func NewHub(logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}

	return &Hub{
		Clients:    make(map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *BroadcastMessage, 256),
		Logger:     logger,
	}
}

// Run starts the hub
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return

		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			h.mu.Unlock()
			h.Logger.Info("client registered", "client_id", client.ID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
			h.Logger.Info("client unregistered", "client_id", client.ID)

		case message := <-h.Broadcast:
			h.broadcast(message)
		}
	}
}

// broadcast broadcasts a message to all subscribed clients
func (h *Hub) broadcast(message *BroadcastMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message.Data)
	if err != nil {
		h.Logger.Error("failed to marshal broadcast message", "error", err)
		return
	}

	for client := range h.Clients {
		if client.IsSubscribed(message.Channel) {
			select {
			case client.Send <- data:
			default:
				// Client send channel is full, close and remove
				close(client.Send)
				delete(h.Clients, client)
			}
		}
	}
}

// BroadcastToChannel broadcasts a message to a specific channel
func (h *Hub) BroadcastToChannel(channel string, data interface{}) {
	select {
	case h.Broadcast <- &BroadcastMessage{
		Channel: channel,
		Data:    data,
	}:
	default:
		// Broadcast channel is full, drop message
		h.Logger.Warn("broadcast channel full, dropping message", "channel", channel)
	}
}

// BroadcastOrderBook broadcasts order book update
func (h *Hub) BroadcastOrderBook(pair string, data interface{}) {
	channel := "orderbook:" + pair
	h.BroadcastToChannel(channel, map[string]interface{}{
		"type": "orderbook",
		"pair": pair,
		"data": data,
	})
}

// BroadcastTrade broadcasts trade update
func (h *Hub) BroadcastTrade(pair string, trade *types.TradeResult) {
	channel := "trades:" + pair
	h.BroadcastToChannel(channel, map[string]interface{}{
		"type":  "trade",
		"pair":  pair,
		"trade": trade,
	})
}

// BroadcastTicker broadcasts ticker update
func (h *Hub) BroadcastTicker(pair string, ticker interface{}) {
	channel := "ticker:" + pair
	h.BroadcastToChannel(channel, map[string]interface{}{
		"type":   "ticker",
		"pair":   pair,
		"ticker": ticker,
	})
}

// HandleWebSocket handles WebSocket connections
func (h *Hub) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.Logger.Error("websocket upgrade failed", "error", err)
		return
	}

	clientID := c.Query("client_id")
	if clientID == "" {
		clientID = generateClientID()
	}

	client := NewClient(clientID, conn, h)
	h.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

// generateClientID generates a unique client ID
func generateClientID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.Clients)
}
