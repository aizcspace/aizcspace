# Agent 进化监控面板 — UI 设计规范

> 文件位置: `frontend/src/features/console/ai-agents/EVOLUTION_DESIGN.md`
> 对应后端: `backend/internal/agent/evolution/`
> 设计版本: v1.0 | 更新: 2026-04-03

---

## 一、功能定位

进化监控面板（Evolution Dashboard）是 Agent 管理页面的子模块，
让用户能够：

1. **观察** Agent 当前的进化状态（信号、基因、记忆图）
2. **审核** 待执行的进化提示词（review 模式下人工确认）
3. **控制** 进化策略切换和循环的启停
4. **追溯** 历史进化事件和反思报告

---

## 二、页面结构

```
/console/agents/:agentId/evolution
│
├── [顶部状态栏] EvolutionStatusBar
│   ├── 进化策略切换器（balanced / innovate / harden / repair-only）
│   ├── 运行模式切换（loop / review / pause）
│   ├── 当前状态徽章（Running / Paused / Pending Review）
│   └── 上次进化时间
│
├── [左侧主内容区]
│   │
│   ├── [Tab 1] 实时监控 (LiveMonitor)
│   │   ├── SignalFeed         — 最近信号流（实时刷新）
│   │   ├── ActiveMutation     — 当前执行中的变异（若有）
│   │   └── PersonalityRadar   — Agent 人格状态雷达图
│   │
│   ├── [Tab 2] 待审核变异 (PendingMutations)
│   │   ├── MutationCard[]     — 每张卡展示：Gene名/触发信号/提示词预览
│   │   │   ├── 展开提示词全文（GEP Prompt）
│   │   │   ├── [批准] 按钮   → POST /mutations/:id/approve
│   │   │   ├── [拒绝] 按钮   → POST /mutations/:id/reject
│   │   │   └── [标记结果] 按钮 → POST /mutations/:id/outcome
│   │   └── 空状态：「暂无待审核的进化变异」
│   │
│   ├── [Tab 3] 基因库 (GeneLibrary)
│   │   ├── 搜索/筛选（按类别 repair/optimize/innovate、来源 public/private）
│   │   ├── GeneCard[]
│   │   │   ├── 成功率进度条
│   │   │   ├── 使用次数
│   │   │   ├── SignalsMatch 标签列表
│   │   │   └── 操作：编辑 / 禁用 / 发布为 Capsule
│   │   └── [+ 新建基因] 按钮（打开 GeneEditor 抽屉）
│   │
│   ├── [Tab 4] 记忆图 (MemoryGraph)
│   │   ├── MemoryGraphSummaryCard
│   │   │   ├── 总节点数 / 成功节点 / 失败节点
│   │   │   ├── 平均分变化
│   │   │   └── 平均节点年龄
│   │   ├── MemoryNodeTimeline — 最近 20 条记忆节点时间轴
│   │   │   └── 每条显示：信号摘要 / Gene名 / outcome 图标 / 分数变化
│   │   └── [清空记忆图] 危险按钮（需二次确认）
│   │
│   ├── [Tab 5] 反思报告 (ReflectionHistory)
│   │   ├── ReflectionCard[]（时间倒序）
│   │   │   ├── 周期范围
│   │   │   ├── 成功率仪表盘
│   │   │   ├── 建议列表（suggestions）
│   │   │   ├── 推荐策略徽章
│   │   │   └── Top 信号 / Top Gene
│   │   └── [立即反思] 按钮
│   │
│   └── [Tab 6] Capsule 仓库 (CapsuleVault)
│       ├── CapsuleCard[]
│       │   ├── 固化来源 Gene
│       │   ├── 成功率 / 验证证据摘要
│       │   ├── [发布到 Hub] 按钮（需用户确认授权共享）
│       │   └── [删除] 按钮
│       └── [从 Hub 导入 Capsule] 按钮 → 打开 Hub 搜索弹窗
│
└── [右侧侧边栏]（宽 320px，可折叠）
    └── EvolutionTimeline — 最近 50 条进化事件流
        └── 每条：时间 / 类型图标 / 摘要
```

---

## 三、核心组件规范

### 3.1 SignalFeed — 实时信号流

**数据来源：** WebSocket 订阅 `/ws/agents/:id/evolution/signals`
或每 10 秒轮询 `GET /api/v1/agents/:id/evolution/signals/recent`

**渲染规则：**
- `SignalSeverity` 映射颜色：
  - `critical` → `bg-red-500` 深红
  - `high`     → `bg-orange-400` 橙色
  - `medium`   → `bg-yellow-400` 黄色
  - `low`      → `bg-green-400` 绿色
- 每条信号展示：`[严重度徽章] 信号名 · 来源 · 频次 · 时间`
- 当新信号到达且 severity >= high 时，右上角弹出 toast 通知
- 最多展示最近 20 条，超出自动淡出

**组件 Props：**
```typescript
interface SignalFeedProps {
  agentId: string;
  signals: Signal[];
  loading: boolean;
  // 实时模式下，父组件通过 signals 传入 WebSocket 推送的数据
}
```

### 3.2 MutationCard — 变异审核卡

**核心交互：**
1. 点击卡片展开 → 显示完整 GEP Prompt（带语法高亮，使用 `react-syntax-highlighter`）
2. 点击「批准」→ 弹出确认对话框 → 调用 approve API → 卡片状态更新为 `executing`
3. 点击「拒绝」→ 弹出原因输入框 → 调用 reject API → 卡片移出列表
4. 点击「标记结果」→ 弹出评分表单（scoreDelta 滑块 + accepted 开关）→ 调用 outcome API

**状态机（本地）：**
```
pending → [批准] → approved → [AI 执行完成] → succeeded / failed
        → [拒绝] → rejected
```

**UI 设计要点：**
- 卡头显示 Gene 类别图标：
  - `repair`   → 🔧 红色工具图标
  - `optimize` → ⚡ 蓝色闪电图标
  - `innovate` → 🚀 紫色火箭图标
- 提示词预览截取前 200 字符，「展开」后显示全文
- 触发信号以 tag 形式展示，hover 显示信号详情

### 3.3 PersonalityRadar — 人格状态雷达图

**使用 ECharts Radar 图表：**

```typescript
const radarOption = {
  radar: {
    indicator: [
      { name: '风险容忍度', max: 1 },
      { name: '探索率',     max: 1 },
      { name: '成功历史',   max: 1 },
      { name: '进化频率',   max: 1 },
      { name: '修复倾向',   max: 1 },
    ],
  },
  series: [{
    type: 'radar',
    data: [personality.riskTolerance, personality.explorationRate, ...]
  }]
};
```

**更新频率：** 反思完成后刷新（监听 SSE 或轮询），非实时

### 3.4 GeneEditor — 基因编辑器抽屉

**表单字段：**

| 字段 | 控件类型 | 说明 |
|------|----------|------|
| name | Input | 基因名称 |
| category | Select | repair / optimize / innovate |
| description | Textarea | 描述 |
| signals_match | TagInput | 信号名称标签输入，支持补全内置信号名 |
| strategy | DynamicList | 可排序的步骤列表 |
| validation | DynamicList | 验证条件列表 |
| epigenetic_marks | TagInput | 语义标签 |
| constraints.max_tokens | NumberInput | 最大 token 数 |
| constraints.require_tests | Switch | 是否要求测试 |
| constraints.cooldown_seconds | NumberInput | 冷却时间（秒） |

**内置信号名自动补全：**
```typescript
const BUILTIN_SIGNALS = [
  'recurring_error', 'critical_crash', 'panic',
  'user_feature_request', 'capability_gap',
  'perf_bottleneck', 'stable_success_plateau',
  'high_latency', 'resource_exhaustion',
  'errsig:', // 前缀提示
];
```

### 3.5 EvolutionTimeline — 进化事件流

**事件类型图标映射：**
```typescript
const EVENT_ICONS = {
  'mutation':        '🧬',
  'signal_detected': '📡',
  'reflection':      '🔍',
  'solidify':        '💊',
  'gene_updated':    '🔬',
  'strategy_change': '🎯',
};
```

**分页：** 初始加载最近 20 条，下拉加载更多（无限滚动）

---

## 四、状态管理

**Zustand Store 设计（`evolutionStore.ts`）：**

```typescript
interface EvolutionState {
  // 配置
  config: EvolveConfig;
  isRunning: boolean;

  // 实时数据
  recentSignals: Signal[];
  pendingMutations: Mutation[];
  personality: PersonalityState;

  // 历史数据（分页）
  reflectionReports: ReflectionReport[];
  memoryNodes: MemoryNode[];
  capsules: Capsule[];
  genes: Gene[];

  // 操作
  startLoop:  (agentId: string) => Promise<void>;
  stopLoop:   (agentId: string) => Promise<void>;
  setStrategy:(agentId: string, strategy: EvolveStrategy) => Promise<void>;
  triggerCycle:(agentId: string) => Promise<CycleOutput>;
  approveMutation: (mutationId: string) => Promise<void>;
  rejectMutation:  (mutationId: string, reason: string) => Promise<void>;
  recordOutcome:   (mutationId: string, accepted: boolean, scoreDelta: number) => Promise<void>;
  triggerReflect:  (agentId: string) => Promise<ReflectionReport>;
  publishCapsule:  (capsuleId: string) => Promise<void>;
}
```

---

## 五、路由集成

在 `/console/agents/:id` 的 Agent 详情页，增加「进化」Tab：

```typescript
// 在 ai-agents/pages/AgentDetailPage.tsx 中新增 Tab
const AGENT_DETAIL_TABS = [
  { key: 'overview',   label: '概览' },
  { key: 'skills',     label: '技能' },
  { key: 'memory',     label: '记忆' },
  { key: 'evolution',  label: '进化', badge: pendingMutationCount },
  //                                  ^^^^^ 待审核数量角标
  { key: 'logs',       label: '日志' },
];
```

**URL 结构：**
```
/console/agents/:id/evolution                  → 默认显示「实时监控」tab
/console/agents/:id/evolution/mutations        → 直接跳到「待审核变异」tab
/console/agents/:id/evolution/genes            → 基因库
/console/agents/:id/evolution/reflections      → 反思报告
```

---

## 六、通知系统

**触发通知的场景：**

| 场景 | 通知类型 | 内容 |
|------|----------|------|
| 新 critical 信号 | Toast（红色，需手动关闭） | 「Agent XXX 检测到严重信号: {signal_name}」 |
| 新待审核变异 | 右上角徽章 + Toast（橙色） | 「新的进化变异等待您的审核」|
| 变异执行成功 | Toast（绿色，3s 自动关闭） | 「进化变异已成功执行，评分提升 +{delta}」|
| 变异执行失败 | Toast（红色，需手动关闭） | 「进化变异执行失败: {reason}」|
| Capsule 固化 | Toast（紫色） | 「成功固化新 Capsule：{name}」|
| 反思完成 | 侧边栏更新 + 可选 Toast | 「反思完成，推荐策略: {strategy}」|

**实现方式：**
- 短周期轮询（review 模式，每 30 秒）: `GET /api/v1/agents/:id/evolution/status`
- 或 SSE 推送: `GET /api/v1/agents/:id/evolution/events/stream`

---

## 七、权限控制

| 功能 | 所需权限 |
|------|----------|
| 查看进化状态/历史 | `agent:read` |
| 启动/停止进化循环 | `agent:write` |
| 审核变异（批准/拒绝） | `agent:write` |
| 编辑/删除 Gene | `agent:write` |
| 发布 Capsule 到 Hub | `hub:publish` |
| 清空记忆图 | `agent:admin` |

---

## 八、待实现列表

- [ ] `evolutionStore.ts` — Zustand Store
- [ ] `EvolutionDashboard.tsx` — 主面板页面（Tab 容器）
- [ ] `SignalFeed.tsx` — 实时信号流组件
- [ ] `MutationCard.tsx` — 变异审核卡
- [ ] `GeneLibrary.tsx` — 基因库列表
- [ ] `GeneEditor.tsx` — 基因编辑器抽屉
- [ ] `MemoryGraphView.tsx` — 记忆图可视化
- [ ] `ReflectionHistory.tsx` — 反思报告列表
- [ ] `PersonalityRadar.tsx` — 人格雷达图（ECharts）
- [ ] `CapsuleVault.tsx` — Capsule 仓库
- [ ] `EvolutionTimeline.tsx` — 事件流侧边栏
- [ ] `evolutionApi.ts` — API 调用层（基于 `/api/v1/agents/:id/evolution/`）
- [ ] `useEvolutionSSE.ts` — SSE 实时事件 Hook
- [ ] 路由集成（在 Agent 详情页添加「进化」Tab）
- [ ] 通知系统集成

---

**最后更新**: 2026-04-03
**UI 框架**: React 19 + Tailwind CSS 3 + shadcn/ui + ECharts 5
**对应后端 API 文档**: `backend/internal/agent/evolution/CLAUDE.md`
