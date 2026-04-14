package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/models"
	"github.com/nats-io/nats.go"
)

// MessageBus 消息总线接口
type MessageBus interface {
	// Publish 发布事件
	Publish(ctx context.Context, subject string, event *models.Event) error

	// Subscribe 订阅事件
	Subscribe(subject string, handler EventHandler) (*Subscription, error)

	// Request 发送请求并等待响应
	Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error)

	// Close 关闭连接
	Close() error
}

// EventHandler 事件处理函数
type EventHandler func(event *models.Event) error

// Subscription 订阅
type Subscription struct {
	sub *nats.Subscription
}

// Unsubscribe 取消订阅
func (s *Subscription) Unsubscribe() error {
	if s.sub != nil {
		return s.sub.Unsubscribe()
	}
	return nil
}

// NATSBus NATS消息总线实现
type NATSBus struct {
	conn *nats.Conn
}

// NewNATSBus 创建NATS消息总线
func NewNATSBus(url string) (*NATSBus, error) {
	conn, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &NATSBus{conn: conn}, nil
}

// Publish 发布事件
func (b *NATSBus) Publish(ctx context.Context, subject string, event *models.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	return b.conn.Publish(subject, data)
}

// Subscribe 订阅事件
func (b *NATSBus) Subscribe(subject string, handler EventHandler) (*Subscription, error) {
	sub, err := b.conn.Subscribe(subject, func(msg *nats.Msg) {
		var event models.Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return
		}
		handler(&event)
	})
	if err != nil {
		return nil, err
	}

	return &Subscription{sub: sub}, nil
}

// Request 发送请求并等待响应
func (b *NATSBus) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	return b.conn.Request(subject, data, timeout)
}

// Close 关闭连接
func (b *NATSBus) Close() error {
	b.conn.Close()
	return nil
}

// Subject helpers
func DeviceSubject(deviceID string, eventType models.EventType) string {
	return fmt.Sprintf("vphone.device.%s.%s", deviceID, eventType)
}

func TaskSubject(taskID string, eventType models.EventType) string {
	return fmt.Sprintf("vphone.task.%s.%s", taskID, eventType)
}

func AgentSubject(agentID string, eventType models.EventType) string {
	return fmt.Sprintf("vphone.agent.%s.%s", agentID, eventType)
}

// AgentsTaskSubject returns the broadcast subject for task dispatch to all agents.
func AgentsTaskSubject(eventType models.EventType) string {
	return fmt.Sprintf("vphone.agents.tasks.%s", eventType)
}

// MockBus 模拟消息总线 (用于测试)
type MockBus struct {
	handlers map[string][]EventHandler
	published []*models.Event
}

// NewMockBus 创建模拟消息总线
func NewMockBus() *MockBus {
	return &MockBus{
		handlers: make(map[string][]EventHandler),
		published: make([]*models.Event, 0),
	}
}

// Publish 发布事件 (模拟)
func (b *MockBus) Publish(ctx context.Context, subject string, event *models.Event) error {
	b.published = append(b.published, event)

	// 调用订阅者
	if handlers, ok := b.handlers[subject]; ok {
		for _, handler := range handlers {
			go handler(event)
		}
	}
	return nil
}

// Subscribe 订阅事件 (模拟)
func (b *MockBus) Subscribe(subject string, handler EventHandler) (*Subscription, error) {
	b.handlers[subject] = append(b.handlers[subject], handler)
	return &Subscription{}, nil
}

// Request 发送请求 (模拟)
func (b *MockBus) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	return nil, nil
}

// Close 关闭连接 (模拟)
func (b *MockBus) Close() error {
	return nil
}

// GetPublished 获取已发布的事件 (测试用)
func (b *MockBus) GetPublished() []*models.Event {
	return b.published
}
