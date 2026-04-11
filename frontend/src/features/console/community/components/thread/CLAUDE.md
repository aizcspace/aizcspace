# ThreadView - 线程面板

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

ThreadView 是社区模块的右侧线程面板，用于显示和回复线程式讨论。

**功能特性**:
- 📝 **线程详情** - 根消息 + 全部回复
- 💬 **回复输入** - 支持回复线程
- 👥 **参与者** - 显示线程参与者
- ⏱️ **时间线** - 显示线程活动时间

---

## 组件结构

```
ThreadView (右侧抽屉/面板)
├── ThreadHeader (线程头部)
│   ├── Title (标题)
│   ├── ReplyCount (回复数)
│   ├── Participants (参与者)
│   └── CloseButton
│
├── ThreadPostList (线程消息列表)
│   ├── RootPost (根消息)
│   │   ├── FullPost (完整消息内容)
│   │   ├── Reactions
│   │   └── Actions
│   │
│   ├── DateSeparator (分隔)
│   │
│   └── ReplyPost[] (回复列表)
│       ├── CollapsedReply (收起时显示)
│       └── ExpandedReply (展开后完整内容)
│
└── ThreadFooter (底部回复区)
    ├── ReplyInput (回复输入)
    └── ThreadActions
```

---

## Props 接口

```typescript
interface ThreadViewProps {
  rootPostId: string;                 // 根消息 ID
  rootPost: Post;                     // 根消息
  replies: Post[];                   // 回复列表
  currentUserId: string;              // 当前用户 ID
  isOpen: boolean;                   // 面板是否打开
  onClose: () => void;              // 关闭面板
  onSendReply: (message: string) => void;  // 发送回复
  onEditReply?: (postId: string, message: string) => void;
  onDeleteReply?: (postId: string) => void;
  onReaction?: (postId: string, emoji: string) => void;
}

interface ThreadHeaderProps {
  rootPost: Post;
  replyCount: number;
  onClose: () => void;
}

interface ThreadPostListProps {
  rootPost: Post;
  replies: Post[];
  currentUserId: string;
  onReply: (postId: string) => void;
  onEdit: (postId: string, message: string) => void;
  onDelete: (postId: string) => void;
  onReaction: (postId: string, emoji: string) => void;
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
  message: string;
  type: 'system' | 'default' | 'ephemeral';
  replyCount: number;
  participants?: string[];   // 参与线程的用户 ID
  reactions?: Reaction[];
  files?: FileInfo[];
  createAt: Timestamp;
  updateAt: Timestamp;
  editAt: Timestamp;
  userId: ID;
  author?: User;
}
```

---

## 实现细节

### ThreadView 主组件

```typescript
function ThreadView({
  rootPostId,
  rootPost,
  replies,
  currentUserId,
  isOpen,
  onClose,
  onSendReply,
  onEditReply,
  onDeleteReply,
  onReaction,
}: ThreadViewProps) {
  const [replyMessage, setReplyMessage] = useState('');
  const [isSending, setIsSending] = useState(false);
  const listRef = useRef<HTMLDivElement>(null);

  // 滚动到底部
  const scrollToBottom = useCallback(() => {
    listRef.current?.scrollTo({
      top: listRef.current.scrollHeight,
      behavior: 'smooth',
    });
  }, []);

  // 发送回复
  const handleSend = async () => {
    if (!replyMessage.trim() || isSending) return;

    setIsSending(true);
    try {
      await onSendReply(replyMessage.trim());
      setReplyMessage('');
      scrollToBottom();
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

  if (!isOpen) return null;

  return (
    <aside className="w-96 h-full flex flex-col bg-slate-900 border-l border-white/5">
      {/* 头部 */}
      <ThreadHeader
        rootPost={rootPost}
        replyCount={replies.length}
        onClose={onClose}
      />

      {/* 消息列表 */}
      <div ref={listRef} className="flex-1 overflow-y-auto">
        <ThreadPostList
          rootPost={rootPost}
          replies={replies}
          currentUserId={currentUserId}
          onEdit={onEditReply}
          onDelete={onDeleteReply}
          onReaction={onReaction}
        />
      </div>

      {/* 底部回复输入 */}
      <div className="p-4 border-t border-white/5">
        <div className="flex items-end gap-2">
          <textarea
            value={replyMessage}
            onChange={(e) => setReplyMessage(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={`回复 ${rootPost.author?.displayName || '此线程'}...`}
            className="flex-1 bg-slate-800 text-white placeholder-gray-500 rounded-lg px-3 py-2 resize-none outline-none focus:ring-2 focus:ring-primary"
            rows={2}
          />
          <Button
            onClick={handleSend}
            disabled={!replyMessage.trim() || isSending}
            className="shrink-0"
          >
            <Send className="w-4 h-4" />
          </Button>
        </div>

        {/* 参与者信息 */}
        <div className="mt-2 flex items-center gap-2 text-xs text-gray-500">
          <span>{replies.length} 条回复</span>
          {rootPost.participants && (
            <>
              <span>·</span>
              <span>{(rootPost.participants || []).length + 1} 人参与</span>
            </>
          )}
        </div>
      </div>
    </aside>
  );
}
```

### ThreadHeader 组件

```typescript
function ThreadHeader({
  rootPost,
  replyCount,
  onClose,
}: ThreadHeaderProps) {
  return (
    <header className="h-14 px-4 flex items-center justify-between border-b border-white/5">
      <div className="flex items-center gap-2">
        <MessageSquare className="w-5 h-5 text-gray-400" />
        <h2 className="font-semibold text-white">线程</h2>
        <Badge variant="secondary" className="text-xs">
          {replyCount} 条回复
        </Badge>
      </div>

      <div className="flex items-center gap-2">
        {/* 参与者头像 */}
        {rootPost.participants?.slice(0, 3).map((userId) => (
          <Avatar key={userId} userId={userId} size={24} className="ring-2 ring-slate-900" />
        ))}
        {rootPost.participants && rootPost.participants.length > 3 && (
          <span className="text-xs text-gray-500">
            +{rootPost.participants.length - 3}
          </span>
        )}

        <IconButton icon={X} onClick={onClose} tooltip="关闭" />
      </div>
    </header>
  );
}
```

### ThreadPostList 组件

```typescript
function ThreadPostList({
  rootPost,
  replies,
  currentUserId,
  onEdit,
  onDelete,
  onReaction,
}: ThreadPostListProps) {
  // 按时间分组回复
  const groupedReplies = useMemo(() => {
    const groups: { date: string; replies: Post[] }[] = [];
    let currentGroup: { date: string; replies: Post[] } | null = null;

    for (const reply of replies) {
      const date = formatDate(reply.createAt);
      if (!currentGroup || currentGroup.date !== date) {
        currentGroup = { date, replies: [] };
        groups.push(currentGroup);
      }
      currentGroup.replies.push(reply);
    }

    return groups;
  }, [replies]);

  return (
    <div className="p-4 space-y-4">
      {/* 根消息 */}
      <div className="pb-4 border-b border-white/5">
        <Post
          post={rootPost}
          currentUserId={currentUserId}
          isThreadRoot={true}
          onEdit={(msg) => onEdit(rootPost.id, msg)}
          onDelete={() => onDelete(rootPost.id)}
          onReaction={(emoji) => onReaction(rootPost.id, emoji)}
        />
      </div>

      {/* 回复列表 */}
      {groupedReplies.map((group) => (
        <div key={group.date}>
          <DateSeparator date={group.date} />
          {group.replies.map((reply) => (
            <Post
              key={reply.id}
              post={reply}
              currentUserId={currentUserId}
              showAvatar={true}
              showHeader={true}
              onEdit={(msg) => onEdit(reply.id, msg)}
              onDelete={() => onDelete(reply.id)}
              onReaction={(emoji) => onReaction(reply.id, emoji)}
            />
          ))}
        </div>
      ))}
    </div>
  );
}
```

### DateSeparator 组件

```typescript
function DateSeparator({ date }: { date: string }) {
  return (
    <div className="flex items-center gap-4 my-4">
      <div className="flex-1 h-px bg-white/10" />
      <span className="text-xs text-gray-500 font-medium">{date}</span>
      <div className="flex-1 h-px bg-white/10" />
    </div>
  );
}
```

---

## 状态管理

```typescript
// store/communityStore.ts

interface CommunityState {
  // 线程状态
  activeThreadId: ID | null;
  threadPosts: Post[];  // 当前线程的所有消息
  isThreadPanelOpen: boolean;
}

interface CommunityActions {
  setActiveThread: (rootId: ID | null) => void;
  setThreadPosts: (posts: Post[]) => void;
  addThreadPost: (post: Post) => void;
  updateThreadPost: (post: Post) => void;
  removeThreadPost: (postId: ID) => void;
  setThreadPanelOpen: (open: boolean) => void;
}

// 打开线程
const openThread = async (rootId: ID) => {
  setActiveThread(rootId);
  setThreadPanelOpen(true);

  // 加载线程消息
  const posts = await communityApi.post.getThread(rootId);
  setThreadPosts(posts);
};

// 关闭线程
const closeThread = () => {
  setActiveThread(null);
  setThreadPosts([]);
  setThreadPanelOpen(false);
};

// 发送回复
const sendThreadReply = async (rootId: ID, message: string) => {
  const reply = await communityApi.post.reply(rootId, { message });
  addThreadPost(reply);
};
```

---

## WebSocket 事件

```typescript
// 监听线程相关事件
useEffect(() => {
  if (!wsConnected || !activeThreadId) return;

  // 新回复
  ws.on('posted', (event) => {
    if (event.data.root_id === activeThreadId) {
      addThreadPost(event.data.post as Post);
    }
  });

  // 回复被编辑
  ws.on('post_edited', (event) => {
    if (event.data.root_id === activeThreadId) {
      updateThreadPost(event.data.post as Post);
    }
  });

  // 回复被删除
  ws.on('post_deleted', (event) => {
    if (event.data.root_id === activeThreadId) {
      removeThreadPost(event.data.post_id as string);
    }
  });

  return () => {
    ws.off('posted');
    ws.off('post_edited');
    ws.off('post_deleted');
  };
}, [wsConnected, activeThreadId]);
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `ThreadView.tsx` | 主组件 |
| `index.ts` | 导出入口 |
| `../post/Post.tsx` | 消息组件 |
| `../types/index.ts` | Post 类型 |
| `../store/communityStore.ts` | 状态管理 |

---

## 下一步工作

### TODO

- [ ] 实现线程关注/取消关注
- [ ] 实现线程静音
- [ ] 实现线程内 @ 提及
- [ ] 实现线程提醒设置
- [ ] 实现折叠长回复

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
