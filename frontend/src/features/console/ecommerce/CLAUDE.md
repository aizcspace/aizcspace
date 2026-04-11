# Ecommerce Workbench - 电商工作台

> 版本: v1.0 | 更新: 2026-03-31 | 状态: ✅ 已完成

## 模块概述

电商工作台是 GAAS 平台的电商管理和 AI 辅助运营模块，提供：
- 🏪 店铺管理
- 📦 商品管理
- 🛒 订单管理
- 📊 数据分析
- 🎨 营销工具
- 🤖 AI 运营助手

## 目录结构

```
ecommerce/
├── CLAUDE.md                   # 模块文档
├── COMPONENTS.md               # 组件文档
├── EcommerceWorkbenchPage.tsx  # 主工作台页面
├── EcommercePageExample.tsx    # 页面示例
├── routes.tsx                  # 路由配置
├── index.ts / index.tsx        # 模块导出
├── services/                   # API 服务
├── components/                 # 组件目录
│   ├── EcommerceWorkbench.tsx  # 工作台组件
│   ├── analytics/              # 数据分析组件
│   ├── banner/                 # 横幅组件
│   ├── cart/                   # 购物车组件
│   ├── marketing/              # 营销组件
│   ├── navigation/             # 导航组件
│   ├── orders/                 # 订单组件
│   ├── payment/                # 支付组件
│   ├── products/               # 商品组件
│   ├── seo/                    # SEO 组件
│   └── store/                  # 店铺组件
├── hooks/                      # 自定义 Hooks
├── stores/                     # 状态管理
├── settings/                   # 设置页面
├── types/                      # TypeScript 类型
└── utils/                      # 工具函数
```

## 功能模块

### 1. 店铺管理 (store)

**功能**:
- 店铺信息设置
- 店铺装修
- 主题切换
- 域名配置
- 营业时间设置

### 2. 商品管理 (products)

**功能**:
- 商品列表
- 商品发布/编辑
- 商品分类
- 库存管理
- 价格管理
- 商品导入/导出
- AI 商品描述生成

### 3. 订单管理 (orders)

**功能**:
- 订单列表
- 订单详情
- 订单状态管理
- 发货管理
- 退款/售后
- 物流跟踪

### 4. 购物车 (cart)

**功能**:
- 购物车列表
- 商品选择
- 优惠计算
- 库存检查

### 5. 支付管理 (payment)

**功能**:
- 支付方式配置
- 支付流水
- 对账单
- 退款处理

### 6. 营销工具 (marketing)

**功能**:
- 优惠券管理
- 满减活动
- 秒杀活动
- 拼团活动
- 会员积分
- 营销数据分析

### 7. 横幅管理 (banner)

**功能**:
- 轮播图管理
- 广告位管理
- 弹窗管理

### 8. 导航管理 (navigation)

**功能**:
- 菜单配置
- 分类导航
- 快捷入口

### 9. SEO 优化 (seo)

**功能**:
- 页面 SEO 设置
- 关键词优化
- Sitemap 生成
- 搜索引擎提交

### 10. 数据分析 (analytics)

**功能**:
- 销售报表
- 流量分析
- 转化漏斗
- 用户画像
- 商品分析

## 核心组件

### EcommerceWorkbench

主工作台组件，整合所有功能模块：
- 左侧边栏（AI Agents、工作流、知识库）
- 中间区域（聊天、代码编辑器、浏览器预览）
- 右侧边栏（团队、资源、数据）

### 功能组件

| 组件 | 路径 | 功能 |
|------|------|------|
| ProductList | products/ | 商品列表 |
| ProductEdit | products/ | 商品编辑 |
| OrderList | orders/ | 订单列表 |
| OrderDetail | orders/ | 订单详情 |
| MarketingDashboard | marketing/ | 营销仪表板 |
| AnalyticsDashboard | analytics/ | 数据分析 |
| StoreSettings | store/ | 店铺设置 |

## 路由配置

```typescript
// routes.tsx
export const ecommerceRoutes: RouteObject[] = [
  {
    path: 'ecommerce',
    element: <EcommerceWorkbenchPage />,
  },
];
```

## 页面结构

```
EcommerceWorkbenchPage
├── 顶部导航
│   ├── 店铺切换
│   ├── 快捷操作
│   └── 用户头像
├── 左侧边栏
│   ├── AI Agents
│   ├── 工作流
│   └── 知识库
├── 中间区域（根据模式切换）
│   ├── 聊天模式 - AI 对话界面
│   ├── 代码模式 - 代码编辑器
│   ├── 浏览模式 - 店铺预览
│   ├── 设置模式 - 系统设置
│   └── 完整模式 - 全功能工作台
└── 右侧边栏
    ├── 团队成员
    ├── 资源列表
    └── 数据统计
```

## 工作流

预置电商工作流：
1. **商品上架流程** - 创建商品 → 设置价格 → 上传图片 → 发布
2. **订单处理流程** - 接收订单 → 确认库存 → 发货 → 完成
3. **营销活动流程** - 创建活动 → 设置规则 → 推广 → 分析
4. **客服流程** - 接收咨询 → AI 回复 → 人工介入 → 解决

## AI 功能

### AI Agents
- **商品助手** - 生成商品标题、描述、标签
- **营销助手** - 生成营销文案、活动方案
- **客服助手** - 自动回复、智能推荐
- **数据分析师** - 销售分析、趋势预测

### AI 能力
- 自然语言生成
- 图像生成（商品图、Banner）
- 数据分析与预测
- 智能推荐

## 依赖组件

### shadcn/ui 组件
- Button, Input, Avatar, Badge
- Card, Dialog, DropdownMenu
- Switch, Tabs, Table
- Select, Textarea

### 第三方库
- `framer-motion` - 动画效果
- `lucide-react` - 图标库
- `@tanstack/react-query` - 数据获取
- `recharts` - 数据图表

## 开发规范

### 组件结构
```typescript
// 使用函数式组件 + TypeScript
interface ComponentProps {
  // Props 定义
}

export function ComponentName({ prop1, prop2 }: ComponentProps) {
  // 组件实现
}
```

### 状态管理
- 使用 Zustand 管理全局状态（店铺、购物车）
- 使用 React Query 管理服务端状态
- 使用 useState 管理局部 UI 状态

### 性能优化
- 使用 React.memo 优化列表渲染
- 使用 useMemo 缓存计算结果
- 图片使用懒加载

**最后更新**: 2026-03-31
