package chain

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/aptos-labs/aptos-go-sdk"
)

// adEventSubscriber Ad 事件订阅器实现
type adEventSubscriber struct {
	client       *aptos.Client
	contractAddr string
	moduleName   string
	eventHandle  string
	pollInterval time.Duration
	isSubscribed bool
	lastSeqNum   uint64
}

// NewAdEventSubscriber 创建 Ad 事件订阅器
func NewAdEventSubscriber(nodeURL, contractAddr string) (*adEventSubscriber, error) {
	client, err := aptos.NewClient(aptos.Devnet)
	if err != nil {
		return nil, fmt.Errorf("create aptos client: %w", err)
	}

	return &adEventSubscriber{
		client:       client,
		contractAddr: contractAddr,
		moduleName:   "AdMatching",
		pollInterval: 5 * time.Second,
		lastSeqNum:   0,
	}, nil
}

// SubscribeCampaignCreated 订阅 CampaignCreated 事件
func (c *adChainClient) SubscribeCampaignCreated(ctx context.Context, handler func(event CampaignCreatedEvent)) error {
	subscriber := &adEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "AdMatching",
		eventHandle:  "campaign_created_events",
		pollInterval: 5 * time.Second,
	}

	// 启动轮询 goroutine
	go subscriber.pollCampaignCreatedEvents(ctx, handler, c.config.NodeURL)

	return nil
}

// pollCampaignCreatedEvents 轮询 CampaignCreated 事件
func (s *adEventSubscriber) pollCampaignCreatedEvents(ctx context.Context, handler func(event CampaignCreatedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "CampaignCreated", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var campaignEvent CampaignCreatedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &campaignEvent); err == nil {
					handler(campaignEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// SubscribeAdDisplayed 订阅 AdDisplayed 事件
func (c *adChainClient) SubscribeAdDisplayed(ctx context.Context, handler func(event AdDisplayedEvent)) error {
	subscriber := &adEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "AdMatching",
		eventHandle:  "ad_displayed_events",
		pollInterval: 3 * time.Second, // 广告展示事件更频繁
	}

	go subscriber.pollAdDisplayedEvents(ctx, handler, c.config.NodeURL)
	return nil
}

// pollAdDisplayedEvents 轮询 AdDisplayed 事件
func (s *adEventSubscriber) pollAdDisplayedEvents(ctx context.Context, handler func(event AdDisplayedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "AdDisplayed", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var displayEvent AdDisplayedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &displayEvent); err == nil {
					handler(displayEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// SubscribeUserRewardEarned 订阅 UserRewardEarned 事件
func (c *adChainClient) SubscribeUserRewardEarned(ctx context.Context, handler func(event UserRewardEarnedEvent)) error {
	subscriber := &adEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "AdMatching",
		eventHandle:  "user_reward_earned_events",
		pollInterval: 5 * time.Second,
	}

	go subscriber.pollUserRewardEarnedEvents(ctx, handler, c.config.NodeURL)
	return nil
}

// pollUserRewardEarnedEvents 轮询 UserRewardEarned 事件
func (s *adEventSubscriber) pollUserRewardEarnedEvents(ctx context.Context, handler func(event UserRewardEarnedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "UserRewardEarned", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var rewardEvent UserRewardEarnedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &rewardEvent); err == nil {
					handler(rewardEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// SubscribeUserRewardClaimed 订阅 UserRewardClaimed 事件
func (c *adChainClient) SubscribeUserRewardClaimed(ctx context.Context, handler func(event UserRewardClaimedEvent)) error {
	subscriber := &adEventSubscriber{
		contractAddr: c.contractAddr,
		moduleName:   "AdMatching",
		eventHandle:  "user_reward_claimed_events",
		pollInterval: 5 * time.Second,
	}

	go subscriber.pollUserRewardClaimedEvents(ctx, handler, c.config.NodeURL)
	return nil
}

// pollUserRewardClaimedEvents 轮询 UserRewardClaimed 事件
func (s *adEventSubscriber) pollUserRewardClaimedEvents(ctx context.Context, handler func(event UserRewardClaimedEvent), nodeURL string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := s.fetchEvents(nodeURL, s.eventHandle, "UserRewardClaimed", s.lastSeqNum)
			if err != nil {
				continue
			}

			for _, event := range events {
				var claimEvent UserRewardClaimedEvent
				data, _ := json.Marshal(event)
				if err := json.Unmarshal(data, &claimEvent); err == nil {
					handler(claimEvent)
					s.lastSeqNum++
				}
			}
		}
	}
}

// fetchEvents 从链上获取事件
func (s *adEventSubscriber) fetchEvents(nodeURL, eventHandle, eventType string, startSeqNum uint64) ([]any, error) {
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
func (s *adEventSubscriber) Unsubscribe() error {
	s.isSubscribed = false
	return nil
}

// AdEventBroadcaster 广告事件广播器
type AdEventBroadcaster struct {
	subscribers map[string][]chan any
	mu          sync.RWMutex
}

// NewAdEventBroadcaster 创建广告事件广播器
func NewAdEventBroadcaster() *AdEventBroadcaster {
	return &AdEventBroadcaster{
		subscribers: make(map[string][]chan any),
	}
}

// Subscribe 订阅特定类型的事件
func (b *AdEventBroadcaster) Subscribe(eventType string) chan any {
	ch := make(chan any, 100)
	b.mu.Lock()
	b.subscribers[eventType] = append(b.subscribers[eventType], ch)
	b.mu.Unlock()
	return ch
}

// Unsubscribe 取消订阅
func (b *AdEventBroadcaster) Unsubscribe(eventType string, ch chan any) {
	b.mu.Lock()
	defer b.mu.Unlock()

	subscribers := b.subscribers[eventType]
	for i, sub := range subscribers {
		if sub == ch {
			close(ch)
			b.subscribers[eventType] = append(subscribers[:i], subscribers[i+1:]...)
			break
		}
	}
}

// Broadcast 广播事件
func (b *AdEventBroadcaster) Broadcast(eventType string, event any) {
	b.mu.RLock()
	subscribers := b.subscribers[eventType]
	b.mu.RUnlock()

	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
			// 通道已满，丢弃事件
		}
	}
}
