# GAAS-PLATFORM 论坛系统设计方案

## 一、Mattermost 项目分析总结

### 1.1 Mattermost Server (后端架构)

**技术栈:**
- **语言:** Go (Golang)
- **Web框架:** 自定义基于 `gorilla/mux` 的路由
- **数据库:** PostgreSQL (主库) + MySQL (支持)
- **缓存:** Redis (集群支持)
- **搜索:** Elasticsearch (可选)
- **消息队列:** 内置基于数据库的消息队列
- **实时通信:** WebSocket (gorilla/websocket)
- **文件存储:** 本地/S3/MinIO

**核心架构特点:**
```
server/
├── api/              # RESTful API 层
├── app/              # 业务逻辑层 (App Layer)
├── model/            # 数据模型
├── store/            # 数据访问层 (DAL)
├── einterfaces/      # 外部接口抽象
├── services/         # 核心服务
│   ├── users/        # 用户服务
│   ├── teams/        # 团队/组织服务
│   ├── channels/     # 频道/板块服务
│   ├── posts/        # 帖子服务
│   └── permissions/  # 权限服务
└── websocket/        # WebSocket 实现
```

**关键设计模式:**
1. **分层架构:** API → App → Store → Database
2. **依赖注入:** 通过 `app.App` 结构体管理服务依赖
3. **接口抽象:** Store 层定义接口，支持多种数据库实现
4. **插件系统:** 支持 Go 和 JavaScript 插件

**论坛相关核心表结构:**
```sql
-- 团队/组织
Teams (Id, Name, DisplayName, Type, AllowedDomains)

-- 频道/板块
Channels (Id, TeamId, Type, DisplayName, Name, Purpose, CreatorId)

-- 帖子/消息
Posts (Id, ChannelId, UserId, Message, Type, CreateAt, UpdateAt, DeleteAt, RootId, ParentId)

-- 回复关系
Posts.RootId → 指向父帖子
Posts.ParentId → 指向直接回复的帖子

-- 线程
Threads (PostId, ChannelId, LastReplyAt, ReplyCount)

-- 用户频道成员
ChannelMembers (ChannelId, UserId, Roles, LastViewedAt, MsgCount, MentionCount)

-- 文件
Files (Id, CreatorId, PostId, ChannelId, Name, Extension, Size, Path)
```

**实时通信机制:**
- WebSocket 连接管理 (hub.go)
- 事件广播系统
- 消息推送: 在线用户通过 WebSocket，离线通过推送服务
- 打字状态、在线状态实时同步

### 1.2 Mattermost Mobile (移动端)

**技术栈:**
- **框架:** React Native 0.72+
- **导航:** React Navigation 6.x
- **状态管理:** Redux + Redux Toolkit
- **网络:** 自定义 API 客户端
- **本地存储:** WatermelonDB (SQLite)
- **推送:** Firebase Cloud Messaging / Apple Push

**移动端架构特点:**
```
app/
├── actions/          # Redux actions
├── components/       # UI 组件
├── constants/        # 常量定义
├── database/         # 本地数据库
├── hooks/            # 自定义 Hooks
├── managers/         # 业务管理器
├── queries/          # 数据查询
├── screens/          # 页面组件
├── store/            # Redux store
└── utils/            # 工具函数
```

**离线优先策略:**
- WatermelonDB 实现本地数据缓存
- 操作先写本地，再同步到服务器
- 支持离线发帖，联网后自动同步

**性能优化:**
- 虚拟列表 (FlatList) 处理大量消息
- 图片懒加载和压缩
- 消息分页加载

### 1.3 Mattermost Docs (文档系统)

**技术栈:**
- **生成工具:** Sphinx (Python)
- **主题:** Read the Docs 主题
- **格式:** reStructuredText + Markdown
- **搜索:** Elasticsearch
- **部署:** GitHub Pages / 自有服务器

**文档组织:**
```
source/
├── about/            # 产品概述
├── install/          # 安装指南
├── configure/        # 配置说明
├── administer/       # 管理文档
├── develop/          # 开发者文档
│   ├── api/          # API 文档
│   ├── plugins/      # 插件开发
│   └── mobile/       # 移动端开发
└── guides/           # 用户指南
```

---

## 二、GAAS-PLATFORM 现有架构分析

### 2.1 整体架构

**三端统一架构:**
```
┌─────────────────────────────────────────────────────────────┐
│                        Frontend Layer                        │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐    │
│  │   Web   │ │ Mobile │ │Desktop │ │Console │ │Workbench│   │
│  │ React19 │ │   RN   │ │ Tauri2 │ │ React19│ │ React19 │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘    │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                      Hub 集中管理平台                         │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │  技能库   │ │  记忆库   │ │  MCP库   │ │ 工作流库 │       │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                        API Gateway                           │
│  ┌────────────────────────────────────────────────┐         │
│  │   Bifrost (AI Gateway)  │  GAAS Core Gateway   │         │
│  └────────────────────────────────────────────────┘         │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                      Core Services                           │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐    │
│  │ Miner  │ │Billing │ │ Token  │ │Knowledge│ │  RAG   │   │
│  │  v2   │ │        │ │  AIZC  │ │        │ │        │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘    │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 技术栈详情

**前端:**
- React 18.3.1 + TypeScript 5.8.3
- Vite 7.1.2 (构建工具)
- React Router 7.9.1 (路由)
- Zustand 5.0.3 + TanStack Query 5.74.0 (状态管理)
- Tailwind CSS 3.4.17 + shadcn/ui (UI)
- React Hook Form + Zod (表单)

**后端:**
- Go 1.24
- Gin 1.11 (Web框架)
- PostgreSQL 15 + Redis 7
- NATS 1.49 (消息队列)
- client-go 0.29 (K8S)

**区块链:**
- Aptos (Move语言)
- @aptos-labs/ts-sdk 1.22
- Wallet adapters (Petra, Martian, Pontem)
- Vertex Protocol (DEX)

**AI/ML:**
- AIZC 工作空间 (Python)
- RAG 系统
- 强化学习训练

### 2.3 现有功能模块

**已存在模块:**
1. **Console 子功能 (33个):**
   - 市场类: AI模型市场、API市场、技能市场、人才市场、MCP市场
   - 工作台类: 开发、视频、量化、AIZC
   - 区块链类: 钱包、跨链桥、代币经济、投资、矿工
   - 系统管理: 计费、监控、组织、个人设置
   - 协作类: **社区、论坛**、通知
   - 核心功能: 工作流、知识库、集成、项目

2. **AIZC 工作空间:**
   - Python 包 (265文件)
   - 核心功能: 执行引擎、规划、内存、会话、插件
   - 多租户 RL 推理服务

3. **GaaS Platform:**
   - 后端服务 (Go)
   - 智能合约 (Move)
   - 多端前端 (Web/Desktop/Mobile)
   - 边缘计算 (ARM64)

### 2.4 认证授权系统

**Keycloak 多域认证:**
- JWT Token 认证
- 支持多 Realm
- RBAC 权限控制
- OAuth2/OIDC 支持

### 2.5 现有论坛功能状态

根据分析，GAAS-PLATFORM 已有 **forum** 和 **community** 模块，但可能功能较简单。

---

## 三、论坛系统设计方案

基于以上分析，提供两种方案：

### 方案 A: 深度集成 Mattermost (推荐用于快速上线)

**核心思路:** 将 Mattermost 作为论坛引擎，与 GAAS-PLATFORM 深度集成。

#### 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                    GAAS-PLATFORM Frontend                    │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Forum UI (React 18.3)                      │  │
│  │  - 使用 GAAS 设计系统                                 │  │
│  │  - 集成 Mattermost API                                │  │
│  │  - 自定义主题和样式                                    │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                    GAAS API Gateway                          │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  Forum API Adapter (Go)                               │  │
│  │  - 统一认证 (Keycloak)                                │  │
│  │  - 请求转发/转换                                       │  │
│  │  - 数据同步                                            │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                   Mattermost Server                          │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐    │
│  │ 用户系统 │ │ 频道/板块│ │ 帖子系统 │ │ 搜索   │ │ 文件  │   │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘    │
└─────────────────────────────────────────────────────────────┘
```

#### 集成要点

**1. 用户系统同步**
```go
// GAAS User → Mattermost User 同步
func SyncUserToMattermost(gasUser *gaas.User) (*mm.User, error) {
    mmUser := &mm.User{
        Email:     gasUser.Email,
        Username:  gasUser.Username,
        FirstName: gasUser.FirstName,
        LastName:  gasUser.LastName,
        AuthData:  gasUser.ID, // 关联 GAAS 用户ID
        AuthService: "gaas",    // 标记来源
    }
    return mattermostClient.CreateUser(mmUser)
}
```

**2. 统一认证 (SSO)**
- 使用 Keycloak 作为 IdP
- Mattermost 配置 OIDC 登录
- 用户登录 GAAS 后自动登录论坛

**3. 数据模型映射**

| GAAS 概念 | Mattermost 概念 | 说明 |
|-----------|----------------|------|
| Organization | Team | 组织对应团队 |
| Project | Channel (Private) | 项目对应私有频道 |
| Forum Category | Channel (Public) | 论坛分类对应公共频道 |
| Topic | Thread | 主题对应线程 |
| Post | Post | 帖子对应消息 |
| Comment | Post (with ParentId) | 评论对应回复消息 |

**4. 自定义前端**
```typescript
// Forum API Client
class ForumClient {
  // 获取板块列表
  async getCategories(): Promise<Category[]> {
    const channels = await mmClient.getChannels();
    return channels.map(c => ({
      id: c.id,
      name: c.display_name,
      description: c.purpose,
      topicCount: c.total_msg_count,
      // ...
    }));
  }

  // 获取主题列表
  async getTopics(channelId: string): Promise<Topic[]> {
    const threads = await mmClient.getThreads(channelId);
    return threads.map(t => ({
      id: t.id,
      title: t.post.message.substring(0, 100),
      author: t.post.user_id,
      replyCount: t.reply_count,
      lastActivity: t.last_reply_at,
      // ...
    }));
  }
}
```

#### 优缺点

**优点:**
- 功能完整 (经过验证的企业级论坛)
- 开发速度快 (只需做适配层和UI)
- 移动端支持好 (可用 Mattermost Mobile)
- 实时通信成熟
- 搜索、文件、通知功能完善

**缺点:**
- 需要维护 Mattermost 实例
- 数据模型不完全匹配 (需要转换)
- 定制受限 (受 Mattermost 架构约束)

---

### 方案 B: 基于 GAAS-PLATFORM 全新实现 (推荐用于长期发展)

**核心思路:** 参考 Mattermost 设计，在 GAAS-PLATFORM 架构内全新实现论坛系统。

#### 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                    GAAS-PLATFORM Frontend                    │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Forum Module (React 18.3)                  │  │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐        │  │
│  │  │Category│ │ Topics │ │ Posts  │ │Search  │        │  │
│  │  │ List   │ │ List   │ │ Detail │ │Page    │        │  │
│  │  └────────┘ └────────┘ └────────┘ └────────┘        │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                    GAAS API Gateway                          │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Forum API (Go/Gin)                       │  │
│  │  - RESTful API                                        │  │
│  │  - WebSocket (实时通知)                                │  │
│  │  - 权限检查                                            │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                   Forum Service (Go)                         │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐    │
│  │Category│ │ Topics │ │ Posts  │ │Search  │ │Files   │    │
│  │Service │ │Service │ │Service │ │Service │ │Service │    │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘    │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                      Data Layer                              │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐            │
│  │ PostgreSQL  │ │    Redis    │ │Elasticsearch│            │
│  │  (主数据)    │ │  (缓存/实时) │ │   (搜索)     │            │
│  └─────────────┘ └─────────────┘ └─────────────┘            │
└─────────────────────────────────────────────────────────────┘
```

#### 数据库设计

```sql
-- 论坛板块/分类
CREATE TABLE forum_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    parent_id UUID REFERENCES forum_categories(id),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(50),
    color VARCHAR(7),
    sort_order INTEGER DEFAULT 0,
    is_private BOOLEAN DEFAULT false,
    allowed_roles VARCHAR[] DEFAULT '{}',
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP,
    UNIQUE(organization_id, slug)
);

-- 论坛主题
CREATE TABLE forum_topics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES forum_categories(id),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    content_type VARCHAR(20) DEFAULT 'markdown', -- markdown, html
    author_id UUID NOT NULL REFERENCES users(id),

    -- 统计字段
    view_count INTEGER DEFAULT 0,
    reply_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,

    -- 状态
    status VARCHAR(20) DEFAULT 'active', -- active, closed, pinned, archived
    is_pinned BOOLEAN DEFAULT false,
    is_announcement BOOLEAN DEFAULT false,

    -- 最后回复
    last_reply_at TIMESTAMP,
    last_reply_by UUID REFERENCES users(id),

    -- 标签
    tags VARCHAR[] DEFAULT '{}',

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP,

    UNIQUE(category_id, slug)
);

-- 论坛回复/评论
CREATE TABLE forum_replies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id UUID NOT NULL REFERENCES forum_topics(id),
    parent_id UUID REFERENCES forum_replies(id), -- 支持嵌套回复
    author_id UUID NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    content_type VARCHAR(20) DEFAULT 'markdown',

    -- 统计
    like_count INTEGER DEFAULT 0,

    -- 状态
    is_solution BOOLEAN DEFAULT false, -- 标记为解决方案
    is_approved BOOLEAN DEFAULT true,

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 用户论坛行为
CREATE TABLE forum_user_stats (
    user_id UUID PRIMARY KEY REFERENCES users(id),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    topic_count INTEGER DEFAULT 0,
    reply_count INTEGER DEFAULT 0,
    like_received INTEGER DEFAULT 0,
    like_given INTEGER DEFAULT 0,
    reputation INTEGER DEFAULT 0,
    last_active_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 用户阅读记录
CREATE TABLE forum_read_records (
    user_id UUID NOT NULL REFERENCES users(id),
    topic_id UUID NOT NULL REFERENCES forum_topics(id),
    last_read_at TIMESTAMP DEFAULT NOW(),
    read_reply_count INTEGER DEFAULT 0,
    PRIMARY KEY (user_id, topic_id)
);

-- 点赞/投票
CREATE TABLE forum_votes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    target_type VARCHAR(20) NOT NULL, -- topic, reply
    target_id UUID NOT NULL,
    vote_type INTEGER NOT NULL, -- 1: upvote, -1: downvote
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, target_type, target_id)
);

-- 附件
CREATE TABLE forum_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id UUID REFERENCES forum_topics(id),
    reply_id UUID REFERENCES forum_replies(id),
    uploader_id UUID NOT NULL REFERENCES users(id),
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    storage_path VARCHAR(500) NOT NULL,
    download_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 订阅/关注
CREATE TABLE forum_subscriptions (
    user_id UUID NOT NULL REFERENCES users(id),
    target_type VARCHAR(20) NOT NULL, -- category, topic
    target_id UUID NOT NULL,
    notification_type VARCHAR(20) DEFAULT 'all', -- all, mention, none
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (user_id, target_type, target_id)
);

-- 索引优化
CREATE INDEX idx_topics_category ON forum_topics(category_id, status, is_pinned, last_reply_at DESC);
CREATE INDEX idx_topics_author ON forum_topics(author_id);
CREATE INDEX idx_topics_search ON forum_topics USING gin(to_tsvector('english', title || ' ' || content));
CREATE INDEX idx_replies_topic ON forum_replies(topic_id, created_at);
CREATE INDEX idx_replies_author ON forum_replies(author_id);
CREATE INDEX idx_votes_target ON forum_votes(target_type, target_id);
```

#### API 设计

```go
// Forum API 路由
func RegisterForumRoutes(r *gin.RouterGroup, auth *middleware.AuthMiddleware) {
    forum := r.Group("/forum")
    forum.Use(auth.RequireAuth())

    // 分类管理
    categories := forum.Group("/categories")
    {
        categories.GET("", handler.ListCategories)
        categories.POST("", auth.RequireRole("admin"), handler.CreateCategory)
        categories.GET("/:slug", handler.GetCategory)
        categories.PUT("/:slug", auth.RequireRole("admin"), handler.UpdateCategory)
        categories.DELETE("/:slug", auth.RequireRole("admin"), handler.DeleteCategory)
    }

    // 主题管理
    topics := forum.Group("/topics")
    {
        topics.GET("", handler.ListTopics)
        topics.POST("", handler.CreateTopic)
        topics.GET("/:id", handler.GetTopic)
        topics.PUT("/:id", handler.UpdateTopic)
        topics.DELETE("/:id", handler.DeleteTopic)
        topics.POST("/:id/pin", auth.RequireRole("moderator"), handler.PinTopic)
        topics.POST("/:id/lock", auth.RequireRole("moderator"), handler.LockTopic)
    }

    // 回复管理
    replies := forum.Group("/replies")
    {
        replies.GET("/topic/:topicId", handler.ListReplies)
        replies.POST("", handler.CreateReply)
        replies.PUT("/:id", handler.UpdateReply)
        replies.DELETE("/:id", handler.DeleteReply)
        replies.POST("/:id/accept", handler.AcceptSolution)
    }

    // 搜索
    forum.GET("/search", handler.Search)

    // 用户相关
    forum.GET("/users/:userId/stats", handler.GetUserStats)
    forum.GET("/users/:userId/topics", handler.GetUserTopics)
    forum.GET("/users/:userId/replies", handler.GetUserReplies)

    // 订阅
    forum.POST("/subscribe", handler.Subscribe)
    forum.DELETE("/unsubscribe", handler.Unsubscribe)

    // 上传
    forum.POST("/upload", handler.UploadAttachment)
}
```

#### 实时通信 (WebSocket)

```go
// WebSocket Hub
type ForumHub struct {
    clients    map[*Client]bool
    broadcast  chan *ForumEvent
    register   chan *Client
    unregister chan *Client
    rooms      map[string]map[*Client]bool // 按房间组织
}

type ForumEvent struct {
    Type      string          `json:"type"`      // new_topic, new_reply, topic_updated
    Channel   string          `json:"channel"`   // category:xxx, topic:xxx
    Data      interface{}     `json:"data"`
    Timestamp int64           `json:"timestamp"`
}

// 事件类型
const (
    EventNewTopic     = "new_topic"
    EventNewReply     = "new_reply"
    EventTopicUpdated = "topic_updated"
    EventTopicDeleted = "topic_deleted"
    EventUserTyping   = "user_typing"
    EventNotification = "notification"
)
```

#### 搜索实现

```go
// 使用 Elasticsearch
type ForumSearchService struct {
    es *elasticsearch.Client
}

func (s *ForumSearchService) IndexTopic(topic *ForumTopic) error {
    doc := map[string]interface{}{
        "id":          topic.ID,
        "title":       topic.Title,
        "content":     topic.Content,
        "category":    topic.CategoryID,
        "author":      topic.AuthorID,
        "tags":        topic.Tags,
        "created_at":  topic.CreatedAt,
        "updated_at":  topic.UpdatedAt,
        "is_pinned":   topic.IsPinned,
        "status":      topic.Status,
    }
    // 索引到 Elasticsearch
}

func (s *ForumSearchService) Search(query string, filters SearchFilters) (*SearchResult, error) {
    // 构建 Elasticsearch 查询
    // 支持全文搜索、过滤、排序、高亮
}
```

#### 前端组件设计

```typescript
// 论坛模块结构
src/features/forum/
├── api/
│   ├── client.ts          # API 客户端
│   ├── categories.ts      # 分类 API
│   ├── topics.ts          # 主题 API
│   ├── replies.ts         # 回复 API
│   └── search.ts          # 搜索 API
├── components/
│   ├── CategoryList.tsx   # 分类列表
│   ├── TopicList.tsx      # 主题列表
│   ├── TopicCard.tsx      # 主题卡片
│   ├── TopicDetail.tsx    # 主题详情
│   ├── ReplyList.tsx      # 回复列表
│   ├── ReplyEditor.tsx    # 回复编辑器
│   ├── SearchBox.tsx      # 搜索框
│   └── RichEditor.tsx     # 富文本编辑器
├── hooks/
│   ├── useCategories.ts   # 分类数据
│   ├── useTopics.ts       # 主题数据
│   ├── useReplies.ts      # 回复数据
│   ├── useWebSocket.ts    # WebSocket
│   └── useSearch.ts       # 搜索
├── pages/
│   ├── ForumHome.tsx      # 论坛首页
│   ├── CategoryPage.tsx   # 分类页面
│   ├── TopicPage.tsx      # 主题页面
│   ├── NewTopicPage.tsx   # 新建主题
│   └── SearchPage.tsx     # 搜索页面
├── store/
│   └── forumStore.ts      # 论坛状态
├── types/
│   └── forum.ts           # 类型定义
└── utils/
    └── markdown.ts        # Markdown 处理
```

#### 与现有系统集成

**1. 用户系统**
```go
// 复用现有 Keycloak 认证
func (h *ForumHandler) RequireAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        user, err := h.authService.ValidateToken(token)
        if err != nil {
            c.AbortWithStatus(401)
            return
        }
        c.Set("user", user)
        c.Next()
    }
}
```

**2. 通知系统**
```go
// 集成现有通知服务
func (s *ForumService) notifyNewReply(reply *ForumReply) {
    // 获取主题订阅者
    subscribers := s.getSubscribers(reply.TopicID)

    for _, userID := range subscribers {
        if userID != reply.AuthorID {
            s.notificationService.Send(Notification{
                UserID:  userID,
                Type:    "forum_new_reply",
                Title:   "新回复",
                Content: fmt.Sprintf("%s 回复了你的主题", reply.AuthorName),
                Data: map[string]interface{}{
                    "topicId": reply.TopicID,
                    "replyId": reply.ID,
                },
            })
        }
    }
}
```

**3. 文件存储**
```go
// 复用现有文件存储服务
func (s *ForumService) UploadAttachment(file multipart.File, header *multipart.FileHeader) (*Attachment, error) {
    // 使用 GAAS 统一的文件存储 (S3/MinIO/本地)
    path, err := s.storageService.Upload(file, header.Filename, header.Size)
    if err != nil {
        return nil, err
    }

    return &Attachment{
        FileName: header.Filename,
        FileSize: header.Size,
        MimeType: header.Header.Get("Content-Type"),
        StoragePath: path,
    }, nil
}
```

#### 优缺点

**优点:**
- 完全掌控代码，可深度定制
- 与 GAAS 架构完美融合
- 数据模型完全匹配业务需求
- 技术栈统一，维护成本低
- 可逐步迭代，风险可控

**缺点:**
- 开发周期较长
- 需要自行实现所有功能
- 测试工作量大

---

## 四、推荐方案

### 短期 (1-2个月): 方案 A (Mattermost 集成)

**适用场景:**
- 需要快速上线论坛功能
- 团队对 Mattermost 熟悉
- 可接受一定的定制限制

**实施步骤:**
1. 部署 Mattermost Server (1周)
2. 实现用户同步和 SSO (1周)
3. 开发 GAAS Forum UI (2-3周)
4. 集成测试和优化 (1周)

### 长期 (3-6个月): 方案 B (全新实现)

**适用场景:**
- 论坛是核心功能
- 需要深度定制
- 长期发展规划

**实施步骤:**
1. 数据库设计和 API 设计 (2周)
2. 后端服务开发 (4-6周)
3. 前端组件开发 (4-6周)
4. 搜索和实时通信 (2周)
5. 测试和优化 (2-4周)

---

## 五、混合方案 (推荐)

**核心思路:** 先使用方案 A 快速上线，同时并行开发方案 B，最终替换。

### 阶段规划

**Phase 1: 快速上线 (4-6周)**
- 部署 Mattermost
- 实现基础集成功能
- 上线基础论坛功能

**Phase 2: 深度定制 (并行进行)**
- 开发 GAAS Forum Service
- 数据迁移工具开发
- 前端组件开发

**Phase 3: 平滑迁移 (2-4周)**
- 数据从 Mattermost 迁移到 GAAS Forum
- 切换 API 层
- Mattermost 作为备选方案保留

---

## 六、技术选型建议

| 组件 | 推荐方案 | 说明 |
|------|---------|------|
| 后端语言 | Go | 与 GAAS 统一 |
| Web框架 | Gin | 现有技术栈 |
| 数据库 | PostgreSQL | 现有数据库 |
| 缓存 | Redis | 现有缓存 |
| 搜索 | Elasticsearch | 专业搜索 |
| 实时通信 | WebSocket | 原生支持 |
| 前端框架 | React 18.3 | 现有技术栈 |
| 编辑器 | TipTap / Slate | 现代富文本编辑器 |
| Markdown | remark / markdown-it | 成熟方案 |
| 文件存储 | S3/MinIO | 统一存储 |

---

## 七、关键功能清单

### MVP 功能 (必须)
- [ ] 板块/分类管理
- [ ] 主题发布、编辑、删除
- [ ] 回复/评论功能
- [ ] 用户认证和权限
- [ ] 基础搜索
- [ ] 文件附件

### 标准功能 (推荐)
- [ ] 富文本编辑器
- [ ] Markdown 支持
- [ ] 标签系统
- [ ] 置顶/精华帖
- [ ] 点赞/投票
- [ ] 订阅/通知
- [ ] 用户等级/声望
- [ ] 高级搜索

### 高级功能 (可选)
- [ ] 实时通知 (WebSocket)
- [ ] 全文搜索 (Elasticsearch)
- [ ] 内容审核
- [ ] 反垃圾
- [ ] 数据分析
- [ ] 移动端适配
- [ ] 暗黑模式
- [ ] 多语言

---

## 八、数据库迁移策略 (从 Mattermost 到 GAAS Forum)

```go
// 数据迁移工具
func MigrateFromMattermost(mmDB *sql.DB, gaasDB *sql.DB) error {
    // 1. 迁移用户 (已存在，只需关联)

    // 2. 迁移板块
    mmTeams, _ := getMattermostTeams(mmDB)
    for _, team := range mmTeams {
        category := &ForumCategory{
            Name: team.DisplayName,
            Slug: slugify(team.Name),
            // ...
        }
        gaasDB.Create(category)
    }

    // 3. 迁移频道到分类
    mmChannels, _ := getMattermostChannels(mmDB)
    // ...

    // 4. 迁移帖子
    mmPosts, _ := getMattermostPosts(mmDB)
    for _, post := range mmPosts {
        if post.RootId == "" {
            // 主题帖
            topic := &ForumTopic{
                Title: post.Message[:min(100, len(post.Message))],
                Content: post.Message,
                // ...
            }
            gaasDB.Create(topic)
        } else {
            // 回复
            reply := &ForumReply{
                Content: post.Message,
                // ...
            }
            gaasDB.Create(reply)
        }
    }

    return nil
}
```

---

## 九、总结与建议

### 最终建议: 采用混合方案

1. **立即行动:** 部署 Mattermost 作为过渡方案
2. **并行开发:** 启动 GAAS Forum Service 开发
3. **平滑过渡:** 3-6个月后切换到自研方案

### 理由:
1. **风险控制:** 快速上线验证需求
2. **技术积累:** 在 Mattermost 使用中学习论坛最佳实践
3. **用户体验:** 避免长时间没有论坛功能
4. **数据安全:** 自研方案长期更可控

### 下一步行动:
1. 确认方案选择
2. 细化技术设计
3. 制定开发计划
4. 分配开发资源
