# TeamSidebar - 团队侧边栏

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

TeamSidebar 是社区模块的左侧团队切换栏，显示用户参与的所有团队/项目，支持快速切换。

**功能特性**:
- 🎯 团队图标快速识别
- ✅ 当前团队高亮显示
- ➕ 创建新团队入口
- ⚙️ 团队设置入口
- 🔄 团队列表动态加载

---

## 组件结构

```
TeamSidebar
├── TeamLogo (GAAS Logo)
├── TeamButton[] (团队按钮列表)
│   ├── TeamIcon
│   └── ActiveIndicator
└── BottomActions
    ├── CreateTeamButton
    └── SettingsButton
```

---

## Props 接口

```typescript
interface TeamSidebarProps {
  teams: Team[];                              // 团队列表
  currentTeamId?: string;                      // 当前选中的团队 ID
  onSelectTeam: (teamId: string) => void;       // 选择团队回调
  onCreateTeam?: () => void;                    // 创建团队回调 (可选)
  className?: string;                           // 自定义样式
}

interface TeamButtonProps {
  team: Team;
  isActive: boolean;
  onClick: () => void;
}
```

---

## 类型定义

```typescript
// types/index.ts 中定义
interface Team {
  id: ID;
  name: string;                    // URL 友好的名称 (slug)
  displayName: string;             // 显示名称
  description?: string;
  type: 'open' | 'invite';        // open: 公开团队, invite: 邀请制
  icon?: string;                   // 团队图标 URL
  memberCount: number;              // 成员数量
  channels: Channel[];             // 频道列表
  lastActivityAt?: Timestamp;
  createdAt: Timestamp;
  updateAt: Timestamp;
}
```

---

## 样式规范

### 布局

```css
/* 整体容器 */
width: 56px;
flex-direction: column;
background: bg-slate-900/80;

/* 团队按钮 */
width: 40px;
height: 40px;
border-radius: 8px;

/* 激活状态 */
background: bg-white/10;  /* 或 primary color */
border: 2px solid primary;
```

### 主题变量

```css
--team-sidebar-bg: hsl(222 47% 11% / 0.8);
--team-sidebar-border: hsl(0 0% 100% / 0.05);
--team-button-hover: hsl(0 0% 100% / 0.1);
--team-button-active: hsl(217 91% 60%);
```

---

## 实现细节

### TeamLogo

```tsx
function TeamLogo() {
  return (
    <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500">
      <span className="text-white font-bold text-lg">G</span>
    </div>
  );
}
```

### TeamButton

```tsx
interface TeamButtonProps {
  team: Team;
  isActive: boolean;
  onClick: () => void;
}

function TeamButton({ team, isActive, onClick }: TeamButtonProps) {
  // 获取团队名称首字母作为图标
  const initials = team.displayName
    .split(' ')
    .map(w => w[0])
    .join('')
    .toUpperCase()
    .slice(0, 2);

  return (
    <button
      className={cn(
        'w-10 h-10 rounded-lg flex items-center justify-center',
        'font-medium text-sm transition-all duration-200',
        isActive
          ? 'bg-primary text-primary-foreground ring-2 ring-primary/50'
          : 'bg-slate-700 text-slate-200 hover:bg-slate-600'
      )}
      onClick={onClick}
      title={team.displayName}
    >
      {team.icon ? (
        <img src={team.icon} alt={team.displayName} className="w-full h-full rounded-lg" />
      ) : (
        initials
      )}
    </button>
  );
}
```

---

## 用户交互

### 点击事件

```typescript
// 选择团队
const handleSelectTeam = (teamId: string) => {
  // 1. 更新当前团队
  setCurrentTeam(teamId);
  
  // 2. 加载团队下的频道
  loadChannels(teamId);
  
  // 3. 更新 URL (可选)
  navigate(`/community/${teamId}`);
};
```

### 状态管理

```typescript
// 在 CommunityPage 中管理
const [currentTeamId, setCurrentTeamId] = useState<string | null>(null);

// 获取团队列表
const { data: teams } = useQuery({
  queryKey: ['community', 'teams'],
  queryFn: () => communityApi.team.getTeams(),
});

// 选择团队
const handleSelectTeam = (teamId: string) => {
  setCurrentTeamId(teamId);
};
```

---

## 响应式设计

### 移动端适配

```typescript
// 移动端: TeamSidebar 隐藏，点击 hamburger 显示 overlay
interface TeamSidebarProps {
  // ...
  isMobileOverlay?: boolean;     // 是否作为移动端 overlay 显示
  onClose?: () => void;          // 关闭 overlay 回调
}

// 移动端样式
{
  '@media (max-width: 768px)': {
    position: 'fixed',
    zIndex: 50,
    left: 0,
    top: 0,
    bottom: 0,
  }
}
```

### 平板适配

```typescript
// 平板: 收窄到 48px，只显示图标
{
  '@media (min-width: 768px) and (max-width: 1024px)': {
    width: '48px',
    '.team-initials': {
      fontSize: '0.75rem',
    }
  }
}
```

---

## 动画效果

### 团队切换动画

```typescript
// 使用 framer-motion
const teamVariants = {
  initial: { scale: 0.9, opacity: 0 },
  animate: { scale: 1, opacity: 1 },
  exit: { scale: 0.9, opacity: 0 },
};

function TeamButton({ team, ... }) {
  return (
    <motion.button
      variants={teamVariants}
      whileHover={{ scale: 1.05 }}
      whileTap={{ scale: 0.95 }}
    >
      {/* ... */}
    </motion.button>
  );
}
```

### Tooltip 提示

```typescript
// 悬停显示团队名称
<Tooltip content={team.displayName} side="right">
  <TeamButton team={team} ... />
</Tooltip>
```

---

## 无障碍 (A11y)

```typescript
// 键盘导航
<button
  role="tab"
  aria-selected={isActive}
  aria-label={`团队 ${team.displayName}${isActive ? '，当前选中' : ''}`}
  tabIndex={isActive ? 0 : -1}
  onKeyDown={(e) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      focusNextTeam();
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault();
      focusPrevTeam();
    }
  }}
>
  {/* ... */}
</button>
```

---

## 性能优化

### 虚拟化列表

如果团队数量很多 (>50)，使用 `react-window` 虚拟化：

```typescript
import { FixedSizeList } from 'react-window';

function VirtualizedTeamList({ teams }: { teams: Team[] }) {
  return (
    <FixedSizeList
      height={600}
      width={56}
      itemCount={teams.length}
      itemSize={48}
    >
      {({ index, style }) => (
        <TeamButton
          style={style}
          team={teams[index]}
        />
      )}
    </FixedSizeList>
  );
}
```

### 记忆化

```typescript
import { useMemo, memo } from 'react';

// 记忆化 TeamButton
const TeamButton = memo(function TeamButton({ team, isActive, onClick }) {
  // ...
});

// 记忆化团队首字母计算
const teamInitials = useMemo(() => {
  return team.displayName
    .split(' ')
    .map(w => w[0])
    .join('')
    .toUpperCase()
    .slice(0, 2);
}, [team.displayName]);
```

---

## 测试

### 单元测试

```typescript
import { render, screen, fireEvent } from '@testing-library/react';
import { TeamSidebar } from './TeamSidebar';

describe('TeamSidebar', () => {
  const mockTeams: Team[] = [
    { id: '1', name: 'gaas', displayName: 'GAAS Platform', type: 'open', memberCount: 10, ... },
    { id: '2', name: 'ai', displayName: 'AI Workspace', type: 'open', memberCount: 5, ... },
  ];

  it('renders team buttons', () => {
    render(
      <TeamSidebar
        teams={mockTeams}
        currentTeamId="1"
        onSelectTeam={jest.fn()}
      />
    );

    expect(screen.getByText('GP')).toBeInTheDocument(); // GAAS Platform initials
    expect(screen.getByText('AI')).toBeInTheDocument(); // AI Workspace initials
  });

  it('calls onSelectTeam when clicked', () => {
    const onSelect = jest.fn();
    render(
      <TeamSidebar
        teams={mockTeams}
        onSelectTeam={onSelect}
      />
    );

    fireEvent.click(screen.getByText('GP'));
    expect(onSelect).toHaveBeenCalledWith('1');
  });

  it('shows active indicator for current team', () => {
    render(
      <TeamSidebar
        teams={mockTeams}
        currentTeamId="1"
        onSelectTeam={jest.fn()}
      />
    );

    const activeButton = screen.getByText('GP').closest('button');
    expect(activeButton).toHaveAttribute('data-active', 'true');
  });
});
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `TeamSidebar.tsx` | 主组件 |
| `index.ts` | 导出入口 |
| `../types/index.ts` | Team 类型定义 |
| `../store/communityStore.ts` | 状态管理 |
| `../services/communityApi.ts` | API 服务 (TODO) |

---

## 下一步工作

### TODO

- [ ] 实现团队创建 Modal
- [ ] 实现团队设置入口
- [ ] 团队未读消息徽章
- [ ] 团队图标自定义上传
- [ ] 团队排序/拖拽
- [ ] 移动端 overlay 模式

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
