package events

import (
	"context"
	"time"
)

// Event 基础事件接口
type Event interface {
	GetType() string
	GetAggregateID() string
	GetTimestamp() time.Time
	GetVersion() int
}

// BaseEvent 基础事件结构
type BaseEvent struct {
	Type        string
	AggregateID string
	Timestamp   time.Time
	Version     int
}

func (e BaseEvent) GetType() string        { return e.Type }
func (e BaseEvent) GetAggregateID() string { return e.AggregateID }
func (e BaseEvent) GetTimestamp() time.Time { return e.Timestamp }
func (e BaseEvent) GetVersion() int        { return e.Version }

// EventBus 事件总线接口
type EventBus interface {
	// Publish 发布事件
	Publish(ctx context.Context, event Event) error

	// Subscribe 订阅事件
	Subscribe(eventType string, handler EventHandler) error

	// Unsubscribe 取消订阅
	Unsubscribe(eventType string, handler EventHandler) error
}

// EventHandler 事件处理器
type EventHandler func(ctx context.Context, event Event) error

// EventStore 事件存储接口
type EventStore interface {
	// Save 保存事件
	Save(ctx context.Context, events []Event) error

	// GetEvents 获取聚合根的所有事件
	GetEvents(ctx context.Context, aggregateID string) ([]Event, error)

	// GetEventsByType 获取指定类型的事件
	GetEventsByType(ctx context.Context, eventType string, from, to time.Time) ([]Event, error)
}
