# ChannelView - 频道消息视图

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

ChannelView 是社区模块的核心区域，用于显示频道消息列表和消息输入框。

**功能特性**:
- 📜 **消息列表** - 虚拟滚动、高效渲染
- 📝 **消息输入** - Markdown 编辑器
- 📎 **文件上传** - 拖拽上传
- 🔖 **消息操作** - 编辑/删除/固定
- 💾 **草稿保存** - 自动保存输入内容
- ⏳ **加载状态** - 骨架屏/分页加载

---

## 组件结构

```
ChannelView
├── ChannelHeader (频道头部)
│   ├── ChannelTitle
│   ├── ChannelDescription
│   ├── HeaderActions
│   │   ├── SearchButton
│   │   ├── PinButton
│   │   └── SettingsButton
│   └── HeaderTabs (可选：成员/设置)
│
├── PostList (消息列表)
│   ├── DateSeparator (日期分隔)
│   ├── Post (单条消息)
│   │   ├── Avatar
│   │   ├── UserName
│   │   ├── Time
│   │   ├── MessageContent
│   │   ├── Reactions (表情反应)
│   │   ├── AttachmentList
│   │   └── PostActions (操作菜单)
│   ├── ThreadPreview (线程预览)
│   └── LoadingMore (加载更多)
│
├── ScrollToBottomButton (滚动到底部)
└── MessageInput (消息输入框)
    ├── EmojiPicker
    ├── Textarea
    ├── FileUpload
    ├── AttachmentPreview
    └── SendButton
```

---

## Props 接口

```typescript
interface ChannelViewProps {
  channel: Channel;                    // 当前频道
  posts: Post[];                      // 消息列表
  currentUser: User;                  // 当前用户
  isLoading?: boolean;                // 加载状态
  hasMore?: boolean;                  // 是否有更多消息
  onLoadMore?: () => void;            // 加载更多
  onSendMessage: (message: string) => void;  // 发送消息
  onEditMessage?: (postId: string, message: string) => void;
  onDeleteMessage?: (postId: string) => void;
  onOpenThread?: (rootId: string) => void;
  onReaction?: (postId: string, emojiName: string) => void;
  className?: string;
}

interface PostListProps {
  posts: Post[];
  currentUserId: string;
  onOpenThread: (rootId: string) => void;
  onEditMessage: (postId: string, message: string) => void;
  onDeleteMessage: (postId: string) => void;
  onReaction: (postId: string, emojiName: string) => void;
}

interface MessageInputProps {
  channelId: string;
  placeholder?: string;
  draft?: string;
  onSend: (message: string) => void;
  onDraftChange?: (draft: string) => void;
}
```

---

## 类型定义

```typescript
// types/index.ts 中定义

interface Post {
  id: ID;
  channelId: ID;
  rootId?: ID;              // 线程根消息 ID
  parentId?: ID;              // 直接父消息 ID
  originalId?: ID;            // 编辑前的原始 ID
  message: string;           // 消息内容 (Markdown)
  type: 'system' | 'default' | 'ephemeral';
  props?: Record<string, unknown>;
  hashtags?: string;
  pendingPostId?: string;    // 客户端临时 ID (乐观更新)
  replyCount: number;         // 回复数
  lastReplyAt?: Timestamp;
  participants?: string[];   // 参与线程的用户 ID
  isPinned: boolean;
  reactions?: Reaction[];
  files?: FileInfo[];
  metadata?: PostMetadata;
  createAt: Timestamp;
  updateAt: Timestamp;
  editAt: Timestamp;
  deleteAt: Timestamp;
  userId: ID;
  author?: User;              // 冗余存储的作者信息
}

interface Reaction {
  userId: ID;
  postId: ID;
  emojiName: string;         // :thumbsup:, :smile: 等
  createAt: Timestamp;
}

interface FileInfo {
  id: ID;
  userId: ID;
  postId?: ID;
  channelId?: ID;
  name: string;
  extension: string;
  size: number;
  mimeType: string;
  width?: number;
  height?: number;
  hasPreviewImage: boolean;
  miniPreview?: string;       // base64 缩略图
  createAt: Timestamp;
  updateAt: Timestamp;
  deleteAt: Timestamp;
}

interface PostMetadata {
  embeds?: Embed[];
  emojis?: Emoji[];
  images?: ImageMetadata[];
  files?: FileMetadata[];
}

interface User {
  id: ID;
  username: string;
  displayName: string;
  avatar?: string;
  status: 'online' | 'away' | 'dnd' | 'offline';
  isBot: boolean;
  roles: string[];
}
```

---

## 实现细节

### ChannelHeader

```typescript
function ChannelHeader({ channel, onOpenSettings }: ChannelHeaderProps) {
  return (
    <header className="h-14 px-4 flex items-center border-b border-white/5">
      {/* 频道图标和名称 */}
      <div className="flex items-center gap-2">
        <ChannelIcon type={channel.type} className="w-5 h-5 text-gray-500" />
        <h1 className="font-semibold text-white">{channel.displayName}</h1>
        {channel.description && (
          <span className="text-gray-500 text-sm hidden md:inline">
            — {channel.description}
          </span>
        )}
      </div>

      {/* 操作按钮 */}
      <div className="ml-auto flex items-center gap-1">
        <IconButton icon={SearchIcon} tooltip="搜索" />
        <IconButton
          icon={PinIcon}
          tooltip={`已固定 ${channel.pinnedPostCount || 0} 条`}
        />
        <IconButton
          icon={MembersIcon}
          tooltip={`${channel.memberCount} 成员`}
        />
        <IconButton icon={SettingsIcon} tooltip="设置" onClick={onOpenSettings} />
      </div>
    </header>
  );
}
```

### PostList (虚拟滚动)

```typescript
import { useVirtualizer } from '@tanstack/react-virtual';

function PostList({ posts, onOpenThread }: PostListProps) {
  const parentRef = useRef<HTMLDivElement>(null);

  const virtualizer = useVirtualizer({
    count: posts.length,
    getScrollElement: () => parentRef.current,
    estimateSize: (index) => estimatePostHeight(posts[index]),
    overscan: 5,  // 预渲染 5 条
  });

  return (
    <div
      ref={parentRef}
      className="flex-1 overflow-y-auto"
      onScroll={() => {
        // 检测滚动到顶部，加载历史消息
        if (parentRef.current?.scrollTop === 0) {
          onLoadMore();
        }
      }}
    >
      {/* 加载历史消息骨架屏 */}
      {isLoadingMore && <LoadingSkeleton />}

      <div
        style={{
          height: `${virtualizer.getTotalSize()}px`,
          position: 'relative',
        }}
      >
        {virtualizer.getVirtualItems().map((virtualRow) => {
          const post = posts[virtualRow.index];
          return (
            <div
              key={post.id}
              style={{
                position: 'absolute',
                top: 0,
                left: 0,
                width: '100%',
                transform: `translateY(${virtualRow.start}px)`,
              }}
            >
              <PostItem
                post={post}
                onOpenThread={() => onOpenThread(post.id)}
              />
            </div>
          );
        })}
      </div>
    </div>
  );
}

// 估算消息高度
function estimatePostHeight(post: Post): number {
  const baseHeight = 60; // 基础行高
  const messageLength = post.message.length;
  const lines = Math.ceil(messageLength / 80); // 假设每行 80 字符
  const lineHeight = 24;
  return baseHeight + lines * lineHeight;
}
```

### Post 组件

```typescript
interface PostItemProps {
  post: Post;
  currentUserId: string;
  onOpenThread: () => void;
  onEdit: () => void;
  onDelete: () => void;
  onReaction: (emoji: string) => void;
}

function PostItem({
  post,
  currentUserId,
  onOpenThread,
  onEdit,
  onDelete,
  onReaction,
}: PostItemProps) {
  const isOwnPost = post.userId === currentUserId;
  const [showActions, setShowActions] = useState(false);

  return (
    <article
      className="px-4 py-2 hover:bg-white/5 transition-colors group"
      onMouseEnter={() => setShowActions(true)}
      onMouseLeave={() => setShowActions(false)}
    >
      <div className="flex gap-3">
        {/* 头像 */}
        <Avatar
          src={post.author?.avatar}
          name={post.author?.displayName || post.author?.username}
          size={36}
        />

        <div className="flex-1 min-w-0">
          {/* 用户信息和时间 */}
          <div className="flex items-baseline gap-2">
            <span className="font-semibold text-white hover:underline cursor-pointer">
              {post.author?.displayName || post.author?.username}
            </span>
            <span className="text-xs text-gray-500">
              {formatRelativeTime(post.createAt)}
            </span>
            {post.editAt > 0 && (
              <span className="text-xs text-gray-600">(已编辑)</span>
            )}
          </div>

          {/* 消息内容 */}
          <div className="mt-1 text-gray-200 whitespace-pre-wrap break-words">
            <MarkdownRenderer content={post.message} />
          </div>

          {/* 附件 */}
          {post.files && post.files.length > 0 && (
            <AttachmentList files={post.files} />
          )}

          {/* 表情反应 */}
          {post.reactions && post.reactions.length > 0 && (
            <ReactionList reactions={post.reactions} onAdd={onReaction} />
          )}

          {/* 线程预览 */}
          {post.replyCount > 0 && (
            <ThreadPreview
              replyCount={post.replyCount}
              participants={post.participants}
              onClick={onOpenThread}
            />
          )}
        </div>

        {/* 操作按钮 (hover 显示) */}
        {showActions && (
          <div className="flex flex-col gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
            <IconButton icon={EmojiIcon} onClick={() => {/* 打开表情选择器 */}} />
            <IconButton icon={ReplyIcon} onClick={onOpenThread} />
            {isOwnPost && (
              <>
                <IconButton icon={EditIcon} onClick={onEdit} />
                <IconButton icon={DeleteIcon} onClick={onDelete} />
              </>
            )}
          </div>
        )}
      </div>
    </article>
  );
}

// 时间格式化
function formatRelativeTime(timestamp: number): string {
  const now = Date.now();
  const diff = now - timestamp;
  const minutes = Math.floor(diff / 60000);
  const hours = Math.floor(diff / 3600000);
  const days = Math.floor(diff / 86400000);

  if (minutes < 1) return '刚刚';
  if (minutes < 60) return `${minutes} 分钟前`;
  if (hours < 24) return `${hours} 小时前`;
  if (days < 7) return `${days} 天前`;
  return new Date(timestamp).toLocaleDateString('zh-CN');
}
```

### MessageInput

```typescript
interface MessageInputProps {
  channelId: string;
  onSend: (message: string) => void;
}

function MessageInput({ channelId, onSend }: MessageInputProps) {
  const [message, setMessage] = useState('');
  const [isSending, setIsSending] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  // 自动调整高度
  const adjustHeight = () => {
    const textarea = textareaRef.current;
    if (textarea) {
      textarea.style.height = 'auto';
      textarea.style.height = `${Math.min(textarea.scrollHeight, 200)}px`;
    }
  };

  // 发送消息
  const handleSend = async () => {
    if (!message.trim() || isSending) return;

    setIsSending(true);
    try {
      await onSend(message.trim());
      setMessage('');
      textareaRef.current?.focus();
    } finally {
      setIsSending(false);
    }
  };

  // 键盘快捷键
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  return (
    <div className="px-4 pb-4">
      <div className="border border-white/10 rounded-lg bg-slate-800/50">
        {/* 附件预览区域 */}
        <AttachmentPreview />

        <div className="flex items-end gap-2 p-2">
          {/* 附件按钮 */}
          <IconButton icon={AttachIcon} tooltip="添加附件" />

          {/* 输入框 */}
          <textarea
            ref={textareaRef}
            value={message}
            onChange={(e) => {
              setMessage(e.target.value);
              adjustHeight();
            }}
            onKeyDown={handleKeyDown}
            placeholder="发送消息... (Shift+Enter 换行)"
            className="flex-1 bg-transparent text-white placeholder-gray-500 resize-none outline-none min-h-[24px] max-h-[200px]"
            rows={1}
          />

          {/* 表情和发送 */}
          <IconButton icon={EmojiIcon} tooltip="表情" />
          <IconButton
            icon={SendIcon}
            disabled={!message.trim() || isSending}
            onClick={handleSend}
            className={cn(
              'text-primary',
              !message.trim() && 'opacity-50'
            )}
          />
        </div>
      </div>
    </div>
  );
}
```

---

## 消息操作

### 编辑消息

```typescript
const handleEditMessage = async (postId: string, newMessage: string) => {
  await communityApi.post.update(postId, { message: newMessage });
};

const PostItem = ({ post }: { post: Post }) => {
  const [isEditing, setIsEditing] = useState(false);
  const [editValue, setEditValue] = useState(post.message);

  if (isEditing) {
    return (
      <div className="flex gap-2">
        <textarea
          value={editValue}
          onChange={(e) => setEditValue(e.target.value)}
          className="flex-1 bg-slate-700 rounded px-2 py-1 text-white"
        />
        <button onClick={() => handleEditMessage(post.id, editValue)}>保存</button>
        <button onClick={() => setIsEditing(false)}>取消</button>
      </div>
    );
  }

  return (
    <div onDoubleClick={() => setIsEditing(true)}>
      {/* 消息内容 */}
    </div>
  );
};
```

### 删除消息

```typescript
const handleDeleteMessage = async (postId: string) => {
  if (!confirm('确定删除这条消息？')) return;
  await communityApi.post.delete(postId);
};
```

### 表情反应

```typescript
const handleReaction = async (postId: string, emojiName: string) => {
  // 查找是否已存在该表情
  const existing = post.reactions?.find(r => r.emojiName === emojiName && r.userId === currentUser.id);

  if (existing) {
    // 移除反应
    await communityApi.post.removeReaction(postId, emojiName);
  } else {
    // 添加反应
    await communityApi.post.addReaction(postId, emojiName);
  }
};
```

---

## WebSocket 实时消息

```typescript
function ChannelView({ channelId }: { channelId: string }) {
  const [posts, setPosts] = useState<Post[]>([]);
  const [wsConnected, setWsConnected] = useState(false);

  useEffect(() => {
    // 加载初始消息
    loadPosts(channelId);

    // 建立 WebSocket 连接
    const ws = connectWebSocket(`/community/ws?channel=${channelId}`);

    ws.on('connected', () => setWsConnected(true));

    // 新消息
    ws.on('posted', (event) => {
      const newPost = event.data.post as Post;
      setPosts(prev => [...prev, newPost]);
      // 滚动到底部
      scrollToBottom();
    });

    // 消息编辑
    ws.on('post_edited', (event) => {
      const updatedPost = event.data.post as Post;
      setPosts(prev =>
        prev.map(p => p.id === updatedPost.id ? updatedPost : p)
      );
    });

    // 消息删除
    ws.on('post_deleted', (event) => {
      const deletedPostId = event.data.post_id as string;
      setPosts(prev => prev.filter(p => p.id !== deletedPostId));
    });

    return () => {
      ws.disconnect();
    };
  }, [channelId]);

  return (
    <div className="flex flex-col h-full">
      <PostList posts={posts} />
      <MessageInput onSend={handleSendMessage} />
    </div>
  );
}
```

---

## 性能优化

### 虚拟滚动

使用 `@tanstack/react-virtual` 实现虚拟列表，只渲染可见区域的消息：

```typescript
const virtualizer = useVirtualizer({
  count: posts.length,
  getScrollElement: () => scrollElement,
  estimateSize: () => 80,  // 估算平均高度
  overscan: 10,  // 预渲染 10 条
});
```

### 消息分组

相同用户的连续消息合并显示：

```typescript
interface MessageGroup {
  author: User;
  posts: Post[];
  timestamp: number;  // 组内最新消息时间
}

// 分组逻辑
function groupPosts(posts: Post[]): MessageGroup[] {
  const groups: MessageGroup[] = [];

  for (const post of posts) {
    const lastGroup = groups[groups.length - 1];

    if (
      lastGroup &&
      lastGroup.author.id === post.userId &&
      post.createAt - lastGroup.timestamp < 300000  // 5 分钟内
    ) {
      lastGroup.posts.push(post);
      lastGroup.timestamp = post.createAt;
    } else {
      groups.push({
        author: post.author!,
        posts: [post],
        timestamp: post.createAt,
      });
    }
  }

  return groups;
}
```

### 记忆化

```typescript
// 记忆化消息渲染
const MemoizedPost = memo(PostItem, (prev, next) => {
  return (
    prev.post.id === next.post.id &&
    prev.post.message === next.post.message &&
    prev.post.updateAt === next.post.updateAt &&
    JSON.stringify(prev.post.reactions) === JSON.stringify(next.post.reactions)
  );
});
```

---

## 无障碍 (A11y)

```typescript
<article
  role="article"
  aria-label={`${post.author?.displayName} 的消息，${formatDate(post.createAt)}`}
>
  <header>
    <span id={`post-author-${post.id}`}>
      {post.author?.displayName}
    </span>
    <time
      dateTime={new Date(post.createAt).toISOString()}
      aria-describedby={`post-author-${post.id}`}
    >
      {formatRelativeTime(post.createAt)}
    </time>
  </header>

  <div aria-live="polite">
    {/* 消息内容 */}
  </div>

  {/* 表情反应 */}
  <div role="group" aria-label="反应">
    {post.reactions?.map(reaction => (
      <button
        key={reaction.emojiName}
        aria-label={`${reaction.emojiName}，${reaction.count}人添加`}
        aria-pressed={hasUserReacted(reaction)}
      >
        {reaction.emojiName}
      </button>
    ))}
  </div>
</article>
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `ChannelView.tsx` | 主组件 |
| `index.ts` | 导出入口 |
| `../post/Post.tsx` | 单条消息组件 |
| `../post/PostList.tsx` | 消息列表组件 |
| `../thread/ThreadView.tsx` | 线程面板 |
| `../types/index.ts` | Post, Channel 类型 |
| `../store/communityStore.ts` | 状态管理 |

---

## 下一步工作

### TODO

- [ ] 实现 Markdown 编辑器（支持代码高亮、链接等）
- [ ] 实现 @ 提及自动补全
- [ ] 实现表情选择器
- [ ] 实现文件拖拽上传
- [ ] 实现消息草稿自动保存
- [ ] 实现已读状态
- [ ] 实现消息引用/回复引用
- [ ] 实现消息搜索高亮

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
