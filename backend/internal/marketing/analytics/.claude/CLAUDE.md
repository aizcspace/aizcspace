# Marketing Analytics 模块

## 模块概述

营销数据分析服务，提供用户行为分析、转化漏斗、留存分析等功能。支持自定义指标和实时报表。

**核心特性**:
- 用户行为分析
- 转化漏斗分析
- 留存率计算
- 自定义指标
- 实时数据看板

## 核心功能

### 1. 事件追踪
收集和存储用户行为事件。

**技术实现**:
```go
type Event struct {
    UserID    string
    EventType string
    Properties map[string]interface{}
    Timestamp time.Time
}

func (ea *EventAnalyzer) Track(ctx context.Context, event *Event) error {
    return ea.stream.Publish(ctx, "events", event)
}
```

### 2. 漏斗分析
分析用户在转化路径上的流失情况。

### 3. 留存分析
计算不同时间段的用户留存率。

## 技术架构

### 依赖模块
- ClickHouse: 事件数据存储
- NATS: 事件流

### 被依赖模块
- backend/internal/marketing/ads: 广告效果分析

### 数据流
```
事件采集 → 数据清洗 → 指标计算 → 报表生成
```

## API 接口

### HTTP 接口
```
POST /api/v1/marketing/analytics/events
GET  /api/v1/marketing/analytics/funnel
GET  /api/v1/marketing/analytics/retention
GET  /api/v1/marketing/analytics/dashboard
```

## 配置说明

```yaml
analytics:
  clickhouse:
    host: localhost
    port: 9000
  retention_periods:
    - 1d
    - 7d
    - 30d
```

## 部署要求

- 端口: 8101
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
