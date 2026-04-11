# Layout 组件设计文档

## 目录职责

存放 AIZC 模块的布局组件，包括主布局、侧边栏、顶部栏和状态横幅。这些组件构成 AIZC 页面的整体框架结构。

## 文件结构

```
layout/
├── AizcLayout.tsx      # AIZC 主布局组件
├── AizcSidebar.tsx     # 侧边栏导航
├── AizcHeader.tsx      # 顶部栏
├── StatusBanner.tsx    # 状态横幅
└── index.ts            # 统一导出
```

---

## 组件设计

### 1. AizcLayout - 主布局组件

**功能描述**: AIZC 模块的顶层布局组件，整合侧边栏、顶部栏和主内容区。

**设计草案**:

```typescript
// AizcLayout.tsx 设计草案

import { Outlet } from 'react-router-dom';
import { AizcSidebar } from './AizcSidebar';
import { AizcHeader } from './AizcHeader';
import { StatusBanner } from './StatusBanner';

interface AizcLayoutProps {
  children?: React.ReactNode;
}

/**
 * AIZC 主布局组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────┐
 * │           AizcHeader                │  高度: 56px
 * ├──────────┬──────────────────────────┤
 * │          │                          │
 * │ Sidebar  │    ┌─────────────────┐   │
 * │ 240px    │    │  StatusBanner   │   │  高度: auto
 * │ fixed    │    ├─────────────────┤   │
 * │          │    │                 │   │
 * │          │    │  Main Content   │   │  flex: 1
 * │          │    │  (Outlet)       │   │
 * │          │    │                 │   │
 * └──────────┴──────────────────────────┘
 */
export function AizcLayout({ children }: AizcLayoutProps) {
  // 响应式侧边栏状态 (移动端可折叠)
  const [sidebarOpen, setSidebarOpen] = useState(false);

  // 从 store 获取系统状态
  const { systemStatus } = useAizcStore();

  return (
    <div className="flex h-screen bg-gray-100">
      {/* 侧边栏 - 桌面端固定，移动端可抽屉 */}
      <AizcSidebar
        isOpen={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
      />

      {/* 主内容区 */}
      <div className="flex flex-col flex-1 overflow-hidden">
        {/* 顶部栏 */}
        <AizcHeader
          onMenuClick={() => setSidebarOpen(true)}
        />

        {/* 可滚动内容区 */}
        <main className="flex-1 overflow-auto p-6">
          {/* 状态横幅 - 显示系统状态警告/通知 */}
          {systemStatus && <StatusBanner status={systemStatus} />}

          {/* 页面内容 */}
          <div className="max-w-7xl mx-auto">
            {children || <Outlet />}
          </div>
        </main>
      </div>
    </div>
  );
}
```

**样式规范**:
- 背景色: `bg-gray-100` (gray-100)
- 最小高度: 100vh
- 主内容区内边距: `p-6` (24px)
- 内容最大宽度: `max-w-7xl` (1280px)

---

### 2. AizcSidebar - 侧边栏

**功能描述**: 左侧导航栏，包含 AIZC 各功能模块的导航入口。

**设计草案**:

```typescript
// AizcSidebar.tsx 设计草案

import { NavLink } from 'react-router-dom';
import {
  LayoutDashboard,
  MessageSquare,
  Database,
  Workflow,
  Puzzle,
  Settings,
  ChevronDown,
  Cpu,
} from 'lucide-react';

interface AizcSidebarProps {
  isOpen: boolean;
  onClose: () => void;
}

// 导航项配置
interface NavItem {
  path: string;
  label: string;
  icon: LucideIcon;
  badge?: number;
}

const mainNavItems: NavItem[] = [
  { path: '/aizc', label: '概览', icon: LayoutDashboard },
  { path: '/aizc/chat', label: 'AI 助手', icon: MessageSquare },
  { path: '/aizc/agents', label: 'AI 代理', icon: Cpu },
  { path: '/aizc/workflows', label: '工作流', icon: Workflow },
  { path: '/aizc/knowledge', label: '知识库', icon: Database },
  { path: '/aizc/skills', label: '技能', icon: Puzzle },
];

const bottomNavItems: NavItem[] = [
  { path: '/aizc/settings', label: '设置', icon: Settings },
];

/**
 * AIZC 侧边栏组件
 *
 * 布局结构:
 * ┌─────────────────┐
 * │    Logo         │  高度: 56px
 * ├─────────────────┤
 * │  Main Nav       │
 * │  - 概览         │
 * │  - AI 助手      │
 * │  - AI 代理      │
 * │  - 工作流       │
 * │  - 知识库       │
 * │  - 技能         │
 * ├─────────────────┤
 * │                 │
 * │  Spacer         │
 * │                 │
 * ├─────────────────┤
 * │  Bottom Nav     │
 * │  - 设置         │
 * └─────────────────┘
 */
export function AizcSidebar({ isOpen, onClose }: AizcSidebarProps) {
  // Agent 列表展开状态
  const [agentsExpanded, setAgentsExpanded] = useState(false);

  // 从 store 获取 Agent 列表
  const { agents } = useAgentStore();

  return (
    <>
      {/* 移动端遮罩层 */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40 lg:hidden"
          onClick={onClose}
        />
      )}

      {/* 侧边栏 */}
      <aside
        className={cn(
          'fixed lg:static inset-y-0 left-0 z-50',
          'w-60 bg-gray-50 border-r border-gray-200',
          'flex flex-col',
          'transition-transform duration-300',
          'lg:translate-x-0',
          isOpen ? 'translate-x-0' : '-translate-x-full'
        )}
      >
        {/* Logo 区域 */}
        <div className="h-14 flex items-center px-4 border-b border-gray-200">
          <AizcLogo className="h-8 w-auto" />
          <span className="ml-2 font-semibold text-gray-900">AIZC</span>
        </div>

        {/* 主导航 */}
        <nav className="flex-1 overflow-y-auto py-4 px-3 space-y-1">
          {mainNavItems.map((item) => (
            <NavLink
              key={item.path}
              to={item.path}
              end={item.path === '/aizc'}
              onClick={onClose}
              className={({ isActive }) =>
                cn(
                  'flex items-center gap-3 px-3 py-2 rounded-md text-sm',
                  'transition-colors duration-200',
                  isActive
                    ? 'bg-blue-50 text-blue-600'
                    : 'text-gray-700 hover:bg-gray-100'
                )
              }
            >
              <item.icon className="h-4 w-4" />
              <span className="flex-1">{item.label}</span>
              {item.badge && (
                <Badge variant="secondary" className="h-5 px-1.5">
                  {item.badge}
                </Badge>
              )}
            </NavLink>
          ))}

          {/* Agent 快捷列表 */}
          <div className="pt-2">
            <button
              onClick={() => setAgentsExpanded(!agentsExpanded)}
              className="flex items-center gap-3 px-3 py-2 w-full text-sm text-gray-700 hover:bg-gray-100 rounded-md"
            >
              <Cpu className="h-4 w-4" />
              <span className="flex-1 text-left">运行中 Agent</span>
              <ChevronDown
                className={cn(
                  'h-4 w-4 transition-transform',
                  agentsExpanded && 'rotate-180'
                )}
              />
            </button>

            {agentsExpanded && (
              <div className="ml-4 mt-1 space-y-1">
                {agents
                  .filter((a) => a.status === 'running')
                  .map((agent) => (
                    <NavLink
                      key={agent.id}
                      to={`/aizc/agents/${agent.id}`}
                      className="flex items-center gap-2 px-3 py-1.5 text-sm text-gray-600 hover:bg-gray-100 rounded-md"
                    >
                      <span
                        className={cn(
                          'h-2 w-2 rounded-full',
                          agent.status === 'running' && 'bg-green-500'
                        )}
                      />
                      <span className="truncate">{agent.name}</span>
                    </NavLink>
                  ))}
              </div>
            )}
          </div>
        </nav>

        {/* 底部导航 */}
        <div className="py-4 px-3 border-t border-gray-200 space-y-1">
          {bottomNavItems.map((item) => (
            <NavLink
              key={item.path}
              to={item.path}
              className={({ isActive }) =>
                cn(
                  'flex items-center gap-3 px-3 py-2 rounded-md text-sm',
                  isActive
                    ? 'bg-blue-50 text-blue-600'
                    : 'text-gray-700 hover:bg-gray-100'
                )
              }
            >
              <item.icon className="h-4 w-4" />
              <span>{item.label}</span>
            </NavLink>
          ))}
        </div>
      </aside>
    </>
  );
}
```

**导航项配置**:
| 路径 | 标签 | 图标 | 说明 |
|------|------|------|------|
| `/aizc` | 概览 | LayoutDashboard | 任务监控首页 |
| `/aizc/chat` | AI 助手 | MessageSquare | 对话界面 |
| `/aizc/agents` | AI 代理 | Cpu | Agent 管理 |
| `/aizc/workflows` | 工作流 | Workflow | 工作流管理 |
| `/aizc/knowledge` | 知识库 | Database | 知识库管理 |
| `/aizc/skills` | 技能 | Puzzle | 技能市场 |
| `/aizc/settings` | 设置 | Settings | 系统设置 |

**样式规范**:
- 宽度: 240px (w-60)
- 背景色: `bg-gray-50`
- 边框: `border-r border-gray-200`
- 激活状态: `bg-blue-50 text-blue-600`
- 悬停状态: `hover:bg-gray-100`

---

### 3. AizcHeader - 顶部栏

**功能描述**: 顶部工具栏，包含移动端菜单按钮、页面标题、全局操作。

**设计草案**:

```typescript
// AizcHeader.tsx 设计草案

import { Menu, Bell, User, LogOut } from 'lucide-react';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

interface AizcHeaderProps {
  onMenuClick: () => void;
}

/**
 * AIZC 顶部栏组件
 *
 * 布局结构:
 * ┌─────────────────────────────────────────────────────┐
 * │ [Menu]  页面标题                        [通知] [用户] │
 * └─────────────────────────────────────────────────────┘
 */
export function AizcHeader({ onMenuClick }: AizcHeaderProps) {
  // 从路由获取当前页面标题
  const location = useLocation();
  const pageTitle = getPageTitle(location.pathname);

  // 从 store 获取通知
  const { notifications, unreadCount } = useNotificationStore();

  return (
    <header className="h-14 bg-white border-b border-gray-200 flex items-center justify-between px-4">
      {/* 左侧: 菜单按钮 + 标题 */}
      <div className="flex items-center gap-4">
        <Button
          variant="ghost"
          size="icon"
          className="lg:hidden"
          onClick={onMenuClick}
        >
          <Menu className="h-5 w-5" />
        </Button>

        <h1 className="text-lg font-semibold text-gray-900">{pageTitle}</h1>
      </div>

      {/* 右侧: 通知 + 用户 */}
      <div className="flex items-center gap-2">
        {/* 通知按钮 */}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon" className="relative">
              <Bell className="h-5 w-5" />
              {unreadCount > 0 && (
                <span className="absolute top-1 right-1 h-4 w-4 bg-red-500 text-white text-xs rounded-full flex items-center justify-center">
                  {unreadCount}
                </span>
              )}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-80">
            {/* 通知列表 */}
            {notifications.length === 0 ? (
              <div className="p-4 text-center text-gray-500">暂无通知</div>
            ) : (
              <div className="max-h-80 overflow-y-auto">
                {notifications.slice(0, 5).map((notification) => (
                  <NotificationItem
                    key={notification.id}
                    notification={notification}
                  />
                ))}
              </div>
            )}
          </DropdownMenuContent>
        </DropdownMenu>

        {/* 用户菜单 */}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon">
              <User className="h-5 w-5" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem>
              <User className="mr-2 h-4 w-4" />
              个人设置
            </DropdownMenuItem>
            <DropdownMenuItem className="text-red-600">
              <LogOut className="mr-2 h-4 w-4" />
              退出登录
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}

// 页面标题映射
function getPageTitle(pathname: string): string {
  const titles: Record<string, string> = {
    '/aizc': '概览',
    '/aizc/chat': 'AI 助手',
    '/aizc/agents': 'AI 代理',
    '/aizc/workflows': '工作流',
    '/aizc/knowledge': '知识库',
    '/aizc/skills': '技能',
    '/aizc/settings': '设置',
  };
  return titles[pathname] || 'AIZC';
}
```

**样式规范**:
- 高度: 56px (h-14)
- 背景色: `bg-white`
- 边框: `border-b border-gray-200`
- 内边距: `px-4`

---

### 4. StatusBanner - 状态横幅

**功能描述**: 显示系统状态警告、错误或通知的横幅组件。

**设计草案**:

```typescript
// StatusBanner.tsx 设计草案

import { AlertCircle, CheckCircle, Info, XCircle, X } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';

interface StatusBannerProps {
  status: SystemStatus;
  onDismiss?: () => void;
}

type BannerType = 'info' | 'success' | 'warning' | 'error';

interface BannerConfig {
  icon: LucideIcon;
  variant: 'default' | 'destructive';
  className: string;
}

const bannerConfigs: Record<BannerType, BannerConfig> = {
  info: {
    icon: Info,
    variant: 'default',
    className: 'bg-blue-50 border-blue-200 text-blue-800',
  },
  success: {
    icon: CheckCircle,
    variant: 'default',
    className: 'bg-green-50 border-green-200 text-green-800',
  },
  warning: {
    icon: AlertCircle,
    variant: 'default',
    className: 'bg-yellow-50 border-yellow-200 text-yellow-800',
  },
  error: {
    icon: XCircle,
    variant: 'destructive',
    className: 'bg-red-50 border-red-200 text-red-800',
  },
};

/**
 * 状态横幅组件
 *
 * 显示系统级别的状态信息，如:
 * - 系统维护通知
 * - Agent 异常状态
 * - 任务失败警告
 * - 版本更新提示
 */
export function StatusBanner({ status, onDismiss }: StatusBannerProps) {
  const [dismissed, setDismissed] = useState(false);

  if (dismissed || !status.visible) {
    return null;
  }

  const config = bannerConfigs[status.type];
  const Icon = config.icon;

  const handleDismiss = () => {
    setDismissed(true);
    onDismiss?.();
  };

  return (
    <Alert
      className={cn('mb-4 relative', config.className)}
      variant={config.variant}
    >
      <Icon className="h-4 w-4" />
      <AlertTitle>{status.title}</AlertTitle>
      <AlertDescription>{status.message}</AlertDescription>

      {status.dismissible && (
        <button
          onClick={handleDismiss}
          className="absolute top-2 right-2 p-1 rounded hover:bg-black/5"
        >
          <X className="h-4 w-4" />
        </button>
      )}
    </Alert>
  );
}

// 使用示例
export function TaskFailedBanner({ task }: { task: Task }) {
  return (
    <StatusBanner
      status={{
        type: 'error',
        title: '任务执行失败',
        message: `任务 "${task.name}" 执行失败: ${task.error?.message}`,
        visible: true,
        dismissible: true,
      }}
    />
  );
}

export function MaintenanceBanner() {
  return (
    <StatusBanner
      status={{
        type: 'warning',
        title: '系统维护',
        message: '系统将于今晚 22:00 进行维护，预计持续 30 分钟。',
        visible: true,
        dismissible: false,
      }}
    />
  );
}
```

**状态类型**:
| 类型 | 图标 | 颜色 | 使用场景 |
|------|------|------|----------|
| info | Info | 蓝色 | 一般信息提示 |
| success | CheckCircle | 绿色 | 操作成功通知 |
| warning | AlertCircle | 黄色 | 警告/注意事项 |
| error | XCircle | 红色 | 错误/异常状态 |

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { AizcLayout } from './AizcLayout';
export { AizcSidebar } from './AizcSidebar';
export { AizcHeader } from './AizcHeader';
export { StatusBanner } from './StatusBanner';

// 类型导出
export type { AizcLayoutProps } from './AizcLayout';
export type { AizcSidebarProps } from './AizcSidebar';
export type { AizcHeaderProps } from './AizcHeader';
export type { StatusBannerProps } from './StatusBanner';
```

---

## 响应式设计

### 断点策略

| 断点 | 侧边栏行为 | 内容区宽度 |
|------|-----------|-----------|
| < 1024px (lg) | 抽屉式，默认隐藏 | 100% |
| >= 1024px (lg) | 固定显示，240px | calc(100% - 240px) |

### 移动端适配

```typescript
// 响应式处理要点

// 1. 侧边栏在移动端为抽屉式
<aside className={cn(
  'fixed lg:static inset-y-0 left-0',
  'transition-transform duration-300',
  'lg:translate-x-0',
  isOpen ? 'translate-x-0' : '-translate-x-full'
)} />

// 2. 移动端显示菜单按钮
<Button className="lg:hidden" onClick={onMenuClick}>
  <Menu />
</Button>

// 3. 移动端遮罩层
{isOpen && <div className="fixed inset-0 bg-black/50 lg:hidden" onClick={onClose} />}
```

---

## 使用示例

### 在路由中使用

```typescript
// App.tsx
import { AizcLayout } from '@/features/aizc/components/layout';

<Route path="/aizc" element={<AizcLayout />}>
  <Route index element={<OverviewPage />} />
  <Route path="chat" element={<ChatPage />} />
  <Route path="agents" element={<AgentsPage />} />
  {/* ... */}
</Route>
```

### 状态横幅条件显示

```typescript
// 在页面中根据状态显示横幅
function OverviewPage() {
  const { currentTask, systemStatus } = useAizcStore();

  return (
    <div>
      {/* 任务失败时显示错误横幅 */}
      {currentTask?.status === 'failed' && (
        <StatusBanner
          status={{
            type: 'error',
            title: '任务执行失败',
            message: currentTask.error?.message || '未知错误',
            visible: true,
            dismissible: true,
          }}
        />
      )}

      {/* 页面内容 */}
      <TaskTable />
    </div>
  );
}
```

---

## 注意事项

1. **性能优化**: 使用 `React.memo` 包装纯展示组件
2. **可访问性**: 确保键盘导航和屏幕阅读器支持
3. **状态管理**: 布局状态 (sidebarOpen) 由 AizcLayout 管理，不提升到全局 store
4. **路由集成**: 使用 React Router 的 `NavLink` 实现导航高亮
5. **图标使用**: 统一使用 `lucide-react` 图标库

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
