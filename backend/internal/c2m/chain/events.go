package chain

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/gorilla/websocket"
)

// EventSubscriber 事件订阅器接口
type EventSubscriber interface {
	// Subscribe 订阅事件
	Subscribe(ctx context.Context, handler func(event any)) error
	// Unsubscribe 取消订阅
	Unsubscribe() error
}

// c2mEventSubscriber C2M 事件订阅器实现
type c2mEventSubscriber struct {
	client        *aptos.Client
	contractAddr  string
	moduleName    string
	eventHandle   string
	pollInterval  time.Duration
	isSubscribed  bool
	lastSeqNum    uint64
}

// NewC2MEventSubscriber 创建 C2M 事件订阅器
func NewC2MEventSubscriber(nodeURL, contractAddr string) (*c2mEventSubscriber, error) {
	client, err := aptos.NewClient(aptos.Devnet)
	if err != nil {
		return nil, fmt.Errorf("create aptos client: %w", err)
	}

	return &c2mEventSubscriber{
		client:       client,
		contractAddr: contractAddr,
		moduleName:   "SupplyDemandMatching",
		pollInterval: 5 * time.Second,
		lastSeqNum:   0,
	}, nil
}

// SubscribeDemandCreated 订阅 DemandCreated 事件
func (c *c2mChainClient) SubscribeDemandCreated(ctx context.Context, handler func(event DemandCreatedEvent)) error {
	subscriber := &c2mEventSubscriber{
		client:       nil, // 使用父客户端
		contractAddr: c.contractAddr,
		moduleName:   "SupplyDemandMatching",
		eventHandle:  "demand_created_events",
		pollInterval: 5 * time.Second,
	}

	// 启动轮询 goroutine
	go subscriber.pollDemandCreatedEvents(ctx, handler, c.config.NodeURL)

	return nil
}

// pollDemandCreatedEvents 轮询 DemandCreated 事件
func (s *c2mEventSubscriber) pollDemandCreatedEvents(ctx context.Context, handler func(event DemandCreatedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "DemandCreated", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var demandEvent DemandCreatedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &demandEvent); err == nil {
					handler(demandEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// SubscribeMatchConfirmed 订阅 MatchConfirmed 事件
func (c *c2mChainClient) SubscribeMatchConfirmed(ctx context.Context, handler func(event MatchConfirmedEvent)) error {
	subscriber := &c2mEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "SupplyDemandMatching",
		eventHandle:  "match_confirmed_events",
		pollInterval: 5 * time.Second,
	}

	go subscriber.pollMatchConfirmedEvents(ctx, handler, c.config.NodeURL)
	return nil
}

// pollMatchConfirmedEvents 轮询 MatchConfirmed 事件
func (s *c2mEventSubscriber) pollMatchConfirmedEvents(ctx context.Context, handler func(event MatchConfirmedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "MatchConfirmed", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var matchEvent MatchConfirmedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &matchEvent); err == nil {
					handler(matchEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// SubscribeMilestoneCompleted 订阅 MilestoneCompleted 事件
func (c *c2mChainClient) SubscribeMilestoneCompleted(ctx context.Context, handler func(event MilestoneCompletedEvent)) error {
	subscriber := &c2mEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "C2MEscrow",
		eventHandle:  "milestone_completed_events",
		pollInterval: 5 * time.Second,
	}

	go subscriber.pollMilestoneCompletedEvents(ctx, handler, c.config.NodeURL)
	return nil
}

// pollMilestoneCompletedEvents 轮询 MilestoneCompleted 事件
func (s *c2mEventSubscriber) pollMilestoneCompletedEvents(ctx context.Context, handler func(event MilestoneCompletedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "MilestoneCompleted", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var milestoneEvent MilestoneCompletedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &milestoneEvent); err == nil {
					handler(milestoneEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// fetchEvents 从链上获取事件
func (s *c2mEventSubscriber) fetchEvents(nodeURL, eventHandle, eventType string, startSeqNum uint64) ([]any, error) {
	url := fmt.Sprintf("%s/accounts/%s/events/%s/%s?start=%d&limit=100",
		nodeURL, s.contractAddr, eventHandle, eventType, startSeqNum)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch events: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var events []any
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("decode events: %w", err)
	}

	return events, nil
}

// Unsubscribe 取消订阅
func (s *c2mEventSubscriber) Unsubscribe() error {
	s.isSubscribed = false
	return nil
}

// WebSocketEventSubscriber WebSocket 事件订阅器（如果 Aptos 支持 WebSocket）
type WebSocketEventSubscriber struct {
	wsURL        string
	contractAddr string
	conn         *websocket.Conn
	handlers     map[string]func(event any)
}

// NewWebSocketEventSubscriber 创建 WebSocket 事件订阅器
func NewWebSocketEventSubscriber(wsURL, contractAddr string) (*WebSocketEventSubscriber, error) {
	return &WebSocketEventSubscriber{
		wsURL:        wsURL,
		contractAddr: contractAddr,
		handlers:     make(map[string]func(event any)),
	}, nil
}

// Subscribe 订阅特定事件类型
func (w *WebSocketEventSubscriber) Subscribe(eventType string, handler func(event any)) error {
	w.handlers[eventType] = handler
	return nil
}

// Connect 建立 WebSocket 连接并监听事件
func (w *WebSocketEventSubscriber) Connect(ctx context.Context) error {
	// 这里可以实现 WebSocket 连接逻辑
	// 目前 Aptos 主要使用 HTTP API，WebSocket 支持有限
	return fmt.Errorf("websocket not fully implemented")
}
