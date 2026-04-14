// Package stream provides screen streaming services for virtual phones
package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebRTCService defines WebRTC streaming service interface
type WebRTCService interface {
	// Connection management
	CreateSession(ctx context.Context, instanceID string, offer SDP) (*Session, error)
	CloseSession(sessionID string) error
	GetSession(sessionID string) (*Session, bool)

	// Stream control
	StartStream(sessionID string) error
	StopStream(sessionID string) error
	PauseStream(sessionID string) error
	ResumeStream(sessionID string) error

	// Input handling
	HandleInput(sessionID string, input InputEvent) error

	// Stats
	GetStats(sessionID string) (*StreamStats, error)

	// WebSocket
	HandleWebSocket(sessionID string, ws *websocket.Conn) error
}

// SDP represents Session Description Protocol
type SDP struct {
	Type string `json:"type"` // offer, answer
	SDP  string `json:"sdp"`
}

// Session represents a WebRTC streaming session
type Session struct {
	ID         string `json:"id"`
	InstanceID string `json:"instance_id"`
	UserID     string `json:"user_id"`
	Status     string `json:"status"` // connecting, streaming, paused, closed

	// WebRTC
	LocalSDP  SDP `json:"local_sdp"`
	RemoteSDP SDP `json:"remote_sdp"`

	// Connection
	WebSocket *websocket.Conn `json:"-"`

	// Timestamps
	CreatedAt time.Time  `json:"created_at"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	ClosedAt  *time.Time `json:"closed_at,omitempty"`
}

// InputEvent represents user input event
type InputEvent struct {
	Type      string  `json:"type"`   // touch, key, swipe, scroll
	Action    string  `json:"action"` // down, up, move, press
	X         float64 `json:"x,omitempty"`
	Y         float64 `json:"y,omitempty"`
	X2        float64 `json:"x2,omitempty"`
	Y2        float64 `json:"y2,omitempty"`
	KeyCode   int     `json:"key_code,omitempty"`
	Text      string  `json:"text,omitempty"`
	Timestamp int64   `json:"timestamp"`
}

// StreamStats represents streaming statistics
type StreamStats struct {
	SessionID     string  `json:"session_id"`
	Bitrate       int     `json:"bitrate"`    // kbps
	FrameRate     int     `json:"frame_rate"` // fps
	Resolution    string  `json:"resolution"`
	Latency       int     `json:"latency"`     // ms
	PacketLoss    float64 `json:"packet_loss"` // percentage
	BytesReceived int64   `json:"bytes_received"`
	BytesSent     int64   `json:"bytes_sent"`
	Duration      int64   `json:"duration"` // seconds
}

// webrtcService implements WebRTCService interface
type webrtcService struct {
	logger   *slog.Logger
	sessions map[string]*Session
	mu       sync.RWMutex

	// Input handler
	inputHandler func(instanceID string, input InputEvent) error
}

// NewWebRTCService creates a new WebRTC streaming service
func NewWebRTCService(logger *slog.Logger, inputHandler func(instanceID string, input InputEvent) error) WebRTCService {
	if logger == nil {
		logger = slog.Default()
	}

	svc := &webrtcService{
		logger:       logger,
		sessions:     make(map[string]*Session),
		inputHandler: inputHandler,
	}

	// Start cleanup goroutine
	go svc.cleanupLoop()

	return svc
}

// CreateSession creates a new streaming session
func (s *webrtcService) CreateSession(ctx context.Context, instanceID string, offer SDP) (*Session, error) {
	sessionID := generateSessionID()

	session := &Session{
		ID:         sessionID,
		InstanceID: instanceID,
		Status:     "connecting",
		RemoteSDP:  offer,
		CreatedAt:  time.Now(),
	}

	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()

	s.logger.Info("webrtc session created",
		"session_id", sessionID,
		"instance_id", instanceID,
	)

	return session, nil
}

// CloseSession closes a streaming session
func (s *webrtcService) CloseSession(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}

	now := time.Now()
	session.Status = "closed"
	session.ClosedAt = &now

	// Close WebSocket connection
	if session.WebSocket != nil {
		session.WebSocket.Close()
	}

	s.mu.Unlock()

	s.logger.Info("webrtc session closed", "session_id", sessionID)

	return nil
}

// GetSession gets a session by ID
func (s *webrtcService) GetSession(sessionID string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[sessionID]
	return session, ok
}

// StartStream starts streaming
func (s *webrtcService) StartStream(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}

	if session.Status != "connecting" && session.Status != "paused" {
		s.mu.Unlock()
		return fmt.Errorf("cannot start stream in status: %s", session.Status)
	}

	now := time.Now()
	session.Status = "streaming"
	session.StartedAt = &now
	s.mu.Unlock()

	s.logger.Info("webrtc stream started", "session_id", sessionID)

	return nil
}

// StopStream stops streaming
func (s *webrtcService) StopStream(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}

	if session.Status != "streaming" && session.Status != "paused" {
		s.mu.Unlock()
		return fmt.Errorf("cannot stop stream in status: %s", session.Status)
	}

	session.Status = "closed"
	now := time.Now()
	session.ClosedAt = &now
	s.mu.Unlock()

	s.logger.Info("webrtc stream stopped", "session_id", sessionID)

	return nil
}

// PauseStream pauses streaming
func (s *webrtcService) PauseStream(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}

	if session.Status != "streaming" {
		s.mu.Unlock()
		return fmt.Errorf("cannot pause stream in status: %s", session.Status)
	}

	session.Status = "paused"
	s.mu.Unlock()

	s.logger.Info("webrtc stream paused", "session_id", sessionID)

	return nil
}

// ResumeStream resumes streaming
func (s *webrtcService) ResumeStream(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}

	if session.Status != "paused" {
		s.mu.Unlock()
		return fmt.Errorf("cannot resume stream in status: %s", session.Status)
	}

	session.Status = "streaming"
	s.mu.Unlock()

	s.logger.Info("webrtc stream resumed", "session_id", sessionID)

	return nil
}

// HandleInput handles user input event
func (s *webrtcService) HandleInput(sessionID string, input InputEvent) error {
	s.mu.RLock()
	session, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		return errors.New("session not found")
	}

	if session.Status != "streaming" {
		return errors.New("stream not active")
	}

	// Call input handler
	if s.inputHandler != nil {
		return s.inputHandler(session.InstanceID, input)
	}

	return nil
}

// GetStats gets stream statistics.
// Note: this service manages sessions over WebSocket; true WebRTC peer-connection
// metrics require a WebRTC library such as Pion. Values returned here are
// derived from session state and configured defaults.
func (s *webrtcService) GetStats(sessionID string) (*StreamStats, error) {
	s.mu.RLock()
	session, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		return nil, errors.New("session not found")
	}

	stats := &StreamStats{
		SessionID:  sessionID,
		Bitrate:    2000, // 2 Mbps
		FrameRate:  30,
		Resolution: "1080x1920",
		Latency:    50,
	}

	if session.StartedAt != nil {
		stats.Duration = int64(time.Since(*session.StartedAt).Seconds())
	}
	if session.Status == "streaming" {
		// Approximate sent/received based on bitrate and duration.
		stats.BytesSent = int64(stats.Bitrate * 1000 / 8 * int(stats.Duration))
	}

	return stats, nil
}

// cleanupLoop periodically cleans up closed sessions
func (s *webrtcService) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.cleanup()
	}
}

// cleanup removes closed sessions older than 1 hour
func (s *webrtcService) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, session := range s.sessions {
		if session.Status == "closed" && session.ClosedAt != nil {
			if now.Sub(*session.ClosedAt) > time.Hour {
				delete(s.sessions, id)
				s.logger.Debug("cleaned up closed session", "session_id", id)
			}
		}
	}
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

// HandleWebSocket handles WebSocket connection for a session
func (s *webrtcService) HandleWebSocket(sessionID string, ws *websocket.Conn) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	if !ok {
		s.mu.Unlock()
		return errors.New("session not found")
	}
	session.WebSocket = ws
	s.mu.Unlock()

	// Handle WebSocket messages
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				s.logger.Error("websocket error", "session_id", sessionID, "error", err)
			}
			break
		}

		// Parse message
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			s.logger.Error("failed to parse websocket message", "error", err)
			continue
		}

		// Handle message based on type
		msgType, _ := msg["type"].(string)
		switch msgType {
		case "input":
			// Handle input event
			var input InputEvent
			if data, ok := msg["data"].(map[string]interface{}); ok {
				inputBytes, _ := json.Marshal(data)
				json.Unmarshal(inputBytes, &input)
				s.HandleInput(sessionID, input)
			}
		case "ping":
			// Send pong
			ws.WriteJSON(map[string]string{"type": "pong"})
		}
	}

	return nil
}
