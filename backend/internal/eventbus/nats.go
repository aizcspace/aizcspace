package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"gaas-platform/backend/internal/interfaces/events"
	"github.com/nats-io/nats.go"
)

// NATSEventBus NATS 实现的事件总线
type NATSEventBus struct {
	conn     *nats.Conn
	handlers map[string][]events.EventHandler
	mu       sync.RWMutex
}

// NewNATSEventBus 创建 NATS 事件总线
func NewNATSEventBus(url string) (*NATSEventBus, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &NATSEventBus{
		conn:     nc,
		handlers: make(map[string][]events.EventHandler),
	}, nil
}

// Publish 发布事件
func (b *NATSEventBus) Publish(ctx context.Context, event events.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	subject := fmt.Sprintf("events.%s", event.GetType())
	if err := b.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	return nil
}

// Subscribe 订阅事件
func (b *NATSEventBus) Subscribe(eventType string, handler events.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// 检查是否已订阅该主题
	if _, exists := b.handlers[eventType]; !exists {
		subject := fmt.Sprintf("events.%s", eventType)
		_, err := b.conn.Subscribe(subject, func(msg *nats.Msg) {
			b.handleMessage(eventType, msg.Data)
		})
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", subject, err)
		}
		b.handlers[eventType] = []events.EventHandler{}
	}

	b.handlers[eventType] = append(b.handlers[eventType], handler)
	return nil
}

// Unsubscribe 取消订阅
func (b *NATSEventBus) Unsubscribe(eventType string, handler events.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers, exists := b.handlers[eventType]
	if !exists {
		return nil
	}

	// 移除处理器
	for i, h := range handlers {
		if fmt.Sprintf("%p", h) == fmt.Sprintf("%p", handler) {
			b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}

	return nil
}

// handleMessage 处理消息
func (b *NATSEventBus) handleMessage(eventType string, data []byte) {
	b.mu.RLock()
	handlers := b.handlers[eventType]
	b.mu.RUnlock()

	for _, handler := range handlers {
		// 反序列化事件并调用处理器
		// 实际实现需要根据事件类型反序列化到具体结构
		_ = handler(context.Background(), nil)
	}
}

// Close 关闭连接
func (b *NATSEventBus) Close() {
	b.conn.Close()
}
