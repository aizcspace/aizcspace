// Package usage 提供统一的使用量追踪服务
// 用于计费、统计、限流等场景
package usage

import (
	"context"
	"sync"
	"time"
)

// Record 使用记录
type Record struct {
	ID        string                 `json:"id"`
	EntityID  string                 `json:"entity_id"`  // 实体ID (用户ID、矿工ID等)
	EntityType string                `json:"entity_type"` // 实体类型 (user, miner, api_key等)
	Resource  string                 `json:"resource"`    // 资源类型 (api_call, token, compute_time等)
	Amount    int64                  `json:"amount"`      // 使用量
	Unit      string                 `json:"unit"`        // 单位 (requests, tokens, seconds)
	Cost      int64                  `json:"cost"`        // 成本 (可选)
	Metadata  map[string]interface{} `json:"metadata"`    // 元数据
	Timestamp time.Time              `json:"timestamp"`
}

// Aggregation 聚合统计
type Aggregation struct {
	EntityID     string    `json:"entity_id"`
	EntityType   string    `json:"entity_type"`
	Resource     string    `json:"resource"`
	Period       string    `json:"period"` // hour, day, month
	PeriodStart  time.Time `json:"period_start"`
	PeriodEnd    time.Time `json:"period_end"`
	TotalAmount  int64     `json:"total_amount"`
	TotalCost    int64     `json:"total_cost"`
	RequestCount int64     `json:"request_count"`
}

// TrackerConfig 追踪器配置
type TrackerConfig struct {
	// 聚合窗口大小
	AggregationWindow time.Duration
	// 最大内存记录数
	MaxInMemoryRecords int
	// 是否启用实时聚合
	EnableRealtimeAggregation bool
	// 存储后端 (memory, redis, database)
	StorageBackend string
}

// DefaultConfig 返回默认配置
func DefaultConfig() TrackerConfig {
	return TrackerConfig{
		AggregationWindow:         time.Hour,
		MaxInMemoryRecords:        10000,
		EnableRealtimeAggregation: true,
		StorageBackend:            "memory",
	}
}

// Storage 存储接口
type Storage interface {
	Save(ctx context.Context, record *Record) error
	Query(ctx context.Context, filter QueryFilter) ([]*Record, error)
	Aggregate(ctx context.Context, filter QueryFilter, period string) ([]*Aggregation, error)
}

// QueryFilter 查询过滤器
type QueryFilter struct {
	EntityID    string
	EntityType  string
	Resource    string
	StartTime   *time.Time
	EndTime     *time.Time
	Limit       int
	Offset      int
}

// Tracker 使用量追踪器
type Tracker struct {
	config    TrackerConfig
	storage   Storage
	records   []*Record
	mu        sync.RWMutex
	aggCache  map[string]*Aggregation
	stopCh    chan struct{}
}

// NewTracker 创建新的使用量追踪器
func NewTracker(config TrackerConfig, storage Storage) *Tracker {
	if storage == nil {
		storage = NewMemoryStorage()
	}
	t := &Tracker{
		config:   config,
		storage:  storage,
		records:  make([]*Record, 0),
		aggCache: make(map[string]*Aggregation),
		stopCh:   make(chan struct{}),
	}

	if config.EnableRealtimeAggregation {
		go t.aggregationWorker()
	}

	return t
}

// Track 记录使用量
func (t *Tracker) Track(ctx context.Context, record *Record) error {
	if record.ID == "" {
		record.ID = generateID()
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}

	// 保存到存储
	if err := t.storage.Save(ctx, record); err != nil {
		return err
	}

	// 更新内存缓存
	t.mu.Lock()
	t.records = append(t.records, record)
	if len(t.records) > t.config.MaxInMemoryRecords {
		t.records = t.records[len(t.records)-t.config.MaxInMemoryRecords:]
	}
	t.mu.Unlock()

	// 实时聚合更新
	if t.config.EnableRealtimeAggregation {
		t.updateAggregation(record)
	}

	return nil
}

// TrackSimple 简化版记录
func (t *Tracker) TrackSimple(ctx context.Context, entityID, entityType, resource string, amount int64, unit string) error {
	return t.Track(ctx, &Record{
		EntityID:   entityID,
		EntityType: entityType,
		Resource:   resource,
		Amount:     amount,
		Unit:       unit,
		Timestamp:  time.Now(),
	})
}

// Query 查询使用记录
func (t *Tracker) Query(ctx context.Context, filter QueryFilter) ([]*Record, error) {
	return t.storage.Query(ctx, filter)
}

// GetAggregation 获取聚合统计
func (t *Tracker) GetAggregation(ctx context.Context, entityID, entityType, resource, period string, startTime, endTime time.Time) (*Aggregation, error) {
	key := aggregationKey(entityID, entityType, resource, period, startTime)

	t.mu.RLock()
	if agg, ok := t.aggCache[key]; ok {
		t.mu.RUnlock()
		return agg, nil
	}
	t.mu.RUnlock()

	// 从存储查询
	filter := QueryFilter{
		EntityID:   entityID,
		EntityType: entityType,
		Resource:   resource,
		StartTime:  &startTime,
		EndTime:    &endTime,
	}
	aggs, err := t.storage.Aggregate(ctx, filter, period)
	if err != nil {
		return nil, err
	}
	if len(aggs) > 0 {
		return aggs[0], nil
	}

	return &Aggregation{
		EntityID:   entityID,
		EntityType: entityType,
		Resource:   resource,
		Period:     period,
		PeriodStart: startTime,
		PeriodEnd:   endTime,
	}, nil
}

// GetStats 获取统计信息
func (t *Tracker) GetStats() map[string]interface{} {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return map[string]interface{}{
		"in_memory_records": len(t.records),
		"aggregation_cache_size": len(t.aggCache),
		"config": t.config,
	}
}

// Stop 停止追踪器
func (t *Tracker) Stop() {
	close(t.stopCh)
}

// 内部方法: 聚合工作协程
func (t *Tracker) aggregationWorker() {
	ticker := time.NewTicker(t.config.AggregationWindow)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			t.flushAggregationCache()
		case <-t.stopCh:
			return
		}
	}
}

// 内部方法: 更新聚合缓存
func (t *Tracker) updateAggregation(record *Record) {
	now := time.Now()
	periods := []string{"hour", "day", "month"}

	for _, period := range periods {
		startTime := truncateToPeriod(now, period)
		key := aggregationKey(record.EntityID, record.EntityType, record.Resource, period, startTime)

		t.mu.Lock()
		agg, ok := t.aggCache[key]
		if !ok {
			agg = &Aggregation{
				EntityID:    record.EntityID,
				EntityType:  record.EntityType,
				Resource:    record.Resource,
				Period:      period,
				PeriodStart: startTime,
				PeriodEnd:   startTime.Add(periodDuration(period)),
			}
			t.aggCache[key] = agg
		}
		agg.TotalAmount += record.Amount
		agg.TotalCost += record.Cost
		agg.RequestCount++
		t.mu.Unlock()
	}
}

// 内部方法: 刷新聚合缓存
func (t *Tracker) flushAggregationCache() {
	t.mu.Lock()
	// 这里可以将聚合数据持久化到存储
	t.aggCache = make(map[string]*Aggregation)
	t.mu.Unlock()
}

// MemoryStorage 内存存储实现
type MemoryStorage struct {
	records []*Record
	mu      sync.RWMutex
}

// NewMemoryStorage 创建内存存储
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		records: make([]*Record, 0),
	}
}

// Save 保存记录
func (m *MemoryStorage) Save(ctx context.Context, record *Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = append(m.records, record)
	return nil
}

// Query 查询记录
func (m *MemoryStorage) Query(ctx context.Context, filter QueryFilter) ([]*Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []*Record
	for _, r := range m.records {
		if filter.EntityID != "" && r.EntityID != filter.EntityID {
			continue
		}
		if filter.EntityType != "" && r.EntityType != filter.EntityType {
			continue
		}
		if filter.Resource != "" && r.Resource != filter.Resource {
			continue
		}
		if filter.StartTime != nil && r.Timestamp.Before(*filter.StartTime) {
			continue
		}
		if filter.EndTime != nil && r.Timestamp.After(*filter.EndTime) {
			continue
		}
		results = append(results, r)
	}

	// 应用分页
	if filter.Offset > 0 {
		if filter.Offset >= len(results) {
			return []*Record{}, nil
		}
		results = results[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(results) {
		results = results[:filter.Limit]
	}

	return results, nil
}

// Aggregate 聚合统计
func (m *MemoryStorage) Aggregate(ctx context.Context, filter QueryFilter, period string) ([]*Aggregation, error) {
	records, err := m.Query(ctx, filter)
	if err != nil {
		return nil, err
	}

	aggMap := make(map[string]*Aggregation)
	for _, r := range records {
		startTime := truncateToPeriod(r.Timestamp, period)
		key := aggregationKey(r.EntityID, r.EntityType, r.Resource, period, startTime)

		agg, ok := aggMap[key]
		if !ok {
			agg = &Aggregation{
				EntityID:    r.EntityID,
				EntityType:  r.EntityType,
				Resource:    r.Resource,
				Period:      period,
				PeriodStart: startTime,
				PeriodEnd:   startTime.Add(periodDuration(period)),
			}
			aggMap[key] = agg
		}
		agg.TotalAmount += r.Amount
		agg.TotalCost += r.Cost
		agg.RequestCount++
	}

	results := make([]*Aggregation, 0, len(aggMap))
	for _, agg := range aggMap {
		results = append(results, agg)
	}
	return results, nil
}

// 辅助函数
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

func aggregationKey(entityID, entityType, resource, period string, startTime time.Time) string {
	return entityID + ":" + entityType + ":" + resource + ":" + period + ":" + startTime.Format("2006010215")
}

func truncateToPeriod(t time.Time, period string) time.Time {
	switch period {
	case "hour":
		return t.Truncate(time.Hour)
	case "day":
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	case "month":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	default:
		return t
	}
}

func periodDuration(period string) time.Duration {
	switch period {
	case "hour":
		return time.Hour
	case "day":
		return 24 * time.Hour
	case "month":
		return 30 * 24 * time.Hour
	default:
		return time.Hour
	}
}
