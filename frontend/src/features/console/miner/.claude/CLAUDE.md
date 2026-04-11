# 矿工控制台 (Miner Console) - 功能配置文档

## 功能概述

矿工控制台是 AI Innovation Hub 平台的核心功能模块，支持三种矿工模式：GPU 集群模式、CLIPROXY API 代理模式和 ARM 边缘服务器模式。矿工通过提供算力、API 代理或边缘计算资源，为平台用户提供 AI 服务，并获得 AIT 代币奖励。

## 三种矿工模式

### 1. GPU 集群模式
**描述**: 矿工在平台 K8S 集群中部署开源 AI 模型，提供 GPU 算力服务

**核心功能**:
- GPU 节点注册和管理
- 开源模型部署（Llama, Mistral, FinGPT 等）
- 资源监控和使用统计
- 自动扩缩容
- 收益计算和分配

**技术实现**:
- K8S Namespace 隔离（每个矿工独立命名空间）
- GPU 资源配额管理（nvidia.com/gpu）
- 模型容器化部署（vLLM, TGI）
- Prometheus 监控
- 按使用量计费（API 调用次数 × 单价）

### 2. CLIPROXY API 代理模式
**描述**: 矿工在 K8S 中部署 CLIPROXY API Pods，通过 OAuth 登录各大厂 CLI 账号，代理调用各平台 AI 模型

**核心功能**:
- OAuth 2.0 账号认证（OpenAI, Claude, Gemini, Doubao 等）
- CLIPROXY Pod 部署和管理
- API 调用统计和计费
- 多账号轮询和负载均衡
- 账号健康检查和自动切换

**技术实现**:
- CLIPROXY 容器化部署
- K8S Secrets 安全存储 OAuth Token
- API 调用代理和转发
- 调用量统计和限流
- 收益按 API 调用量分配

### 3. ARM 边缘服务器模式
**描述**: 销售 ARM 边缘服务器，部署 CLIPROXY API Docker + V2Ray 住宅 IP 代理 + FRPC 隧道

**核心功能**:
- 边缘服务器注册和管理
- CLIPROXY Docker 部署
- V2Ray 住宅 IP 代理服务
- FRPC 隧道连接平台 FRPS
- 远程监控和管理
- 自动更新和维护

**技术实现**:
- ARM 架构优化的 Docker 镜像
- V2Ray 配置和管理
- FRPC/FRPS 隧道建立
- 心跳检测和状态上报
- 远程命令执行
- 收益按服务时长和流量分配

## 目录结构

```
src/features/console/miner/
├── .claude/
│   └── CLAUDE.md                    # 本文件
├── pages/
│   ├── MinerDashboard.tsx           # 矿工仪表板
│   ├── GPUClusterPage.tsx           # GPU 集群管理
│   ├── CLIPROXYPage.tsx             # CLIPROXY 管理
│   ├── EdgeServerPage.tsx           # 边缘服务器管理
│   └── EarningsPage.tsx             # 收益管理
├── components/
│   ├── dashboard/
│   │   ├── OverviewCard.tsx         # 总览卡片
│   │   ├── EarningsChart.tsx        # 收益图表
│   │   └── ResourceUsageChart.tsx   # 资源使用图表
│   ├── gpu/
│   │   ├── GPUNodeList.tsx          # GPU 节点列表
│   │   ├── GPUNodeCard.tsx          # GPU 节点卡片
│   │   ├── ModelDeployDialog.tsx    # 模型部署对话框
│   │   ├── ResourceMonitor.tsx      # 资源监控
│   │   └── ModelSelector.tsx        # 模型选择器
│   ├── cliproxy/
│   │   ├── AccountList.tsx          # 账号列表
│   │   ├── AccountCard.tsx          # 账号卡片
│   │   ├── OAuthDialog.tsx          # OAuth 认证对话框
│   │   ├── APIStatsChart.tsx        # API 统计图表
│   │   └── ProxyConfigPanel.tsx     # 代理配置面板
│   ├── edge-server/
│   │   ├── ServerList.tsx           # 服务器列表
│   │   ├── ServerCard.tsx           # 服务器卡片
│   │   ├── ServerDetailDialog.tsx   # 服务器详情对话框
│   │   ├── TunnelStatusPanel.tsx    # 隧道状态面板
│   │   └── V2RayConfigPanel.tsx     # V2Ray 配置面板
│   └── earnings/
│       ├── EarningsTable.tsx        # 收益表格
│       ├── WithdrawalDialog.tsx     # 提现对话框
│       └── TokenStatsCard.tsx       # 代币统计卡片
├── hooks/
│   ├── useMinerDashboard.ts         # 仪表板数据 Hook
│   ├── useGPUNodes.ts               # GPU 节点 Hook
│   ├── useCLIPROXYAccounts.ts       # CLIPROXY 账号 Hook
│   ├── useEdgeServers.ts            # 边缘服务器 Hook
│   └── useEarnings.ts               # 收益数据 Hook
├── services/
│   ├── minerApi.ts                  # 矿工 API 服务
│   ├── gpuApi.ts                    # GPU API 服务
│   ├── cliproxyApi.ts               # CLIPROXY API 服务
│   ├── edgeServerApi.ts             # 边缘服务器 API 服务
│   └── earningsApi.ts               # 收益 API 服务
├── stores/
│   ├── minerStore.ts                # 矿工状态管理
│   └── earningsStore.ts             # 收益状态管理
├── types/
│   ├── miner.ts                     # 矿工类型定义
│   ├── gpu.ts                       # GPU 类型定义
│   ├── cliproxy.ts                  # CLIPROXY 类型定义
│   ├── edgeServer.ts                # 边缘服务器类型定义
│   └── earnings.ts                  # 收益类型定义
└── utils/
    ├── resourceCalculator.ts        # 资源计算工具
    ├── earningsCalculator.ts        # 收益计算工具
    └── statusFormatter.ts           # 状态格式化工具
```

## 核心数据模型

### GPU 节点模型
```typescript
interface GPUNode {
  id: string
  minerId: string
  nodeName: string
  gpuModel: string              // 'NVIDIA A100', 'NVIDIA H100', etc.
  gpuCount: number
  memoryGB: number
  status: 'online' | 'offline' | 'deploying' | 'error'
  k8sNamespace: string
  k8sPodName?: string
  deployedModel?: {
    name: string                // 'meta-llama/Llama-2-7b-hf'
    version: string
    framework: 'vllm' | 'tgi' | 'triton'
  }
  resourceUsage: {
    gpuUtilization: number      // 0-100
    memoryUsed: number          // GB
    powerUsage: number          // Watts
  }
  earnings: {
    totalCalls: number
    totalTokens: number
    totalAIT: number
  }
  createdAt: string
  updatedAt: string
}
```

### CLIPROXY 账号模型
```typescript
interface CLIPROXYAccount {
  id: string
  minerId: string
  provider: 'openai' | 'claude' | 'gemini' | 'doubao' | 'other'
  accountName: string
  oauthToken: string            // 加密存储
  refreshToken?: string
  expiresAt: string
  status: 'active' | 'expired' | 'error' | 'rate_limited'
  podName?: string
  k8sNamespace: string
  apiStats: {
    totalCalls: number
    successCalls: number
    failedCalls: number
    totalTokens: number
    avgLatency: number          // ms
  }
  earnings: {
    totalAIT: number
    lastSettlement: string
  }
  createdAt: string
  updatedAt: string
}
```

### 边缘服务器模型
```typescript
interface EdgeServer {
  id: string
  minerId: string
  serverName: string
  serverId: string              // 唯一标识
  ipAddress: string
  publicIP?: string
  location?: {
    country: string
    city: string
  }
  hardware: {
    cpuModel: string
    cpuCores: number
    memoryGB: number
    storageGB: number
  }
  services: {
    cliproxy: {
      status: 'running' | 'stopped' | 'error'
      version: string
      accounts: number
    }
    v2ray: {
      status: 'running' | 'stopped' | 'error'
      version: string
      connections: number
    }
    frpc: {
      status: 'connected' | 'disconnected' | 'error'
      version: string
      tunnelId: string
    }
  }
  stats: {
    uptime: number              // seconds
    totalTraffic: number        // GB
    apiCalls: number
    proxyRequests: number
  }
  earnings: {
    totalAIT: number
    lastSettlement: string
  }
  lastHeartbeat: string
  createdAt: string
  updatedAt: string
}
```

### 收益模型
```typescript
interface Earning {
  id: string
  minerId: string
  earningType: 'gpu' | 'cliproxy' | 'edge_server'
  sourceId: string              // GPU节点ID/账号ID/服务器ID
  sourceName: string
  amount: number                // USD
  aitAmount: number             // AIT 代币
  details: {
    metric: string              // 'api_calls', 'tokens', 'uptime', 'traffic'
    value: number
    rate: number                // 单价
  }
  status: 'pending' | 'settled' | 'withdrawn'
  earnedAt: string
  settledAt?: string
}
```

## API 接口设计

### 矿工仪表板 API
```typescript
// GET /api/v1/miner/dashboard
interface MinerDashboardResponse {
  overview: {
    totalEarnings: number       // 总收益（AIT）
    todayEarnings: number       // 今日收益
    activeNodes: number         // 活跃节点数
    totalCalls: number          // 总调用次数
  }
  gpuCluster: {
    totalNodes: number
    onlineNodes: number
    totalGPUs: number
    avgUtilization: number
  }
  cliproxy: {
    totalAccounts: number
    activeAccounts: number
    totalCalls: number
    avgLatency: number
  }
  edgeServers: {
    totalServers: number
    onlineServers: number
    totalTraffic: number
    totalUptime: number
  }
  earningsChart: {
    date: string
    amount: number
  }[]
}
```

### GPU 集群 API
```typescript
// GET /api/v1/miner/gpu/nodes
interface ListGPUNodesResponse {
  nodes: GPUNode[]
  total: number
  page: number
  pageSize: number
}

// POST /api/v1/miner/gpu/nodes
interface CreateGPUNodeRequest {
  nodeName: string
  gpuModel: string
  gpuCount: number
  memoryGB: number
}

// POST /api/v1/miner/gpu/nodes/:id/deploy
interface DeployModelRequest {
  modelName: string             // 'meta-llama/Llama-2-7b-hf'
  framework: 'vllm' | 'tgi' | 'triton'
  quantization?: '4bit' | '8bit' | 'none'
  maxTokens?: number
  temperature?: number
}

// GET /api/v1/miner/gpu/nodes/:id/metrics
interface GPUMetricsResponse {
  timestamp: string
  gpuUtilization: number
  memoryUsed: number
  powerUsage: number
  temperature: number
  apiCalls: number
  tokensGenerated: number
}
```

### CLIPROXY API
```typescript
// GET /api/v1/miner/cliproxy/accounts
interface ListCLIPROXYAccountsResponse {
  accounts: CLIPROXYAccount[]
  total: number
}

// POST /api/v1/miner/cliproxy/accounts
interface CreateCLIPROXYAccountRequest {
  provider: string
  accountName: string
  oauthCode: string             // OAuth 授权码
}

// POST /api/v1/miner/cliproxy/accounts/:id/refresh
interface RefreshTokenResponse {
  success: boolean
  expiresAt: string
}

// GET /api/v1/miner/cliproxy/accounts/:id/stats
interface CLIPROXYStatsResponse {
  hourlyStats: {
    hour: string
    calls: number
    tokens: number
    errors: number
  }[]
  topModels: {
    model: string
    calls: number
    percentage: number
  }[]
}
```

### 边缘服务器 API
```typescript
// GET /api/v1/miner/edge-servers
interface ListEdgeServersResponse {
  servers: EdgeServer[]
  total: number
}

// POST /api/v1/miner/edge-servers
interface RegisterEdgeServerRequest {
  serverName: string
  serverId: string
  hardware: {
    cpuModel: string
    cpuCores: number
    memoryGB: number
    storageGB: number
  }
}

// POST /api/v1/miner/edge-servers/:id/command
interface ExecuteCommandRequest {
  command: 'restart_cliproxy' | 'restart_v2ray' | 'restart_frpc' | 'update'
  params?: Record<string, any>
}

// GET /api/v1/miner/edge-servers/:id/logs
interface GetServerLogsResponse {
  logs: {
    timestamp: string
    service: string
    level: string
    message: string
  }[]
}
```

### 收益 API
```typescript
// GET /api/v1/miner/earnings
interface ListEarningsRequest {
  startDate?: string
  endDate?: string
  earningType?: 'gpu' | 'cliproxy' | 'edge_server'
  status?: 'pending' | 'settled' | 'withdrawn'
  page?: number
  pageSize?: number
}

interface ListEarningsResponse {
  earnings: Earning[]
  total: number
  summary: {
    totalAmount: number
    totalAIT: number
    pendingAmount: number
    settledAmount: number
  }
}

// POST /api/v1/miner/earnings/withdraw
interface WithdrawRequest {
  amount: number                // AIT 数量
  walletAddress: string
}

interface WithdrawResponse {
  success: boolean
  transactionId: string
  estimatedTime: string
}
```

## 状态管理

### Miner Store
```typescript
interface MinerState {
  // 仪表板数据
  dashboard: MinerDashboardResponse | null

  // GPU 集群
  gpuNodes: GPUNode[]
  selectedGPUNode: GPUNode | null

  // CLIPROXY
  cliproxyAccounts: CLIPROXYAccount[]
  selectedAccount: CLIPROXYAccount | null

  // 边缘服务器
  edgeServers: EdgeServer[]
  selectedServer: EdgeServer | null

  // 收益
  earnings: Earning[]
  earningsSummary: {
    totalAmount: number
    totalAIT: number
    pendingAmount: number
  }

  // UI 状态
  loading: boolean
  error: string | null

  // Actions
  fetchDashboard: () => Promise<void>
  fetchGPUNodes: () => Promise<void>
  deployModel: (nodeId: string, config: DeployModelRequest) => Promise<void>
  fetchCLIPROXYAccounts: () => Promise<void>
  addCLIPROXYAccount: (config: CreateCLIPROXYAccountRequest) => Promise<void>
  fetchEdgeServers: () => Promise<void>
  registerEdgeServer: (config: RegisterEdgeServerRequest) => Promise<void>
  fetchEarnings: (params: ListEarningsRequest) => Promise<void>
  requestWithdrawal: (request: WithdrawRequest) => Promise<void>
}
```

## UI 组件规范

### 仪表板页面 (MinerDashboard.tsx)
**布局**:
- 顶部：总览卡片（总收益、今日收益、活跃节点、总调用）
- 中部：收益趋势图表（ECharts 折线图）
- 底部：三种模式的快速统计卡片

**交互**:
- 点击卡片跳转到对应的详情页面
- 图表支持时间范围选择（今日、本周、本月、自定义）
- 实时数据更新（WebSocket 或轮询）

### GPU 集群页面 (GPUClusterPage.tsx)
**布局**:
- 顶部：操作栏（添加节点、刷新、筛选）
- 主体：GPU 节点卡片网格
- 侧边栏：选中节点的详细信息和监控图表

**交互**:
- 点击"添加节点"打开注册对话框
- 点击节点卡片显示详情
- 点击"部署模型"打开模型选择对话框
- 实时显示 GPU 使用率、温度等指标

### CLIPROXY 页面 (CLIPROXYPage.tsx)
**布局**:
- 顶部：操作栏（添加账号、刷新、筛选）
- 主体：账号卡片列表
- 右侧：API 调用统计图表

**交互**:
- 点击"添加账号"打开 OAuth 认证流程
- 点击账号卡片显示详细统计
- 支持刷新 Token
- 显示账号状态（活跃、过期、限流）

### 边缘服务器页面 (EdgeServerPage.tsx)
**布局**:
- 顶部：操作栏（注册服务器、刷新、筛选）
- 主体：服务器卡片列表
- 详情面板：服务状态、隧道状态、日志查看

**交互**:
- 点击"注册服务器"显示注册指南和配置脚本
- 点击服务器卡片显示详情
- 支持远程命令执行（重启服务、更新）
- 实时显示心跳状态

### 收益页面 (EarningsPage.tsx)
**布局**:
- 顶部：收益统计卡片（总收益、待结算、已提现）
- 中部：收益历史表格（支持筛选和排序）
- 右侧：提现面板

**交互**:
- 表格支持按类型、状态、时间筛选
- 点击"提现"打开提现对话框
- 显示提现历史和状态

## 开发规范

### 命名约定
- 组件文件：PascalCase (e.g., `GPUNodeCard.tsx`)
- Hook 文件：camelCase with `use` prefix (e.g., `useGPUNodes.ts`)
- 类型文件：camelCase (e.g., `miner.ts`)
- API 服务：camelCase with `Api` suffix (e.g., `minerApi.ts`)

### 代码组织
- 每个页面组件独立文件
- 复用组件放在 `components/` 目录
- 业务逻辑封装在 Hook 中
- API 调用封装在 Service 中
- 类型定义集中管理

### 性能优化
- 使用 `React.memo` 优化列表组件
- 使用 `useMemo` 缓存计算结果
- 使用 `useCallback` 优化回调函数
- 图表数据使用虚拟滚动
- 实时数据使用 WebSocket 而非轮询

### 错误处理
- 所有 API 调用必须有错误处理
- 使用 Toast 提示用户操作结果
- 网络错误显示重试按钮
- 表单验证使用 Zod Schema

### 安全规范
- OAuth Token 加密存储
- API 调用使用 HTTPS
- 敏感信息不在前端明文显示
- 用户操作需要二次确认（如提现）

## 测试要求

### 单元测试
- Hook 测试覆盖率 > 80%
- 工具函数测试覆盖率 100%
- 组件快照测试

### 集成测试
- API 调用测试（Mock 数据）
- 状态管理测试
- 路由跳转测试

### E2E 测试
- 矿工注册流程
- GPU 节点部署流程
- CLIPROXY 账号添加流程
- 收益提现流程

## 部署配置

### 环境变量
```bash
# 矿工服务 API
VITE_MINER_API_URL=https://api.aizcspace.com/miner

# WebSocket 地址
VITE_MINER_WS_URL=wss://api.aizcspace.com/miner/ws

# K8S 配置
VITE_K8S_NAMESPACE_PREFIX=miner-

# FRPS 服务器地址
VITE_FRPS_SERVER=frps.aizcspace.com:7000
```

### 功能开关
```typescript
export const MINER_FEATURES = {
  GPU_CLUSTER: true,
  CLIPROXY: true,
  EDGE_SERVER: true,
  REAL_TIME_MONITORING: true,
  AUTO_SCALING: false,        // 待开发
  ADVANCED_ANALYTICS: false   // 待开发
}
```

## 常见问题

### Q: GPU 节点如何注册？
A: 矿工需要提供 GPU 硬件信息，平台审核后在 K8S 中创建对应的 Namespace 和资源配额。

### Q: CLIPROXY 如何处理 Token 过期？
A: 系统会自动检测 Token 过期时间，提前尝试刷新。如果刷新失败，会通知矿工重新授权。

### Q: 边缘服务器如何保证安全？
A: 使用 FRPC 加密隧道连接平台，所有通信都经过 TLS 加密。服务器只能执行预定义的命令。

### Q: 收益如何计算？
A:
- GPU 模式：按 API 调用次数和 Token 数量计费
- CLIPROXY 模式：按代理的 API 调用量计费
- 边缘服务器模式：按在线时长和流量计费

### Q: 如何提现？
A: 收益达到最低提现额度后，可以申请提现到绑定的钱包地址。提现通常在 24 小时内完成。

## 参考资源

- [Kubernetes GPU 管理](https://kubernetes.io/docs/tasks/manage-gpus/scheduling-gpus/)
- [OAuth 2.0 规范](https://oauth.net/2/)
- [FRPC/FRPS 文档](https://github.com/fatedier/frp)
- [V2Ray 配置指南](https://www.v2ray.com/)
- [vLLM 部署文档](https://docs.vllm.ai/)

---

**最后更新**: 2026-01-24
**维护者**: AI Innovation Hub Team
**版本**: v1.0.0
