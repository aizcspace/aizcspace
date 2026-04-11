# TrendRadar 热点新闻聚合系统 - 功能配置文档

## 功能概述

TrendRadar 是 AI Innovation Hub 平台的智能新闻聚合和推送系统，支持从 11 个热榜平台和自定义 RSS 源采集热点新闻，进行智能分析和聚合，并通过多种渠道推送给用户。为 APP 用户和金融量化工作台提供实时新闻数据源。

**核心能力**:
- 📰 11 个热榜平台数据采集（今日头条、百度、微博、知乎等）
- 🔗 自定义 RSS 订阅源管理
- 🤖 AI 智能新闻分析和分类
- 📊 关键词匹配和热点追踪
- 📱 多渠道推送（飞书、钉钉、企业微信、Telegram 等 11 个渠道）
- 🎯 推送到 APP 用户和量化工作台
- 📈 数据统计和可视化

**参考项目**: TrendRadar (轻量级热点新闻聚合工具)

## 目录结构

```
src/features/admin/trendradar/
├── .claude/
│   └── CLAUDE.md                    # 本文件
├── pages/
│   ├── Dashboard.tsx                # 仪表板
│   ├── ConfigPage.tsx               # 配置管理
│   ├── TrendsPage.tsx               # 热点数据
│   ├── RSSPage.tsx                  # RSS 管理
│   └── PushHistoryPage.tsx          # 推送历史
├── components/
│   ├── config/
│   │   ├── PlatformConfig.tsx       # 平台配置
│   │   ├── RSSConfig.tsx            # RSS 源配置
│   │   ├── ChannelConfig.tsx        # 推送渠道配置
│   │   ├── ReportConfig.tsx         # 报告配置
│   │   └── KeywordConfig.tsx        # 关键词配置
│   ├── dashboard/
│   │   ├── TrendsDashboard.tsx      # 热点仪表板
│   │   ├── RealTimeMonitor.tsx      # 实时监控
│   │   ├── StatisticsCard.tsx       # 统计卡片
│   │   └── HotKeywordsChart.tsx     # 热词图表
│   ├── data/
│   │   ├── HotlistTable.tsx         # 热榜表格
│   │   ├── RSSTable.tsx             # RSS 表格
│   │   ├── KeywordAnalysis.tsx      # 关键词分析
│   │   ├── TrendHistory.tsx         # 趋势历史
│   │   └── NewsDetail.tsx           # 新闻详情
│   ├── push/
│   │   ├── PushHistoryTable.tsx     # 推送历史表格
│   │   ├── ManualPushDialog.tsx     # 手动推送对话框
│   │   ├── ScheduleConfig.tsx       # 定时配置
│   │   ├── ChannelStatus.tsx        # 渠道状态
│   │   └── PushPreview.tsx          # 推送预览
│   └── integration/
│       ├── AppPushConfig.tsx        # APP 推送配置
│       ├── QuantWorkbenchConfig.tsx # 量化工作台配置
│       └── WebhookConfig.tsx        # Webhook 配置
├── hooks/
│   ├── useTrendRadar.ts             # TrendRadar Hook
│   ├── useConfig.ts                 # 配置 Hook
│   ├── useTrends.ts                 # 热点数据 Hook
│   ├── useRSS.ts                    # RSS Hook
│   └── usePush.ts                   # 推送 Hook
├── services/
│   ├── trendradarApi.ts             # TrendRadar API
│   ├── configApi.ts                 # 配置 API
│   ├── trendsApi.ts                 # 热点数据 API
│   ├── rssApi.ts                    # RSS API
│   └── pushApi.ts                   # 推送 API
├── stores/
│   ├── trendradarStore.ts           # TrendRadar 状态管理
│   └── configStore.ts               # 配置状态管理
├── types/
│   ├── config.ts                    # 配置类型
│   ├── trend.ts                     # 热点类型
│   ├── rss.ts                       # RSS 类型
│   └── push.ts                      # 推送类型
└── utils/
    ├── platformParser.ts            # 平台解析工具
    ├── rssParser.ts                 # RSS 解析工具
    └── pushFormatter.ts             # 推送格式化工具
```

## 核心数据模型

### 配置模型
```typescript
interface TrendRadarConfig {
  id: string
  userId?: string                    // 用户级配置（可选）
  
  // 平台配置
  platforms: {
    enabled: boolean
    sources: {
      id: string                     // 'toutiao', 'baidu', 'weibo', etc.
      name: string
      enabled: boolean
    }[]
  }
  
  // RSS 配置
  rss: {
    enabled: boolean
    freshnessFilter: {
      enabled: boolean
      maxAgeDays: number
    }
    feeds: {
      id: string
      name: string
      url: string
      category: 'finance' | 'tech' | 'general' | 'other'
      maxAgeDays?: number
      enabled: boolean
    }[]
  }
  
  // 关键词配置
  keywords: {
    enabled: boolean
    words: string[]
    matchMode: 'any' | 'all'
  }
  
  // 报告配置
  report: {
    mode: 'daily' | 'current' | 'incremental'
    displayMode: 'keyword' | 'platform'
    rankThreshold: number
    maxNewsPerKeyword: number
  }
  
  // 显示配置
  display: {
    regionOrder: string[]
    regions: {
      hotlist: boolean
      newItems: boolean
      rss: boolean
      standalone: boolean
      aiAnalysis: boolean
    }
    standalone: {
      platforms: string[]
      rssFeeds: string[]
      maxItems: number
    }
  }
  
  // 推送配置
  push: {
    enabled: boolean
    schedule: string                 // Cron 表达式
    channels: {
      feishu: {
        enabled: boolean
        webhookUrls: string[]
      }
      dingtalk: {
        enabled: boolean
        webhookUrls: string[]
      }
      wework: {
        enabled: boolean
        webhookUrls: string[]
      }
      telegram: {
        enabled: boolean
        botTokens: string[]
        chatIds: string[]
      }
      email: {
        enabled: boolean
        from: string
        to: string[]
        smtp: {
          host: string
          port: number
          secure: boolean
          auth: {
            user: string
            pass: string
          }
        }
      }
      // ... 其他渠道
    }
  }
  
  // 集成配置
  integration: {
    appPush: {
      enabled: boolean
      targetUsers: 'all' | 'subscribed' | 'custom'
      userIds?: string[]
    }
    quantWorkbench: {
      enabled: boolean
      autoAnalyze: boolean           // 自动 FinGPT 分析
      categories: string[]
    }
  }
  
  createdAt: string
  updatedAt: string
}
```

### 热点数据模型
```typescript
interface Trend {
  id: string
  platformId: string
  platformName: string
  
  // 新闻信息
  title: string
  url: string
  rank?: number
  hotScore?: number
  
  // 元数据
  author?: string
  publishedAt?: string
  category?: string
  tags?: string[]
  
  // 关键词匹配
  matchedKeywords: string[]
  
  // 统计信息
  stats: {
    views?: number
    comments?: number
    shares?: number
  }
  
  // 状态
  isNew: boolean
  isPushed: boolean
  
  createdAt: string
  updatedAt: string
}
```

### RSS 数据模型
```typescript
interface RSSItem {
  id: string
  feedId: string
  feedName: string
  
  // 文章信息
  title: string
  link: string
  description?: string
  content?: string
  
  // 元数据
  author?: string
  publishedAt: string
  categories?: string[]
  
  // 关键词匹配
  matchedKeywords: string[]
  
  // 状态
  isNew: boolean
  isPushed: boolean
  
  createdAt: string
}
```

### 推送记录模型
```typescript
interface PushRecord {
  id: string
  
  // 推送信息
  channel: 'feishu' | 'dingtalk' | 'wework' | 'telegram' | 'email' | 'app' | 'quant' | 'other'
  channelName: string
  
  // 推送内容
  content: {
    type: 'hotlist' | 'rss' | 'combined'
    reportType: string
    mode: string
    itemCount: number
  }
  
  // 推送结果
  status: 'success' | 'failed' | 'partial'
  messageCount: number
  successCount: number
  failedCount: number
  errorMessage?: string
  
  // 接收者信息
  recipients?: {
    type: 'webhook' | 'user' | 'group'
    identifier: string
    status: 'success' | 'failed'
    error?: string
  }[]
  
  pushedAt: string
}
```

### 关键词分析模型
```typescript
interface KeywordAnalysis {
  keyword: string
  
  // 统计信息
  stats: {
    totalCount: number
    todayCount: number
    weekCount: number
    monthCount: number
  }
  
  // 趋势数据
  trend: {
    date: string
    count: number
  }[]
  
  // 相关新闻
  relatedNews: {
    title: string
    source: string
    url: string
    publishedAt: string
  }[]
  
  // 热度变化
  heatChange: {
    value: number
    percentage: number
    direction: 'up' | 'down' | 'stable'
  }
}
```

## 支持的平台

### 热榜平台（11个）
```typescript
const SUPPORTED_PLATFORMS = [
  { id: 'toutiao', name: '今日头条', category: 'news' },
  { id: 'baidu', name: '百度热搜', category: 'search' },
  { id: 'weibo', name: '微博', category: 'social' },
  { id: 'zhihu', name: '知乎', category: 'qa' },
  { id: 'douyin', name: '抖音', category: 'video' },
  { id: 'bilibili', name: 'bilibili', category: 'video' },
  { id: 'wallstreetcn', name: '华尔街见闻', category: 'finance' },
  { id: 'thepaper', name: '澎湃新闻', category: 'news' },
  { id: 'cailianshe', name: '财联社', category: 'finance' },
  { id: 'ifeng', name: '凤凰网', category: 'news' },
  { id: 'tieba', name: '贴吧', category: 'forum' }
]
```

### 推送渠道（11个）
```typescript
const PUSH_CHANNELS = [
  { id: 'feishu', name: '飞书', maxSize: 29 * 1024 },
  { id: 'dingtalk', name: '钉钉', maxSize: 20 * 1024 },
  { id: 'wework', name: '企业微信', maxSize: 4 * 1024 },
  { id: 'telegram', name: 'Telegram', maxSize: Infinity },
  { id: 'ntfy', name: 'ntfy', maxSize: Infinity },
  { id: 'bark', name: 'Bark', maxSize: 3.6 * 1024 },
  { id: 'slack', name: 'Slack', maxSize: 4 * 1024 },
  { id: 'email', name: '邮件', maxSize: Infinity },
  { id: 'webhook', name: '通用 Webhook', maxSize: Infinity },
  { id: 'app', name: 'APP 推送', maxSize: Infinity },
  { id: 'quant', name: '量化工作台', maxSize: Infinity }
]
```

## API 接口设计

### 配置管理 API
```typescript
// GET /api/v1/trendradar/config
interface GetConfigResponse {
  config: TrendRadarConfig
}

// PUT /api/v1/trendradar/config
interface UpdateConfigRequest {
  platforms?: Partial<TrendRadarConfig['platforms']>
  rss?: Partial<TrendRadarConfig['rss']>
  keywords?: Partial<TrendRadarConfig['keywords']>
  report?: Partial<TrendRadarConfig['report']>
  display?: Partial<TrendRadarConfig['display']>
  push?: Partial<TrendRadarConfig['push']>
  integration?: Partial<TrendRadarConfig['integration']>
}

interface UpdateConfigResponse {
  config: TrendRadarConfig
}

// POST /api/v1/trendradar/config/validate
interface ValidateConfigRequest {
  config: Partial<TrendRadarConfig>
}

interface ValidateConfigResponse {
  valid: boolean
  errors?: {
    field: string
    message: string
  }[]
}
```

### 热点数据 API
```typescript
// GET /api/v1/trendradar/trends
interface GetTrendsRequest {
  platformId?: string
  keywords?: string[]
  startDate?: string
  endDate?: string
  isNew?: boolean
  page?: number
  pageSize?: number
}

interface GetTrendsResponse {
  trends: Trend[]
  total: number
  page: number
  pageSize: number
}

// GET /api/v1/trendradar/trends/:id
interface GetTrendDetailResponse {
  trend: Trend
  relatedTrends?: Trend[]
}

// GET /api/v1/trendradar/trends/stats
interface GetTrendsStatsResponse {
  totalTrends: number
  todayTrends: number
  newTrends: number
  topKeywords: {
    keyword: string
    count: number
  }[]
  platformStats: {
    platformId: string
    platformName: string
    count: number
  }[]
}
```

### RSS 管理 API
```typescript
// GET /api/v1/trendradar/rss/feeds
interface GetRSSFeedsResponse {
  feeds: TrendRadarConfig['rss']['feeds']
}

// POST /api/v1/trendradar/rss/feeds
interface AddRSSFeedRequest {
  name: string
  url: string
  category: string
  maxAgeDays?: number
}

interface AddRSSFeedResponse {
  feed: TrendRadarConfig['rss']['feeds'][0]
}

// PUT /api/v1/trendradar/rss/feeds/:id
interface UpdateRSSFeedRequest {
  name?: string
  url?: string
  category?: string
  maxAgeDays?: number
  enabled?: boolean
}

// DELETE /api/v1/trendradar/rss/feeds/:id

// GET /api/v1/trendradar/rss/items
interface GetRSSItemsRequest {
  feedId?: string
  keywords?: string[]
  startDate?: string
  endDate?: string
  isNew?: boolean
  page?: number
  pageSize?: number
}

interface GetRSSItemsResponse {
  items: RSSItem[]
  total: number
}

// POST /api/v1/trendradar/rss/feeds/:id/refresh
interface RefreshRSSFeedResponse {
  success: boolean
  itemsCount: number
}
```

### 推送管理 API
```typescript
// GET /api/v1/trendradar/push/history
interface GetPushHistoryRequest {
  channel?: string
  status?: 'success' | 'failed' | 'partial'
  startDate?: string
  endDate?: string
  page?: number
  pageSize?: number
}

interface GetPushHistoryResponse {
  records: PushRecord[]
  total: number
  stats: {
    totalPushes: number
    successRate: number
    avgMessageCount: number
  }
}

// POST /api/v1/trendradar/push/manual
interface ManualPushRequest {
  channels: string[]
  content: {
    type: 'hotlist' | 'rss' | 'combined'
    trendIds?: string[]
    rssItemIds?: string[]
  }
  preview?: boolean
}

interface ManualPushResponse {
  success: boolean
  records: PushRecord[]
  preview?: {
    channel: string
    content: string
  }[]
}

// POST /api/v1/trendradar/push/test
interface TestChannelRequest {
  channel: string
  config: Record<string, any>
}

interface TestChannelResponse {
  success: boolean
  message: string
  latency?: number
}

// GET /api/v1/trendradar/push/status
interface GetPushStatusResponse {
  channels: {
    channel: string
    enabled: boolean
    status: 'healthy' | 'error' | 'unknown'
    lastPush?: string
    lastError?: string
  }[]
}
```

### 关键词分析 API
```typescript
// GET /api/v1/trendradar/keywords/analysis
interface GetKeywordAnalysisRequest {
  keywords?: string[]
  startDate?: string
  endDate?: string
}

interface GetKeywordAnalysisResponse {
  analyses: KeywordAnalysis[]
}

// GET /api/v1/trendradar/keywords/trending
interface GetTrendingKeywordsResponse {
  keywords: {
    keyword: string
    count: number
    change: number
    changePercent: number
  }[]
}
```

### 集成 API
```typescript
// POST /api/v1/trendradar/integration/app/push
interface PushToAppRequest {
  trends: Trend[]
  targetUsers: 'all' | 'subscribed' | 'custom'
  userIds?: string[]
}

interface PushToAppResponse {
  success: boolean
  pushedCount: number
}

// POST /api/v1/trendradar/integration/quant/push
interface PushToQuantRequest {
  news: (Trend | RSSItem)[]
  autoAnalyze: boolean
}

interface PushToQuantResponse {
  success: boolean
  analysisResults?: any[]
}
```

## 数据采集流程

### 采集架构
```
定时任务调度器 (Cron)
    ↓
数据采集服务 (Go)
    ├─ 热榜平台爬虫
    │  ├─ NewsNow API 调用
    │  ├─ 数据解析
    │  └─ 去重和过滤
    └─ RSS 订阅源采集
       ├─ RSS Feed 解析
       ├─ 新鲜度过滤
       └─ 关键词匹配
    ↓
数据存储 (PostgreSQL)
    ↓
数据分析和聚合
    ├─ 关键词统计
    ├─ 热度计算
    └─ 趋势分析
    ↓
推送分发
    ├─ 多渠道推送
    ├─ APP 推送
    └─ 量化工作台推送
```

### 采集配置
```typescript
interface CrawlerConfig {
  // 采集频率
  schedule: {
    hotlist: string              // Cron: '0 * * * *' (每小时)
    rss: string                  // Cron: '*/30 * * * *' (每30分钟)
  }
  
  // 重试配置
  retry: {
    maxRetries: number
    minWait: number              // 秒
    maxWait: number              // 秒
  }
  
  // 代理配置
  proxy?: {
    enabled: boolean
    url: string
  }
  
  // 并发控制
  concurrency: {
    maxConcurrent: number
    requestDelay: number         // 毫秒
  }
}
```

## 推送系统

### 推送流程
```
触发条件
├─ 定时推送 (Cron)
├─ 手动推送
└─ 事件触发 (新热点出现)
    ↓
内容准备
├─ 数据聚合
├─ 格式化
└─ 分批处理
    ↓
渠道分发
├─ 飞书/钉钉/企业微信
├─ Telegram/Email
├─ APP 推送
└─ 量化工作台
    ↓
结果记录
├─ 推送状态
├─ 错误日志
└─ 统计数据
```

### 推送格式化
```typescript
// 飞书格式
interface FeishuMessage {
  msg_type: 'interactive'
  card: {
    header: {
      title: {
        content: string
        tag: 'plain_text'
      }
    }
    elements: Array<{
      tag: 'div' | 'markdown' | 'hr'
      text?: {
        content: string
        tag: 'lark_md'
      }
    }>
  }
}

// 钉钉格式
interface DingtalkMessage {
  msgtype: 'markdown'
  markdown: {
    title: string
    text: string
  }
}

// 企业微信格式
interface WeworkMessage {
  msgtype: 'markdown'
  markdown: {
    content: string
  }
}
```

## UI 组件规范

### 仪表板 (Dashboard.tsx)
**布局**:
- 顶部：统计卡片（总热点数、今日新增、推送次数）
- 中间：实时热点流
- 右侧：热词云图

**交互**:
- 实时数据更新（WebSocket）
- 点击热点查看详情
- 快捷推送按钮

### 配置页面 (ConfigPage.tsx)
**布局**:
- 左侧：配置导航（平台、RSS、关键词、推送、集成）
- 右侧：配置表单

**交互**:
- 表单验证
- 实时保存
- 测试按钮

### 热点数据页面 (TrendsPage.tsx)
**布局**:
- 顶部：筛选器（平台、关键词、时间）
- 主体：热点表格
- 右侧：详情面板

**交互**:
- 表格排序和筛选
- 批量操作
- 导出数据

### 推送历史页面 (PushHistoryPage.tsx)
**布局**:
- 顶部：筛选器（渠道、状态、时间）
- 主体：推送记录表格
- 详情：推送内容预览

**交互**:
- 查看推送详情
- 重新推送
- 错误日志查看

## 开发规范

### 命名约定
- 组件文件：PascalCase
- Hook 文件：camelCase with `use` prefix
- 类型文件：camelCase

### 代码组织
- 每个页面组件独立文件
- 复用组件放在 `components/` 目录
- 业务逻辑封装在 Hook 中

### 性能优化
- 使用 `React.memo` 优化列表组件
- 热点数据使用虚拟滚动
- 推送历史分页加载

### 错误处理
- 所有 API 调用必须有错误处理
- 推送失败显示重试按钮
- 配置验证错误提示

## 测试要求

### 单元测试
- Hook 测试覆盖率 > 80%
- 工具函数测试覆盖率 100%

### 集成测试
- 数据采集测试
- 推送系统测试

### E2E 测试
- 完整配置流程
- 手动推送流程

## 部署配置

### 环境变量
```bash
# TrendRadar 服务 API
VITE_TRENDRADAR_API_URL=https://api.aizcspace.com/trendradar

# 数据采集配置
TRENDRADAR_CRAWLER_SCHEDULE_HOTLIST=0 * * * *
TRENDRADAR_CRAWLER_SCHEDULE_RSS=*/30 * * * *

# 推送配置
TRENDRADAR_PUSH_SCHEDULE=0 9,18 * * *

# 代理配置
TRENDRADAR_PROXY_ENABLED=false
TRENDRADAR_PROXY_URL=http://proxy.example.com:8080
```

### 后端服务部署

#### Go 服务
```go
// backend/services/trendradar-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── crawler/
│   │   ├── hotlist.go
│   │   └── rss.go
│   ├── analyzer/
│   │   └── keyword.go
│   ├── pusher/
│   │   ├── feishu.go
│   │   ├── dingtalk.go
│   │   └── telegram.go
│   └── storage/
│       └── postgres.go
└── pkg/
    └── config/
        └── config.go
```

#### K8S 部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: trendradar-service
spec:
  replicas: 2
  template:
    spec:
      containers:
      - name: trendradar
        image: trendradar-service:latest
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: trendradar-secrets
              key: database-url
```

## 常见问题

### Q: 如何添加新的热榜平台？
A: 在配置中添加平台信息，后端实现对应的爬虫逻辑。

### Q: 推送失败如何处理？
A: 系统会自动重试，可以在推送历史中查看错误日志并手动重新推送。

### Q: 如何避免重复推送？
A: 系统会记录已推送的新闻，使用 `incremental` 模式只推送新增内容。

### Q: RSS 源更新频率如何控制？
A: 在 RSS 配置中设置更新频率，默认每 30 分钟更新一次。

### Q: 如何集成到量化工作台？
A: 在集成配置中启用量化工作台推送，系统会自动将新闻推送到量化工作台并触发 FinGPT 分析。

---

**最后更新**: 2026-01-24
**维护者**: AI Innovation Hub Team
**版本**: v1.0.0
