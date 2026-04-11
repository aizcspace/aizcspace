# Console Routes - 控制台路由配置

> 版本: v1.0 | 更新: 2026-03-31 | 状态: ✅ 已完成

## 路由配置

统一路由文件: `routes.tsx`

### 结构

```typescript
consoleRoutes: RouteObject[]
├── /console
│   ├── /dashboard           # 仪表盘
│   ├── /financial/*         # 金融工作台
│   ├── /video/*             # 视频工作台
│   ├── /ecommerce/*         # 电商工作台
│   ├── /dev/*               # 开发工作台
│   ├── /ai-models/*         # AI 模型市场
│   ├── /api-market/*        # API 市场
│   ├── /skill-market/*      # 技能市场
│   ├── /talent-market/*     # 人才市场
│   ├── /mcp-market/*        # MCP 市场
│   ├── /agent-market/*      # Agent 市场
│   ├── /wallet/*            # 钱包
│   ├── /bridge              # 跨链桥
│   ├── /token-economy/*     # 代币经济
│   ├── /investment/*        # 投资管理
│   ├── /miner/*             # 矿工中心
│   ├── /dex/*               # DEX 交易
│   ├── /launchpad/*         # Launchpad
│   ├── /workflows/*         # 工作流
│   ├── /knowledge/*         # 知识库
│   ├── /billing/*           # 计费
│   ├── /monitoring          # 监控
│   ├── /settings/*          # 设置
│   ├── /api-keys            # API 密钥
│   ├── /community/*         # 社区
│   ├── /forum/*             # 论坛
│   └── /notifications       # 通知
```

### 特性

1. **懒加载** - 所有页面使用 `React.lazy` 懒加载
2. **Suspense** - 统一加载状态
3. **通配符路由** - 工作台模块使用 `/*` 支持子路由

## 导航配置

导航配置在 `config/navigation.ts`

### 导航项结构

```typescript
interface NavItem {
  id: string;           // 唯一标识
  label: string;        // 显示名称
  path: string;         // 路由路径
  icon: string;         // 图标名称
  children?: NavItem[]; // 子菜单
}
```

### 导航分组

1. **仪表盘** - 首页概览
2. **工作台** - 金融/视频/电商/开发
3. **市场** - AI模型/API/技能/人才/MCP/Agent
4. **区块链** - 钱包/跨链/代币/投资/矿工/DEX/Launchpad
5. **工作流** - 可视化编排
6. **知识库** - RAG 知识管理
7. **社区** - 论坛和消息
8. **计费** - 费用管理
9. **设置** - 系统配置

## 子模块路由

各工作台模块独立维护自己的子路由：

- `financial/routes.tsx` - 金融工作台子路由
- `video/routes.tsx` - 视频工作台子路由
- `ecommerce/routes.tsx` - 电商工作台子路由

## 使用方式

在主路由中引入:

```typescript
import { consoleRoutes } from './features/console/routes';

const router = createBrowserRouter([
  ...consoleRoutes,
  // ...其他路由
]);
```

**最后更新**: 2026-03-31
