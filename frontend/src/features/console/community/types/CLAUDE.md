# Community Types - 类型定义

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

Community 模块的 TypeScript 类型定义，定义所有核心数据模型。

---

## 类型列表

```
types/
├── index.ts  # 所有类型统一导出
└── CLAUDE.md # 本文档
```

---

## 核心类型

### Team (团队/项目)

```typescript
/**
 * Team - 团队/项目
 * 对应 GAAS 的项目概念
 * 
 * @example
 * {
 *   id: 'team_abc123',
 *   name: 'gaas-platform',
 *   displayName: 'GAAS Platform',
 *   description: '主项目',
 *   type: 'open',
 *   memberCount: 128,
 *   channels: [],
 *   createdAt: 1711234567890,
 *   updateAt: 1711234567890,
 * }
 */
interface Team {
  /** 唯一 ID */
  id: ID;
  
  /** URL 友好的名称 (slug) */
  name: string;
  
  /** 显示名称 */
  displayName: string;
  
  /** 描述 */
  description?: string;
  
  /** 类型: open=公开团队, invite=邀请制 */
  type: 'open' | 'invite';
  
  /** 团队图标 URL */
  icon?: string;
  
  /** 成员数量 */
  memberCount: number;
  
  /** 频道列表 (可选，嵌套) */
  channels: Channel[];
  
  /** 最后活动时间 */
  lastActivityAt?: Timestamp;
  
  /** 创建时间 */
  createdAt: Timestamp;
  
  /** 更新时间 */
  updateAt: Timestamp;
}
```

### Channel (频道)

```typescript
/**
 * Channel - 频道
 * 类似 Slack/Mattermost 的频道概念
 */
interface Channel {
  id: ID;
  
  /** 所属团队 ID */
  teamId: ID;
  
  /** URL 友好的频道名称 */
  name: string;
  
  /** 显示名称 */
  displayName: string;
  
  /** 频道描述 */
  description?: string;
  
  /** 类型 */
  type: 'public' | 'private' | 'direct' | 'group';
  
  /** 所属分类 ID */
  categoryId?: ID;
  
  /** 创建者 ID */
  creatorId: ID;
  
  /** 成员数量 */
  memberCount: number;
  
  /** 总消息数 */
  totalMsgCount: number;
  
  /** 最后发帖时间 */
  lastPostAt?: Timestamp;
  
  /** 未读消息数 */
  unreadCount: number;
  
  /** 提及数 (@我) */
  mentionCount: number;
  
  /** 是否收藏 */
  isFavorite: boolean;
  
  createdAt: Timestamp;
  updateAt: Timestamp;
}
```

### Post (消息)

```typescript
/**
 * Post - 消息/帖子
 * 频道内的基本消息单元
 */
interface Post {
  id: ID;
  
  /** 所属频道 */
  channelId: ID;
  
  /** 线程根消息 ID (如果是回复) */
  rootId?: ID;
  
  /** 直接父消息 ID */
  parentId?: ID;
  
  /** 编辑前的原始 ID (追踪编辑历史) */
  originalId?: ID;
  
  /** 消息内容 (Markdown) */
  message: string;
  
  /** 消息类型 */
  type: 'system' | 'default' | 'ephemeral';
  
  /** 扩展属性 */
  props?: Record<string, unknown>;
  
  /** 话题标签 */
  hashtags?: string;
  
  /** 客户端临时 ID (乐观更新时使用) */
  pendingPostId?: string;
  
  /** 回复数 */
  replyCount: number;
  
  /** 最后回复时间 */
  lastReplyAt?: Timestamp;
  
  /** 参与者用户 ID 列表 */
  participants?: string[];
  
  /** 是否已固定 */
  isPinned: boolean;
  
  /** 表情反应 */
  reactions?: Reaction[];
  
  /** 附件 */
  files?: FileInfo[];
  
  /** 元数据 */
  metadata?: PostMetadata;
  
  createAt: Timestamp;
  updateAt: Timestamp;
  editAt: Timestamp;
  deleteAt: Timestamp;
  
  /** 作者用户 ID */
  userId: ID;
  
  /** 冗余存储的作者信息 */
  author?: User;
}

/** 消息元数据 */
interface PostMetadata {
  embeds?: Embed[];
  emojis?: Emoji[];
  images?: ImageMetadata[];
  files?: FileMetadata[];
}

/** 嵌入内容 */
interface Embed {
  type: 'image' | 'link' | 'video';
  url: string;
  data?: Record<string, unknown>;
}
```

### Thread (线程)

```typescript
/**
 * Thread - 线程
 * 消息的回复链
 */
interface Thread {
  /** 与 root post id 相同 */
  id: ID;
  
  channelId: ID;
  
  /** 回复数 */
  replyCount: number;
  
  /** 最后回复时间 */
  lastReplyAt: Timestamp;
  
  /** 参与者用户 ID 列表 */
  participants: string[];
  
  /** 当前用户是否关注 */
  isFollowing: boolean;
  
  /** 未读回复数 */
  unreadReplies: number;
  
  /** 最后查看时间 */
  lastViewedAt?: Timestamp;
  
  /** 消息列表 (按时间排序) */
  posts: Post[];
}
```

### User (用户)

```typescript
/**
 * User - 用户
 */
interface User {
  id: ID;
  
  username: string;
  
  email: string;
  
  nickname?: string;
  
  firstName?: string;
  lastName?: string;
  
  /** 显示名称 (优先使用) */
  displayName: string;
  
  /** 头像 URL */
  avatar?: string;
  
  /** 职位 */
  position?: string;
  
  /** 时区 */
  timezone?: string;
  
  /** 语言 */
  locale?: string;
  
  /** 角色列表 */
  roles: string[];
  
  /** 扩展属性 */
  props?: Record<string, unknown>;
  
  /** 通知设置 */
  notifyProps?: UserNotifyProps;
  
  /** 在线状态 */
  status: 'online' | 'away' | 'dnd' | 'offline';
  
  /** 是否为 Bot */
  isBot: boolean;
  
  createAt: Timestamp;
  updateAt: Timestamp;
  deleteAt: Timestamp;
  
  /** 最后活动时间 */
  lastActivityAt?: Timestamp;
}

/** 用户通知设置 */
interface UserNotifyProps {
  channel?: 'default' | 'all' | 'mention' | 'none';
  comments?: 'never' | 'root' | 'any';
  desktop?: 'default' | 'all' | 'mention' | 'none';
  email?: 'true' | 'false';
  mentionKeys?: string;
  push?: 'default' | 'all' | 'mention' | 'none';
}
```

### ChannelCategory (频道分类)

```typescript
/**
 * ChannelCategory - 频道分类
 * 用于组织频道的侧边栏分组
 */
interface ChannelCategory {
  id: ID;
  teamId: ID;
  userId: ID;  // 个人分类时需要
  
  name: string;  // favorites/channels/direct_messages/custom
  displayName: string;
  
  type: 'favorites' | 'channels' | 'direct_messages' | 'custom';
  
  sortOrder: number;
  sorting: 'alpha' | 'manual' | 'recent';
  
  /** 频道 ID 列表 */
  channelIds: string[];
  
  collapsed: boolean;
  muted: boolean;
}
```

### Reaction (表情反应)

```typescript
/**
 * Reaction - 表情反应
 */
interface Reaction {
  userId: ID;
  postId: ID;
  
  /** 表情名称，格式: :emoji_name: */
  emojiName: string;
  
  createAt: Timestamp;
}
```

### FileInfo (文件信息)

```typescript
/**
 * FileInfo - 文件信息
 */
interface FileInfo {
  id: ID;
  userId: ID;
  postId?: ID;
  channelId?: ID;
  
  name: string;
  extension: string;
  size: number;
  mimeType: string;
  
  /** 图片/视频宽高 */
  width?: number;
  height?: number;
  
  /** 是否有预览图 */
  hasPreviewImage: boolean;
  
  /** base64 缩略图 */
  miniPreview?: string;
  
  createAt: Timestamp;
  updateAt: Timestamp;
  deleteAt: Timestamp;
}
```

### WebSocket 事件

```typescript
/**
 * WebSocket 事件类型
 */
type WebSocketEventType =
  | 'posted'           // 新消息
  | 'post_edited'      // 消息编辑
  | 'post_deleted'     // 消息删除
  | 'channel_viewed'   // 频道已读
  | 'channel_updated'  // 频道更新
  | 'channel_deleted'  // 频道删除
  | 'direct_added'     // 私信添加
  | 'new_user'         // 新用户
  | 'user_added'       // 用户加入
  | 'user_removed'     // 用户离开
  | 'user_updated'     // 用户更新
  | 'status_change'    // 状态变化
  | 'typing'           // 正在输入
  | 'reaction_added'   // 表情添加
  | 'reaction_removed' // 表情移除
  | 'thread_updated'   // 线程更新
  | 'thread_follow_changed' // 关注状态变化
  | 'preferences_changed'   // 偏好设置变化
  | 'hello'            // 连接成功
  | 'pong';            // 心跳响应

/**
 * WebSocket 事件
 */
interface WebSocketEvent {
  event: WebSocketEventType;
  data: Record<string, unknown>;
  broadcast: {
    omitUsers?: Record<string, boolean>;
    userId?: string;
    channelId?: string;
    teamId?: string;
  };
  seq: number;
  timestamp: Timestamp;
}
```

### 分页类型

```typescript
/**
 * 分页参数
 */
interface PaginationParams {
  page?: number;
  perPage?: number;
  cursor?: string;
  since?: Timestamp;
}

/**
 * 分页响应
 */
interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  perPage: number;
  hasMore: boolean;
  nextCursor?: string;
}
```

### 搜索类型

```typescript
/**
 * 搜索参数
 */
interface SearchParams {
  terms: string;
  teamId?: string;
  channelId?: string;
  isOrSearch?: boolean;
  includeDeletedChannels?: boolean;
  timeZoneOffset?: number;
  page?: number;
  perPage?: number;
}

/**
 * 搜索结果
 */
interface SearchResult {
  /** 按相关性排序的 Post ID */
  order: string[];
  posts: Record<string, Post>;
  files?: FileInfo[];
  channels?: Record<string, Channel>;
  users?: Record<string, User>;
}
```

---

## 基础类型

```typescript
/** 时间戳 */
type Timestamp = number;

/** 唯一 ID */
type ID = string;
```

---

## 类型工具

```typescript
/** Partial but required fields */
type PartialExcept<T, K extends keyof T> = Partial<T> & Required<Pick<T, K>>;

/** Make some fields required */
type RequireFields<T, K extends keyof T> = T & Required<Pick<T, K>>;

/** Omit specific fields */
type Omit<T, K extends keyof T> = Pick<T, Exclude<keyof T, K>>;

/** Extract array element type */
type ArrayElement<T> = T extends readonly (infer U)[] ? U : never;
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `index.ts` | 所有类型定义 |
| `../components/*/` | 各组件的 Props 类型 |
| `../services/communityApi.ts` | API 服务类型 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
