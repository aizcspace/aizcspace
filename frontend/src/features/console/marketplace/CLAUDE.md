# Console - Marketplace（统一资源市场前端）

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **GitHub Marketplace**: `../../../references/github-marketplace/`
  - 核心文件: `app/marketplace/` - 市场页面
  - 核心文件: `app/marketplace/search/` - 搜索功能
  - 用途: 资源市场设计、搜索和筛选、评价系统

- **VS Code Marketplace**: `../../../references/vscode-marketplace/`
  - 核心文件: `src/vs/workbench/contrib/extensions/` - 扩展市场
  - 核心文件: `src/vs/workbench/contrib/extensions/browser/extensionsViews.ts` - 扩展视图
  - 用途: 扩展浏览、安装流程、评分系统

- **npm Registry UI**: `../../../references/npm-registry/`
  - 核心文件: `components/package/` - 包详情页
  - 核心文件: `components/search/` - 搜索组件
  - 用途: 包搜索、版本管理、依赖展示

### 辅助参考
- **TanStack Query**: `../../../references/query/`
  - 核心文件: `packages/react-query/src/` - 数据查询
  - 用途: 资源列表查询、缓存管理

- **Algolia Search**: `../../../references/algolia/`
  - 核心文件: `packages/react-instantsearch/` - 即时搜索
  - 用途: 全文搜索、实时筛选、分面搜索

- **shadcn/ui**: `../../../references/ui/`
  - 核心文件: `apps/www/registry/default/ui/` - UI 组件
  - 用途: Card、Dialog、Badge 等组件

### 架构对比

**GitHub Marketplace 架构**:
```
GitHub Marketplace:
├── Browse (浏览)
│   ├── Categories (分类)
│   ├── Featured (精选)
│   ├── Trending (热门)
│   └── New (最新)
├── Search (搜索)
│   ├── Full-text Search (全文搜索)
│   ├── Filters (筛选器)
│   │   ├── Category (分类)
│   │   ├── Price (价格)
│   │   └── Verified (已验证)
│   └── Sort (排序)
├── Detail Page (详情页)
│   ├── Overview (概览)
│   ├── Pricing (定价)
│   ├── Reviews (评价)
│   ├── Installation (安装)
│   └── Support (支持)
└── Purchase Flow (购买流程)
    ├── Add to Cart (加入购物车)
    ├── Checkout (结账)
    └── Install (安装)
```

**VS Code Marketplace 架构**:
```
VS Code Marketplace:
├── Extension List (扩展列表)
│   ├── Popular (热门)
│   ├── Trending (趋势)
│   ├── Recently Added (最近添加)
│   └── Most Downloaded (最多下载)
├── Extension Detail (扩展详情)
│   ├── README (说明文档)
│   ├── Changelog (更新日志)
│   ├── Dependencies (依赖)
│   ├── Ratings & Reviews (评分评价)
│   └── Version History (版本历史)
├── Search & Filter (搜索筛选)
│   ├── Keyword Search (关键词搜索)
│   ├── Category Filter (分类筛选)
│   ├── Tag Filter (标签筛选)
│   └── Sort Options (排序选项)
└── Install Flow (安装流程)
    ├── One-click Install (一键安装)
    ├── Auto Update (自动更新)
    └── Dependency Resolution (依赖解析)
```

**GAAS Marketplace 适配**:
```
GAAS Marketplace:
├── Multi-type Resources - 参考 GitHub Marketplace
│   ├── Recipe Market (工作流市场)
│   ├── MCP Market (MCP 服务器市场)
│   ├── API Market (API 市场)
│   ├── Skill Market (技能市场)
│   └── CLI Market (CLI 工具市场)
├── Unified Browse - 参考 VS Code Marketplace
│   ├── Category Navigation (分类导航)
│   ├── Featured Section (精选区域)
│   ├── Trending Section (热门区域)
│   └── Recommended Section (推荐区域)
├── Advanced Search - 参考 Algolia + GitHub
│   ├── Full-text Search (全文搜索)
│   ├── Faceted Filters (分面筛选)
│   │   ├── Resource Type (资源类型)
│   │   ├── Price Range (价格范围)
│   │   ├── Rating (评分)
│   │   └── Tags (标签)
│   ├── Sort Options (排序选项)
│   │   ├── Relevance (相关性)
│   │   ├── Downloads (下载量)
│   │   ├── Rating (评分)
│   │   ├── Price (价格)
│   │   └── Date (日期)
│   └── Search History (搜索历史)
├── Resource Detail - 参考 npm + VS Code
│   ├── Overview Tab (概览)
│   ├── Documentation Tab (文档)
│   ├── Versions Tab (版本)
│   ├── Reviews Tab (评价)
│   └── Dependencies Tab (依赖)
├── AIZC Payment - GAAS 特有
│   ├── Balance Check (余额检查)
│   ├── Purchase Confirmation (购买确认)
│   ├── Transaction Record (交易记录)
│   └── Auto Revenue Split (自动分账)
├── Review System - 参考 GitHub + VS Code
│   ├── Star Rating (星级评分)
│   ├── Written Review (文字评价)
│   ├── Helpful Votes (有用投票)
│   └── Developer Response (开发者回复)
└── My Resources - GAAS 特有
    ├── Purchased (已购买)
    ├── Installed (已安装)
    ├── Updates Available (可更新)
    └── Usage Stats (使用统计)
```

### 代码示例

参考 `github-marketplace/app/marketplace/page.tsx:50-150`:
```tsx
// 市场首页（参考 GitHub Marketplace）
// pages/MarketplaceDashboard.tsx
import { useQuery } from '@tanstack/react-query';
import { marketplaceApi } from '../api/marketplaceApi';

export function MarketplaceDashboard() {
  // 参考 TanStack Query 并行查询
  const { data: featured } = useQuery({
    queryKey: ['marketplace', 'featured'],
    queryFn: () => marketplaceApi.getFeatured(),
  });

  const { data: trending } = useQuery({
    queryKey: ['marketplace', 'trending'],
    queryFn: () => marketplaceApi.getTrending(),
  });

  const { data: categories } = useQuery({
    queryKey: ['marketplace', 'categories'],
    queryFn: () => marketplaceApi.getCategories(),
  });

  return (
    <div className="space-y-8">
      {/* 分类导航（参考 GitHub Marketplace Categories）*/}
      <div className="grid grid-cols-5 gap-4">
        {categories?.map(cat => (
          <CategoryCard
            key={cat.id}
            category={cat}
            icon={cat.icon}
            count={cat.resourceCount}
          />
        ))}
      </div>

      {/* 精选资源（参考 GitHub Marketplace Featured）*/}
      <section>
        <h2 className="text-2xl font-bold mb-4">精选资源</h2>
        <div className="grid grid-cols-4 gap-4">
          {featured?.map(resource => (
            <ResourceCard key={resource.id} resource={resource} />
          ))}
        </div>
      </section>

      {/* 热门资源（参考 GitHub Marketplace Trending）*/}
      <section>
        <h2 className="text-2xl font-bold mb-4">热门资源</h2>
        <div className="grid grid-cols-4 gap-4">
          {trending?.map(resource => (
            <ResourceCard key={resource.id} resource={resource} />
          ))}
        </div>
      </section>
    </div>
  );
}
```

参考 `vscode-marketplace/src/vs/workbench/contrib/extensions/browser/extensionsViews.ts:200-300`:
```tsx
// 资源卡片（参考 VS Code Extension Card）
// components/ResourceCard.tsx
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { StarIcon, DownloadIcon } from 'lucide-react';

interface ResourceCardProps {
  resource: Resource;
}

export function ResourceCard({ resource }: ResourceCardProps) {
  return (
    <Card className="hover:shadow-lg transition-shadow cursor-pointer">
      <CardHeader>
        {/* 参考 VS Code Extension Icon */}
        <img
          src={resource.icon}
          alt={resource.name}
          className="w-12 h-12 rounded"
        />
        <CardTitle className="line-clamp-1">{resource.name}</CardTitle>
        <CardDescription className="line-clamp-2">
          {resource.description}
        </CardDescription>
      </CardHeader>
      <CardContent>
        {/* 参考 VS Code Extension Rating */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-1">
            <StarIcon className="w-4 h-4 fill-yellow-400 text-yellow-400" />
            <span className="font-medium">{resource.rating.toFixed(1)}</span>
            <span className="text-sm text-muted-foreground">
              ({resource.reviews})
            </span>
          </div>
          {/* 参考 GitHub Marketplace Badge */}
          <Badge variant="secondary">{resource.type}</Badge>
        </div>

        {/* 参考 npm Registry Downloads */}
        <div className="mt-2 flex items-center justify-between">
          <span className="text-lg font-bold">
            {resource.price === 0 ? '免费' : `${resource.price} AIZC`}
          </span>
          <div className="flex items-center gap-1 text-sm text-muted-foreground">
            <DownloadIcon className="w-4 h-4" />
            <span>{formatNumber(resource.downloads)}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
```

参考 `algolia/packages/react-instantsearch/src/components/SearchBox.tsx:50-150`:
```tsx
// 搜索和筛选（参考 Algolia InstantSearch）
// components/SearchBar.tsx
import { useState, useCallback } from 'react';
import { useDebounce } from '@/hooks/useDebounce';
import { Input } from '@/components/ui/input';
import { SearchIcon } from 'lucide-react';

export function SearchBar({ onSearch }: { onSearch: (query: string) => void }) {
  const [query, setQuery] = useState('');

  // 参考 Algolia 防抖搜索
  const debouncedQuery = useDebounce(query, 300);

  // 参考 Algolia onSearch 回调
  useCallback(() => {
    if (debouncedQuery) {
      onSearch(debouncedQuery);
    }
  }, [debouncedQuery, onSearch]);

  return (
    <div className="relative">
      <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
      <Input
        type="search"
        placeholder="搜索 Recipe、MCP、API、Skill、CLI..."
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        className="pl-10"
      />
    </div>
  );
}
```

参考 `github-marketplace/app/marketplace/[slug]/page.tsx:100-200`:
```tsx
// 购买对话框（参考 GitHub Marketplace Purchase Flow）
// components/PurchaseDialog.tsx
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { usePurchase } from '../hooks/usePurchase';
import { useTokenBalance } from '../../token-economy/hooks/useTokenBalance';

export function PurchaseDialog({ resource, open, onOpenChange }: PurchaseDialogProps) {
  const { purchase, isPurchasing } = usePurchase();
  const { balance } = useTokenBalance();

  const handlePurchase = async () => {
    // 参考 GitHub Marketplace 余额检查
    if (balance.aizc.available < resource.price) {
      toast.error('AIZC 余额不足');
      return;
    }

    try {
      // 参考 GitHub Marketplace 购买流程
      await purchase(resource.id);
      toast.success('购买成功！');
      onOpenChange(false);
    } catch (error) {
      toast.error('购买失败：' + error.message);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>购买确认</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          {/* 参考 GitHub Marketplace 资源信息展示 */}
          <div className="flex items-center gap-4">
            <img src={resource.icon} className="w-16 h-16 rounded" />
            <div>
              <div className="font-bold">{resource.name}</div>
              <div className="text-sm text-muted-foreground">{resource.type}</div>
            </div>
          </div>

          <Separator />

          {/* 参考 GitHub Marketplace 价格明细 */}
          <div className="space-y-2">
            <div className="flex justify-between">
              <span>价格:</span>
              <span className="font-bold">{resource.price} AIZC</span>
            </div>
            <div className="flex justify-between">
              <span>当前余额:</span>
              <span>{balance.aizc.available.toFixed(4)} AIZC</span>
            </div>
            <div className="flex justify-between">
              <span>购买后余额:</span>
              <span>{(balance.aizc.available - resource.price).toFixed(4)} AIZC</span>
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={handlePurchase} disabled={isPurchasing}>
            {isPurchasing ? '购买中...' : '确认购买'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

参考 `query/packages/react-query/src/useMutation.ts:100-200`:
```tsx
// 购买 Hook（参考 TanStack Query Mutation）
// hooks/usePurchase.ts
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { marketplaceApi } from '../api/marketplaceApi';

export function usePurchase() {
  const queryClient = useQueryClient();

  // 参考 TanStack Query useMutation
  const purchaseMutation = useMutation({
    mutationFn: marketplaceApi.purchaseResource,
    // 参考 TanStack Query onSuccess
    onSuccess: () => {
      // 失效相关缓存
      queryClient.invalidateQueries({ queryKey: ['marketplace', 'my-resources'] });
      queryClient.invalidateQueries({ queryKey: ['token', 'balance'] });
      queryClient.invalidateQueries({ queryKey: ['token', 'transactions'] });
    },
    // 参考 TanStack Query onError
    onError: (error) => {
      console.error('Purchase failed:', error);
    },
  });

  return {
    purchase: purchaseMutation.mutateAsync,
    isPurchasing: purchaseMutation.isPending,
  };
}
```

### 核心创新

**相比标准应用市场的扩展**:
1. **五合一市场**: Recipe/MCP/API/Skill/CLI 五大资源类型统一管理
2. **AIZC 支付**: 使用平台代币 AIZC 统一支付，无需多种支付方式
3. **自动分账**: 开发者获得 90% 收益，平台 10% 手续费，自动结算
4. **智能推荐**: AI 驱动的个性化推荐，基于用户行为和偏好
5. **版本管理**: 语义化版本控制，自动更新通知
6. **依赖解析**: 自动检测和安装依赖资源
7. **使用统计**: 实时统计资源使用情况，帮助开发者优化
8. **安全审核**: 代码扫描 + 人工审核，确保资源安全可靠

## 模块概述

统一资源市场前端提供 Recipe、MCP、API、Skill、CLI 五大市场的统一浏览、搜索、购买和管理界面。

**核心功能**:
- 🛒 资源浏览和搜索
- 💰 AIZC 支付购买
- ⭐ 评价和评分
- 📦 已购资源管理
- 🔍 智能推荐

## 目录结构

```
console/marketplace/
├── pages/
│   ├── MarketplaceDashboard.tsx  # 市场首页
│   ├── ResourceList.tsx          # 资源列表
│   ├── ResourceDetail.tsx        # 资源详情
│   ├── MyResources.tsx           # 我的资源
│   └── PublishResource.tsx       # 发布资源
├── components/
│   ├── ResourceCard.tsx          # 资源卡片
│   ├── SearchBar.tsx             # 搜索栏
│   ├── FilterPanel.tsx           # 筛选面板
│   ├── PurchaseDialog.tsx        # 购买对话框
│   ├── ReviewForm.tsx            # 评价表单
│   └── RecommendSection.tsx      # 推荐区域
├── hooks/
│   ├── useResources.ts           # 资源 Hook
│   ├── usePurchase.ts            # 购买 Hook
│   └── useReviews.ts             # 评价 Hook
├── api/
│   └── marketplaceApi.ts         # 市场 API
└── types/
    └── marketplace.types.ts      # 类型定义
```

## 核心组件

### 1. 市场首页

```tsx
export function MarketplaceDashboard() {
  const { featured, trending, categories } = useMarketplaceData();

  return (
    <div className="space-y-8">
      {/* 分类导航 */}
      <div className="grid grid-cols-5 gap-4">
        {categories.map(cat => (
          <CategoryCard key={cat.id} category={cat} />
        ))}
      </div>

      {/* 精选资源 */}
      <section>
        <h2 className="text-2xl font-bold mb-4">精选资源</h2>
        <div className="grid grid-cols-4 gap-4">
          {featured.map(resource => (
            <ResourceCard key={resource.id} resource={resource} />
          ))}
        </div>
      </section>

      {/* 热门资源 */}
      <section>
        <h2 className="text-2xl font-bold mb-4">热门资源</h2>
        <div className="grid grid-cols-4 gap-4">
          {trending.map(resource => (
            <ResourceCard key={resource.id} resource={resource} />
          ))}
        </div>
      </section>
    </div>
  );
}
```

### 2. 资源卡片

```tsx
export function ResourceCard({ resource }: { resource: Resource }) {
  return (
    <Card className="hover:shadow-lg transition-shadow cursor-pointer">
      <CardHeader>
        <img src={resource.icon} alt={resource.name} className="w-12 h-12" />
        <CardTitle>{resource.name}</CardTitle>
        <CardDescription>{resource.description}</CardDescription>
      </CardHeader>
      <CardContent>
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-1">
            <StarIcon className="w-4 h-4 fill-yellow-400" />
            <span>{resource.rating.toFixed(1)}</span>
            <span className="text-muted-foreground">({resource.reviews})</span>
          </div>
          <Badge>{resource.type}</Badge>
        </div>
        <div className="mt-2 flex items-center justify-between">
          <span className="text-lg font-bold">
            {resource.price === 0 ? '免费' : `${resource.price} AIZC`}
          </span>
          <span className="text-sm text-muted-foreground">
            {resource.downloads} 下载
          </span>
        </div>
      </CardContent>
    </Card>
  );
}
```

### 3. 购买对话框

```tsx
export function PurchaseDialog({ resource, open, onOpenChange }: PurchaseDialogProps) {
  const { purchase, isPurchasing } = usePurchase();
  const { balance } = useTokenBalance();

  const handlePurchase = async () => {
    if (balance.aizc.available < resource.price) {
      toast.error('AIZC 余额不足');
      return;
    }

    try {
      await purchase(resource.id);
      toast.success('购买成功！');
      onOpenChange(false);
    } catch (error) {
      toast.error('购买失败：' + error.message);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>购买确认</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          <div className="flex items-center gap-4">
            <img src={resource.icon} className="w-16 h-16" />
            <div>
              <div className="font-bold">{resource.name}</div>
              <div className="text-sm text-muted-foreground">{resource.type}</div>
            </div>
          </div>

          <Separator />

          <div className="space-y-2">
            <div className="flex justify-between">
              <span>价格:</span>
              <span className="font-bold">{resource.price} AIZC</span>
            </div>
            <div className="flex justify-between">
              <span>当前余额:</span>
              <span>{balance.aizc.available.toFixed(4)} AIZC</span>
            </div>
            <div className="flex justify-between">
              <span>购买后余额:</span>
              <span>{(balance.aizc.available - resource.price).toFixed(4)} AIZC</span>
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={handlePurchase} disabled={isPurchasing}>
            {isPurchasing ? '购买中...' : '确认购买'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

## API 服务

```typescript
export const marketplaceApi = {
  // 获取资源列表
  getResources: async (params: ResourceQueryParams) => {
    const response = await apiClient.get('/api/v1/marketplace/resources', { params });
    return response.data;
  },

  // 获取资源详情
  getResource: async (id: string) => {
    const response = await apiClient.get(`/api/v1/marketplace/resources/${id}`);
    return response.data;
  },

  // 购买资源
  purchaseResource: async (id: string) => {
    const response = await apiClient.post(`/api/v1/marketplace/resources/${id}/purchase`);
    return response.data;
  },

  // 搜索资源
  searchResources: async (query: string) => {
    const response = await apiClient.get('/api/v1/marketplace/search', { params: { query } });
    return response.data;
  },

  // 获取推荐
  getRecommendations: async () => {
    const response = await apiClient.get('/api/v1/marketplace/recommend');
    return response.data;
  },
};
```

## 类型定义

```typescript
export interface Resource {
  id: string;
  type: 'recipe' | 'mcp' | 'api' | 'skill' | 'cli';
  name: string;
  slug: string;
  description: string;
  icon: string;
  screenshots: string[];
  author: {
    id: string;
    name: string;
    avatar: string;
  };
  version: string;
  category: string;
  tags: string[];
  price: number;
  priceModel: 'free' | 'one_time' | 'subscription';
  downloads: number;
  activeUsers: number;
  rating: number;
  reviews: number;
  status: 'approved' | 'pending' | 'rejected';
  createdAt: string;
  updatedAt: string;
}
```

## 开发要点

1. **搜索优化**
   - 防抖搜索
   - 搜索历史
   - 热门搜索

2. **支付流程**
   - 余额检查
   - 二次确认
   - 购买记录

3. **用户体验**
   - 加载骨架屏
   - 无限滚动
   - 图片懒加载

## 相关文档

- [后端 Marketplace 模块](../../../backend/internal/marketplace/CLAUDE.md)
- [代币经济前端](../token-economy/CLAUDE.md)
