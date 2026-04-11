# GAAS Community 重构方案

> 基于 Mattermost 架构重构社区系统
> 版本: v2.0 | 日期: 2026-03-29

## 1. 现状分析

### 1.1 现有代码结构

**前端 (frontend/src/features/console/community)**:
- API 层: `communityApi.ts` - 基础 CRUD 操作
- Hook 层: `useCommunity.ts` - 简单状态管理
- 组件层: 独立的 Modal 组件
- 问题: 缺少 WebSocket 实时通信、线程回复、表情反应等高级功能

**后端 (backend/internal/forum)**:
- Handler: `handler.go` - 完整的 REST API
- Service: `service.go` - 业务逻辑层
- 问题: 数据模型较简单，缺少嵌套回复、全文搜索等

### 1.2 与 Mattermost 的差距

| 功能 | Mattermost | GAAS 现状 | 优先级 |
|------|-----------|-----------|--------|
| 线程回复 (Thread) | ✅ 完整支持 | ❌ 单层评论 | P0 |
| 嵌套回复深度 | ✅ 无限嵌套 | ❌ 单层 | P0 |
| 表情反应 (Reaction) | ✅ 支持 | ❌ 无 | P1 |
| WebSocket 实时通信 | ✅ 完整 | ⚠️ 部分 | P0 |
| 全文搜索 | ✅ ES支持 | ⚠️ 基础 | P1 |
| @提及 | ✅ 支持 | ⚠️ 部分 | P1 |
| 帖子编辑历史 | ✅ 支持 | ❌ 无 | P2 |
| 文件附件 | ✅ 支持 | ⚠️ 部分 | P1 |

---

## 2. 重构目标

### 2.1 核心目标

1. **线程化讨论** - 实现 Mattermost 风格的线程回复
2. **实时通信** - WebSocket 实现实时通知和状态同步
3. **嵌套回复** - 支持多层嵌套评论
4. **表情反应** - 添加 emoji 反应功能
5. **项目集成** - 强化 Projects 与 Forum 的集成

### 2.2 数据模型升级

参考 Mattermost 的 `Posts` 表设计，添加 `root_id` 和 `parent_id` 字段支持线程。

---

## 3. 重构实施计划

### Phase 1: 数据库迁移 (1-2天)

#### 3.1.1 修改现有表

```sql
-- 1. 修改 forum_posts 表，添加线程支持
ALTER TABLE forum_posts ADD COLUMN IF NOT EXISTS root_id VARCHAR(26);
ALTER TABLE forum_posts ADD COLUMN IF NOT EXISTS parent_id VARCHAR(26);
ALTER TABLE forum_posts ADD COLUMN IF NOT EXISTS depth INTEGER DEFAULT 0;
ALTER TABLE forum_posts ADD COLUMN IF NOT EXISTS reply_count INTEGER DEFAULT 0;

-- 2. 创建帖子路径表 (用于快速查询嵌套回复)
CREATE TABLE IF NOT EXISTS forum_post_paths (
    id VARCHAR(26) PRIMARY KEY,
    post_id VARCHAR(26) NOT NULL,
    ancestor_id VARCHAR(26) NOT NULL,
    depth INTEGER NOT NULL,
    UNIQUE(post_id, ancestor_id)
);

CREATE INDEX idx_post_paths_post ON forum_post_paths(post_id);
CREATE INDEX idx_post_paths_ancestor ON forum_post_paths(ancestor_id);

-- 3. 创建表情反应表
CREATE TABLE IF NOT EXISTS forum_reactions (
    id VARCHAR(26) PRIMARY KEY,
    post_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    emoji_name VARCHAR(64) NOT NULL,
    create_at BIGINT NOT NULL,
    UNIQUE(post_id, user_id, emoji_name)
);

CREATE INDEX idx_reactions_post ON forum_reactions(post_id);
CREATE INDEX idx_reactions_user ON forum_reactions(user_id);

-- 4. 修改 forum_topics 表，添加最后回复信息
ALTER TABLE forum_topics ADD COLUMN IF NOT EXISTS last_post_at BIGINT;
ALTER TABLE forum_topics ADD COLUMN IF NOT EXISTS last_post_user_id VARCHAR(26);
ALTER TABLE forum_topics ADD COLUMN IF NOT EXISTS last_post_user_name VARCHAR(64);

-- 5. 创建编辑历史表
CREATE TABLE IF NOT EXISTS forum_edit_history (
    id VARCHAR(26) PRIMARY KEY,
    post_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    old_content TEXT,
    new_content TEXT,
    edit_reason VARCHAR(256),
    created_at BIGINT NOT NULL
);

CREATE INDEX idx_edit_history_post ON forum_edit_history(post_id);
```

### Phase 2: 后端 API 重构 (3-4天)

#### 3.2.1 数据模型更新

```go
// types/types.go
package types

// Post 帖子/回复 (参考 Mattermost)
type Post struct {
    ID          string `json:"id" db:"id"`
    TopicID     string `json:"topic_id" db:"topic_id"`
    UserID      string `json:"user_id" db:"user_id"`
    UserName    string `json:"user_name" db:"user_name"`
    UserAvatar  string `json:"user_avatar" db:"user_avatar"`

    // 线程关系 (关键)
    RootID      string `json:"root_id,omitempty" db:"root_id"`       // 根帖子ID
    ParentID    string `json:"parent_id,omitempty" db:"parent_id"`   // 直接父帖子ID
    Depth       int    `json:"depth" db:"depth"`                      // 嵌套深度

    // 内容
    Content     string `json:"content" db:"content"`
    ContentType string `json:"content_type" db:"content_type"`        // markdown/html

    // 类型
    Type        string `json:"type" db:"type"`                        // reply/system/edit_history

    // 特性
    IsSolution  bool   `json:"is_solution" db:"is_solution"`          // 是否解决方案

    // 统计
    LikeCount   int    `json:"like_count" db:"like_count"`
    ReplyCount  int    `json:"reply_count" db:"reply_count"`

    // 反应
    Reactions   []*Reaction `json:"reactions,omitempty" db:"-"`

    // 编辑
    EditHistory []*EditHistory `json:"edit_history,omitempty" db:"-"`
    LastEditAt  int64          `json:"last_edit_at,omitempty" db:"last_edit_at"`

    // 审计
    CreatedAt   int64  `json:"created_at" db:"created_at"`
    UpdatedAt   int64  `json:"updated_at" db:"updated_at"`
    DeletedAt   int64  `json:"deleted_at,omitempty" db:"deleted_at"`
}

// Reaction 表情反应
type Reaction struct {
    ID        string `json:"id" db:"id"`
    PostID    string `json:"post_id" db:"post_id"`
    UserID    string `json:"user_id" db:"user_id"`
    EmojiName string `json:"emoji_name" db:"emoji_name"`  // :thumbsup: :heart:
    CreateAt  int64  `json:"create_at" db:"create_at"`
}

// EditHistory 编辑历史
type EditHistory struct {
    ID         string `json:"id" db:"id"`
    PostID     string `json:"post_id" db:"post_id"`
    UserID     string `json:"user_id" db:"user_id"`
    OldContent string `json:"old_content" db:"old_content"`
    NewContent string `json:"new_content" db:"new_content"`
    EditReason string `json:"edit_reason,omitempty" db:"edit_reason"`
    CreatedAt  int64  `json:"created_at" db:"created_at"`
}

// Thread 线程 (一组相关的回复)
type Thread struct {
    RootPost    *Post   `json:"root_post"`
    Replies     []*Post `json:"replies"`
    TotalCount  int     `json:"total_count"`
    UnreadCount int     `json:"unread_count"`
}
```

#### 3.2.2 Service 层重构

```go
// service/thread_service.go
package service

import (
    "context"
    "database/sql"
    "fmt"
    "gaas-platform/backend/internal/forum/model"
    "gaas-platform/backend/internal/forum/repository"
)

// ThreadService 线程服务
type ThreadService struct {
    postRepo    repository.PostRepository
    reactionRepo repository.ReactionRepository
    wsHub       *WebSocketHub
}

// CreateReply 创建回复 (支持嵌套)
func (s *ThreadService) CreateReply(ctx context.Context, userID string, req *CreateReplyRequest) (*model.Post, error) {
    // 1. 获取父帖子
    parent, err := s.postRepo.GetByID(ctx, req.ParentID)
    if err != nil {
        return nil, fmt.Errorf("parent post not found: %w", err)
    }

    // 2. 确定 root_id
    rootID := parent.RootID
    if rootID == "" {
        // 父帖子是根帖子
        rootID = parent.ID
    }

    // 3. 计算深度
    depth := parent.Depth + 1
    if depth > 10 { // 最大深度限制
        depth = 10
    }

    // 4. 创建帖子
    post := &model.Post{
        TopicID:  parent.TopicID,
        UserID:   userID,
        Content:  req.Content,
        RootID:   rootID,
        ParentID: req.ParentID,
        Depth:    depth,
        Type:     "reply",
    }

    if err := s.postRepo.Create(ctx, post); err != nil {
        return nil, err
    }

    // 5. 更新父帖子的回复数
    if err := s.postRepo.IncrementReplyCount(ctx, req.ParentID); err != nil {
        // 记录错误但不中断
        log.Printf("Failed to increment reply count: %v", err)
    }

    // 6. 更新根帖子的回复数
    if rootID != "" && rootID != post.ID {
        if err := s.postRepo.IncrementReplyCount(ctx, rootID); err != nil {
            log.Printf("Failed to increment root reply count: %v", err)
        }
    }

    // 7. 更新主题的 last_post 信息
    if err := s.updateTopicLastPost(ctx, parent.TopicID, post); err != nil {
        log.Printf("Failed to update topic last post: %v", err)
    }

    // 8. 广播 WebSocket 事件
    s.wsHub.Broadcast(&WebSocketEvent{
        Type:      EventPostCreated,
        Channel:   fmt.Sprintf("topic:%s", parent.TopicID),
        Data:      post,
        Timestamp: time.Now().Unix(),
    })

    return post, nil
}

// GetThread 获取完整线程
func (s *ThreadService) GetThread(ctx context.Context, rootID string, opts *ThreadQueryOptions) (*model.Thread, error) {
    // 1. 获取根帖子
    rootPost, err := s.postRepo.GetByID(ctx, rootID)
    if err != nil {
        return nil, err
    }

    // 2. 获取所有回复 (按深度排序)
    replies, err := s.postRepo.GetByRootID(ctx, rootID, opts)
    if err != nil {
        return nil, err
    }

    // 3. 加载反应
    for _, reply := range replies {
        reactions, _ := s.reactionRepo.GetByPostID(ctx, reply.ID)
        reply.Reactions = reactions
    }

    return &model.Thread{
        RootPost:   rootPost,
        Replies:    replies,
        TotalCount: len(replies),
    }, nil
}

// GetThreadTree 获取线程树形结构
func (s *ThreadService) GetThreadTree(ctx context.Context, rootID string) (*PostTreeNode, error) {
    posts, err := s.postRepo.GetByRootID(ctx, rootID, nil)
    if err != nil {
        return nil, err
    }

    // 构建树
    return buildPostTree(posts), nil
}

// buildPostTree 构建帖子树
func buildPostTree(posts []*model.Post) *PostTreeNode {
    if len(posts) == 0 {
        return nil
    }

    // 按 ID 索引
    nodeMap := make(map[string]*PostTreeNode)
    var root *PostTreeNode

    for _, post := range posts {
        node := &PostTreeNode{
            Post:     post,
            Children: []*PostTreeNode{},
        }
        nodeMap[post.ID] = node

        if post.RootID == "" || post.RootID == post.ID {
            root = node
        }
    }

    // 建立父子关系
    for _, post := range posts {
        if post.ParentID != "" && post.ParentID != post.ID {
            if parent, ok := nodeMap[post.ParentID]; ok {
                parent.Children = append(parent.Children, nodeMap[post.ID])
            }
        }
    }

    return root
}

// AddReaction 添加表情反应
func (s *ThreadService) AddReaction(ctx context.Context, postID string, userID string, emojiName string) error {
    // 检查是否已存在
    exists, err := s.reactionRepo.Exists(ctx, postID, userID, emojiName)
    if err != nil {
        return err
    }
    if exists {
        return ErrDuplicateReaction
    }

    reaction := &model.Reaction{
        PostID:    postID,
        UserID:    userID,
        EmojiName: emojiName,
        CreateAt:  time.Now().Unix(),
    }

    if err := s.reactionRepo.Create(ctx, reaction); err != nil {
        return err
    }

    // 广播事件
    s.wsHub.Broadcast(&WebSocketEvent{
        Type:      EventReactionAdded,
        Channel:   fmt.Sprintf("post:%s", postID),
        Data:      reaction,
        Timestamp: time.Now().Unix(),
    })

    return nil
}
```

### Phase 3: WebSocket 实现 (2-3天)

#### 3.3.1 Hub 架构 (参考 Mattermost)

```go
// websocket/hub.go
package websocket

import (
    "encoding/json"
    "sync"
    "time"

    "github.com/gorilla/websocket"
)

// Hub manages WebSocket connections
type Hub struct {
    // Registered clients by user ID
    clients map[string]*Client

    // Channel subscriptions: topic_id -> set of clients
    topicChannels map[string]map[*Client]bool

    // User status subscriptions
    userChannels map[string]map[*Client]bool

    // Register requests
    register chan *Client

    // Unregister requests
    unregister chan *Client

    // Broadcast channel
    broadcast chan *Event

    // Mutex for thread safety
    mu sync.RWMutex
}

// Event WebSocket 事件
type Event struct {
    Type      string          `json:"type"`
    Channel   string          `json:"channel"`   // topic:xxx, post:xxx, user:xxx
    Data      json.RawMessage `json:"data"`
    Timestamp int64           `json:"timestamp"`
    UserID    string          `json:"user_id,omitempty"`
}

// Event types
const (
    EventTopicCreated     = "topic_created"
    EventTopicUpdated     = "topic_updated"
    EventPostCreated      = "post_created"
    EventPostUpdated      = "post_updated"
    EventPostDeleted      = "post_deleted"
    EventReactionAdded    = "reaction_added"
    EventReactionRemoved  = "reaction_removed"
    EventUserTyping       = "user_typing"
    EventUserStatusChange = "user_status_change"
    EventNotification     = "notification"
)

// NewHub creates a new Hub
func NewHub() *Hub {
    return &Hub{
        clients:       make(map[string]*Client),
        topicChannels: make(map[string]map[*Client]bool),
        userChannels:  make(map[string]map[*Client]bool),
        register:      make(chan *Client),
        unregister:    make(chan *Client),
        broadcast:     make(chan *Event, 256),
    }
}

// Run starts the Hub
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client.UserID] = client
            h.mu.Unlock()

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client.UserID]; ok {
                delete(h.clients, client.UserID)
                close(client.Send)
                // Remove from all channels
                h.removeFromAllChannels(client)
            }
            h.mu.Unlock()

        case event := <-h.broadcast:
            h.handleBroadcast(event)
        }
    }
}

// handleBroadcast handles broadcasting events
func (h *Hub) handleBroadcast(event *Event) {
    h.mu.RLock()
    defer h.mu.RUnlock()

    // Parse channel
    channelType, channelID := parseChannel(event.Channel)

    var targets map[*Client]bool

    switch channelType {
    case "topic":
        targets = h.topicChannels[channelID]
    case "user":
        targets = h.userChannels[channelID]
    case "broadcast":
        // Broadcast to all clients
        for _, client := range h.clients {
            select {
            case client.Send <- event:
            default:
                // Channel full, skip
            }
        }
        return
    }

    // Send to targets
    for client := range targets {
        select {
        case client.Send <- event:
        default:
            // Channel full, skip
        }
    }
}

// SubscribeTopic subscribes a client to a topic channel
func (h *Hub) SubscribeTopic(client *Client, topicID string) {
    h.mu.Lock()
    defer h.mu.Unlock()

    if h.topicChannels[topicID] == nil {
        h.topicChannels[topicID] = make(map[*Client]bool)
    }
    h.topicChannels[topicID][client] = true
    client.Subscriptions[topicID] = true
}

// UnsubscribeTopic unsubscribes a client from a topic channel
func (h *Hub) UnsubscribeTopic(client *Client, topicID string) {
    h.mu.Lock()
    defer h.mu.Unlock()

    if clients, ok := h.topicChannels[topicID]; ok {
        delete(clients, client)
        if len(clients) == 0 {
            delete(h.topicChannels, topicID)
        }
    }
    delete(client.Subscriptions, topicID)
}

// Client represents a WebSocket client
type Client struct {
    Hub           *Hub
    Conn          *websocket.Conn
    Send          chan *Event
    UserID        string
    Subscriptions map[string]bool
    mu            sync.RWMutex
}

// ReadPump pumps messages from the WebSocket connection
func (c *Client) ReadPump() {
    defer func() {
        c.Hub.unregister <- c
        c.Conn.Close()
    }()

    c.Conn.SetReadLimit(65536)
    c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
    c.Conn.SetPongHandler(func(string) error {
        c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
        return nil
    })

    for {
        _, message, err := c.Conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("WebSocket error: %v", err)
            }
            break
        }

        // Handle client messages (typing indicators, etc.)
        var msg ClientMessage
        if err := json.Unmarshal(message, &msg); err != nil {
            continue
        }

        c.handleMessage(&msg)
    }
}

// WritePump pumps messages to the WebSocket connection
func (c *Client) WritePump() {
    ticker := time.NewTicker(30 * time.Second)
    defer func() {
        ticker.Stop()
        c.Conn.Close()
    }()

    for {
        select {
        case event, ok := <-c.Send:
            c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if !ok {
                c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }

            if err := c.Conn.WriteJSON(event); err != nil {
                return
            }

        case <-ticker.C:
            c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}
```

### Phase 4: 前端重构 (4-5天)

#### 3.4.1 组件重构

```typescript
// components/ThreadView.tsx
import React, { useEffect, useState } from 'react';
import { useWebSocket } from '../hooks/useWebSocket';
import { PostNode } from './PostNode';

interface ThreadViewProps {
  topicId: string;
  rootPostId: string;
}

interface PostTreeNode {
  post: Post;
  children: PostTreeNode[];
  depth: number;
}

export function ThreadView({ topicId, rootPostId }: ThreadViewProps) {
  const [thread, setThread] = useState<Thread | null>(null);
  const [replyingTo, setReplyingTo] = useState<string | null>(null);
  const { subscribe, onEvent } = useWebSocket();

  // 订阅主题频道
  useEffect(() => {
    subscribe(`topic:${topicId}`);
  }, [topicId, subscribe]);

  // 监听新回复
  useEffect(() => {
    const unsubscribe = onEvent('post_created', (event) => {
      const newPost = event.data as Post;
      if (newPost.topic_id === topicId) {
        setThread((prev) => {
          if (!prev) return prev;
          return {
            ...prev,
            replies: [...prev.replies, newPost],
            total_count: prev.total_count + 1,
          };
        });
      }
    });

    return unsubscribe;
  }, [topicId, onEvent]);

  // 构建树形结构
  const postTree = React.useMemo(() => {
    if (!thread) return null;
    return buildPostTree(thread.replies, rootPostId);
  }, [thread, rootPostId]);

  if (!thread) {
    return <ThreadSkeleton />;
  }

  return (
    <div className="thread-view">
      {/* 根帖子 */}
      <RootPost post={thread.root_post} />

      {/* 回复列表 */}
      <div className="replies mt-6">
        <h3 className="text-lg font-semibold mb-4">
          {thread.total_count} 条回复
        </h3>

        {postTree?.children.map((node) => (
          <PostNode
            key={node.post.id}
            node={node}
            replyingTo={replyingTo}
            onReply={(postId) => setReplyingTo(postId)}
            onCancelReply={() => setReplyingTo(null)}
          />
        ))}
      </div>
    </div>
  );
}

// PostNode 递归组件
interface PostNodeProps {
  node: PostTreeNode;
  replyingTo: string | null;
  onReply: (postId: string) => void;
  onCancelReply: () => void;
}

function PostNode({ node, replyingTo, onReply, onCancelReply }: PostNodeProps) {
  const isReplying = replyingTo === node.post.id;

  return (
    <div
      className="post-node"
      style={{ marginLeft: `${node.depth * 24}px` }}
    >
      <PostCard post={node.post} />

      {/* 操作栏 */}
      <div className="post-actions flex gap-4 mt-2">
        <ReactionBar postId={node.post.id} reactions={node.post.reactions} />
        <button onClick={() => onReply(node.post.id)}>回复</button>
        <button>点赞</button>
      </div>

      {/* 回复编辑器 */}
      {isReplying && (
        <ReplyEditor
          parentId={node.post.id}
          rootId={node.post.root_id || node.post.id}
          onCancel={onCancelReply}
          onSuccess={onCancelReply}
        />
      )}

      {/* 递归渲染子回复 */}
      {node.children.length > 0 && (
        <div className="nested-replies mt-4">
          {node.children.map((child) => (
            <PostNode
              key={child.post.id}
              node={child}
              replyingTo={replyingTo}
              onReply={onReply}
              onCancelReply={onCancelReply}
            />
          ))}
        </div>
      )}
    </div>
  );
}

// ReactionBar 表情反应栏
interface ReactionBarProps {
  postId: string;
  reactions: Reaction[];
}

function ReactionBar({ postId, reactions }: ReactionBarProps) {
  const [showPicker, setShowPicker] = useState(false);
  const { addReaction, removeReaction } = useReactions();

  // 按表情分组统计
  const reactionCounts = React.useMemo(() => {
    const counts: Record<string, { count: number; users: string[] }> = {};
    reactions.forEach((r) => {
      if (!counts[r.emoji_name]) {
        counts[r.emoji_name] = { count: 0, users: [] };
      }
      counts[r.emoji_name].count++;
      counts[r.emoji_name].users.push(r.user_id);
    });
    return counts;
  }, [reactions]);

  return (
    <div className="reaction-bar flex items-center gap-2">
      {Object.entries(reactionCounts).map(([emoji, data]) => (
        <button
          key={emoji}
          className="reaction-badge px-2 py-1 rounded-full bg-gray-100 hover:bg-gray-200 text-sm"
          title={data.users.join(', ')}
          onClick={() => addReaction(postId, emoji)}
        >
          {emoji} {data.count}
        </button>
      ))}

      <button
        className="add-reaction p-1 rounded hover:bg-gray-100"
        onClick={() => setShowPicker(!showPicker)}
      >
        +
      </button>

      {showPicker && (
        <EmojiPicker
          onSelect={(emoji) => {
            addReaction(postId, emoji);
            setShowPicker(false);
          }}
          onClose={() => setShowPicker(false)}
        />
      )}
    </div>
  );
}
```

#### 3.4.2 Hook 重构

```typescript
// hooks/useThread.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { forumApi } from '../api/forumApi';

export function useThread(rootPostId: string) {
  const queryClient = useQueryClient();

  // 获取线程
  const { data: thread, isLoading } = useQuery({
    queryKey: ['thread', rootPostId],
    queryFn: () => forumApi.getThread(rootPostId),
  });

  // 创建回复
  const createReplyMutation = useMutation({
    mutationFn: (data: CreateReplyRequest) =>
      forumApi.createReply(rootPostId, data),
    onSuccess: (newPost) => {
      // 乐观更新
      queryClient.setQueryData(['thread', rootPostId], (old: Thread | undefined) => {
        if (!old) return old;
        return {
          ...old,
          replies: [...old.replies, newPost],
          total_count: old.total_count + 1,
        };
      });
    },
  });

  // 添加反应
  const addReactionMutation = useMutation({
    mutationFn: ({ postId, emoji }: { postId: string; emoji: string }) =>
      forumApi.addReaction(postId, emoji),
    onSuccess: (_, variables) => {
      // 刷新线程数据
      queryClient.invalidateQueries({ queryKey: ['thread', rootPostId] });
    },
  });

  return {
    thread,
    isLoading,
    createReply: createReplyMutation.mutate,
    addReaction: addReactionMutation.mutate,
  };
}

// hooks/useWebSocket.ts
import { useEffect, useRef, useCallback } from 'react';
import { useAuthStore } from '@/stores/authStore';

export function useWebSocket() {
  const ws = useRef<WebSocket | null>(null);
  const listeners = useRef<Map<string, Set<Function>>>(new Map());
  const { token, user } = useAuthStore();

  // 连接 WebSocket
  useEffect(() => {
    if (!token) return;

    const wsUrl = `${import.meta.env.VITE_WS_URL}/forum/ws?token=${token}`;
    ws.current = new WebSocket(wsUrl);

    ws.current.onopen = () => {
      console.log('WebSocket connected');
    };

    ws.current.onmessage = (event) => {
      const message = JSON.parse(event.data);
      handleMessage(message);
    };

    ws.current.onclose = () => {
      console.log('WebSocket disconnected');
    };

    return () => {
      ws.current?.close();
    };
  }, [token]);

  // 处理消息
  const handleMessage = useCallback((message: WebSocketEvent) => {
    const { type } = message;
    const typeListeners = listeners.current.get(type);
    if (typeListeners) {
      typeListeners.forEach((listener) => listener(message));
    }
  }, []);

  // 订阅频道
  const subscribe = useCallback((channel: string) => {
    ws.current?.send(
      JSON.stringify({
        action: 'subscribe',
        channel,
      })
    );
  }, []);

  // 取消订阅
  const unsubscribe = useCallback((channel: string) => {
    ws.current?.send(
      JSON.stringify({
        action: 'unsubscribe',
        channel,
      })
    );
  }, []);

  // 注册事件监听
  const onEvent = useCallback((type: string, handler: Function) => {
    if (!listeners.current.has(type)) {
      listeners.current.set(type, new Set());
    }
    listeners.current.get(type)!.add(handler);

    // 返回取消订阅函数
    return () => {
      listeners.current.get(type)?.delete(handler);
    };
  }, []);

  // 发送打字指示器
  const sendTyping = useCallback((channel: string) => {
    ws.current?.send(
      JSON.stringify({
        action: 'typing',
        channel,
      })
    );
  }, []);

  return {
    subscribe,
    unsubscribe,
    onEvent,
    sendTyping,
  };
}
```

---

## 4. 迁移策略

### 4.1 数据库迁移

```bash
# 1. 备份现有数据
pg_dump gaas_platform > backup_pre_community_refactor.sql

# 2. 运行迁移脚本
cd backend/internal/forum/migration
psql gaas_platform < 002_add_thread_support.sql

# 3. 数据迁移脚本
psql gaas_platform < migrate_posts_to_thread.sql
```

### 4.2 兼容性处理

```go
// 兼容旧 API
type PostResponse struct {
    // 旧字段
    ID      string `json:"id"`
    Title   string `json:"title"`
    Content string `json:"content"`

    // 新字段 (线程支持)
    RootID   string `json:"root_id,omitempty"`
    ParentID string `json:"parent_id,omitempty"`
    Depth    int    `json:"depth"`

    // 兼容字段
    Replies []Reply `json:"replies,omitempty"` // 旧格式兼容
}

// 转换函数
func ConvertToOldFormat(posts []*Post) []*PostResponse {
    // 将新格式的线程转换为旧格式
    // 用于保持前端兼容性
}
```

---

## 5. 实施检查清单

### 后端

- [ ] 数据库迁移脚本
- [ ] Post 模型更新 (添加 root_id, parent_id, depth)
- [ ] Thread Service 实现
- [ ] Reaction Service 实现
- [ ] WebSocket Hub 实现
- [ ] API 路由更新
- [ ] 单元测试

### 前端

- [ ] ThreadView 组件
- [ ] PostNode 递归组件
- [ ] ReactionBar 组件
- [ ] ReplyEditor 组件
- [ ] useThread Hook
- [ ] useWebSocket Hook
- [ ] 类型定义更新

### 集成

- [ ] Projects 集成测试
- [ ] WebSocket 连接测试
- [ ] 性能测试 (大数据量帖子)
- [ ] 回滚方案验证

---

## 6. 相关文档

- [Mattermost Server 分析](../../../references/analysis_mattermost_server.md)
- [Forum CLAUDE.md](../../../backend/internal/forum/CLAUDE.md)
- [Community CLAUDE.md](../../../frontend/src/features/console/community/CLAUDE.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team
