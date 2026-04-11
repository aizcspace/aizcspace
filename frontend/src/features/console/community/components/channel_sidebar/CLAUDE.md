# ChannelSidebar - 频道侧边栏

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

ChannelSidebar 是社区模块的频道列表区域，参考 Mattermost 设计，支持：
- 频道分类折叠/展开
- 未读消息计数
- 频道类型图标 (公开/私有/私信)
- 收藏频道快速访问

**功能特性**:
- 📁 **分类折叠** - 支持收藏/频道/私信三大分类
- 🔔 **未读计数** - 显示未读消息数和提及数
- #️⃣ **频道类型** - Hash(公开)/Lock(私有)/User(私信)
- ⭐ **收藏标记** - 收藏频道置顶显示
- ➕ **创建频道** - 新建频道入口
- ⚙️ **频道设置** - 频道管理入口

---

## 组件结构

```
ChannelSidebar
├── Header (当前团队名 + 设置)
├── ScrollArea (可滚动区域)
│   ├── CategorySection[] (分类分组)
│   │   ├── CategoryHeader (分类头部)
│   │   │   ├── ChevronIcon (展开/折叠图标)
│   │   │   ├── CategoryName (分类名称)
│   │   │   └── CreateButton (创建频道按钮)
│   │   │
│   │   └── ChannelButton[] (频道列表)
│   │       ├── ChannelIcon (Hash/Lock/User)
│   │       ├── ChannelName
│   │       ├── UnreadBadge (未读徽章)
│   │       └── MentionBadge (提及徽章)
│   │
│   └── DirectMessagesSection (私信分组)
│       ├── UserAvatar[]
│       └── StatusIndicator
│
└── Footer (用户状态 + 设置)
```

---

## Props 接口

```typescript
interface ChannelSidebarProps {
  teamName: string;                              // 当前团队名称
  categories: ChannelCategory[];                   // 分类列表
  channels: Channel[];                             // 频道列表
  currentChannelId?: string;                       // 当前选中的频道 ID
  onSelectChannel: (channelId: string) => void;   // 选择频道回调
  onCreateChannel?: () => void;                   // 创建频道回调
  className?: string;
}

interface CategorySectionProps {
  category: ChannelCategory;
  channels: Channel[];
  currentChannelId?: string;
  onSelectChannel: (channelId: string) => void;
  onCreateChannel?: () => void;
  isCollapsed: boolean;
  onToggleCollapse: () => void;
}

interface ChannelButtonProps {
  channel: Channel;
  isActive: boolean;
  isUnread: boolean;
  mentionCount: number;
  onClick: () => void;
}
```

---

## 类型定义

```typescript
// types/index.ts 中定义

interface Channel {
  id: ID;
  teamId: ID;
  name: string;                    // URL 友好名称
  displayName: string;             // 显示名称
  description?: string;
  type: 'public' | 'private' | 'direct' | 'group';
  categoryId?: ID;
  creatorId: ID;
  memberCount: number;
  totalMsgCount: number;          // 总消息数
  lastPostAt?: Timestamp;
  unreadCount: number;            // 未读数
  mentionCount: number;            // 提及数
  isFavorite: boolean;
  createdAt: Timestamp;
  updateAt: Timestamp;
}

interface ChannelCategory {
  id: ID;
  teamId: ID;
  userId: ID;                     // 个人分类时需要
  name: string;                    // favorites/channels/direct_messages/custom
  displayName: string;
  type: 'favorites' | 'channels' | 'direct_messages' | 'custom';
  sortOrder: number;
  sorting: 'alpha' | 'manual' | 'recent';
  channelIds: string[];           // 频道 ID 列表
  collapsed: boolean;
  muted: boolean;
}
```

---

## 分类类型

| type | displayName | 图标 | 说明 |
|------|------------|------|------|
| `favorites` | 收藏 | ⭐ | 用户收藏的频道 |
| `channels` | 频道 | #️⃣ | 公开/私有频道 |
| `direct_messages` | 私信 | 👤 | 用户私信会话 |
| `custom` | 自定义 | 📁 | 用户自定义分类 |

---

## 样式规范

### 布局

```css
/* 整体容器 */
width: 256px;
background: bg-slate-900/50;

/* 频道按钮 */
height: 32px;
padding: 0 8px;
border-radius: 4px;

/* 未读计数 */
background: bg-primary;
color: white;
font-size: 10px;
min-width: 18px;
height: 18px;
border-radius: 9px;

/* 提及计数 */
background: bg-red-500;
```

### 频道图标

| 类型 | 图标 | 说明 |
|------|------|------|
| `public` | Hash (#) | 公开频道 |
| `private` | Lock | 私有频道 |
| `direct` | User | 单人私信 |
| `group` | Users | 群组私信 |

---

## 实现细节

### CategorySection 组件

```typescript
interface CategorySectionProps {
  category: ChannelCategory;
  channels: Channel[];
  currentChannelId?: string;
  onSelectChannel: (channelId: string) => void;
  onCreateChannel?: () => void;
  isCollapsed: boolean;
  onToggleCollapse: () => void;
}

function CategorySection({
  category,
  channels,
  currentChannelId,
  onSelectChannel,
  onCreateChannel,
  isCollapsed,
  onToggleCollapse,
}: CategorySectionProps) {
  // 获取分类下的频道
  const categoryChannels = channels.filter(
    ch => category.channelIds.includes(ch.id)
  );

  // 获取分类显示名称
  const displayName = getCategoryDisplayName(category);

  // 获取分类图标
  const CategoryIcon = getCategoryIcon(category);

  return (
    <Collapsible
      open={!isCollapsed}
      onOpenChange={onToggleCollapse}
    >
      <CollapsibleTrigger asChild>
        <button className="w-full flex items-center gap-1 px-2 py-1.5 text-xs font-semibold text-gray-400 uppercase hover:text-gray-200">
          <ChevronIcon
            className={cn(
              'w-3 h-3 transition-transform',
              isCollapsed ? '-rotate-90' : ''
            )}
          />
          <CategoryIcon className="w-3 h-3" />
          <span className="flex-1 text-left">{displayName}</span>
          {onCreateChannel && (
            <Plus
              className="w-3 h-3 opacity-0 group-hover:opacity-100"
              onClick={(e) => {
                e.stopPropagation();
                onCreateChannel();
              }}
            />
          )}
        </button>
      </CollapsibleTrigger>

      <CollapsibleContent>
        {categoryChannels.map(channel => (
          <ChannelButton
            key={channel.id}
            channel={channel}
            isActive={channel.id === currentChannelId}
            onClick={() => onSelectChannel(channel.id)}
          />
        ))}
      </CollapsibleContent>
    </Collapsible>
  );
}
```

### ChannelButton 组件

```typescript
function ChannelButton({
  channel,
  isActive,
  onClick,
}: ChannelButtonProps) {
  const hasUnread = channel.unreadCount > 0;
  const hasMention = channel.mentionCount > 0;

  return (
    <button
      className={cn(
        'w-full h-8 flex items-center gap-2 px-2 rounded-md',
        'text-sm transition-colors',
        isActive
          ? 'bg-slate-700 text-white'
          : hasUnread
          ? 'text-white font-medium'
          : 'text-gray-400 hover:text-white hover:bg-white/5'
      )}
      onClick={onClick}
    >
      {/* 频道类型图标 */}
      <ChannelIcon type={channel.type} />

      {/* 频道名称 */}
      <span className="flex-1 truncate text-left">
        {channel.displayName}
      </span>

      {/* 未读/提及徽章 */}
      {hasMention && (
        <span className="px-1.5 py-0.5 text-xs font-bold bg-red-500 text-white rounded-full">
          {channel.mentionCount}
        </span>
      )}
      {hasUnread && !hasMention && (
        <span className="px-1.5 py-0.5 text-xs font-medium bg-slate-600 text-white rounded-full">
          {channel.unreadCount}
        </span>
      )}
    </button>
  );
}

// 频道图标组件
function ChannelIcon({ type }: { type: Channel['type'] }) {
  const iconClass = 'w-4 h-4 flex-shrink-0';

  switch (type) {
    case 'public':
      return <Hash className={iconClass} />;
    case 'private':
      return <Lock className={iconClass} />;
    case 'direct':
      return <MessageSquare className={iconClass} />;
    case 'group':
      return <Users className={iconClass} />;
  }
}
```

### 未读数徽章

```typescript
function UnreadBadge({ count, mention }: { count: number; mention: boolean }) {
  if (count === 0) return null;

  return (
    <span
      className={cn(
        'px-1.5 py-0.5 text-xs font-bold rounded-full min-w-[18px] text-center',
        mention
          ? 'bg-red-500 text-white'    // 提及：红色
          : 'bg-slate-600 text-white'     // 未读：灰色
      )}
    >
      {count > 99 ? '99+' : count}
    </span>
  );
}
```

---

## 用户交互

### 选择频道

```typescript
const handleSelectChannel = (channelId: string) => {
  // 1. 更新当前频道
  setCurrentChannel(channelId);

  // 2. 标记已读
  markChannelAsRead(channelId);

  // 3. 加载频道消息
  loadPosts(channelId);

  // 4. 更新 URL
  navigate(`/community/${teamId}/${channelId}`);
};
```

### 分类折叠

```typescript
const [collapsedCategories, setCollapsedCategories] = useState<Set<string>>(new Set());

const toggleCategory = (categoryId: string) => {
  setCollapsedCategories(prev => {
    const next = new Set(prev);
    if (next.has(categoryId)) {
      next.delete(categoryId);
    } else {
      next.add(categoryId);
    }
    return next;
  });
};
```

### 创建频道

```typescript
const [showCreateModal, setShowCreateModal] = useState(false);

const handleCreateChannel = () => {
  setShowCreateModal(true);
};

// CreateChannelModal 实现
function CreateChannelModal() {
  const [name, setName] = useState('');
  const [type, setType] = useState<'public' | 'private'>('public');

  const handleSubmit = async () => {
    await communityApi.channel.create({
      name,
      type,
      teamId: currentTeamId,
    });
    // 刷新频道列表
    queryClient.invalidateQueries(['community', 'channels']);
    setShowCreateModal(false);
  };

  return (
    <Dialog open={showCreateModal} onOpenChange={setShowCreateModal}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>创建频道</DialogTitle>
        </DialogHeader>
        {/* 表单... */}
      </DialogContent>
    </Dialog>
  );
}
```

---

## 状态管理

```typescript
// store/communityStore.ts

interface CommunityActions {
  // 频道操作
  setCurrentChannel: (channel: Channel | null) => void;
  updateChannelUnread: (
    channelId: ID,
    unreadCount: number,
    mentionCount: number
  ) => void;
  markChannelAsRead: (channelId: ID) => void;

  // 分类操作
  setCategories: (categories: ChannelCategory[]) => void;
  updateCategory: (category: ChannelCategory) => void;
}

// 实现
updateChannelUnread: (channelId, unreadCount, mentionCount) => {
  set(state => ({
    channels: state.channels.map(ch =>
      ch.id === channelId
        ? { ...ch, unreadCount, mentionCount }
        : ch
    ),
  }));
},

markChannelAsRead: (channelId) => {
  set(state => ({
    channels: state.channels.map(ch =>
      ch.id === channelId
        ? { ...ch, unreadCount: 0, mentionCount: 0 }
        : ch
    ),
  }));
},
```

---

## WebSocket 实时更新

```typescript
// 监听 WebSocket 事件
useEffect(() => {
  if (!wsConnected) return;

  const handleNewMessage = (event: WebSocketEvent) => {
    if (event.event === 'posted') {
      const { channel_id, post } = event.data;

      // 更新频道未读数
      updateChannelUnread(channel_id, (prev) => ({
        unreadCount: prev.unreadCount + 1,
        lastPostAt: post.createAt,
      }));
    }
  };

  ws.on('posted', handleNewMessage);

  return () => {
    ws.off('posted', handleNewMessage);
  };
}, [wsConnected]);
```

---

## 性能优化

### 虚拟化长列表

如果频道数量很多，使用虚拟化：

```typescript
import { VariableSizeList } from 'react-window';

function ChannelList({ channels }: { channels: Channel[] }) {
  const listRef = useRef<VariableSizeList>(null);

  return (
    <VariableSizeList
      ref={listRef}
      height={400}
      width={256}
      itemCount={channels.length}
      itemSize={(index) => 32} // 固定高度
    >
      {({ index, style }) => (
        <ChannelButton
          style={style}
          channel={channels[index]}
        />
      )}
    </VariableSizeList>
  );
}
```

### 记忆化

```typescript
import { useMemo, memo } from 'react';

// 记忆化分类分组
const categorySections = useMemo(() => {
  return categories.map(category => ({
    category,
    channels: channels.filter(ch =>
      category.channelIds.includes(ch.id)
    ),
  }));
}, [categories, channels]);

// 记忆化频道按钮
const ChannelButton = memo(function ChannelButton({ channel, ... }) {
  // ...
});
```

---

## 无障碍 (A11y)

```typescript
<nav aria-label="频道列表">
  {/* 分类 */}
  <div role="group" aria-labelledby="category-favorites">
    <h3 id="category-favorites">收藏</h3>
    <ul>
      {favorites.map(channel => (
        <li key={channel.id}>
          <button
            aria-label={`${channel.displayName}${channel.mentionCount > 0 ? `，有 ${channel.mentionCount} 条提及` : ''}`}
            aria-current={isActive ? 'page' : undefined}
          >
            <ChannelIcon type={channel.type} />
            <span>{channel.displayName}</span>
            {channel.mentionCount > 0 && (
              <span aria-label={`${channel.mentionCount} 条未读提及`}>
                {channel.mentionCount}
              </span>
            )}
          </button>
        </li>
      ))}
    </ul>
  </div>
</nav>
```

---

## 测试

### 单元测试

```typescript
describe('ChannelSidebar', () => {
  const mockCategories: ChannelCategory[] = [
    {
      id: 'cat1',
      name: 'favorites',
      displayName: '收藏',
      type: 'favorites',
      channelIds: ['ch1'],
      collapsed: false,
      muted: false,
      sortOrder: 0,
      sorting: 'manual',
      teamId: 'team1',
      userId: 'user1',
    },
  ];

  const mockChannels: Channel[] = [
    {
      id: 'ch1',
      name: 'general',
      displayName: '综合讨论',
      type: 'public',
      unreadCount: 5,
      mentionCount: 2,
      teamId: 'team1',
      creatorId: 'user1',
      memberCount: 10,
      totalMsgCount: 100,
      isFavorite: true,
      createdAt: Date.now(),
      updateAt: Date.now(),
    },
  ];

  it('renders channels under correct category', () => {
    render(
      <ChannelSidebar
        categories={mockCategories}
        channels={mockChannels}
        onSelectChannel={jest.fn()}
      />
    );

    expect(screen.getByText('收藏')).toBeInTheDocument();
    expect(screen.getByText('综合讨论')).toBeInTheDocument();
  });

  it('shows unread badge for unread channels', () => {
    render(
      <ChannelSidebar
        categories={mockCategories}
        channels={mockChannels}
        onSelectChannel={jest.fn()}
      />
    );

    // 提及徽章
    expect(screen.getByText('2')).toBeInTheDocument();
  });

  it('calls onSelectChannel when channel is clicked', () => {
    const onSelect = jest.fn();
    render(
      <ChannelSidebar
        categories={mockCategories}
        channels={mockChannels}
        onSelectChannel={onSelect}
      />
    );

    fireEvent.click(screen.getByText('综合讨论'));
    expect(onSelect).toHaveBeenCalledWith('ch1');
  });
});
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `ChannelSidebar.tsx` | 主组件 |
| `index.ts` | 导出入口 |
| `../types/index.ts` | Channel, ChannelCategory 类型 |
| `../store/communityStore.ts` | 状态管理 |
| `../services/communityApi.ts` | API 服务 (TODO) |

---

## 下一步工作

### TODO

- [ ] 实现创建频道 Modal
- [ ] 实现频道设置入口
- [ ] 实现收藏频道管理 (添加/移除)
- [ ] 实现频道拖拽排序
- [ ] 实现分类自定义创建
- [ ] 实现私信快捷搜索
- [ ] 实现频道静音功能

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
