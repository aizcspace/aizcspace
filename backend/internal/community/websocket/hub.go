// Package websocket provides real-time communication for community module
package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"gaas-platform/backend/internal/community/model"
	"gaas-platform/backend/internal/community/service"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins in development
		// In production, check against allowed origins
		return true
	},
}

// Client represents a WebSocket client connection
type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan []byte
	UserID   string
	TeamID   string
	Channels map[string]bool // channels the user is subscribed to
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *Message
	userIndex  map[string]map[*Client]bool // userID -> clients
	mu         sync.RWMutex

	postService *service.PostService
	botService  *service.BotService
}

// Message represents a WebSocket message
type Message struct {
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	ChannelID string                 `json:"channel_id,omitempty"`
	TeamID    string                 `json:"team_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Timestamp int64                  `json:"timestamp"`
}

// NewHub creates a new WebSocket hub
func NewHub(postService *service.PostService, botService *service.BotService) *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		broadcast:   make(chan *Message),
		userIndex:   make(map[string]map[*Client]bool),
		postService: postService,
		botService:  botService,
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			if h.userIndex[client.UserID] == nil {
				h.userIndex[client.UserID] = make(map[*Client]bool)
			}
			h.userIndex[client.UserID][client] = true
			h.mu.Unlock()
			log.Printf("Client registered: %s", client.UserID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.userIndex[client.UserID], client)
				if len(h.userIndex[client.UserID]) == 0 {
					delete(h.userIndex, client.UserID)
				}
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("Client unregistered: %s", client.UserID)

		case message := <-h.broadcast:
			h.handleBroadcast(message)
		}
	}
}

// handleBroadcast handles broadcasting messages to clients
func (h *Hub) handleBroadcast(message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	// Broadcast to channel subscribers
	if message.ChannelID != "" {
		for client := range h.clients {
			if client.Channels[message.ChannelID] {
				select {
				case client.Send <- data:
				default:
					// Client's send buffer is full, skip
				}
			}
		}
		return
	}

	// Broadcast to team members
	if message.TeamID != "" {
		for client := range h.clients {
			if client.TeamID == message.TeamID {
				select {
				case client.Send <- data:
				default:
					// Client's send buffer is full, skip
				}
			}
		}
		return
	}

	// Broadcast to specific user
	if message.UserID != "" {
		if clients, ok := h.userIndex[message.UserID]; ok {
			for client := range clients {
				select {
				case client.Send <- data:
				default:
					// Client's send buffer is full, skip
				}
			}
		}
		return
	}

	// Broadcast to all clients
	for client := range h.clients {
		select {
		case client.Send <- data:
		default:
			// Client's send buffer is full, skip
		}
	}
}

// HandleWebSocket handles WebSocket connections
func (h *Hub) HandleWebSocket(c *gin.Context) {
	userID := c.GetString("userID") // Set by auth middleware
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &Client{
		Hub:      h,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		UserID:   userID,
		Channels: make(map[string]bool),
	}

	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		c.handleMessage(message)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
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
func (c *Client) handleMessage(data []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("Error unmarshaling message: %v", err)
		return
	}

	action, _ := msg["action"].(string)

	switch action {
	case "subscribe_channel":
		channelID, _ := msg["channel_id"].(string)
		if channelID != "" {
			c.Channels[channelID] = true
			c.sendAck("subscribed", map[string]interface{}{"channel_id": channelID})
		}

	case "unsubscribe_channel":
		channelID, _ := msg["channel_id"].(string)
		if channelID != "" {
			delete(c.Channels, channelID)
			c.sendAck("unsubscribed", map[string]interface{}{"channel_id": channelID})
		}

	case "typing":
		channelID, _ := msg["channel_id"].(string)
		if channelID != "" {
			c.Hub.broadcast <- &Message{
				Type:      "typing",
				ChannelID: channelID,
				UserID:    c.UserID,
				Data: map[string]interface{}{
					"user_id": c.UserID,
				},
				Timestamp: time.Now().Unix(),
			}
		}

	case "status_change":
		status, _ := msg["status"].(string)
		c.Hub.broadcast <- &Message{
			Type:   "status_change",
			UserID: c.UserID,
			Data: map[string]interface{}{
				"user_id": c.UserID,
				"status":  status,
			},
			Timestamp: time.Now().Unix(),
		}
	}
}

// sendAck sends an acknowledgment message to the client
func (c *Client) sendAck(action string, data map[string]interface{}) {
	msg := &Message{
		Type:      "ack",
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	msg.Data["action"] = action

	dataBytes, _ := json.Marshal(msg)
	c.Send <- dataBytes
}

// BroadcastPost broadcasts a new post event
func (h *Hub) BroadcastPost(post *model.Post) {
	h.broadcast <- &Message{
		Type:      "posted",
		ChannelID: post.ChannelID,
		Data: map[string]interface{}{
			"post": post,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastPostEdited broadcasts a post edited event
func (h *Hub) BroadcastPostEdited(post *model.Post) {
	h.broadcast <- &Message{
		Type:      "post_edited",
		ChannelID: post.ChannelID,
		Data: map[string]interface{}{
			"post": post,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastPostDeleted broadcasts a post deleted event
func (h *Hub) BroadcastPostDeleted(postID, channelID string) {
	h.broadcast <- &Message{
		Type:      "post_deleted",
		ChannelID: channelID,
		Data: map[string]interface{}{
			"post_id": postID,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastReactionAdded broadcasts a reaction added event
func (h *Hub) BroadcastReactionAdded(reaction *model.Reaction) {
	h.broadcast <- &Message{
		Type:      "reaction_added",
		ChannelID: reaction.PostID, // Will be resolved to channel
		Data: map[string]interface{}{
			"reaction": reaction,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastReactionRemoved broadcasts a reaction removed event
func (h *Hub) BroadcastReactionRemoved(postID, userID, emojiName string) {
	h.broadcast <- &Message{
		Type:      "reaction_removed",
		ChannelID: postID,
		Data: map[string]interface{}{
			"post_id":    postID,
			"user_id":    userID,
			"emoji_name": emojiName,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastChannelUpdated broadcasts a channel updated event
func (h *Hub) BroadcastChannelUpdated(channel *model.Channel) {
	h.broadcast <- &Message{
		Type:   "channel_updated",
		TeamID: channel.TeamID,
		Data: map[string]interface{}{
			"channel": channel,
		},
		Timestamp: time.Now().Unix(),
	}
}

// BroadcastThreadUpdated broadcasts a thread updated event
func (h *Hub) BroadcastThreadUpdated(rootID string, replyCount int) {
	h.broadcast <- &Message{
		Type: "thread_updated",
		Data: map[string]interface{}{
			"root_id":     rootID,
			"reply_count": replyCount,
		},
		Timestamp: time.Now().Unix(),
	}
}

// SendDirectMessage sends a direct message to a specific user
func (h *Hub) SendDirectMessage(userID string, msgType string, data map[string]interface{}) {
	h.broadcast <- &Message{
		Type:      msgType,
		UserID:    userID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}
