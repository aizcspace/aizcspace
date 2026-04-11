# Usage 使用统计模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Prometheus**: `../../references/prometheus/`
  - 核心文件: `prometheus/storage/tsdb/` - 时序数据库存储
  - 核心文件: `prometheus/promql/` - 查询语言
  - 核心文件: `prometheus/scrape/` - 指标采集
  - 用途: 指标收集、时序存储、查询聚合

- **InfluxDB**: `../../references/influxdb/`
  - 核心文件: `influxdb/tsdb/engine/` - 时序引擎
  - 核心文件: `influxdb/query/` - 查询处理
  - 核心文件: `influxdb/services/retention/` - 数据保留策略
  - 用途: 高性能时序数据存储、数据压缩、自动降采样

- **Grafana**: `../../references/grafana/`
  - 核心文件: `grafana/pkg/api/dashboard.go` - 仪表板 API
  - 核心文件: `grafana/pkg/tsdb/` - 时序数据源
  - 核心文件: `grafana/pkg/services/alerting/` - 告警服务
  - 用途: 可视化、告警、仪表板

### 辅助参考
- **StatsD**: `../../references/statsd/`
  - 核心文件: `statsd/stats.js` - 指标聚合
  - 用途: 实时指标聚合、UDP 协议

- **OpenTelemetry**: `../../references/opentelemetry/`
  - 核心文件: `opentelemetry-go/sdk/metric/` - 指标 SDK
  - 核心文件: `opentelemetry-go/exporters/` - 导出器
  - 用途: 标准化指标收集、分布式追踪

- **Datadog Agent**: `../../references/datadog-agent/`
  - 核心文件: `datadog-agent/pkg/metrics/` - 指标处理
  - 核心文件: `datadog-agent/pkg/aggregator/` - 聚合器
  - 用途: 多源指标收集、智能聚合

### 架构对比

**Prometheus 架构**:
```
Prometheus:
├── Scraping (采集)
│   ├── Service Discovery (服务发现)
│   ├── Target Management (目标管理)
│   └── Pull Model (拉模式)
├── Storage (存储)
│   ├── TSDB (时序数据库)
│   ├── Compression (压缩)
│   └── Retention (保留策略)
├── Query (查询)
│   ├── PromQL (查询语言)
│   ├── Aggregation (聚合)
│   └── Functions (函数)
└── Alerting (告警)
    ├── Alert Rules (告警规则)
    ├── Alertmanager (告警管理)
    └── Notification (通知)
```

**InfluxDB 架构**:
```
InfluxDB:
├── Write Path (写入路径)
│   ├── Line Protocol (行协议)
│   ├── WAL (预写日志)
│   └── TSM Engine (时序引擎)
├── Storage (存储)
│   ├── Sharding (分片)
│   ├── Compression (压缩)
│   └── Downsampling (降采样)
├── Query (查询)
│   ├── InfluxQL (查询语言)
│   ├── Flux (新查询语言)
│   └── Continuous Queries (连续查询)
└── Retention (保留)
    ├── Retention Policies (保留策略)
    └── Auto-Deletion (自动删除)
```

**GAAS Usage 适配**:
```
GAAS Usage:
├── Collection - 参考 Prometheus + OpenTelemetry
│   ├── API 调用指标收集
│   ├── Token 使用量统计
│   ├── 资源消耗监控
│   └── 多租户隔离
├── Storage - 参考 InfluxDB
│   ├── PostgreSQL 时序表
│   ├── Redis 实时缓存
│   ├── 分片存储策略
│   └── 自动归档
├── Aggregation - 参考 Prometheus PromQL
│   ├── 实时聚合（分钟级）
│   ├── 小时/天/月汇总
│   ├── 多维度分组
│   └── 百分位计算
├── Quota - 扩展
│   ├── 配额管理
│   ├── 限流控制
│   ├── 超额告警
│   └── 自动扩容
└── Billing Integration - 扩展
    ├── 使用量计费
    ├── 账单生成
    ├── 成本分析
    └── 预算控制
```

### 代码示例

参考 `prometheus/storage/tsdb/db.go:200-300`:
```go
// 我们的使用量收集器（参考 Prometheus Scraper）
type UsageCollector struct {
    db        *sql.DB
    redis     *redis.Client
    interval  time.Duration
    metrics   map[string]*Metric
}

// 收集使用量（参考 Prometheus Scrape）
func (c *UsageCollector) Collect(ctx context.Context, userID string, metric *UsageMetric) error {
    // 1. 构建时序数据点（参考 Prometheus Sample）
    point := &DataPoint{
        Timestamp: time.Now().Unix(),
        UserID:    userID,
        Metric:    metric.Name,
        Value:     metric.Value,
        Labels: map[string]string{
            "service": metric.Service,
            "model":   metric.Model,
            "region":  metric.Region,
        },
    }

    // 2. 写入 Redis 缓冲（参考 Prometheus WAL）
    key := fmt.Sprintf("usage:%s:%d", userID, time.Now().Unix()/60)
    err := c.redis.HIncrByFloat(ctx, key, metric.Name, metric.Value).Err()
    if err != nil {
        return err
    }

    // 3. 设置过期时间（1小时）
    c.redis.Expire(ctx, key, time.Hour)

    // 4. 异步持久化到 PostgreSQL（参考 InfluxDB TSM）
    go c.persistToDatabase(point)

    return nil
}

// 持久化到数据库（参考 InfluxDB Write）
func (c *UsageCollector) persistToDatabase(point *DataPoint) error {
    query := `
        INSERT INTO usage_metrics (
            timestamp, user_id, metric_name, value, labels
        ) VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (timestamp, user_id, metric_name)
        DO UPDATE SET value = usage_metrics.value + EXCLUDED.value
    `

    labelsJSON, _ := json.Marshal(point.Labels)
    _, err := c.db.Exec(query,
        time.Unix(point.Timestamp, 0),
        point.UserID,
        point.Metric,
        point.Value,
        labelsJSON,
    )

    return err
}
```

参考 `prometheus/promql/engine.go:400-500`:
```go
// 查询使用量（参考 Prometheus PromQL）
type UsageQuery struct {
    db        *sql.DB
    redis     *redis.Client
}

// 查询聚合数据（参考 PromQL Range Query）
func (q *UsageQuery) QueryRange(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
    // 1. 检查 Redis 缓存（参考 Prometheus Query Cache）
    cacheKey := fmt.Sprintf("query:%s:%d:%d", req.UserID, req.StartTime, req.EndTime)
    if cached, err := q.redis.Get(ctx, cacheKey).Result(); err == nil {
        var result QueryResult
        json.Unmarshal([]byte(cached), &result)
        return &result, nil
    }

    // 2. 构建查询（参考 PromQL）
    query := `
        SELECT
            time_bucket($1, timestamp) AS bucket,
            metric_name,
            SUM(value) as total,
            AVG(value) as avg,
            MAX(value) as max,
            MIN(value) as min,
            percentile_cont(0.95) WITHIN GROUP (ORDER BY value) as p95
        FROM usage_metrics
        WHERE user_id = $2
          AND timestamp >= $3
          AND timestamp < $4
        GROUP BY bucket, metric_name
        ORDER BY bucket
    `

    // 3. 执行查询
    rows, err := q.db.QueryContext(ctx, query,
        req.Interval,
        req.UserID,
        time.Unix(req.StartTime, 0),
        time.Unix(req.EndTime, 0),
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    // 4. 解析结果（参考 Prometheus Result）
    result := &QueryResult{
        Series: make(map[string]*TimeSeries),
    }

    for rows.Next() {
        var bucket time.Time
        var metric string
        var total, avg, max, min, p95 float64

        rows.Scan(&bucket, &metric, &total, &avg, &max, &min, &p95)

        if _, ok := result.Series[metric]; !ok {
            result.Series[metric] = &TimeSeries{
                Metric: metric,
                Points: []DataPoint{},
            }
        }

        result.Series[metric].Points = append(result.Series[metric].Points, DataPoint{
            Timestamp: bucket.Unix(),
            Values: map[string]float64{
                "total": total,
                "avg":   avg,
                "max":   max,
                "min":   min,
                "p95":   p95,
            },
        })
    }

    // 5. 缓存结果（参考 Prometheus Cache）
    resultJSON, _ := json.Marshal(result)
    q.redis.Set(ctx, cacheKey, resultJSON, 5*time.Minute)

    return result, nil
}
```

参考 `influxdb/services/retention/service.go:100-200`:
```go
// 数据保留策略（参考 InfluxDB Retention Policy）
type RetentionService struct {
    db       *sql.DB
    policies map[string]*RetentionPolicy
}

type RetentionPolicy struct {
    Name       string
    Duration   time.Duration
    Interval   time.Duration
    Aggregation string
}

// 应用保留策略（参考 InfluxDB Retention Enforcement）
func (s *RetentionService) ApplyPolicies(ctx context.Context) error {
    for _, policy := range s.policies {
        // 1. 删除过期数据（参考 InfluxDB Drop Shard）
        if policy.Duration > 0 {
            cutoff := time.Now().Add(-policy.Duration)
            _, err := s.db.ExecContext(ctx,
                "DELETE FROM usage_metrics WHERE timestamp < $1",
                cutoff,
            )
            if err != nil {
                return err
            }
        }

        // 2. 降采样（参考 InfluxDB Continuous Query）
        if policy.Aggregation != "" {
            err := s.downsample(ctx, policy)
            if err != nil {
                return err
            }
        }
    }

    return nil
}

// 降采样（参考 InfluxDB Downsampling）
func (s *RetentionService) downsample(ctx context.Context, policy *RetentionPolicy) error {
    query := `
        INSERT INTO usage_metrics_hourly (timestamp, user_id, metric_name, value)
        SELECT
            time_bucket('1 hour', timestamp) as hour,
            user_id,
            metric_name,
            ` + policy.Aggregation + `(value) as value
        FROM usage_metrics
        WHERE timestamp >= NOW() - INTERVAL '2 hours'
          AND timestamp < NOW() - INTERVAL '1 hour'
        GROUP BY hour, user_id, metric_name
        ON CONFLICT (timestamp, user_id, metric_name) DO NOTHING
    `

    _, err := s.db.ExecContext(ctx, query)
    return err
}
```

### 核心创新

**相比 Prometheus 和 InfluxDB 的扩展**:
1. **多租户隔离**: 每个用户独立的使用量统计，支持组织级聚合
2. **实时配额**: 基于使用量的实时配额检查和限流控制
3. **计费集成**: 使用量直接关联到计费系统，自动生成账单
4. **多维度分析**: 支持按服务、模型、区域、时间等多维度分析
5. **预测告警**: 基于历史数据预测使用量趋势，提前告警
6. **成本优化**: 自动识别高成本操作，提供优化建议
7. **混合存储**: Redis 实时缓存 + PostgreSQL 持久化 + 时序表优化

## 模块职责

Usage 模块负责：
1. API 调用统计
2. 资源使用量统计
3. 用量计量和聚合
4. 使用报表生成
5. 配额管理和限流
6. 用量预警

## 目录结构

```
usage/
├── collector/         # 用量收集
│   ├── collector.go  # 收集器接口
│   ├── api.go        # API 调用收集
│   ├── resource.go   # 资源使用收集
│   └── batch.go      # 批量收集
├── meter/             # 计量器
│   ├── meter.go      # 计量器接口
│   ├── counter.go    # 计数器
│   ├── gauge.go      # 仪表
│   └── histogram.go  # 直方图
├── aggregator/        # 聚合器
│   ├── aggregator.go # 聚合器
│   ├── hourly.go     # 小时聚合
│   ├── daily.go      # 日聚合
│   └── monthly.go    # 月聚合
├── quota/             # 配额管理
│   ├── manager.go    # 配额管理器
│   ├── limiter.go    # 限流器
│   └── policy.go     # 配额策略
├── report/            # 报表生成
│   ├── generator.go  # 报表生成器
│   ├── template.go   # 报表模板
│   └── export.go     # 报表导出
└── alert/             # 用量预警
    ├── monitor.go    # 监控器
    ├── rule.go       # 预警规则
    └── notifier.go   # 通知器
```

## 核心功能

### 1. 用量收集

```go
// 用量收集器接口
type Collector interface {
    Collect(ctx context.Context, usage *Usage) error
    Flush(ctx context.Context) error
}

// 用量记录
type Usage struct {
    ID           string                 `json:"id"`
    UserID       string                 `json:"user_id"`
    WorkspaceID  string                 `json:"workspace_id"`
    ResourceType ResourceType           `json:"resource_type"`
    ResourceID   string                 `json:"resource_id"`
    Quantity     float64                `json:"quantity"`
    Unit         string                 `json:"unit"`
    Metadata     map[string]interface{} `json:"metadata"`
    Timestamp    time.Time              `json:"timestamp"`
}

// 资源类型
type ResourceType string
const (
    ResourceTypeAPICall    ResourceType = "api_call"
    ResourceTypeToken      ResourceType = "token"
    ResourceTypeStorage    ResourceType = "storage"
    ResourceTypeCompute    ResourceType = "compute"
    ResourceTypeBandwidth  ResourceType = "bandwidth"
)

// API 调用收集器
type APICollector struct {
    storage   storage.Storage
    buffer    []*Usage
    batchSize int
    mu        sync.Mutex
}

// 收集 API 调用
func (c *APICollector) Collect(ctx context.Context, usage *Usage) error {
    c.mu.Lock()
    defer c.mu.Unlock()

    // 添加到缓冲区
    c.buffer = append(c.buffer, usage)

    // 达到批量大小，刷新
    if len(c.buffer) >= c.batchSize {
        return c.flush(ctx)
    }

    return nil
}

// 刷新缓冲区
func (c *APICollector) flush(ctx context.Context) error {
    if len(c.buffer) == 0 {
        return nil
    }

    // 批量写入存储
    if err := c.storage.BatchInsertUsage(ctx, c.buffer); err != nil {
        return err
    }

    // 清空缓冲区
    c.buffer = c.buffer[:0]
    return nil
}

// 定时刷新
func (c *APICollector) StartAutoFlush(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            c.Flush(ctx)
            return
        case <-ticker.C:
            c.mu.Lock()
            c.flush(ctx)
            c.mu.Unlock()
        }
    }
}
```

### 2. 用量计量

```go
// 计量器接口
type Meter interface {
    Record(ctx context.Context, value float64, labels map[string]string) error
    Get(ctx context.Context, labels map[string]string) (float64, error)
}

// 计数器
type Counter struct {
    name    string
    storage storage.Storage
}

// 记录计数
func (c *Counter) Record(ctx context.Context, value float64, labels map[string]string) error {
    key := c.buildKey(labels)
    return c.storage.IncrBy(ctx, key, int64(value))
}

// 获取计数
func (c *Counter) Get(ctx context.Context, labels map[string]string) (float64, error) {
    key := c.buildKey(labels)
    val, err := c.storage.Get(ctx, key)
    if err != nil {
        return 0, err
    }
    return float64(val), nil
}

// 仪表（当前值）
type Gauge struct {
    name    string
    storage storage.Storage
}

// 设置值
func (g *Gauge) Set(ctx context.Context, value float64, labels map[string]string) error {
    key := g.buildKey(labels)
    return g.storage.Set(ctx, key, value)
}

// 直方图（分布统计）
type Histogram struct {
    name    string
    buckets []float64
    storage storage.Storage
}

// 观察值
func (h *Histogram) Observe(ctx context.Context, value float64, labels map[string]string) error {
    // 找到对应的桶
    bucket := h.findBucket(value)

    // 增加桶计数
    key := h.buildBucketKey(bucket, labels)
    return h.storage.IncrBy(ctx, key, 1)
}

// 获取分布
func (h *Histogram) GetDistribution(ctx context.Context, labels map[string]string) (map[float64]int64, error) {
    dist := make(map[float64]int64)

    for _, bucket := range h.buckets {
        key := h.buildBucketKey(bucket, labels)
        count, err := h.storage.Get(ctx, key)
        if err != nil {
            continue
        }
        dist[bucket] = count
    }

    return dist, nil
}
```

### 3. 用量聚合

```go
// 聚合器
type Aggregator struct {
    storage storage.Storage
}

// 聚合配置
type AggregationConfig struct {
    ResourceType ResourceType
    Interval     time.Duration
    Functions    []AggregateFunction
}

// 聚合函数
type AggregateFunction string
const (
    AggregateFunctionSum   AggregateFunction = "sum"
    AggregateFunctionAvg   AggregateFunction = "avg"
    AggregateFunctionMin   AggregateFunction = "min"
    AggregateFunctionMax   AggregateFunction = "max"
    AggregateFunctionCount AggregateFunction = "count"
)

// 聚合结果
type AggregationResult struct {
    UserID       string                 `json:"user_id"`
    ResourceType ResourceType           `json:"resource_type"`
    Period       time.Time              `json:"period"`
    Metrics      map[string]float64     `json:"metrics"`
}

// 按小时聚合
func (a *Aggregator) AggregateHourly(ctx context.Context, config AggregationConfig) error {
    now := time.Now()
    startTime := now.Truncate(time.Hour).Add(-time.Hour)
    endTime := now.Truncate(time.Hour)

    // 查询原始数据
    usages, err := a.storage.GetUsageByTimeRange(ctx, config.ResourceType, startTime, endTime)
    if err != nil {
        return err
    }

    // 按用户分组
    userUsages := make(map[string][]*Usage)
    for _, usage := range usages {
        userUsages[usage.UserID] = append(userUsages[usage.UserID], usage)
    }

    // 聚合每个用户的数据
    for userID, usages := range userUsages {
        result := &AggregationResult{
            UserID:       userID,
            ResourceType: config.ResourceType,
            Period:       startTime,
            Metrics:      make(map[string]float64),
        }

        // 应用聚合函数
        for _, fn := range config.Functions {
            result.Metrics[string(fn)] = a.applyFunction(fn, usages)
        }

        // 保存聚合结果
        if err := a.storage.SaveAggregation(ctx, result); err != nil {
            return err
        }
    }

    return nil
}

// 应用聚合函数
func (a *Aggregator) applyFunction(fn AggregateFunction, usages []*Usage) float64 {
    switch fn {
    case AggregateFunctionSum:
        var sum float64
        for _, u := range usages {
            sum += u.Quantity
        }
        return sum

    case AggregateFunctionAvg:
        if len(usages) == 0 {
            return 0
        }
        var sum float64
        for _, u := range usages {
            sum += u.Quantity
        }
        return sum / float64(len(usages))

    case AggregateFunctionMin:
        if len(usages) == 0 {
            return 0
        }
        min := usages[0].Quantity
        for _, u := range usages {
            if u.Quantity < min {
                min = u.Quantity
            }
        }
        return min

    case AggregateFunctionMax:
        if len(usages) == 0 {
            return 0
        }
        max := usages[0].Quantity
        for _, u := range usages {
            if u.Quantity > max {
                max = u.Quantity
            }
        }
        return max

    case AggregateFunctionCount:
        return float64(len(usages))

    default:
        return 0
    }
}
```

### 4. 配额管理

```go
// 配额管理器
type QuotaManager struct {
    storage storage.Storage
    limiter *RateLimiter
}

// 配额定义
type Quota struct {
    ID           string       `json:"id"`
    UserID       string       `json:"user_id"`
    ResourceType ResourceType `json:"resource_type"`
    Limit        int64        `json:"limit"`        // 配额限制
    Used         int64        `json:"used"`         // 已使用
    Period       QuotaPeriod  `json:"period"`       // 周期
    ResetAt      time.Time    `json:"reset_at"`     // 重置时间
}

// 配额周期
type QuotaPeriod string
const (
    QuotaPeriodHourly  QuotaPeriod = "hourly"
    QuotaPeriodDaily   QuotaPeriod = "daily"
    QuotaPeriodMonthly QuotaPeriod = "monthly"
)

// 检查配额
func (m *QuotaManager) CheckQuota(ctx context.Context, userID string, resourceType ResourceType, quantity int64) error {
    // 获取配额
    quota, err := m.storage.GetQuota(ctx, userID, resourceType)
    if err != nil {
        return err
    }

    // 检查是否需要重置
    if time.Now().After(quota.ResetAt) {
        quota.Used = 0
        quota.ResetAt = m.calculateNextReset(quota.Period)
    }

    // 检查是否超限
    if quota.Used+quantity > quota.Limit {
        return &QuotaExceededError{
            UserID:       userID,
            ResourceType: resourceType,
            Limit:        quota.Limit,
            Used:         quota.Used,
            Requested:    quantity,
        }
    }

    return nil
}

// 消费配额
func (m *QuotaManager) ConsumeQuota(ctx context.Context, userID string, resourceType ResourceType, quantity int64) error {
    // 检查配额
    if err := m.CheckQuota(ctx, userID, resourceType, quantity); err != nil {
        return err
    }

    // 增加使用量
    return m.storage.IncrQuotaUsed(ctx, userID, resourceType, quantity)
}

// 限流器
type RateLimiter struct {
    storage storage.Storage
}

// 限流配置
type RateLimitConfig struct {
    Rate     int           // 速率（次数）
    Interval time.Duration // 时间间隔
}

// 检查限流
func (l *RateLimiter) Allow(ctx context.Context, key string, config RateLimitConfig) (bool, error) {
    now := time.Now()
    windowStart := now.Truncate(config.Interval)

    // 获取当前窗口的计数
    count, err := l.storage.GetRateLimitCount(ctx, key, windowStart)
    if err != nil {
        return false, err
    }

    // 检查是否超限
    if count >= int64(config.Rate) {
        return false, nil
    }

    // 增加计数
    if err := l.storage.IncrRateLimitCount(ctx, key, windowStart); err != nil {
        return false, err
    }

    return true, nil
}
```

### 5. 使用报表

```go
// 报表生成器
type ReportGenerator struct {
    storage storage.Storage
}

// 报表类型
type ReportType string
const (
    ReportTypeUsageSummary ReportType = "usage_summary"
    ReportTypeCostAnalysis ReportType = "cost_analysis"
    ReportTypeTrend        ReportType = "trend"
)

// 报表请求
type ReportRequest struct {
    UserID       string       `json:"user_id"`
    Type         ReportType   `json:"type"`
    ResourceType ResourceType `json:"resource_type,omitempty"`
    StartTime    time.Time    `json:"start_time"`
    EndTime      time.Time    `json:"end_time"`
    GroupBy      string       `json:"group_by"` // day, week, month
}

// 报表数据
type Report struct {
    ID        string                 `json:"id"`
    Type      ReportType             `json:"type"`
    Data      interface{}            `json:"data"`
    CreatedAt time.Time              `json:"created_at"`
}

// 生成使用摘要报表
func (g *ReportGenerator) GenerateUsageSummary(ctx context.Context, req ReportRequest) (*Report, error) {
    // 查询聚合数据
    aggregations, err := g.storage.GetAggregations(ctx, req.UserID, req.StartTime, req.EndTime)
    if err != nil {
        return nil, err
    }

    // 按资源类型分组
    summary := make(map[ResourceType]*UsageSummary)
    for _, agg := range aggregations {
        if _, ok := summary[agg.ResourceType]; !ok {
            summary[agg.ResourceType] = &UsageSummary{
                ResourceType: agg.ResourceType,
            }
        }

        s := summary[agg.ResourceType]
        s.TotalUsage += agg.Metrics["sum"]
        s.AvgUsage = agg.Metrics["avg"]
        s.MaxUsage = math.Max(s.MaxUsage, agg.Metrics["max"])
        s.MinUsage = math.Min(s.MinUsage, agg.Metrics["min"])
    }

    return &Report{
        ID:        uuid.New().String(),
        Type:      ReportTypeUsageSummary,
        Data:      summary,
        CreatedAt: time.Now(),
    }, nil
}

// 使用摘要
type UsageSummary struct {
    ResourceType ResourceType `json:"resource_type"`
    TotalUsage   float64      `json:"total_usage"`
    AvgUsage     float64      `json:"avg_usage"`
    MaxUsage     float64      `json:"max_usage"`
    MinUsage     float64      `json:"min_usage"`
}
```

### 6. 用量预警

```go
// 预警监控器
type AlertMonitor struct {
    storage  storage.Storage
    notifier Notifier
    rules    []*AlertRule
}

// 预警规则
type AlertRule struct {
    ID           string       `json:"id"`
    Name         string       `json:"name"`
    ResourceType ResourceType `json:"resource_type"`
    Condition    string       `json:"condition"` // usage > 80% of quota
    Threshold    float64      `json:"threshold"`
    Enabled      bool         `json:"enabled"`
}

// 检查预警
func (m *AlertMonitor) Check(ctx context.Context) error {
    for _, rule := range m.rules {
        if !rule.Enabled {
            continue
        }

        // 获取所有用户的配额
        quotas, err := m.storage.GetAllQuotas(ctx, rule.ResourceType)
        if err != nil {
            continue
        }

        // 检查每个用户
        for _, quota := range quotas {
            usagePercent := float64(quota.Used) / float64(quota.Limit) * 100

            if usagePercent >= rule.Threshold {
                // 触发预警
                alert := &Alert{
                    RuleID:       rule.ID,
                    UserID:       quota.UserID,
                    ResourceType: rule.ResourceType,
                    Message:      fmt.Sprintf("Usage %.2f%% exceeds threshold %.2f%%", usagePercent, rule.Threshold),
                    Severity:     m.calculateSeverity(usagePercent),
                    Timestamp:    time.Now(),
                }

                // 发送通知
                if err := m.notifier.Notify(ctx, alert); err != nil {
                    slog.Error("failed to send alert", "error", err)
                }
            }
        }
    }

    return nil
}

// 预警
type Alert struct {
    RuleID       string       `json:"rule_id"`
    UserID       string       `json:"user_id"`
    ResourceType ResourceType `json:"resource_type"`
    Message      string       `json:"message"`
    Severity     string       `json:"severity"`
    Timestamp    time.Time    `json:"timestamp"`
}

// 通知器接口
type Notifier interface {
    Notify(ctx context.Context, alert *Alert) error
}
```

## 使用示例

```go
// 1. 收集 API 调用
collector := usage.NewAPICollector(storage, 100)
go collector.StartAutoFlush(ctx, 10*time.Second)

usage := &usage.Usage{
    UserID:       "user-123",
    WorkspaceID:  "ws-456",
    ResourceType: usage.ResourceTypeAPICall,
    ResourceID:   "claude-3-opus",
    Quantity:     1,
    Unit:         "call",
    Timestamp:    time.Now(),
}
collector.Collect(ctx, usage)

// 2. 检查配额
quotaManager := usage.NewQuotaManager(storage)
if err := quotaManager.CheckQuota(ctx, "user-123", usage.ResourceTypeAPICall, 1); err != nil {
    // 配额不足
    return err
}

// 3. 生成报表
reportGen := usage.NewReportGenerator(storage)
report, err := reportGen.GenerateUsageSummary(ctx, usage.ReportRequest{
    UserID:    "user-123",
    Type:      usage.ReportTypeUsageSummary,
    StartTime: time.Now().AddDate(0, -1, 0),
    EndTime:   time.Now(),
})
```

## 开发要点

1. **性能优化**
   - 批量写入
   - 异步收集
   - 数据聚合
   - 缓存热数据

2. **准确性**
   - 原子操作
   - 事务保证
   - 幂等性
   - 数据校验

3. **可扩展性**
   - 水平扩展
   - 分片存储
   - 时序数据库
   - 数据归档

4. **监控告警**
   - 实时监控
   - 阈值预警
   - 多渠道通知
   - 预警降噪
