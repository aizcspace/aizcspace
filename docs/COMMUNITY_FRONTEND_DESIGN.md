# GAAS Community 前端重构设计

> 版本: v2.0 | 日期: 2026-03-29 | 参考: Mattermost + Discord + 现代社区设计

## 1. 设计目标

### 1.1 用户体验

- 🎯 **沉浸式阅读** - 减少视觉干扰，聚焦内容
- 🚀 **快速导航** - 像 Discord 一样快速切换频道
- 💬 **流畅讨论** - Mattermost 风格的线程回复
- 🎨 **现代美学** - 简洁、现代、专业

### 1.2 响应式设计

- **桌面端** - 三栏布局 (导航 + 内容 + 侧边)
- **平板端** - 两栏布局 (导航 + 内容)
- **移动端** - 单栏 + 底部导航

---

## 2. 整体布局

### 2.1 桌面端布局 (1440px+)

```
┌─────────────────────────────────────────────────────────────┐
│  Header (固定)                                               │
│  [Logo] [搜索] [通知] [用户头像]                              │
├──────────┬──────────────────────────────────────┬───────────┤
│          │                                      │           │
│  Sidebar │           Main Content               │  Right    │
│  (固定)   │                                      │  Sidebar  │
│          │  ┌────────────────────────────────┐  │  (可收起) │
│  社区     │  │                                │  │           │
│  ├── 讨论 │  │   Thread View                  │  │  用户列表  │
│  ├── 问答 │  │   ┌─────────┐                  │  │  在线状态  │
│  ├── 活动 │  │   │ 原帖    │                  │  │  相关推荐  │
│  ├── 知识 │  │   ├─────────┤                  │  │           │
│  └── ...  │  │   │ 回复1   │                  │  │           │
│          │  │   │ ├── 回复1.1                 │  │           │
│  项目     │  │   │ └── 回复1.2                 │  │           │
│  └── ...  │  │   │ 回复2                      │  │           │
│          │  │   │ ├── 回复2.1                 │  │           │
│          │  │   │ └── 回复2.2                 │  │           │
│          │  │   └─────────┘                  │  │           │
│          │  └────────────────────────────────┘  │           │
│          │                                      │           │
├──────────┴──────────────────────────────────────┴───────────┤
│  Reply Bar (固定在底部)                                       │
│  [头像] [输入框] [附件] [表情] [发送]                         │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 组件层级

```
CommunityLayout
├── CommunityHeader
├── CommunitySidebar (Left)
│   ├── CategoryNav
│   │   ├── CategoryItem (可展开)
│   │   │   ├── ChannelList
│   │   │   │   ├── ChannelItem
│   ├── ProjectNav
│   └── UserSection
├── MainContent (Center)
│   ├── ThreadView
│   │   ├── RootPost
│   │   │   ├── PostHeader
│   │   │   ├── PostContent
│   │   │   └── PostActions
│   │   ├── ReplyList
│   │   │   └── PostNode (递归)
│   │   └── ReplyEditor
│   ├── TopicListView
│   │   ├── TopicListItem
│   │   └── Pagination
│   └── EmptyState
├── RightSidebar (Right, 可收起)
│   ├── OnlineUsers
│   ├── RelatedTopics
│   └── ProjectInfo (项目页面)
└── ReplyBar (Fixed Bottom)
    ├── ReplyInput
    ├── AttachmentButton
    └── EmojiPicker
```

---

## 3. 核心组件设计

### 3.1 CommunityLayout

```tsx
// layouts/CommunityLayout.tsx
import { ResizablePanel, ResizablePanelGroup } from '@/components/ui/resizable';
import { useMediaQuery } from '@/hooks/useMediaQuery';

export function CommunityLayout() {
  const isMobile = useMediaQuery('(max-width: 768px)');
  const [leftCollapsed, setLeftCollapsed] = useState(false);
  const [rightCollapsed, setRightCollapsed] = useState(true);

  if (isMobile) {
    return <MobileCommunityLayout />;
  }

  return (
    <div className="h-screen flex flex-col bg-background">
      <CommunityHeader />

      <ResizablePanelGroup direction="horizontal" className="flex-1">
        {/* 左侧边栏 */}
        <ResizablePanel
          defaultSize={20}
          minSize={15}
          maxSize={30}
          collapsedSize={4}
          collapsible
          onCollapse={() => setLeftCollapsed(true)}
          onExpand={() => setLeftCollapsed(false)}
        >
          <CommunitySidebar collapsed={leftCollapsed} />
        </ResizablePanel>

        {/* 主内容区 */}
        <ResizablePanel defaultSize={60}>
          <MainContent />
        </ResizablePanel>

        {/* 右侧边栏 */}
        <ResizablePanel
          defaultSize={20}
          minSize={15}
          maxSize={30}
          collapsedSize={0}
          collapsible
          onCollapse={() => setRightCollapsed(true)}
          onExpand={() => setRightCollapsed(false)}
        >
          <RightSidebar collapsed={rightCollapsed} />
        </ResizablePanel>
      </ResizablePanelGroup>

      <ReplyBar />
    </div>
  );
}
```

### 3.2 ThreadView

```tsx
// components/thread/ThreadView.tsx
import { useVirtualizer } from '@tanstack/react-virtual';

interface ThreadViewProps {
  topicId: string;
}

export function ThreadView({ topicId }: ThreadViewProps) {
  const { thread, isLoading } = useThread(topicId);
  const parentRef = useRef<HTMLDivElement>(null);

  // 虚拟列表优化
  const virtualizer = useVirtualizer({
    count: thread?.replies.length || 0,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 150,
  });

  if (isLoading) return <ThreadSkeleton />;

  return (
    <div className="flex-1 overflow-hidden flex flex-col">
      {/* 根帖子 */}
      <div className="flex-shrink-0 border-b">
        <RootPost post={thread.root_post} />
      </div>

      {/* 回复列表 - 虚拟滚动 */}
      <div ref={parentRef} className="flex-1 overflow-auto">
        <div
          style={{
            height: `${virtualizer.getTotalSize()}px`,
            width: '100%',
            position: 'relative',
          }}
        >
          {virtualizer.getVirtualItems().map((virtualItem) => (
            <div
              key={virtualItem.key}
              style={{
                position: 'absolute',
                top: 0,
                left: 0,
                width: '100%',
                transform: `translateY(${virtualItem.start}px)`,
              }}
            >
              <PostNode
                post={thread.replies[virtualItem.index]}
                isLast={virtualItem.index === thread.replies.length - 1}
              />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
```

### 3.3 PostNode (递归组件)

```tsx
// components/thread/PostNode.tsx
import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';

interface PostNodeProps {
  post: Post;
  depth?: number;
  isLast?: boolean;
}

export function PostNode({ post, depth = 0, isLast }: PostNodeProps) {
  const [isCollapsed, setIsCollapsed] = useState(false);
  const [showReply, setShowReply] = useState(false);
  const [isHovered, setIsHovered] = useState(false);

  const hasReplies = post.children && post.children.length > 0;

  return (
    <div
      className={cn(
        'group relative transition-colors',
        depth === 0 ? 'border-b' : '',
        isHovered && 'bg-muted/50'
      )}
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* 缩进指示器 */}
      {depth > 0 && (
        <div
          className="absolute left-0 top-0 bottom-0 w-px bg-border"
          style={{ marginLeft: `${(depth - 1) * 24 + 16}px` }}
        />
      )}

      <div
        className="flex gap-3 p-4"
        style={{ paddingLeft: `${depth * 24 + 16}px` }}
      >
        {/* 头像 */}
        <div className="flex-shrink-0">
          <Avatar className="h-10 w-10">
            <AvatarImage src={post.user_avatar} />
            <AvatarFallback>{post.user_name[0]}</AvatarFallback>
          </Avatar>

          {/* 展开/折叠按钮 */}
          {hasReplies && (
            <button
              onClick={() => setIsCollapsed(!isCollapsed)}
              className="mt-2 mx-auto w-6 h-6 rounded-full bg-muted hover:bg-muted-foreground/20 flex items-center justify-center text-xs"
            >
              {isCollapsed ? '+' : '-'}
            </button>
          )}
        </div>

        {/* 内容区 */}
        <div className="flex-1 min-w-0">
          {/* 头部 */}
          <div className="flex items-center gap-2 mb-1">
            <span className="font-semibold text-sm">{post.user_name}</span>
            <Badge variant="secondary" className="text-xs">
              {post.user_level}
            </Badge>
            <time className="text-xs text-muted-foreground">
              {formatRelativeTime(post.created_at)}
            </time>
            {post.is_edited && (
              <span className="text-xs text-muted-foreground">(已编辑)</span>
            )}
          </div>

          {/* 内容 */}
          <div className="prose prose-sm max-w-none">
            <MarkdownContent content={post.content} />
          </div>

          {/* 附件 */}
          {post.attachments?.length > 0 && (
            <AttachmentList attachments={post.attachments} />
          )}

          {/* 操作栏 */}
          <div className="flex items-center gap-4 mt-3">
            <ReactionBar postId={post.id} reactions={post.reactions} />

            <div className="flex items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                className="h-8 px-2"
                onClick={() => setShowReply(!showReply)}
              >
                <MessageCircle className="h-4 w-4 mr-1" />
                回复
              </Button>

              <Button variant="ghost" size="sm" className="h-8 px-2">
                <Share2 className="h-4 w-4 mr-1" />
                分享
              </Button>

              <Button variant="ghost" size="sm" className="h-8 px-2">
                <MoreHorizontal className="h-4 w-4" />
              </Button>
            </div>
          </div>

          {/* 回复编辑器 */}
          <AnimatePresence>
            {showReply && (
              <motion.div
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: 'auto' }}
                exit={{ opacity: 0, height: 0 }}
                className="mt-4"
              >
                <ReplyEditor
                  parentId={post.id}
                  rootId={post.root_id || post.id}
                  onCancel={() => setShowReply(false)}
                  onSuccess={() => setShowReply(false)}
                />
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      </div>

      {/* 子回复 */}
      <AnimatePresence>
        {!isCollapsed && hasReplies && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
          >
            {post.children?.map((child, index) => (
              <PostNode
                key={child.id}
                post={child}
                depth={depth + 1}
                isLast={isLast && index === (post.children?.length || 0) - 1}
              />
            ))}
          </motion.div>
        )}
      </AnimatePresence>

      {/* 最后回复的连接线 */}
      {isLast && depth > 0 && (
        <div
          className="absolute left-0 bottom-0 w-px bg-border"
          style={{
            marginLeft: `${(depth - 1) * 24 + 16}px`,
            height: '50%',
          }}
        />
      )}
    </div>
  );
}
```

### 3.4 ReactionBar

```tsx
// components/reactions/ReactionBar.tsx
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';

const COMMON_EMOJIS = ['👍', '❤️', '😄', '🎉', '🤔', '👀', '🔥', '👏'];

interface ReactionBarProps {
  postId: string;
  reactions: Reaction[];
}

export function ReactionBar({ postId, reactions }: ReactionBarProps) {
  const { addReaction, removeReaction } = useReactions();
  const currentUser = useCurrentUser();

  // 按表情分组
  const groupedReactions = useMemo(() => {
    const groups: Record<string, { count: number; users: User[]; hasReacted: boolean }> = {};

    reactions.forEach((reaction) => {
      if (!groups[reaction.emoji_name]) {
        groups[reaction.emoji_name] = { count: 0, users: [], hasReacted: false };
      }
      groups[reaction.emoji_name].count++;
      groups[reaction.emoji_name].users.push(reaction.user);
      if (reaction.user_id === currentUser?.id) {
        groups[reaction.emoji_name].hasReacted = true;
      }
    });

    return groups;
  }, [reactions, currentUser]);

  const handleReaction = (emoji: string) => {
    const hasReacted = groupedReactions[emoji]?.hasReacted;
    if (hasReacted) {
      removeReaction(postId, emoji);
    } else {
      addReaction(postId, emoji);
    }
  };

  return (
    <div className="flex items-center gap-1">
      {Object.entries(groupedReactions).map(([emoji, data]) => (
        <TooltipProvider key={emoji}>
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                onClick={() => handleReaction(emoji)}
                className={cn(
                  'inline-flex items-center gap-1 px-2 py-1 rounded-full text-sm transition-colors',
                  data.hasReacted
                    ? 'bg-primary/20 text-primary hover:bg-primary/30'
                    : 'bg-muted hover:bg-muted-foreground/20'
                )}
              >
                <span>{emoji}</span>
                <span className="text-xs font-medium">{data.count}</span>
              </button>
            </TooltipTrigger>
            <TooltipContent side="bottom">
              <p>{data.users.map((u) => u.name).join(', ')}</p>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      ))}

      {/* 添加反应按钮 */}
      <Popover>
        <PopoverTrigger asChild>
          <button
            className="p-1.5 rounded-full text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
          >
            <SmilePlus className="h-4 w-4" />
          </button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-2" align="start">
          <div className="flex gap-1">
            {COMMON_EMOJIS.map((emoji) => (
              <button
                key={emoji}
                onClick={() => handleReaction(emoji)}
                className="p-2 hover:bg-muted rounded text-xl transition-colors"
              >
                {emoji}
              </button>
            ))}
          </div>
        </PopoverContent>
      </Popover>
    </div>
  );
}
```

### 3.5 ReplyBar

```tsx
// components/input/ReplyBar.tsx
import { Textarea } from '@/components/ui/textarea';
import { useWebSocket } from '@/hooks/useWebSocket';

export function ReplyBar() {
  const [content, setContent] = useState('');
  const [attachments, setAttachments] = useState<File[]>([]);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const { sendTyping } = useWebSocket();
  const currentTopic = useCurrentTopic();

  // 自动调整高度
  useEffect(() => {
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto';
      textareaRef.current.style.height = `${Math.min(textareaRef.current.scrollHeight, 200)}px`;
    }
  }, [content]);

  // 发送打字指示器
  const handleTyping = useCallback(() => {
    if (currentTopic) {
      sendTyping(`topic:${currentTopic.id}`);
    }
  }, [currentTopic, sendTyping]);

  const handleSubmit = async () => {
    if (!content.trim()) return;

    await createReply({
      content,
      attachments,
    });

    setContent('');
    setAttachments([]);
  };

  return (
    <div className="border-t bg-background p-4">
      <div className="max-w-4xl mx-auto">
        {/* 附件预览 */}
        {attachments.length > 0 && (
          <div className="flex gap-2 mb-3">
            {attachments.map((file, index) => (
              <AttachmentPreview
                key={index}
                file={file}
                onRemove={() => removeAttachment(index)}
              />
            ))}
          </div>
        )}

        <div className="flex gap-3">
          <Avatar className="h-10 w-10 flex-shrink-0">
            <AvatarImage src={currentUser?.avatar} />
            <AvatarFallback>{currentUser?.name[0]}</AvatarFallback>
          </Avatar>

          <div className="flex-1 bg-muted rounded-lg">
            <Textarea
              ref={textareaRef}
              value={content}
              onChange={(e) => setContent(e.target.value)}
              onKeyDown={handleTyping}
              placeholder="写下你的回复..."
              className="min-h-[44px] max-h-[200px] border-0 bg-transparent resize-none focus-visible:ring-0 focus-visible:ring-offset-0"
              rows={1}
            />

            <div className="flex items-center justify-between px-3 py-2">
              <div className="flex items-center gap-1">
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button variant="ghost" size="icon" className="h-8 w-8">
                        <Paperclip className="h-4 w-4" />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>添加附件</TooltipContent>
                  </Tooltip>

                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button variant="ghost" size="icon" className="h-8 w-8">
                        <AtSign className="h-4 w-4" />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>提及用户</TooltipContent>
                  </Tooltip>

                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button variant="ghost" size="icon" className="h-8 w-8">
                        <Smile className="h-4 w-4" />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>表情</TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>

              <div className="flex items-center gap-2">
                <span className="text-xs text-muted-foreground">
                  {content.length}/2000
                </span>
                <Button
                  size="sm"
                  disabled={!content.trim()}
                  onClick={handleSubmit}
                >
                  <Send className="h-4 w-4 mr-1" />
                  发送
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
```

---

## 4. 状态管理设计

### 4.1 Zustand Store

```typescript
// stores/communityStore.ts
import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface CommunityState {
  // 当前视图
  currentView: 'discussions' | 'qa' | 'events' | 'knowledge';
  setCurrentView: (view: CommunityState['currentView']) => void;

  // 当前频道/分类
  currentCategory: Category | null;
  setCurrentCategory: (category: Category | null) => void;

  // 当前话题
  currentTopic: Topic | null;
  setCurrentTopic: (topic: Topic | null) => void;

  // 展开的频道
  expandedCategories: Set<string>;
  toggleCategory: (categoryId: string) => void;

  // 阅读历史
  readHistory: Record<string, number>; // post_id -> last_read_at
  markAsRead: (postId: string) => void;

  // 草稿
  drafts: Record<string, string>; // channel_id -> content
  saveDraft: (channelId: string, content: string) => void;

  // UI 状态
  rightSidebarOpen: boolean;
  toggleRightSidebar: () => void;
}

export const useCommunityStore = create<CommunityState>()(
  devtools(
    persist(
      (set) => ({
        currentView: 'discussions',
        setCurrentView: (view) => set({ currentView: view }),

        currentCategory: null,
        setCurrentCategory: (category) => set({ currentCategory: category }),

        currentTopic: null,
        setCurrentTopic: (topic) => set({ currentTopic: topic }),

        expandedCategories: new Set(),
        toggleCategory: (categoryId) =>
          set((state) => {
            const newSet = new Set(state.expandedCategories);
            if (newSet.has(categoryId)) {
              newSet.delete(categoryId);
            } else {
              newSet.add(categoryId);
            }
            return { expandedCategories: newSet };
          }),

        readHistory: {},
        markAsRead: (postId) =>
          set((state) => ({
            readHistory: {
              ...state.readHistory,
              [postId]: Date.now(),
            },
          })),

        drafts: {},
        saveDraft: (channelId, content) =>
          set((state) => ({
            drafts: { ...state.drafts, [channelId]: content },
          })),

        rightSidebarOpen: false,
        toggleRightSidebar: () =>
          set((state) => ({ rightSidebarOpen: !state.rightSidebarOpen })),
      }),
      {
        name: 'community-store',
        partialize: (state) => ({
          currentView: state.currentView,
          expandedCategories: Array.from(state.expandedCategories),
          drafts: state.drafts,
        }),
      }
    ),
    { name: 'CommunityStore' }
  )
);
```

---

## 5. 路由设计

```typescript
// routes/community.tsx
export const communityRoutes = [
  {
    path: '/community',
    element: <CommunityLayout />,
    children: [
      { index: true, element: <CommunityHome /> },
      {
        path: 'forum',
        children: [
          { index: true, element: <ForumHome /> },
          { path: ':categorySlug', element: <CategoryView /> },
          { path: ':categorySlug/:topicSlug', element: <TopicView /> },
        ],
      },
      {
        path: 'qa',
        children: [
          { index: true, element: <QAHome /> },
          { path: ':questionId', element: <QuestionView /> },
        ],
      },
      {
        path: 'events',
        children: [
          { index: true, element: <EventsHome /> },
          { path: ':eventId', element: <EventView /> },
        ],
      },
      {
        path: 'knowledge',
        children: [
          { index: true, element: <KnowledgeHome /> },
          { path: ':articleId', element: <ArticleView /> },
        ],
      },
    ],
  },
  // 项目论坛
  {
    path: '/projects/:projectId/forum',
    element: <ProjectForumLayout />,
    children: [
      { index: true, element: <ProjectForumHome /> },
      { path: ':topicSlug', element: <TopicView /> },
    ],
  },
];
```

---

## 6. 性能优化

### 6.1 虚拟滚动

```typescript
// hooks/useVirtualList.ts
import { useVirtualizer } from '@tanstack/react-virtual';

export function useVirtualList<T>(items: T[], itemHeight: number) {
  const parentRef = useRef<HTMLDivElement>(null);

  const virtualizer = useVirtualizer({
    count: items.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => itemHeight,
    overscan: 5,
  });

  return {
    parentRef,
    virtualizer,
    virtualItems: virtualizer.getVirtualItems(),
    totalSize: virtualizer.getTotalSize(),
  };
}
```

### 6.2 代码分割

```typescript
// 懒加载社区页面
const CommunityLayout = lazy(() => import('./layouts/CommunityLayout'));
const ThreadView = lazy(() => import('./components/thread/ThreadView'));

// 预加载
const preloadCommunity = () => {
  import('./layouts/CommunityLayout');
  import('./components/thread/ThreadView');
};
```

---

## 7. 响应式适配

### 7.1 移动端布局

```tsx
// layouts/MobileCommunityLayout.tsx
export function MobileCommunityLayout() {
  const [activeTab, setActiveTab] = useState<'channels' | 'content' | 'users'>('content');

  return (
    <div className="h-screen flex flex-col">
      {/* 顶部导航 */}
      <MobileHeader />

      {/* 主内容 */}
      <div className="flex-1 overflow-hidden">
        {activeTab === 'channels' && <MobileSidebar />}
        {activeTab === 'content' && <MainContent />}
        {activeTab === 'users' && <MobileUserList />}
      </div>

      {/* 底部导航 */}
      <MobileTabBar activeTab={activeTab} onChange={setActiveTab} />
    </div>
  );
}
```

---

## 8. 测试策略

```typescript
// __tests__/ThreadView.test.tsx
describe('ThreadView', () => {
  it('renders root post and replies', async () => {
    render(<ThreadView topicId="test-topic" />);

    await waitFor(() => {
      expect(screen.getByText('Test Root Post')).toBeInTheDocument();
    });

    expect(screen.getAllByTestId('post-node').length).toBe(3);
  });

  it('handles reply creation', async () => {
    render(<ThreadView topicId="test-topic" />);

    const replyButton = screen.getByText('回复');
    fireEvent.click(replyButton);

    const textarea = screen.getByPlaceholderText('写下你的回复...');
    fireEvent.change(textarea, { target: { value: 'New reply' } });

    fireEvent.click(screen.getByText('发送'));

    await waitFor(() => {
      expect(screen.getByText('New reply')).toBeInTheDocument();
    });
  });

  it('handles reactions', async () => {
    render(<ThreadView topicId="test-topic" />);

    const reactionButton = screen.getByLabelText('添加反应');
    fireEvent.click(reactionButton);

    fireEvent.click(screen.getByText('👍'));

    await waitFor(() => {
      expect(screen.getByText('👍 1')).toBeInTheDocument();
    });
  });
});
```

---

## 9. 文件结构

```
frontend/src/features/console/community/
├── api/
│   ├── forumApi.ts
│   ├── qaApi.ts
│   ├── eventsApi.ts
│   └── knowledgeApi.ts
├── components/
│   ├── thread/
│   │   ├── ThreadView.tsx
│   │   ├── PostNode.tsx
│   │   ├── RootPost.tsx
│   │   └── ReplyList.tsx
│   ├── reactions/
│   │   ├── ReactionBar.tsx
│   │   └── EmojiPicker.tsx
│   ├── input/
│   │   ├── ReplyBar.tsx
│   │   ├── ReplyEditor.tsx
│   │   └── MentionInput.tsx
│   ├── sidebar/
│   │   ├── CommunitySidebar.tsx
│   │   ├── CategoryNav.tsx
│   │   └── ProjectNav.tsx
│   ├── layout/
│   │   ├── CommunityLayout.tsx
│   │   ├── MobileCommunityLayout.tsx
│   │   ├── RightSidebar.tsx
│   │   └── CommunityHeader.tsx
│   └── shared/
│       ├── MarkdownContent.tsx
│       ├── AttachmentList.tsx
│       └── UserMention.tsx
├── hooks/
│   ├── useThread.ts
│   ├── useWebSocket.ts
│   ├── useReactions.ts
│   └── useVirtualList.ts
├── stores/
│   ├── communityStore.ts
│   └── threadStore.ts
├── types/
│   └── index.ts
├── utils/
│   ├── treeBuilder.ts
│   └── formatters.ts
├── pages/
│   ├── ForumPage.tsx
│   ├── QAPage.tsx
│   ├── EventsPage.tsx
│   └── KnowledgePage.tsx
└── routes.tsx
```

---

**最后更新**: 2026-03-29
**设计系统**: shadcn/ui + Tailwind CSS
**参考**: Mattermost, Discord, Slack
