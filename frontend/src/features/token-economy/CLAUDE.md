# Token Economy 代币经济模块

## 模块概述

Token Economy 模块为 GAAS Platform 提供完整的代币经济系统展示和管理功能，支持 AIZC 和 AIT 双代币的实时数据展示、交易历史、质押收益等功能。

**核心功能**:
- 代币概览仪表盘
- 实时价格和市值展示
- 代币持有和交易历史
- 质押挖矿收益计算
- 代币转账和接收
- 经济模型数据可视化

**技术栈**:
- React 18.3 + TypeScript 5.8
- TanStack Query 数据获取
- Recharts 数据可视化
- shadcn/ui 组件库
- Lucide React 图标

## 目录结构

```
token-economy/
├── CLAUDE.md                 # 本文件
├── TokenEconomyPage.tsx     # 主页面组件
├── components/              # 子组件
│   ├── TokenCard.tsx       # 代币卡片
│   ├── PriceChart.tsx      # 价格图表
│   ├── StakingPanel.tsx    # 质押面板
│   └── TransactionList.tsx # 交易列表
├── hooks/                   # 自定义 Hooks
│   ├── useTokenStats.ts    # 代币统计
│   ├── usePriceHistory.ts  # 价格历史
│   └── useStaking.ts       # 质押数据
├── services/                # API 服务
│   └── tokenEconomyApi.ts  # 代币经济 API
├── types/                   # 类型定义
│   └── tokenEconomy.ts     # 类型定义
└── utils/                   # 工具函数
    └── calculations.ts     # 收益计算
```

## 核心组件

### TokenEconomyPage

**文件**: `TokenEconomyPage.tsx`

**功能**:
- 代币经济概览展示
- 多标签页导航（概览/代币/质押/历史）
- 实时数据自动刷新
- 响应式布局适配

**主要状态**:
```typescript
const [activeTab, setActiveTab] = useState('overview');
const [selectedToken, setSelectedToken] = useState('AIZC');
```

**数据获取**:
```typescript
const { data: statsData, isLoading } = useQuery({
  queryKey: ['token-economy'],
  queryFn: () => fetch(`${API_BASE}/stats`).then(r => r.json()),
  refetchInterval: 30000, // 30秒自动刷新
});
```

## 数据模型

### TokenStats
```typescript
interface TokenStats {
  totalSupply: number;
  circulatingSupply: number;
  marketCap: number;
  price: number;
  priceChange24h: number;
  volume24h: number;
  holders: number;
}
```

### StakingInfo
```typescript
interface StakingInfo {
  stakedAmount: number;
  rewards: number;
  apy: number;
  lockPeriod: number;
  unlockTime: number;
}
```

### Transaction
```typescript
interface Transaction {
  id: string;
  type: 'transfer' | 'stake' | 'unstake' | 'claim';
  amount: number;
  token: 'AIZC' | 'AIT';
  from: string;
  to: string;
  timestamp: number;
  status: 'pending' | 'success' | 'failed';
}
```

## API 接口

### GET /api/v1/token-economy/stats
获取代币经济统计数据

**响应**:
```json
{
  "code": 0,
  "data": {
    "aizc": {
      "price": 1.25,
      "priceChange24h": 5.2,
      "marketCap": 125000000,
      "volume24h": 2500000
    },
    "ait": {
      "price": 0.08,
      "priceChange24h": -2.1,
      "marketCap": 80000000,
      "volume24h": 1200000
    }
  }
}
```

### GET /api/v1/token-economy/tokens
获取代币列表

### GET /api/v1/token-economy/staking
获取质押信息

### GET /api/v1/token-economy/transactions
获取交易历史

## 依赖关系

### 依赖模块
- `services/api/client.ts`: API 客户端
- `hooks/useWallet.ts`: 钱包连接
- `components/ui/*`: shadcn/ui 组件

### 被依赖模块
- `pages/TokenEconomyPage.tsx`: 页面路由
- `features/console/dashboard`: 控制台仪表盘

## 配置说明

```typescript
// config/constants.ts
const TOKEN_ECONOMY_CONFIG = {
  refreshInterval: 30000,    // 数据刷新间隔（毫秒）
  chartTimeRange: '7d',     // 默认图表时间范围
  tokens: ['AIZC', 'AIT'],  // 支持的代币
  stakingPools: [
    { id: 'aizc-30d', name: 'AIZC 30天', apy: 12.5 },
    { id: 'aizc-90d', name: 'AIZC 90天', apy: 18.2 },
    { id: 'ait-30d', name: 'AIT 30天', apy: 8.5 },
  ],
};
```

## 使用示例

### 查看代币经济概览
```typescript
import { TokenEconomyPage } from '@/features/token-economy';

function App() {
  return <TokenEconomyPage />;
}
```

### 获取代币统计数据
```typescript
import { useTokenStats } from './hooks/useTokenStats';

function TokenCard({ tokenId }: { tokenId: string }) {
  const { data: stats, isLoading } = useTokenStats(tokenId);

  if (isLoading) return <Skeleton />;

  return (
    <Card>
      <CardHeader>
        <CardTitle>{tokenId}</CardTitle>
        <CardDescription>${stats?.price}</CardDescription>
      </CardHeader>
    </Card>
  );
}
```

### 计算质押收益
```typescript
import { calculateStakingRewards } from './utils/calculations';

const rewards = calculateStakingRewards({
  amount: 1000,
  apy: 12.5,
  days: 30,
});
```

## 性能优化

1. **数据缓存**: 使用 TanStack Query 缓存 API 响应
2. **自动刷新**: 30秒间隔自动刷新数据
3. **懒加载**: 图表组件按需加载
4. **虚拟滚动**: 长交易列表使用虚拟滚动

## 安全考虑

1. **价格数据验证**: 验证 API 返回的价格数据合理性
2. **交易确认**: 重要操作需要用户二次确认
3. **错误处理**: 网络错误时显示友好提示

## 测试要点

- 价格变化显示正确（上涨绿色/下跌红色）
- 数据自动刷新正常工作
- 图表渲染性能
- 响应式布局适配

---

**最后更新**: 2026-03-30
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
