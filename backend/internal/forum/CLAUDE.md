# GAAS Forum 模块 - 新一代论坛系统

> 版本: v2.0 | 更新: 2026-03-29 | 参考: Mattermost Server + GAAS Platform

## 模块概述

GAAS Forum 是 GAAS Platform 的新一代社区论坛系统，参考 Mattermost Server 架构设计，提供企业级的讨论、协作和知识分享平台。

**核心特性**:
- 🏛️ **多层级板块系统** - 支持分类/板块/子版块三级结构
- 💬 **线程式讨论** - 支持嵌套回复和主题分支
- 🔍 **全文搜索** - 基于 Elasticsearch 的高级搜索
- 🔔 **实时通知** - WebSocket 实时推送
- 📎 **富媒体支持** - 文件附件、图片、代码块
- 🏷️ **标签系统** - 灵活的内容分类
- 👥 **用户互动** - 关注、@提及、私信
- 🛡️ **内容审核** - 敏感词过滤、举报处理
- 🔗 **项目集成** - 与 Projects 模块深度集成

---

## 技术架构

### 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                        API Layer                            │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐              │
│  │ REST API   │ │ WebSocket  │ │ GraphQL    │              │
│  │ (Gin)      │ │ (Gorilla)  │ │ (可选)     │              │
│  └────────────┘ └────────────┘ └────────────┘              │
├─────────────────────────────────────────────────────────────┤
│                    Service Layer (App)                      │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐              │
│  │ Category   │ │ Topic      │ │ Post       │              │
│  │ Service    │ │ Service    │ │ Service    │              │
│  ├────────────┤ ├────────────┤ ├────────────┤              │
│  │ Search     │ │ Notification│ │ Moderation │              │
│  │ Service    │ │ Service    │ │ Service    │              │
│  └────────────┘ └────────────┘ └────────────┘              │
├─────────────────────────────────────────────────────────────┤
│                    Store Layer (DAL)                        │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐              │
│  │ SQLStore   │ │ Cache      │ │ Search     │              │
│  │ (GORM)     │ │ (Redis)    │ │ (ES)       │              │
│  └────────────┘ └────────────┘ └────────────┘              │
├─────────────────────────────────────────────────────────────┤
│                      Data Layer                             │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐              │
│  │ PostgreSQL │ │ Redis      │ │Elasticsearch│              │
│  │ (主数据)    │ │ (缓存)      │ │ (搜索引擎)  │              │
│  └────────────┘ └────────────┘ └────────────┘              │
└─────────────────────────────────────────────────────────────┘
```

### 目录结构

```
backend/internal/forum/
├── api/                      # HTTP API 层
│   ├── handler.go           # HTTP 处理器
│   ├── router.go            # 路由配置
│   └── middleware.go        # 中间件
├── service/                  # 业务逻辑层
│   ├── category_service.go   # 分类服务
│   ├── topic_service.go      # 主题服务
│   ├── post_service.go       # 帖子服务
│   ├── search_service.go     # 搜索服务
│   ├── notification_service.go # 通知服务
│   ├── moderation_service.go # 审核服务
│   └── project_integration.go # 项目集成
├── store/                    # 数据访问层
│   ├── sqlstore/
│   │   ├── category_store.go
│   │   ├── topic_store.go
│   │   ├── post_store.go
│   │   └── user_store.go
│   ├── cache/
│   │   └── redis_store.go
│   └── search/
│       └── elasticsearch.go
├── websocket/                # WebSocket 层
│   ├── hub.go               # Hub 管理
│   ├── client.go            # 客户端连接
│   └── handler.go           # 事件处理
├── model/                    # 数据模型
│   ├── category.go
│   ├── topic.go
│   ├── post.go
│   └── notification.go
├── types/                    # 类型定义
│   ├── types.go             # 领域模型
│   └── dto.go               # DTOs
├── migration/                # 数据库迁移
│   └── migrations/
├── worker/                   # 后台任务
│   ├── notification_worker.go
│   └── search_indexer.go
└── module.go                # 模块初始化
```

---

## 数据模型 (参考 Mattermost)

### 核心实体关系

```
Organization (组织/团队)
    └── Category (分类)
        └── Topic (主题/帖子)
            ├── Post (回复/评论)
            │   ├── Reaction (表情反应)
            │   └── File (附件)
            └── Tag (标签)

User
    ├── UserStats (用户统计)
    ├── Follow (关注关系)
    ├── PrivateMessage (私信)
    └── Notification (通知)

Project (项目)
    └── ProjectForum (项目专属论坛)
```

### 数据库表结构

#### 1. 分类表 (forum_categories)

```sql
CREATE TABLE forum_categories (
    id VARCHAR(26) PRIMARY KEY,              -- 唯一ID (26字符，类似 Mattermost)
    organization_id VARCHAR(26) NOT NULL,    -- 组织ID
    parent_id VARCHAR(26),                   -- 父分类ID (支持嵌套)
    name VARCHAR(64) NOT NULL,               -- 分类名称
    display_name VARCHAR(128) NOT NULL,      -- 显示名称
    slug VARCHAR(64) NOT NULL,               -- URL 标识
    description VARCHAR(1024),               -- 描述
    icon VARCHAR(50),                        -- 图标
    color VARCHAR(7),                        -- 主题色
    sort_order INTEGER DEFAULT 0,            -- 排序
    type VARCHAR(16) DEFAULT 'public',       -- 类型: public/private/project
    project_id VARCHAR(26),                  -- 关联项目ID (项目专属论坛)

    -- 权限配置
    create_topic_roles VARCHAR(256),         -- 可发帖角色
    reply_roles VARCHAR(256),                -- 可回复角色

    -- 统计
    topic_count INTEGER DEFAULT 0,
    post_count INTEGER DEFAULT 0,

    -- 审计
    created_by VARCHAR(26) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT DEFAULT 0,             -- 软删除

    UNIQUE(organization_id, slug),
    FOREIGN KEY (parent_id) REFERENCES forum_categories(id)
);

CREATE INDEX idx_categories_org ON forum_categories(organization_id, deleted_at);
CREATE INDEX idx_categories_parent ON forum_categories(parent_id, deleted_at);
CREATE INDEX idx_categories_project ON forum_categories(project_id);
```

#### 2. 主题表 (forum_topics)

```sql
CREATE TABLE forum_topics (
    id VARCHAR(26) PRIMARY KEY,
    category_id VARCHAR(26) NOT NULL,
    organization_id VARCHAR(26) NOT NULL,
    project_id VARCHAR(26),                  -- 关联项目ID

    -- 作者信息
    user_id VARCHAR(26) NOT NULL,
    user_name VARCHAR(64),                   -- 冗余存储，方便展示
    user_avatar VARCHAR(256),

    -- 内容
    title VARCHAR(200) NOT NULL,
    slug VARCHAR(200) NOT NULL,              -- URL 友好标识
    summary VARCHAR(500),                    -- 摘要
    content TEXT,                            -- 内容 (Markdown)
    content_type VARCHAR(16) DEFAULT 'markdown', -- markdown/html

    -- 类型和状态
    type VARCHAR(16) DEFAULT 'discussion',   -- discussion/question/share/tutorial/news
    status VARCHAR(16) DEFAULT 'active',     -- active/closed/pinned/archived/deleted

    -- 特性标记
    is_pinned BOOLEAN DEFAULT FALSE,
    is_essence BOOLEAN DEFAULT FALSE,
    is_locked BOOLEAN DEFAULT FALSE,
    is_anonymous BOOLEAN DEFAULT FALSE,      -- 匿名贴

    -- 标签
    tags VARCHAR(500),                       -- JSON 数组

    -- 统计
    view_count INTEGER DEFAULT 0,
    post_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,
    favorite_count INTEGER DEFAULT 0,

    -- 最后回复
    last_post_at BIGINT,
    last_post_user_id VARCHAR(26),
    last_post_user_name VARCHAR(64),

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT DEFAULT 0,

    UNIQUE(category_id, slug),
    FOREIGN KEY (category_id) REFERENCES forum_categories(id)
);

CREATE INDEX idx_topics_category ON forum_topics(category_id, status, is_pinned, last_post_at DESC);
CREATE INDEX idx_topics_user ON forum_topics(user_id, deleted_at);
CREATE INDEX idx_topics_project ON forum_topics(project_id, deleted_at);
CREATE INDEX idx_topics_search ON forum_topics USING gin(to_tsvector('chinese', title || ' ' || content));
```

#### 3. 帖子/回复表 (forum_posts)

```sql
CREATE TABLE forum_posts (
    id VARCHAR(26) PRIMARY KEY,
    topic_id VARCHAR(26) NOT NULL,
    organization_id VARCHAR(26) NOT NULL,

    -- 作者
    user_id VARCHAR(26) NOT NULL,
    user_name VARCHAR(64),
    user_avatar VARCHAR(256),

    -- 内容
    content TEXT NOT NULL,
    content_type VARCHAR(16) DEFAULT 'markdown',

    -- 线程关系 (关键: 支持嵌套回复)
    root_id VARCHAR(26),                     -- 根帖子ID (主题的第一个帖子)
    parent_id VARCHAR(26),                   -- 直接父帖子ID
    depth INTEGER DEFAULT 0,                 -- 嵌套深度

    -- 类型
    type VARCHAR(16) DEFAULT 'reply',        -- reply/system/edit_history

    -- 特性
    is_solution BOOLEAN DEFAULT FALSE,       -- 问答帖的解决方案
    is_anonymous BOOLEAN DEFAULT FALSE,

    -- 编辑历史
    edit_history VARCHAR(4000),              -- JSON 存储编辑记录
    last_edit_at BIGINT,

    -- 统计
    like_count INTEGER DEFAULT 0,
    reply_count INTEGER DEFAULT 0,

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT DEFAULT 0,
    deleted_by VARCHAR(26),
    delete_reason VARCHAR(256),

    FOREIGN KEY (topic_id) REFERENCES forum_topics(id),
    FOREIGN KEY (parent_id) REFERENCES forum_posts(id)
);

CREATE INDEX idx_posts_topic ON forum_posts(topic_id, deleted_at, created_at);
CREATE INDEX idx_posts_root ON forum_posts(root_id, deleted_at);
CREATE INDEX idx_posts_parent ON forum_posts(parent_id, deleted_at);
CREATE INDEX idx_posts_user ON forum_posts(user_id, deleted_at);
```

#### 4. 表情反应表 (forum_reactions)

```sql
CREATE TABLE forum_reactions (
    id VARCHAR(26) PRIMARY KEY,
    post_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    emoji_name VARCHAR(64) NOT NULL,         -- :thumbsup: :heart: 等
    create_at BIGINT NOT NULL,

    UNIQUE(post_id, user_id, emoji_name),
    FOREIGN KEY (post_id) REFERENCES forum_posts(id)
);

CREATE INDEX idx_reactions_post ON forum_reactions(post_id);
```

#### 5. 用户统计表 (forum_user_stats)

```sql
CREATE TABLE forum_user_stats (
    user_id VARCHAR(26) PRIMARY KEY,
    organization_id VARCHAR(26) NOT NULL,

    -- 发帖统计
    topic_count INTEGER DEFAULT 0,
    post_count INTEGER DEFAULT 0,

    -- 互动统计
    like_received INTEGER DEFAULT 0,
    like_given INTEGER DEFAULT 0,

    -- 声望系统
    reputation INTEGER DEFAULT 0,            -- 声望值
    level VARCHAR(16) DEFAULT 'newbie',      -- 等级

    -- 连续活跃
    streak_days INTEGER DEFAULT 0,           -- 连续登录天数
    last_active_at BIGINT,

    -- 审计
    created_at BIGINT DEFAULT 0,
    updated_at BIGINT DEFAULT 0,

    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

#### 6. 关注关系表 (forum_follows)

```sql
CREATE TABLE forum_follows (
    id VARCHAR(26) PRIMARY KEY,
    follower_id VARCHAR(26) NOT NULL,        -- 关注者
    following_id VARCHAR(26) NOT NULL,       -- 被关注者
    create_at BIGINT NOT NULL,

    UNIQUE(follower_id, following_id),
    FOREIGN KEY (follower_id) REFERENCES users(id),
    FOREIGN KEY (following_id) REFERENCES users(id)
);

CREATE INDEX idx_follows_follower ON forum_follows(follower_id);
CREATE INDEX idx_follows_following ON forum_follows(following_id);
```

#### 7. 私信表 (forum_private_messages)

```sql
CREATE TABLE forum_private_messages (
    id VARCHAR(26) PRIMARY KEY,
    sender_id VARCHAR(26) NOT NULL,
    receiver_id VARCHAR(26) NOT NULL,

    -- 内容
    content TEXT NOT NULL,
    content_type VARCHAR(16) DEFAULT 'text',

    -- 状态
    is_read BOOLEAN DEFAULT FALSE,
    read_at BIGINT,

    -- 审计
    created_at BIGINT NOT NULL,
    deleted_by_sender BOOLEAN DEFAULT FALSE,
    deleted_by_receiver BOOLEAN DEFAULT FALSE
);

CREATE INDEX idx_pm_sender ON forum_private_messages(sender_id, created_at DESC);
CREATE INDEX idx_pm_receiver ON forum_private_messages(receiver_id, is_read, created_at DESC);
```

#### 8. 通知表 (forum_notifications)

```sql
CREATE TABLE forum_notifications (
    id VARCHAR(26) PRIMARY KEY,
    user_id VARCHAR(26) NOT NULL,

    -- 通知类型
    type VARCHAR(32) NOT NULL,               -- reply/like/mention/follow/system

    -- 关联对象
    target_id VARCHAR(26),                   -- 目标对象ID
    target_type VARCHAR(16),                 -- topic/post/user

    -- 内容
    title VARCHAR(200),
    content VARCHAR(1000),

    -- 状态
    is_read BOOLEAN DEFAULT FALSE,
    read_at BIGINT,

    -- 审计
    created_at BIGINT NOT NULL
);

CREATE INDEX idx_notifications_user ON forum_notifications(user_id, is_read, created_at DESC);
```

#### 9. 举报表 (forum_reports)

```sql
CREATE TABLE forum_reports (
    id VARCHAR(26) PRIMARY KEY,
    reporter_id VARCHAR(26) NOT NULL,

    -- 举报目标
    target_id VARCHAR(26) NOT NULL,
    target_type VARCHAR(16) NOT NULL,        -- topic/post/user

    -- 举报内容
    reason VARCHAR(32) NOT NULL,             -- spam/abuse/harassment/off_topic/other
    description VARCHAR(1000),

    -- 状态
    status VARCHAR(16) DEFAULT 'pending',    -- pending/resolved/rejected

    -- 处理
    handler_id VARCHAR(26),
    handle_note VARCHAR(1000),
    handled_at BIGINT,

    -- 审计
    created_at BIGINT NOT NULL
);

CREATE INDEX idx_reports_status ON forum_reports(status, created_at);
```

#### 10. 项目论坛关联表 (forum_project_forums)

```sql
CREATE TABLE forum_project_forums (
    id VARCHAR(26) PRIMARY KEY,
    project_id VARCHAR(26) NOT NULL UNIQUE,  -- 项目ID
    category_id VARCHAR(26) NOT NULL,        -- 关联的分类ID

    -- 配置
    is_public BOOLEAN DEFAULT TRUE,          -- 是否公开
    allow_guest_post BOOLEAN DEFAULT FALSE,  -- 允许访客发帖

    -- 统计
    topic_count INTEGER DEFAULT 0,
    member_count INTEGER DEFAULT 0,

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,

    FOREIGN KEY (category_id) REFERENCES forum_categories(id)
);

CREATE INDEX idx_project_forums_project ON forum_project_forums(project_id);
```

---

## API 接口设计

### RESTful API

#### 分类管理

```
GET    /api/v1/forum/categories                    # 获取分类列表 (树形结构)
POST   /api/v1/forum/categories                    # 创建分类 (管理员)
GET    /api/v1/forum/categories/:id                # 获取分类详情
PUT    /api/v1/forum/categories/:id                # 更新分类 (管理员)
DELETE /api/v1/forum/categories/:id                # 删除分类 (管理员)
GET    /api/v1/forum/categories/:id/topics         # 获取分类下的主题
GET    /api/v1/forum/categories/:id/stats          # 获取分类统计
```

#### 主题管理

```
GET    /api/v1/forum/topics                         # 主题列表 (支持筛选、排序)
POST   /api/v1/forum/topics                         # 创建主题
GET    /api/v1/forum/topics/:id                     # 主题详情
PUT    /api/v1/forum/topics/:id                     # 更新主题
DELETE /api/v1/forum/topics/:id                     # 删除主题
POST   /api/v1/forum/topics/:id/pin                # 置顶/取消置顶 (版主)
POST   /api/v1/forum/topics/:id/essence            # 加精/取消加精 (版主)
POST   /api/v1/forum/topics/:id/lock               # 锁定/解锁 (版主)
POST   /api/v1/forum/topics/:id/like               # 点赞
DELETE /api/v1/forum/topics/:id/like               # 取消点赞
POST   /api/v1/forum/topics/:id/favorite           # 收藏
DELETE /api/v1/forum/topics/:id/favorite           # 取消收藏
GET    /api/v1/forum/topics/:id/posts              # 获取主题下的帖子
```

#### 帖子管理

```
POST   /api/v1/forum/posts                          # 创建帖子/回复
GET    /api/v1/forum/posts/:id                     # 帖子详情
PUT    /api/v1/forum/posts/:id                     # 编辑帖子
DELETE /api/v1/forum/posts/:id                     # 删除帖子
POST   /api/v1/forum/posts/:id/like                # 点赞
DELETE /api/v1/forum/posts/:id/like                # 取消点赞
POST   /api/v1/forum/posts/:id/reactions           # 添加表情反应
DELETE /api/v1/forum/posts/:id/reactions/:emoji    # 移除表情反应
POST   /api/v1/forum/posts/:id/accept              # 采纳为解决方案 (问答帖)
```

#### 搜索

```
GET    /api/v1/forum/search?keyword=xxx&type=topic&category=xxx&sort=relevance
```

#### 用户互动

```
GET    /api/v1/forum/users/:id/profile             # 用户论坛资料
GET    /api/v1/forum/users/:id/topics              # 用户的主题
GET    /api/v1/forum/users/:id/posts               # 用户的帖子
GET    /api/v1/forum/users/:id/favorites           # 用户的收藏
POST   /api/v1/forum/users/:id/follow              # 关注用户
DELETE /api/v1/forum/users/:id/follow              # 取消关注
GET    /api/v1/forum/users/:id/followers           # 粉丝列表
GET    /api/v1/forum/users/:id/following           # 关注列表
GET    /api/v1/forum/users/:id/stats               # 用户统计
```

#### 私信

```
GET    /api/v1/forum/conversations                  # 会话列表
GET    /api/v1/forum/conversations/:user_id/messages # 获取与某用户的私信
POST   /api/v1/forum/messages                       # 发送私信
POST   /api/v1/forum/messages/:id/read             # 标记已读
GET    /api/v1/forum/messages/unread/count         # 未读数
```

#### 通知

```
GET    /api/v1/forum/notifications                  # 通知列表
POST   /api/v1/forum/notifications/:id/read        # 标记已读
POST   /api/v1/forum/notifications/read-all        # 全部已读
GET    /api/v1/forum/notifications/unread/count    # 未读数
DELETE /api/v1/forum/notifications/:id             # 删除通知
```

#### 管理

```
GET    /api/v1/forum/admin/reports                  # 举报列表
POST   /api/v1/forum/admin/reports/:id/handle      # 处理举报
GET    /api/v1/forum/admin/users                   # 用户管理
POST   /api/v1/forum/admin/users/:id/ban           # 封禁用户
POST   /api/v1/forum/admin/users/:id/unban         # 解封用户
```

#### 项目论坛集成

```
GET    /api/v1/forum/projects/:project_id/forum     # 获取项目论坛信息
POST   /api/v1/forum/projects/:project_id/forum     # 创建项目论坛
PUT    /api/v1/forum/projects/:project_id/forum     # 更新项目论坛配置
GET    /api/v1/forum/projects/:project_id/topics    # 获取项目关联的主题
```

### WebSocket API

#### 连接

```
WS     /api/v1/forum/ws?token=xxx
```

#### 事件类型

```go
const (
    // 帖子相关
    EventTopicCreated     = "topic_created"
    EventTopicUpdated     = "topic_updated"
    EventTopicDeleted     = "topic_deleted"
    EventPostCreated      = "post_created"
    EventPostUpdated      = "post_updated"
    EventPostDeleted      = "post_deleted"

    // 互动相关
    EventTopicLiked       = "topic_liked"
    EventPostLiked        = "post_liked"
    EventReactionAdded    = "reaction_added"
    EventReactionRemoved  = "reaction_removed"

    // 用户相关
    EventUserMentioned    = "user_mentioned"
    EventUserFollowed     = "user_followed"

    // 通知
    EventNotification     = "notification"

    // 在线状态
    EventTyping           = "typing"
    EventStatusChanged    = "status_changed"
)
```

#### 消息格式

```json
{
  "event": "post_created",
  "channel": "topic:abc123",
  "data": {
    "post_id": "post_xxx",
    "topic_id": "topic_abc123",
    "user_id": "user_yyy",
    "content": "回复内容"
  },
  "timestamp": 1640000000000
}
```

---

## 项目集成

### Projects 模块集成

#### 场景

1. **项目专属论坛** - 每个项目自动创建专属讨论区
2. **项目话题关联** - 话题可以标记关联的项目
3. **项目动态展示** - 在项目中展示相关讨论

#### 集成 API

```go
// ProjectIntegrationService 项目集成服务
type ProjectIntegrationService struct {
    projectRepo    projects.Repository
    categoryRepo   forum.CategoryRepository
    topicRepo      forum.TopicRepository
}

// CreateProjectForum 为项目创建论坛
func (s *ProjectIntegrationService) CreateProjectForum(ctx context.Context, projectID string) (*forum.Category, error) {
    // 1. 获取项目信息
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return nil, err
    }

    // 2. 创建分类
    category := &forum.Category{
        Name:        fmt.Sprintf("Project: %s", project.Name),
        DisplayName: project.Name,
        Slug:        fmt.Sprintf("project-%s", project.Slug),
        Type:        "project",
        ProjectID:   projectID,
        Description: project.Description,
    }

    if err := s.categoryRepo.Create(ctx, category); err != nil {
        return nil, err
    }

    // 3. 创建项目论坛关联
    projectForum := &forum.ProjectForum{
        ProjectID:  projectID,
        CategoryID: category.ID,
    }

    if err := s.projectForumRepo.Create(ctx, projectForum); err != nil {
        return nil, err
    }

    return category, nil
}

// GetProjectTopics 获取项目相关话题
func (s *ProjectIntegrationService) GetProjectTopics(ctx context.Context, projectID string, opts forum.ListOptions) ([]*forum.Topic, error) {
    return s.topicRepo.GetByProjectID(ctx, projectID, opts)
}
```

#### 前端集成

```typescript
// 在 ProjectDetailPage 中展示项目论坛
import { ProjectForumCard } from './components/ProjectForumCard';

export function ProjectDetailPage({ projectId }: { projectId: string }) {
  return (
    <div className="grid grid-cols-3 gap-4">
      <div className="col-span-2">
        <ProjectIntroCard projectId={projectId} />
        <ProjectProgressCard projectId={projectId} />
        {/* 项目论坛 */}
        <ProjectForumCard projectId={projectId} />
      </div>
      <div>
        <ProjectInvestorsCard projectId={projectId} />
        <ProjectContributorsCard projectId={projectId} />
      </div>
    </div>
  );
}
```

---

## 实现规范

### 分层架构

```go
// API Handler -> Service -> Store -> Database

// 1. Handler 层 - 处理 HTTP 请求
func (h *TopicHandler) Create(c *gin.Context) {
    var req CreateTopicRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse{Message: err.Error()})
        return
    }

    userID := c.GetString("user_id")
    topic, err := h.topicService.Create(c.Request.Context(), userID, &req)
    if err != nil {
        c.JSON(500, ErrorResponse{Message: err.Error()})
        return
    }

    c.JSON(201, topic)
}

// 2. Service 层 - 业务逻辑
func (s *TopicService) Create(ctx context.Context, userID string, req *CreateTopicRequest) (*Topic, error) {
    // 验证用户权限
    if err := s.checkCreatePermission(ctx, userID, req.CategoryID); err != nil {
        return nil, err
    }

    // 创建主题
    topic := &Topic{
        Title:   req.Title,
        Content: req.Content,
        UserID:  userID,
        // ...
    }

    if err := s.topicRepo.Create(ctx, topic); err != nil {
        return nil, err
    }

    // 发送通知
    s.notificationService.NotifyTopicCreated(ctx, topic)

    // 索引到搜索引擎
    s.searchService.IndexTopic(ctx, topic)

    return topic, nil
}

// 3. Store 层 - 数据访问
func (r *TopicRepository) Create(ctx context.Context, topic *Topic) error {
    return r.db.WithContext(ctx).Create(topic).Error
}
```

### 错误处理

```go
// 定义错误类型
var (
    ErrCategoryNotFound = errors.New("category not found")
    ErrTopicNotFound    = errors.New("topic not found")
    ErrNoPermission     = errors.New("no permission")
    ErrTopicLocked      = errors.New("topic is locked")
)

// Service 层返回业务错误
func (s *TopicService) Update(ctx context.Context, userID string, topicID string, req *UpdateRequest) (*Topic, error) {
    topic, err := s.topicRepo.GetByID(ctx, topicID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrTopicNotFound
        }
        return nil, err
    }

    if topic.IsLocked {
        return nil, ErrTopicLocked
    }

    if topic.UserID != userID && !s.isModerator(ctx, userID, topic.CategoryID) {
        return nil, ErrNoPermission
    }

    // ...
}
```

### 事务处理

```go
func (s *TopicService) DeleteWithPosts(ctx context.Context, topicID string) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // 删除所有帖子
        if err := tx.Where("topic_id = ?", topicID).Delete(&Post{}).Error; err != nil {
            return err
        }

        // 删除主题
        if err := tx.Delete(&Topic{ID: topicID}).Error; err != nil {
            return err
        }

        // 更新分类统计
        if err := tx.Model(&Category{}).Where("id = ?", topic.CategoryID).
            UpdateColumn("topic_count", gorm.Expr("topic_count - 1")).Error; err != nil {
            return err
        }

        return nil
    })
}
```

---

## 性能优化

### 数据库优化

1. **索引策略**
   - 所有外键字段建立索引
   - 常用查询字段建立复合索引
   - 全文搜索使用 GIN 索引

2. **查询优化**
   - 使用预加载避免 N+1 问题
   - 分页查询使用游标分页
   - 热门数据使用 Redis 缓存

3. **分表策略** (未来)
   - 按组织分表
   - 历史数据归档

### 缓存策略

```go
// Redis 缓存键
cacheKeyTopic       = "forum:topic:%s"
cacheKeyTopicList   = "forum:topics:category:%s:page:%d"
cacheKeyUserStats   = "forum:stats:user:%s"
cacheKeyHotTopics   = "forum:topics:hot"

// 缓存时间
cacheTTLTopic       = 5 * time.Minute
cacheTTLTopicList   = 1 * time.Minute
cacheTTLUserStats   = 10 * time.Minute
```

### 搜索优化

```go
// Elasticsearch 索引配置
{
  "mappings": {
    "properties": {
      "title": {
        "type": "text",
        "analyzer": "ik_max_word",        // 中文分词
        "search_analyzer": "ik_smart"
      },
      "content": {
        "type": "text",
        "analyzer": "ik_max_word"
      },
      "tags": {
        "type": "keyword"
      },
      "created_at": {
        "type": "date"
      }
    }
  }
}
```

---

## 测试策略

### 单元测试

```bash
cd backend/internal/forum
go test ./... -v
go test ./... -cover
```

### 集成测试

```bash
# 运行集成测试
go test ./... -tags=integration

# 使用 Docker 运行测试环境
docker-compose -f docker-compose.test.yml up
go test ./... -tags=integration -db=postgres
```

---

## 部署配置

### 环境变量

```bash
# 论坛配置
FORUM_DEFAULT_PAGE_SIZE=20
FORUM_MAX_PAGE_SIZE=100
FORUM_MAX_TITLE_LENGTH=200
FORUM_MAX_CONTENT_LENGTH=50000

# WebSocket
FORUM_WEBSOCKET_ENABLED=true
FORUM_WEBSOCKET_PING_INTERVAL=30
FORUM_WEBSOCKET_READ_TIMEOUT=60

# 搜索
FORUM_SEARCH_ENGINE=elasticsearch
FORUM_SEARCH_INDEX_PREFIX=forum

# 缓存
FORUM_CACHE_ENABLED=true
FORUM_CACHE_TTL=300
```

### 水平扩展

```yaml
# 多实例部署时 WebSocket 使用 Redis Pub/Sub
websocket:
  hub:
    type: redis                    # 使用 Redis 广播
    redis:
      addr: redis:6379
      channel: forum:ws:broadcast
```

---

## 相关文档

- [前端论坛组件](../frontend/src/features/console/forum/README.md)
- [社区模块](../frontend/src/features/console/community/README.md)
- [项目集成](./PROJECT_INTEGRATION.md)
- [API 文档](../../docs/api/forum.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team
**版本**: v2.0.0
**参考**: Mattermost Server Architecture
