// Package stream provides input handling for virtual phone streaming
package stream

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// InputHandler handles input events from clients
type InputHandler struct {
	logger    *slog.Logger
	adbClient ADBClient
	mu        sync.RWMutex
	handlers  map[string]InputEventHandler
}

// InputEventHandler is a function that handles input events
type InputEventHandler func(event InputEvent) error

// ADBClient defines ADB client interface
type ADBClient interface {
	Tap(serial string, x, y int) error
	Swipe(serial string, x1, y1, x2, y2 int, duration int) error
	InputText(serial, text string) error
	PressKey(serial string, keyCode int) error
	LongPress(serial string, x, y int, duration int) error
}

// NewInputHandler creates a new input handler
func NewInputHandler(logger *slog.Logger, adbClient ADBClient) *InputHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &InputHandler{
		logger:    logger,
		adbClient: adbClient,
		handlers:  make(map[string]InputEventHandler),
	}
}

// RegisterHandler registers a handler for a specific instance
func (h *InputHandler) RegisterHandler(instanceID string, serial string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.handlers[instanceID] = func(event InputEvent) error {
		return h.handleEvent(serial, event)
	}

	h.logger.Info("input handler registered", "instance_id", instanceID, "serial", serial)
}

// UnregisterHandler unregisters a handler for a specific instance
func (h *InputHandler) UnregisterHandler(instanceID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.handlers, instanceID)
	h.logger.Info("input handler unregistered", "instance_id", instanceID)
}

// Handle handles an input event for an instance
func (h *InputHandler) Handle(instanceID string, event InputEvent) error {
	h.mu.RLock()
	handler, ok := h.handlers[instanceID]
	h.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no input handler registered for instance %s", instanceID)
	}

	return handler(event)
}

// handleEvent processes an input event
func (h *InputHandler) handleEvent(serial string, event InputEvent) error {
	switch event.Type {
	case "touch":
		return h.handleTouch(serial, event)
	case "swipe":
		return h.handleSwipe(serial, event)
	case "key":
		return h.handleKey(serial, event)
	case "text":
		return h.handleText(serial, event)
	default:
		return fmt.Errorf("unknown input type: %s", event.Type)
	}
}

// handleTouch handles touch events
func (h *InputHandler) handleTouch(serial string, event InputEvent) error {
	x := int(event.X)
	y := int(event.Y)

	switch event.Action {
	case "down", "up", "click":
		return h.adbClient.Tap(serial, x, y)
	case "longpress":
		duration := 1000 // default 1 second
		return h.adbClient.LongPress(serial, x, y, duration)
	default:
		return fmt.Errorf("unknown touch action: %s", event.Action)
	}
}

// handleSwipe handles swipe events
func (h *InputHandler) handleSwipe(serial string, event InputEvent) error {
	x1 := int(event.X)
	y1 := int(event.Y)
	x2 := int(event.X2)
	y2 := int(event.Y2)

	duration := 300 // default 300ms
	if event.Timestamp > 0 {
		duration = int(event.Timestamp)
	}

	return h.adbClient.Swipe(serial, x1, y1, x2, y2, duration)
}

// handleKey handles key events
func (h *InputHandler) handleKey(serial string, event InputEvent) error {
	return h.adbClient.PressKey(serial, event.KeyCode)
}

// handleText handles text input events
func (h *InputHandler) handleText(serial string, event InputEvent) error {
	return h.adbClient.InputText(serial, event.Text)
}

// KeyCodeMap maps key names to Android key codes
var KeyCodeMap = map[string]int{
	"HOME":        3,
	"BACK":        4,
	"CALL":        5,
	"ENDCALL":     6,
	"VOLUME_UP":   24,
	"VOLUME_DOWN": 25,
	"POWER":       26,
	"CAMERA":      27,
	"CLEAR":       28,
	"MENU":        82,
	"SEARCH":      84,
	"ENTER":       66,
	"DPAD_CENTER": 23,
	"DPAD_UP":     19,
	"DPAD_DOWN":   20,
	"DPAD_LEFT":   21,
	"DPAD_RIGHT":  22,
}

// ParseInputEvent parses an input event from JSON
func ParseInputEvent(data []byte) (*InputEvent, error) {
	var event InputEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, err
	}

	// Set timestamp if not provided
	if event.Timestamp == 0 {
		event.Timestamp = time.Now().UnixMilli()
	}

	return &event, nil
}
