package events

import (
	"sync"
	"time"
)

// Event represents a generic event in the system
type Event struct {
	Topic     string
	Payload   interface{}
	Timestamp time.Time
}

// Handler is a function that processes events
type Handler func(evt Event)

// Bus provides synchronous in-memory pub/sub for backend module decoupling
type Bus struct {
	mu       sync.RWMutex
	subs     map[string][]Handler
	bufSize  int
}

// NewBus creates a new event bus
func NewBus() *Bus {
	return &Bus{
		subs:    make(map[string][]Handler),
		bufSize: 64,
	}
}

// Subscribe registers a handler for a topic
func (b *Bus) Subscribe(topic string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], h)
}

// Unsubscribe removes all handlers for a topic (useful for testing)
func (b *Bus) Unsubscribe(topic string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.subs, topic)
}

// Publish synchronously dispatches an event to all subscribers
func (b *Bus) Publish(topic string, payload interface{}) {
	b.mu.RLock()
	handlers := make([]Handler, len(b.subs[topic]))
	copy(handlers, b.subs[topic])
	b.mu.RUnlock()

	evt := Event{
		Topic:     topic,
		Payload:   payload,
		Timestamp: time.Now(),
	}

	for _, h := range handlers {
		h(evt)
	}
}

// Topics returns a snapshot of all subscribed topics
func (b *Bus) Topics() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	topics := make([]string, 0, len(b.subs))
	for t := range b.subs {
		topics = append(topics, t)
	}
	return topics
}
