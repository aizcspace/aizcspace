# 协同工作台 (Collaboration Workbench)

一个类似 Mattermost 的协同工作台，支持开发人员和 AI Agent 协同工作。

## 当前配置

### 可用 Agents
1. **Claude Code** - 代码开发助手
   - 能力: 代码生成、代码审查、重构、Debug
   - 模型: Claude 3.5 Sonnet
   - 当前任务: 重构 Organizations 页面 (65% 进度)

2. **Code Reviewer** - 代码审查助手
   - 能力: 代码审查、安全审计、性能分析、最佳实践检查
   - 模型: GPT-4o

3. **Test Runner** - 测试执行助手
   - 能力: 单元测试、E2E测试、覆盖率分析、Bug报告
   - 模型: Claude 3 Haiku
   - 当前任务: 运行 E2E 测试套件 (42% 进度)

4. **Data Analyst** - 数据分析助手
   - 能力: 数据分析、报告生成、可视化、趋势预测
   - 模型: GPT-4o

### 可用频道
- **Frontend V2 项目** - GAAS 平台前端 V2 版本开发
- **AI Agent 开发** - AI Agent 系统开发讨论
- **通用频道** - 团队通用讨论
- **开发团队** - 开发团队内部讨论 (私有)
- **私信** - 与 Alice Chen 的私信
- **系统通知** - 系统和 Agent 通知

## 功能特性

### 1. 频道列表 (ChannelList)
- 项目频道
- 团队频道
- 私聊
- 系统通知
- 支持搜索频道

### 2. 消息区域 (MessageArea)
- 用户消息
- AI Agent 消息
- 系统通知
- 富媒体消息 (代码块、文件、链接预览)
- 消息反应 (emoji)
- 消息操作 (回复、编辑、删除)
- 实时消息发送

### 3. 成员列表 (MemberList)
- 在线成员
- 离线成员
- AI Agents (带能力标签)
- 成员状态显示
- 快速操作菜单

### 4. Agent 工作数据板 (AgentDashboard)
- **任务标签**: 显示 Agent 任务状态、进度、日志
- **Agents 标签**: 显示所有可用 Agents 和状态
- **看板标签**: 任务看板 (待办、进行中、审核中、已完成)
- **文件标签**: 项目文件共享

### 5. 任务看板
- 待办 (WIP: 5)
- 进行中 (WIP: 3)
- 审核中 (WIP: 2)
- 已完成 (WIP: 10)

### 6. 文件共享
- 项目文件列表
- 文件版本追踪
- 文件预览和下载

## 设计风格

- **玻璃态暗色主题**
  - `bg-slate-900/50`
  - `backdrop-blur-xl`
  - `border border-white/10`
  - `rounded-2xl`

- **渐变按钮**
  - `bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500`

- **状态颜色**
  - 在线: `bg-emerald-500`
  - 忙碌: `bg-red-500`
  - 离开: `bg-amber-500`
  - 离线: `bg-gray-500`

## 布局

```
┌─────────────────┬──────────────────────────────────┬─────────────────┐
│   ChannelList   │         MessageArea              │ AgentDashboard  │
│   (左侧边栏)     │          (中间消息区域)           │  (右侧边栏)     │
│                 │                                  │                 │
│  - 项目频道      │  - 聊天消息                      │  - 任务标签     │
│  - 团队频道      │  - 系统通知                      │  - Agents标签   │
│  - 私聊         │  - Agent消息                     │  - 看板标签     │
│  - 系统通知      │  - 富媒体消息                     │  - 文件标签     │
│                 │                                  │                 │
│  - 搜索频道     │  - 消息输入框                     │  - 任务状态     │
│                 │                                  │  - 执行日志     │
│                 │  - 代码块预览                     │                 │
│                 │  - 文件附件                     │                 │
│                 │  - 表情反应                     │                 │
└─────────────────┴──────────────────────────────────┴─────────────────┘
```

## 使用说明

### 切换频道
点击左侧频道列表中的频道即可切换。

### 发送消息
1. 在输入框输入消息
2. 按 Enter 发送
3. Shift + Enter 换行
4. 支持 @ 提及成员

### 查看 Agent 任务
1. 点击右侧 Agent 面板
2. 切换到"任务"标签
3. 展开任务查看日志

### 召唤 AI Agent
在消息中输入 `@Claude` 可以召唤 Claude Code Agent 回复。

## 文件结构

```
organizations/
├── OrganizationsPage.tsx      # 主页面
├── index.ts                   # 导出文件
├── types/
│   └── index.ts              # 类型定义
├── store/
│   └── collaborationStore.ts # Zustand Store
├── mock/
│   └── data.ts               # 模拟数据
└── components/
    ├── ChannelList.tsx       # 频道列表
    ├── MessageArea.tsx       # 消息区域
    ├── MemberList.tsx        # 成员列表
    └── AgentDashboard.tsx    # Agent 工作数据板
```

## 依赖

- `framer-motion` - 动画
- `lucide-react` - 图标
- `zustand` - 状态管理
- `@/components/ui/*` - shadcn/ui 组件

## 未来功能

- [ ] WebSocket 实时通信
- [ ] 消息搜索
- [ ] 文件上传
- [ ] 视频会议集成
- [ ] 代码审查工作流
- [ ] Agent 任务调度
- [ ] 实时协作编辑
