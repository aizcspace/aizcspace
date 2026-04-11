# Marketing Workbench - 营销工作台

## 模块概述

营销工作台是 GAAS Platform 的第五大工作台，为项目方提供全方位的营销解决方案，包括内容创作、社交媒体管理、广告投放、数据分析等功能。

**核心价值**:
- 🎨 AI 驱动的内容创作（文案、海报、视频）
- 📱 多平台社交媒体管理（Twitter、Discord、Telegram）
- 💰 广告投放和 ROI 分析
- 📊 营销数据分析和用户画像
- 🤖 自动化营销工作流
- 🎯 精准用户触达和转化

## 技术栈

### 后端
- **语言**: Go 1.23+
- **AI 集成**: LiteLLM (多模型支持)
- **社交媒体 API**: Twitter API v2, Discord Bot, Telegram Bot
- **广告平台**: Google Ads API, Facebook Ads API
- **数据分析**: ClickHouse (时序数据), PostgreSQL (关系数据)
- **任务调度**: NATS JetStream + Cron

### 前端
- **框架**: React 19 + TypeScript
- **图表**: ECharts 5.6, Recharts
- **编辑器**: TipTap (富文本), Fabric.js (图片编辑)
- **日历**: FullCalendar (内容排期)

## 目录结构

```
backend/internal/marketing/
├── CLAUDE.md                    # 本文档
├── service.go                   # 营销服务主入口
├── content/                     # 内容创作模块
│   ├── generator.go            # AI 内容生成器
│   ├── copywriter.go           # 文案生成
│   ├── poster.go               # 海报生成
│   ├── video.go                # 短视频生成
│   └── template.go             # 模板管理
├── social/                      # 社交媒体管理
│   ├── twitter.go              # Twitter 集成
│   ├── discord.go              # Discord 集成
│   ├── telegram.go             # Telegram 集成
│   ├── scheduler.go            # 内容排期
│   └── analytics.go            # 社交数据分析
├── ads/                         # 广告投放模块
│   ├── google_ads.go           # Google Ads
│   ├── facebook_ads.go         # Facebook Ads
│   ├── twitter_ads.go          # Twitter Ads
│   ├── campaign.go             # 广告活动管理
│   └── roi.go                  # ROI 分析
├── analytics/                   # 数据分析模块
│   ├── user_profile.go         # 用户画像
│   ├── funnel.go               # 转化漏斗
│   ├── cohort.go               # 群组分析
│   ├── attribution.go          # 归因分析
│   └── dashboard.go            # 数据看板
├── automation/                  # 自动化模块
│   ├── workflow.go             # 营销工作流
│   ├── trigger.go              # 触发器
│   ├── action.go               # 自动化动作
│   └── ab_test.go              # A/B 测试
├── crm/                         # 客户关系管理
│   ├── contact.go              # 联系人管理
│   ├── segment.go              # 用户分群
│   ├── tag.go                  # 标签管理
│   └── lifecycle.go            # 生命周期管理
└── repository/                  # 数据访问层
    ├── content_repo.go
    ├── campaign_repo.go
    ├── analytics_repo.go
    └── crm_repo.go

frontend/src/features/console/marketing/
├── content/                     # 内容创作界面
│   ├── ContentGenerator.tsx   # 内容生成器
│   ├── CopyWriter.tsx          # 文案编辑器
│   ├── PosterDesigner.tsx      # 海报设计器
│   └── VideoCreator.tsx        # 视频创作器
├── social/                      # 社交媒体管理
│   ├── SocialDashboard.tsx     # 社交媒体看板
│   ├── PostScheduler.tsx       # 内容排期
│   ├── UnifiedInbox.tsx        # 统一收件箱
│   └── SocialAnalytics.tsx     # 社交数据分析
├── ads/                         # 广告投放
│   ├── CampaignList.tsx        # 广告列表
│   ├── CampaignCreator.tsx     # 创建广告
│   ├── AdPerformance.tsx       # 广告效果
│   └── ROIAnalysis.tsx         # ROI 分析
├── analytics/                   # 数据看板
│   ├── MarketingDashboard.tsx  # 营销看板
│   ├── UserProfile.tsx         # 用户画像
│   ├── ConversionFunnel.tsx    # 转化漏斗
│   └── AttributionReport.tsx   # 归因报告
├── automation/                  # 自动化
│   ├── WorkflowEditor.tsx      # 工作流编辑器
│   ├── TriggerConfig.tsx       # 触发器配置
│   └── ABTestManager.tsx       # A/B 测试管理
├── components/                  # 通用组件
├── hooks/                       # 自定义 Hooks
├── store/                       # 状态管理
└── api/                         # API 调用
```

## 核心功能

### 1. AI 内容创作 ⭐⭐⭐

**功能描述**: 使用 AI 自动生成营销内容

**支持类型**:
- 📝 文案生成（推文、博客、邮件）
- 🎨 海报生成（活动海报、产品宣传）
- 🎬 短视频生成（15-60秒营销视频）
- 📄 白皮书生成（项目介绍、技术文档）

**实现示例**:
```go
// content/generator.go
package content

import (
    "context"
    "fmt"
)

type ContentGenerator struct {
    llmClient   LLMClient
    imageGen    ImageGenerator
    videoGen    VideoGenerator
}

// 生成营销文案
func (g *ContentGenerator) GenerateCopy(ctx context.Context, req *CopyRequest) (*CopyResponse, error) {
    prompt := fmt.Sprintf(`
作为专业的营销文案撰写者，为以下产品生成吸引人的营销文案：

产品名称: %s
产品类型: %s
目标受众: %s
营销目标: %s
语气风格: %s
字数限制: %d

要求：
1. 突出产品核心价值
2. 使用情感化语言
3. 包含行动号召（CTA）
4. 符合目标受众特征
`, req.ProductName, req.ProductType, req.TargetAudience, req.Goal, req.Tone, req.MaxWords)

    resp, err := g.llmClient.ChatCompletion(ctx, prompt)
    if err != nil {
        return nil, err
    }

    return &CopyResponse{
        Content: resp.Content,
        Tokens:  resp.Tokens,
    }, nil
}

// 生成营销海报
func (g *ContentGenerator) GeneratePoster(ctx context.Context, req *PosterRequest) (*PosterResponse, error) {
    // 1. 生成海报文案
    copyResp, err := g.GenerateCopy(ctx, &CopyRequest{
        ProductName:    req.ProductName,
        ProductType:    req.ProductType,
        TargetAudience: req.TargetAudience,
        Goal:           "吸引眼球",
        Tone:           "简洁有力",
        MaxWords:       50,
    })
    if err != nil {
        return nil, err
    }

    // 2. 生成海报图片
    imagePrompt := fmt.Sprintf("Marketing poster for %s, %s style, high quality, professional",
        req.ProductName, req.Style)

    imageResp, err := g.imageGen.Generate(ctx, imagePrompt)
    if err != nil {
        return nil, err
    }

    // 3. 合成海报（图片 + 文案）
    posterURL, err := g.composePoster(imageResp.ImageURL, copyResp.Content, req.Template)
    if err != nil {
        return nil, err
    }

    return &PosterResponse{
        PosterURL: posterURL,
        Copy:      copyResp.Content,
    }, nil
}
```

### 2. 社交媒体管理 ⭐⭐⭐

**功能描述**: 统一管理多个社交媒体平台

**支持平台**:
- Twitter (推文、回复、DM)
- Discord (服务器管理、公告)
- Telegram (频道、群组)
- Reddit (帖子、评论)

**核心功能**:
- 📅 内容排期发布
- 💬 统一收件箱（所有平台消息）
- 📊 社交数据分析
- 🤖 自动回复和互动

**实现示例**:
```go
// social/scheduler.go
package social

import (
    "context"
    "time"
)

type SocialScheduler struct {
    twitterClient  TwitterClient
    discordClient  DiscordClient
    telegramClient TelegramClient
    cronService    CronService
    repo           Repository
}

// 排期发布内容
func (s *SocialScheduler) SchedulePost(ctx context.Context, req *ScheduleRequest) error {
    // 1. 保存到数据库
    post := &ScheduledPost{
        Content:     req.Content,
        Platforms:   req.Platforms,
        ScheduledAt: req.ScheduledAt,
        Status:      "pending",
    }

    if err := s.repo.CreateScheduledPost(ctx, post); err != nil {
        return err
    }

    // 2. 创建定时任务
    jobID, err := s.cronService.AddJob(req.ScheduledAt, func() {
        s.publishPost(ctx, post)
    })
    if err != nil {
        return err
    }

    post.JobID = jobID
    return s.repo.UpdateScheduledPost(ctx, post)
}

// 发布内容到多个平台
func (s *SocialScheduler) publishPost(ctx context.Context, post *ScheduledPost) {
    for _, platform := range post.Platforms {
        switch platform {
        case "twitter":
            s.twitterClient.Tweet(ctx, post.Content)
        case "discord":
            s.discordClient.SendMessage(ctx, post.ChannelID, post.Content)
        case "telegram":
            s.telegramClient.SendMessage(ctx, post.ChatID, post.Content)
        }
    }

    post.Status = "published"
    post.PublishedAt = time.Now()
    s.repo.UpdateScheduledPost(ctx, post)
}
```

### 3. 广告投放管理 ⭐⭐

**功能描述**: 统一管理多平台广告投放

**支持平台**:
- Google Ads (搜索广告、展示广告)
- Facebook Ads (信息流广告)
- Twitter Ads (推广推文)

**核心功能**:
- 💰 预算管理和分配
- 🎯 受众定向
- 📊 实时监控和优化
- 💹 ROI 分析

### 4. 营销数据分析 ⭐⭐⭐

**功能描述**: 全方位的营销数据分析

**分析维度**:
- 👥 用户画像（人口统计、行为特征）
- 🔄 转化漏斗（从曝光到转化）
- 📈 群组分析（留存、活跃度）
- 🎯 归因分析（哪个渠道带来转化）

## API 接口

### 内容创作 API

```
POST   /api/v1/marketing/content/generate-copy      # 生成文案
POST   /api/v1/marketing/content/generate-poster    # 生成海报
POST   /api/v1/marketing/content/generate-video     # 生成视频
GET    /api/v1/marketing/content/templates          # 获取模板列表
POST   /api/v1/marketing/content/templates          # 创建模板
```

### 社交媒体 API

```
POST   /api/v1/marketing/social/schedule            # 排期发布
GET    /api/v1/marketing/social/posts               # 获取已发布内容
GET    /api/v1/marketing/social/inbox               # 统一收件箱
POST   /api/v1/marketing/social/reply               # 回复消息
GET    /api/v1/marketing/social/analytics           # 社交数据分析
```

### 广告投放 API

```
POST   /api/v1/marketing/ads/campaigns              # 创建广告活动
GET    /api/v1/marketing/ads/campaigns              # 获取广告列表
GET    /api/v1/marketing/ads/campaigns/:id          # 获取广告详情
PUT    /api/v1/marketing/ads/campaigns/:id          # 更新广告
DELETE /api/v1/marketing/ads/campaigns/:id          # 删除广告
GET    /api/v1/marketing/ads/campaigns/:id/metrics  # 获取广告数据
```

### 数据分析 API

```
GET    /api/v1/marketing/analytics/dashboard        # 营销看板
GET    /api/v1/marketing/analytics/funnel           # 转化漏斗
GET    /api/v1/marketing/analytics/cohort           # 群组分析
GET    /api/v1/marketing/analytics/attribution      # 归因分析
GET    /api/v1/marketing/analytics/user-profile     # 用户画像
```

## 数据模型

### 营销内容表 (marketing_contents)

```sql
CREATE TABLE marketing_contents (
    id UUID PRIMARY KEY,
    project_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL,  -- copy, poster, video
    title VARCHAR(255),
    content TEXT,
    media_url TEXT,
    template_id UUID,
    status VARCHAR(50),
    created_by UUID,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_marketing_contents_project ON marketing_contents(project_id);
CREATE INDEX idx_marketing_contents_type ON marketing_contents(type);
```

### 排期发布表 (scheduled_posts)

```sql
CREATE TABLE scheduled_posts (
    id UUID PRIMARY KEY,
    project_id UUID NOT NULL,
    content_id UUID,
    platforms TEXT[],  -- ['twitter', 'discord']
    scheduled_at TIMESTAMP NOT NULL,
    published_at TIMESTAMP,
    status VARCHAR(50) DEFAULT 'pending',  -- pending, published, failed
    job_id VARCHAR(255),
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_scheduled_posts_project ON scheduled_posts(project_id);
CREATE INDEX idx_scheduled_posts_status ON scheduled_posts(status);
CREATE INDEX idx_scheduled_posts_scheduled_at ON scheduled_posts(scheduled_at);
```

### 广告活动表 (ad_campaigns)

```sql
CREATE TABLE ad_campaigns (
    id UUID PRIMARY KEY,
    project_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    platform VARCHAR(50) NOT NULL,  -- google, facebook, twitter
    budget DECIMAL(10, 2),
    daily_budget DECIMAL(10, 2),
    start_date DATE,
    end_date DATE,
    targeting JSONB,  -- 受众定向配置
    status VARCHAR(50) DEFAULT 'draft',  -- draft, active, paused, completed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ad_campaigns_project ON ad_campaigns(project_id);
CREATE INDEX idx_ad_campaigns_platform ON ad_campaigns(platform);
CREATE INDEX idx_ad_campaigns_status ON ad_campaigns(status);
```

### 营销事件表 (marketing_events) - ClickHouse

```sql
CREATE TABLE marketing_events (
    event_id UUID,
    user_id UUID,
    project_id UUID,
    event_type String,  -- impression, click, signup, purchase
    platform String,
    campaign_id UUID,
    metadata String,  -- JSON
    timestamp DateTime
) ENGINE = MergeTree()
ORDER BY (project_id, timestamp)
PARTITION BY toYYYYMM(timestamp);
```

## 使用 AIZC 代币

营销工作台的所有 AI 功能都消耗 AIT 代币：

| 功能 | 消耗 AIT |
|------|----------|
| 文案生成（100字） | 0.001 AIT |
| 海报生成 | 0.01 AIT |
| 短视频生成（15秒） | 0.1 AIT |
| 数据分析报告 | 0.005 AIT |
| 用户画像分析 | 0.003 AIT |

## 环境变量

```bash
# 社交媒体 API
TWITTER_API_KEY=xxx
TWITTER_API_SECRET=xxx
TWITTER_ACCESS_TOKEN=xxx
TWITTER_ACCESS_SECRET=xxx
DISCORD_BOT_TOKEN=xxx
TELEGRAM_BOT_TOKEN=xxx

# 广告平台 API
GOOGLE_ADS_CLIENT_ID=xxx
GOOGLE_ADS_CLIENT_SECRET=xxx
GOOGLE_ADS_DEVELOPER_TOKEN=xxx
FACEBOOK_ADS_ACCESS_TOKEN=xxx
FACEBOOK_ADS_APP_ID=xxx

# AI 服务
LITELLM_API_KEY=xxx
STABLE_DIFFUSION_API_KEY=xxx
ANIMATEDIFF_API_KEY=xxx

# 数据库
CLICKHOUSE_HOST=localhost
CLICKHOUSE_PORT=9000
CLICKHOUSE_USER=default
CLICKHOUSE_PASSWORD=xxx
```

## 开发规范

### 代码规范
- 遵循 Go 官方代码规范
- 使用 golangci-lint 进行代码检查
- 所有公共函数必须有注释
- 错误处理必须完整

### 测试规范
- 单元测试覆盖率 > 80%
- 集成测试覆盖核心 API
- Mock 外部 API 调用
- 使用 testify 进行断言

### 安全规范
- 所有第三方 API Key 存储在 Vault
- 用户数据加密存储
- 实施 API 限流保护
- 输入验证和清理

## 监控指标

### 业务指标
- 内容生成成功率 > 95%
- 社交媒体发布成功率 > 99%
- 广告投放 ROI > 2.0
- 数据分析查询时间 < 3s

### 技术指标
- API 响应时间 P95 < 500ms
- API 响应时间 P99 < 1s
- 错误率 < 0.1%
- 系统可用性 > 99.9%

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team - Marketing Team
**版本**: v1.0.0
