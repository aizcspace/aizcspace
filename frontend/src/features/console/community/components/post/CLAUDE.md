# Post - 消息组件

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

Post 组件是社区模块中最基础的原子组件，用于渲染单条消息内容。

**功能特性**:
- 👤 **用户信息** - 头像、名称、时间
- 📝 **Markdown 渲染** - 支持链接、代码、列表等
- 😀 **表情反应** - 添加/移除反应
- 📎 **附件展示** - 图片、文件预览
- 🔗 **消息引用** - 引用回复
- ✏️ **编辑状态** - 内联编辑

---

## 组件结构

```
Post
├── Avatar (用户头像)
├── PostContent (消息内容)
│   ├── PostHeader (头部：名称+时间+状态)
│   │   ├── UserName
│   │   ├── Timestamp
│   │   ├── EditedBadge (已编辑)
│   │   └── BotBadge (机器人)
│   │
│   ├── MessageBody (消息体)
│   │   ├── MarkdownRenderer
│   │   ├── LinkPreview
│   │   └── EmbedContent
│   │
│   ├── AttachmentList (附件列表)
│   │
│   └── ReactionBar (反应栏)
│       ├── ReactionButton[]
│       └── AddReactionButton
│
├── PostActions (操作菜单)
│   ├── ReplyButton
│   ├── ReactionButton
│   ├── EditButton
│   ├── DeleteButton
│   └── MoreButton
│
└── ThreadPreview (线程预览)
```

---

## Props 接口

```typescript
interface PostProps {
  post: Post;
  currentUserId: string;
  isThreadRoot?: boolean;        // 是否为线程根消息
  showAvatar?: boolean;         // 是否显示头像（连续消息组可隐藏）
  showHeader?: boolean;          // 是否显示头部（连续消息组可隐藏）
  onReply?: () => void;
  onEdit?: (message: string) => void;
  onDelete?: () => void;
  onReaction?: (emojiName: string) => void;
  onOpenThread?: () => void;
  className?: string;
}

interface ReactionListProps {
  reactions: Reaction[];
  currentUserId: string;
  onAddReaction?: (emojiName: string) => void;
  onRemoveReaction?: (emojiName: string) => void;
}

interface AttachmentListProps {
  files: FileInfo[];
  onPreview?: (fileId: string) => void;
  onDownload?: (fileId: string) => void;
}
```

---

## 类型定义

```typescript
// types/index.ts

interface Post {
  id: ID;
  channelId: ID;
  rootId?: ID;
  parentId?: ID;
  originalId?: ID;
  message: string;
  type: 'system' | 'default' | 'ephemeral';
  props?: Record<string, unknown>;
  hashtags?: string;
  pendingPostId?: string;
  replyCount: number;
  lastReplyAt?: Timestamp;
  participants?: string[];
  isPinned: boolean;
  reactions?: Reaction[];
  files?: FileInfo[];
  metadata?: PostMetadata;
  createAt: Timestamp;
  updateAt: Timestamp;
  editAt: Timestamp;
  deleteAt: Timestamp;
  userId: ID;
  author?: User;
}

interface Reaction {
  userId: ID;
  postId: ID;
  emojiName: string;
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
  miniPreview?: string;
  createAt: Timestamp;
  updateAt: Timestamp;
  deleteAt: Timestamp;
}

interface User {
  id: ID;
  username: string;
  displayName: string;
  avatar?: string;
  isBot: boolean;
  status: 'online' | 'away' | 'dnd' | 'offline';
}
```

---

## 实现细节

### Post 主组件

```typescript
function Post({
  post,
  currentUserId,
  isThreadRoot = false,
  showAvatar = true,
  showHeader = true,
  onReply,
  onEdit,
  onDelete,
  onReaction,
  onOpenThread,
}: PostProps) {
  const [isEditing, setIsEditing] = useState(false);
  const [editValue, setEditValue] = useState(post.message);
  const [showActions, setShowActions] = useState(false);
  const [showReactionPicker, setShowReactionPicker] = useState(false);

  const isOwnPost = post.userId === currentUserId;
  const isEdited = post.editAt > 0 && post.editAt !== post.createAt;
  const hasAttachments = post.files && post.files.length > 0;
  const hasReactions = post.reactions && post.reactions.length > 0;

  return (
    <article
      className={cn(
        'group flex gap-3 px-4 py-2 hover:bg-white/5 transition-colors',
        isThreadRoot && 'border-l-2 border-primary',
        className
      )}
      onMouseEnter={() => setShowActions(true)}
      onMouseLeave={() => {
        setShowActions(false);
        setShowReactionPicker(false);
      }}
    >
      {/* 头像 */}
      {showAvatar && (
        <Avatar
          user={post.author}
          size={36}
          className="flex-shrink-0"
        />
      )}

      <div className="flex-1 min-w-0">
        {/* 头部信息 */}
        {showHeader && (
          <div className="flex items-baseline gap-2 mb-1">
            <button className="font-semibold text-white hover:underline text-left">
              {post.author?.displayName || post.author?.username}
            </button>
            {post.author?.isBot && (
              <span className="px-1.5 py-0.5 text-xs bg-blue-500/20 text-blue-400 rounded">
                BOT
              </span>
            )}
            <time className="text-xs text-gray-500">
              {formatTime(post.createAt)}
            </time>
            {isEdited && (
              <span className="text-xs text-gray-600">(已编辑)</span>
            )}
          </div>
        )}

        {/* 编辑状态 */}
        {isEditing ? (
          <EditMessageForm
            initialValue={editValue}
            onSave={(newMessage) => {
              onEdit?.(newMessage);
              setIsEditing(false);
            }}
            onCancel={() => {
              setEditValue(post.message);
              setIsEditing(false);
            }}
          />
        ) : (
          <>
            {/* 消息内容 */}
            <div className="text-gray-200 whitespace-pre-wrap break-words">
              <MarkdownRenderer content={post.message} />
            </div>

            {/* 附件 */}
            {hasAttachments && (
              <AttachmentList
                files={post.files!}
                onPreview={(fileId) => {/* 预览 */}}
                onDownload={(fileId) => {/* 下载 */}}
              />
            )}

            {/* 反应栏 */}
            {hasReactions && (
              <ReactionBar
                reactions={post.reactions!}
                currentUserId={currentUserId}
                onAddReaction={(emoji) => onReaction?.(emoji)}
                onRemoveReaction={(emoji) => onReaction?.(emoji)}
              />
            )}

            {/* 线程预览 */}
            {isThreadRoot && post.replyCount > 0 && (
              <ThreadPreview
                replyCount={post.replyCount}
                participants={post.participants}
                onClick={onOpenThread}
              />
            )}
          </>
        )}
      </div>

      {/* 操作按钮 */}
      {showActions && !isEditing && (
        <PostActions
          isOwnPost={isOwnPost}
          onReply={() => onReply?.()}
          onReaction={() => setShowReactionPicker(!showReactionPicker)}
          onEdit={() => setIsEditing(true)}
          onDelete={() => onDelete?.()}
        />
      )}

      {/* 表情选择器 */}
      {showReactionPicker && (
        <EmojiPicker
          onSelect={(emoji) => {
            onReaction?.(emoji);
            setShowReactionPicker(false);
          }}
          onClose={() => setShowReactionPicker(false)}
        />
      )}
    </article>
  );
}
```

### Markdown 渲染

```typescript
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { vscDarkPlus } from 'react-syntax-highlighter/dist/cjs/styles/prism';

function MarkdownRenderer({ content }: { content: string }) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        // 代码块
        code({ node, inline, className, children, ...props }) {
          const match = /language-(\w+)/.exec(className || '');
          const language = match ? match[1] : '';

          return !inline && language ? (
            <SyntaxHighlighter
              style={vscDarkPlus}
              language={language}
              PreTag="div"
              className="rounded-lg my-2"
            >
              {String(children).replace(/\n$/, '')}
            </SyntaxHighlighter>
          ) : (
            <code
              className={cn(
                'px-1.5 py-0.5 rounded bg-slate-700 text-pink-400 text-sm',
                className
              )}
              {...props}
            >
              {children}
            </code>
          );
        },

        // 链接
        a({ href, children }) {
          return (
            <a
              href={href}
              target="_blank"
              rel="noopener noreferrer"
              className="text-blue-400 hover:underline"
            >
              {children}
            </a>
          );
        },

        // 引用
        blockquote({ children }) {
          return (
            <blockquote className="border-l-4 border-slate-600 pl-4 my-2 text-gray-400 italic">
              {children}
            </blockquote>
          );
        },

        // 列表
        ul({ children }) {
          return <ul className="list-disc list-inside my-2 space-y-1">{children}</ul>;
        },
        ol({ children }) {
          return <ol className="list-decimal list-inside my-2 space-y-1">{children}</ol>;
        },
      }}
    >
      {content}
    </ReactMarkdown>
  );
}
```

### ReactionBar 组件

```typescript
function ReactionBar({
  reactions,
  currentUserId,
  onAddReaction,
  onRemoveReaction,
}: ReactionBarProps) {
  // 按 emoji 分组
  const reactionGroups = useMemo(() => {
    const groups = new Map<string, { count: number; hasCurrentUser: boolean }>();
    for (const r of reactions) {
      const existing = groups.get(r.emojiName);
      if (existing) {
        existing.count++;
        if (r.userId === currentUserId) existing.hasCurrentUser = true;
      } else {
        groups.set(r.emojiName, {
          count: 1,
          hasCurrentUser: r.userId === currentUserId,
        });
      }
    }
    return groups;
  }, [reactions, currentUserId]);

  return (
    <div className="flex flex-wrap gap-1 mt-2">
      {Array.from(reactionGroups.entries()).map(([emoji, { count, hasCurrentUser }]) => (
        <button
          key={emoji}
          onClick={() => {
            if (hasCurrentUser) {
              onRemoveReaction?.(emoji);
            } else {
              onAddReaction?.(emoji);
            }
          }}
          className={cn(
            'inline-flex items-center gap-1 px-2 py-1 rounded-full text-sm transition-colors',
            hasCurrentUser
              ? 'bg-blue-500/20 text-blue-400 border border-blue-500/50'
              : 'bg-slate-700 text-gray-300 hover:bg-slate-600'
          )}
        >
          <span>{emoji}</span>
          <span className="font-medium">{count}</span>
        </button>
      ))}

      {/* 添加反应按钮 */}
      <button
        onClick={() => {/* 打开表情选择器 */}}
        className="inline-flex items-center justify-center w-8 h-8 rounded-full bg-slate-700 text-gray-400 hover:bg-slate-600 hover:text-white transition-colors"
      >
        <Plus className="w-4 h-4" />
      </button>
    </div>
  );
}
```

### AttachmentList 组件

```typescript
function AttachmentList({ files, onPreview, onDownload }: AttachmentListProps) {
  const imageFiles = files.filter(f => f.mimeType.startsWith('image/'));
  const otherFiles = files.filter(f => !f.mimeType.startsWith('image/'));

  return (
    <div className="mt-2 space-y-2">
      {/* 图片附件 */}
      {imageFiles.length > 0 && (
        <div className={cn(
          'grid gap-2',
          imageFiles.length === 1 && 'grid-cols-1',
          imageFiles.length === 2 && 'grid-cols-2',
          imageFiles.length >= 3 && 'grid-cols-3'
        )}>
          {imageFiles.map(file => (
            <div
              key={file.id}
              className="relative rounded-lg overflow-hidden cursor-pointer group"
              onClick={() => onPreview?.(file.id)}
            >
              {file.hasPreviewImage ? (
                <img
                  src={`/api/files/${file.id}/preview`}
                  alt={file.name}
                  className="w-full h-auto object-cover"
                />
              ) : (
                <div className="aspect-video bg-slate-700 flex items-center justify-center">
                  <FileIcon extension={file.extension} />
                </div>
              )}
              <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                <Expand className="w-6 h-6 text-white" />
              </div>
            </div>
          ))}
        </div>
      )}

      {/* 其他文件 */}
      {otherFiles.length > 0 && (
        <div className="space-y-1">
          {otherFiles.map(file => (
            <div
              key={file.id}
              className="flex items-center gap-3 p-2 rounded-lg bg-slate-700/50 hover:bg-slate-700 cursor-pointer"
              onClick={() => onDownload?.(file.id)}
            >
              <FileIcon extension={file.extension} className="w-8 h-8 text-gray-400" />
              <div className="flex-1 min-w-0">
                <p className="text-sm text-white truncate">{file.name}</p>
                <p className="text-xs text-gray-500">{formatFileSize(file.size)}</p>
              </div>
              <Download className="w-4 h-4 text-gray-400" />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
```

---

## 表情反应操作

### 添加反应

```typescript
const handleAddReaction = async (postId: string, emojiName: string) => {
  // 乐观更新
  updatePostReaction(postId, emojiName, 'add');

  try {
    await communityApi.post.addReaction(postId, emojiName);
  } catch (error) {
    // 回滚
    updatePostReaction(postId, emojiName, 'remove');
    toast.error('添加反应失败');
  }
};

// 乐观更新函数
function updatePostReaction(postId: string, emojiName: string, action: 'add' | 'remove') {
  setPosts(prev =>
    prev.map(post => {
      if (post.id !== postId) return post;

      const reactions = post.reactions || [];
      if (action === 'add') {
        return {
          ...post,
          reactions: [
            ...reactions,
            { userId: currentUserId, emojiName, createAt: Date.now() }
          ]
        };
      } else {
        return {
          ...post,
          reactions: reactions.filter(
            r => !(r.emojiName === emojiName && r.userId === currentUserId)
          )
        };
      }
    })
  );
}
```

### 移除反应

```typescript
const handleRemoveReaction = async (postId: string, emojiName: string) => {
  // 乐观更新
  updatePostReaction(postId, emojiName, 'remove');

  try {
    await communityApi.post.removeReaction(postId, emojiName);
  } catch (error) {
    // 回滚
    updatePostReaction(postId, emojiName, 'add');
    toast.error('移除反应失败');
  }
};
```

---

## 性能优化

### 组件记忆化

```typescript
// 防止不必要的重渲染
const MemoizedPost = memo(Post, (prev, next) => {
  return (
    prev.post.id === next.post.id &&
    prev.post.message === next.post.message &&
    prev.post.updateAt === next.post.updateAt &&
    prev.post.editAt === next.post.editAt &&
    prev.showAvatar === next.showAvatar &&
    prev.showHeader === next.showHeader &&
    JSON.stringify(prev.post.reactions) === JSON.stringify(next.post.reactions) &&
    (prev.post.files?.length || 0) === (next.post.files?.length || 0) &&
    prev.currentUserId === next.currentUserId
  );
});
```

### 动态导入重组件

```typescript
// Markdown 渲染器较大，动态导入
const MarkdownRenderer = lazy(() => import('./MarkdownRenderer'));

function PostContent({ message }: { message: string }) {
  return (
    <Suspense fallback={<div className="h-6 bg-slate-700 rounded animate-pulse" />}>
      <MarkdownRenderer content={message} />
    </Suspense>
  );
}
```

---

## 测试

### 单元测试

```typescript
describe('Post', () => {
  const mockPost: Post = {
    id: 'post1',
    channelId: 'ch1',
    message: 'Hello, World!',
    type: 'default',
    userId: 'user1',
    author: {
      id: 'user1',
      username: 'alice',
      displayName: 'Alice Chen',
      avatar: undefined,
      isBot: false,
      status: 'online',
      roles: ['user'],
      createAt: Date.now(),
      updateAt: Date.now(),
      deleteAt: 0,
    },
    replyCount: 0,
    reactions: [
      { userId: 'user2', postId: 'post1', emojiName: '👍', createAt: Date.now() }
    ],
    createAt: Date.now(),
    updateAt: Date.now(),
    editAt: 0,
    deleteAt: 0,
  };

  it('renders message content', () => {
    render(<Post post={mockPost} currentUserId="user1" />);
    expect(screen.getByText('Hello, World!')).toBeInTheDocument();
  });

  it('renders author name', () => {
    render(<Post post={mockPost} currentUserId="user1" />);
    expect(screen.getByText('Alice Chen')).toBeInTheDocument();
  });

  it('renders reactions', () => {
    render(<Post post={mockPost} currentUserId="user1" />);
    expect(screen.getByText('👍')).toBeInTheDocument();
    expect(screen.getByText('1')).toBeInTheDocument(); // count
  });

  it('calls onReaction when reaction clicked', async () => {
    const onReaction = jest.fn();
    render(
      <Post post={mockPost} currentUserId="user1" onReaction={onReaction} />
    );

    await userEvent.click(screen.getByText('👍'));
    expect(onReaction).toHaveBeenCalledWith('👍');
  });
});
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `Post.tsx` | 单条消息组件 |
| `PostList.tsx` | 消息列表组件 |
| `index.ts` | 导出入口 |
| `../types/index.ts` | Post, Reaction 类型 |
| `../../services/communityApi.ts` | API 服务 |

---

## 下一步工作

### TODO

- [ ] 实现 @ 提及高亮
- [ ] 实现消息内链接预览
- [ ] 实现编辑历史查看
- [ ] 实现消息草稿预览
- [ ] 实现 GIF 搜索

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
