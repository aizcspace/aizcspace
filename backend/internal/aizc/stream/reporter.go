package stream

import (
	"time"
)

// MessageType defines the kind of message streamed from a Daemon
type MessageType string

const (
	MsgText       MessageType = "text"
	MsgThinking   MessageType = "thinking"
	MsgToolUse    MessageType = "tool_use"
	MsgToolResult MessageType = "tool_result"
	MsgError      MessageType = "error"
	MsgDone       MessageType = "done"
)

// Message is a single item in the task execution message stream
type Message struct {
	TaskID    string         `json:"task_id"`
	Type      MessageType    `json:"type"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

// Batch is a collection of messages reported together to reduce network overhead
type Batch struct {
	TaskID    string    `json:"task_id"`
	DaemonID  string    `json:"daemon_id"`
	Messages  []Message `json:"messages"`
	Timestamp time.Time `json:"timestamp"`
}

// Reporter defines the interface for ingesting streamed task messages
// from Daemons and forwarding them to the realtime layer (e.g. WS Hub)
type Reporter interface {
	// Report ingests a single message
	Report(msg *Message) error

	// ReportBatch ingests multiple messages at once
	ReportBatch(batch *Batch) error

	// Flush forces any buffered messages to be delivered
	Flush() error
}
