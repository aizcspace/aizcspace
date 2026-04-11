# Community Pages - 社区页面组件

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 概述

Community 模块的页面组件层，包含主页面和用户资料页。

---

## 页面列表

```
pages/
├── CLAUDE.md           # 本文档
├── CommunityPage.tsx   # 三栏主布局页
└── UserProfilePage.tsx # 用户资料页
```

---

## CommunityPage - 三栏主布局页

### 功能

- 🏢 **团队侧边栏** - TeamSidebar
- 📋 **频道侧边栏** - ChannelSidebar  
- 💬 **频道消息视图** - ChannelView
- 🔗 **线程面板** - ThreadView (可选展开)

### 布局结构

```
┌──────────┬──────────────┬────────────────────────────┐
│ Team     │ Channel      │ Channel View                  │
│ Sidebar │ Sidebar      │ ┌────────────────────────┐ │
│ (56px)  │ (256px)      │ │ ChannelHeader           │ │
│          │              │ ├────────────────────────┤ │
│ [G]     │ ▼ 收藏       │ │                        │ │
│ [A]     │   # channel-1 │ │ PostList               │ │
│ [Q]     │              │ │ (Virtual Scrolling)     │ │
│          │ ▼ 频道       │ │                        │ │
│          │   # general  │ │                        │ │
│          │   # dev       │ ├────────────────────────┤ │
│          │              │ │ MessageInput           │ │
│  + ─    │              │ └────────────────────────┘ │
└──────────┴──────────────┴─┴────────────────────────┴─┘
                    可选 → ThreadView (右侧抽屉)
```

### Props

```typescript
interface CommunityPageProps {
  // 可选：初始选中的团队/频道
  initialTeamId?: string;
  initialChannelId?: string;
}
```

### 实现

```typescript
export function CommunityPage({ initialTeamId, initialChannelId }: CommunityPageProps) {
  // 状态
  const [currentTeamId, setCurrentTeamId] = useState<string | null>(initialTeamId || null);
  const [currentChannelId, setCurrentChannelId] = useState<string | null>(initialChannelId || null);
  const [threadPanelOpen, setThreadPanelOpen] = useState(false);
  const [activeThreadId, setActiveThreadId] = useState<string | null>(null);

  // 数据查询
  const { data: teams = [] } = useQuery({
    queryKey: ['community', 'teams'],
    queryFn: () => communityApi.team.getTeams(),
  });

  const { data: channels = [] } = useQuery({
    queryKey: ['community', 'teams', currentTeamId, 'channels'],
    queryFn: () => communityApi.channel.getChannels(currentTeamId!),
    enabled: !!currentTeamId,
  });

  const { data: posts = [], isLoading: postsLoading } = useQuery({
    queryKey: ['community', 'channels', currentChannelId, 'posts'],
    queryFn: () => communityApi.post.getPosts(currentChannelId!, {}),
    enabled: !!currentChannelId,
  });

  const currentTeam = teams.find(t => t.id === currentTeamId);
  const currentChannel = channels.find(c => c.id === currentChannelId);

  // 选择团队
  const handleSelectTeam = (teamId: string) => {
    setCurrentTeamId(teamId);
    setCurrentChannelId(null); // 切换团队时重置频道
  };

  // 选择频道
  const handleSelectChannel = (channelId: string) => {
    setCurrentChannelId(channelId);
  };

  // 打开线程
  const handleOpenThread = (rootId: string) => {
    setActiveThreadId(rootId);
    setThreadPanelOpen(true);
  };

  // 发送消息
  const handleSendMessage = async (message: string) => {
    if (!currentChannelId) return;
    await communityApi.post.create(currentChannelId, { message });
  };

  return (
    <div className="flex h-screen bg-slate-950 text-white">
      {/* Team Sidebar */}
      <TeamSidebar
        teams={teams}
        currentTeamId={currentTeamId || undefined}
        onSelectTeam={handleSelectTeam}
        onCreateTeam={() => {/* TODO */}}
      />

      {/* Channel Sidebar */}
      {currentTeam && (
        <ChannelSidebar
          teamName={currentTeam.displayName}
          categories={categories}
          channels={channels}
          currentChannelId={currentChannelId || undefined}
          onSelectChannel={handleSelectChannel}
          onCreateChannel={() => {/* TODO */}}
        />
      )}

      {/* Channel View */}
      {currentChannel ? (
        <ChannelView
          channel={currentChannel}
          posts={posts}
          currentUser={currentUser}
          isLoading={postsLoading}
          onSendMessage={handleSendMessage}
          onOpenThread={handleOpenThread}
          onEditMessage={handleEditMessage}
          onDeleteMessage={handleDeleteMessage}
          onReaction={handleReaction}
          className="flex-1"
        />
      ) : (
        <EmptyState
          title="选择一个频道"
          description="从左侧选择一个频道开始聊天"
          icon={Hash}
        />
      )}

      {/* Thread Panel */}
      <Sheet open={threadPanelOpen} onOpenChange={setThreadPanelOpen}>
        <SheetContent side="right" className="w-96 p-0">
          {activeThreadId && (
            <ThreadView
              rootPostId={activeThreadId}
              rootPost={posts.find(p => p.id === activeThreadId)!}
              replies={threadReplies}
              currentUserId={currentUser.id}
              isOpen={threadPanelOpen}
              onClose={() => {
                setThreadPanelOpen(false);
                setActiveThreadId(null);
              }}
              onSendReply={handleSendReply}
            />
          )}
        </SheetContent>
      </Sheet>
    </div>
  );
}
```

---

## UserProfilePage - 用户资料页

### 功能

- 👤 **基本信息** - 头像、名称、职位等
- 📊 **统计数据** - 发帖数、回复数等
- 🏷️ **标签/技能** - 用户技能标签
- 🔗 **社交链接** - GitHub、Twitter 等
- 📅 **活动时间** - 最近活动时间

### 布局

```
UserProfilePage
├── ProfileHeader
│   ├── Avatar (大头像)
│   ├── UserInfo
│   │   ├── DisplayName
│   │   ├── Username
│   │   ├── Status
│   │   └── BotBadge (如果是 Bot)
│   ├── ActionButtons (编辑/关注等)
│   └── SocialLinks
│
├── ProfileTabs
│   ├── Overview (概览)
│   ├── Posts (帖子)
│   ├── Threads (线程)
│   └── Files (文件)
│
└── ProfileContent
    ├── OverviewContent
    │   ├── StatsGrid
    │   ├── BioSection
    │   └── SkillsSection
    │
    ├── PostsContent
    │   └── PostList
    │
    ├── ThreadsContent
    │   └── ThreadList
    │
    └── FilesContent
        └── FileGrid
```

### 实现

```typescript
interface UserProfilePageProps {
  userId: string;
  isOwnProfile?: boolean;  // 是否为自己的资料页
}

export function UserProfilePage({ userId, isOwnProfile = false }: UserProfilePageProps) {
  const [activeTab, setActiveTab] = useState<'overview' | 'posts' | 'threads' | 'files'>('overview');

  // 查询用户信息
  const { data: user, isLoading } = useQuery({
    queryKey: ['community', 'users', userId],
    queryFn: () => communityApi.user.getUser(userId),
  });

  // 查询用户帖子
  const { data: userPosts } = useQuery({
    queryKey: ['community', 'users', userId, 'posts'],
    queryFn: () => communityApi.user.getPosts(userId),
  });

  if (isLoading) return <ProfileSkeleton />;
  if (!user) return <NotFound message="用户不存在" />;

  return (
    <div className="container mx-auto max-w-4xl py-8">
      {/* 头部 */}
      <ProfileHeader user={user} isOwnProfile={isOwnProfile} />

      {/* 标签页 */}
      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as any)}>
        <TabsList>
          <TabsTrigger value="overview">概览</TabsTrigger>
          <TabsTrigger value="posts">帖子</TabsTrigger>
          <TabsTrigger value="threads">线程</TabsTrigger>
          <TabsTrigger value="files">文件</TabsTrigger>
        </TabsList>

        <TabsContent value="overview">
          <OverviewContent user={user} posts={userPosts} />
        </TabsContent>

        <TabsContent value="posts">
          <PostsContent userId={userId} />
        </TabsContent>

        <TabsContent value="threads">
          <ThreadsContent userId={userId} />
        </TabsContent>

        <TabsContent value="files">
          <FilesContent userId={userId} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `CommunityPage.tsx` | 三栏主布局 |
| `UserProfilePage.tsx` | 用户资料页 |
| `../components/team_sidebar/` | 团队侧边栏 |
| `../components/channel_sidebar/` | 频道侧边栏 |
| `../components/channel_view/` | 频道视图 |
| `../components/thread/` | 线程面板 |
| `../store/communityStore.ts` | 状态管理 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
