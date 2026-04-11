// Package protocol defines common protocols and interfaces for GAAS Platform
package protocol

import (
	"context"
	"time"
)

// Message represents a generic message
type Message struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Sender    string                 `json:"sender"`
	Recipient string                 `json:"recipient"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]string      `json:"metadata"`
}

// Request represents a generic request
type Request struct {
	ID       string                 `json:"id"`
	Method   string                 `json:"method"`
	Params   map[string]interface{} `json:"params"`
	Headers  map[string]string      `json:"headers"`
	Timeout  time.Duration          `json:"timeout"`
}

// Response represents a generic response
type Response struct {
	ID       string                 `json:"id"`
	RequestID string                `json:"request_id"`
	Status   int                    `json:"status"`
	Data     map[string]interface{} `json:"data"`
	Error    *Error                 `json:"error,omitempty"`
	Latency  time.Duration          `json:"latency"`
}

// Error represents a protocol error
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Handler handles protocol messages
type Handler interface {
	Handle(ctx context.Context, msg *Message) (*Response, error)
}

// Middleware represents protocol middleware
type Middleware func(Handler) Handler

// Router routes messages to handlers
type Router interface {
	Register(route string, handler Handler)
	Route(ctx context.Context, msg *Message) (*Response, error)
	Use(middleware ...Middleware)
}

// Validator validates requests
type Validator interface {
	Validate(req *Request) error
}

// Serializer serializes/deserializes messages
type Serializer interface {
	Serialize(msg *Message) ([]byte, error)
	Deserialize(data []byte) (*Message, error)
}

// Protocol constants
const (
	// Message types
	MessageTypeRequest  = "request"
	MessageTypeResponse = "response"
	MessageTypeEvent    = "event"
	MessageTypeCommand  = "command"

	// Status codes
	StatusOK             = 200
	StatusCreated        = 201
	StatusBadRequest     = 400
	StatusUnauthorized   = 401
	StatusForbidden      = 403
	StatusNotFound       = 404
	StatusInternalError  = 500
	StatusServiceUnavailable = 503
)

// NewMessage creates a new message
func NewMessage(msgType, sender, recipient string, payload map[string]interface{}) *Message {
	return &Message{
		ID:        generateID(),
		Type:      msgType,
		Sender:    sender,
		Recipient: recipient,
		Payload:   payload,
		Timestamp: time.Now(),
		Metadata:  make(map[string]string),
	}
}

// NewRequest creates a new request
func NewRequest(method string, params map[string]interface{}) *Request {
	return &Request{
		ID:      generateID(),
		Method:  method,
		Params:  params,
		Headers: make(map[string]string),
		Timeout: 30 * time.Second,
	}
}

// NewResponse creates a new response
func NewResponse(requestID string, status int, data map[string]interface{}) *Response {
	return &Response{
		ID:        generateID(),
		RequestID: requestID,
		Status:    status,
		Data:      data,
	}
}

// NewError creates a new error response
func NewError(code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// generateID generates a unique ID
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
