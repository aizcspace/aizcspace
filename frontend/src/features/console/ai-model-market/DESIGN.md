# AI模型市场页面设计文档

## 页面架构

```
AI Model Market Page
├── Header（页面头部）
│   ├── 标题和描述
│   ├── 统计信息（在线模型数、活跃Providers等）
│   └── 操作按钮（刷新、添加Provider）
├── Tab导航
│   ├── 模型市场（核心功能）
│   ├── 我的Providers（用户自己的Provider配置）
│   ├── 我的Keys（API Key管理）
│   └── 矿工中心（矿工配置面板）
├── 内容区域
│   ├── 模型列表（网格/列表视图）
│   ├── Provider管理面板
│   ├── Key管理面板
│   └── 矿工配置表单
└── 侧边栏（可选）
    ├── 价格筛选
    ├── Provider筛选
    └── 模型类型筛选
```

## 核心功能模块

### 1. 模型市场（默认Tab）
**功能：**
- 展示所有可用模型（从Bifrost获取）
- 模型卡片：名称、提供商、价格、延迟、状态
- 搜索和筛选（按提供商、类型、价格区间）
- 排序（价格、延迟、热度）
- 收藏/使用模型按钮

**数据流：**
```
用户打开页面 → 调用 Bifrost /v1/models → 获取模型列表 → 合并价格数据 → 渲染模型卡片
```

### 2. 我的Providers
**功能：**
- 列出用户配置的所有Providers
- 添加新Provider（表单）
- 编辑Provider配置
- 删除Provider
- 查看Provider状态（在线/离线）

**Provider类型：**
- 平台保底Provider（官方API，用户不可编辑）
- 用户自定义Provider（基于OpenAI协议的第三方API）
- 矿工Provider（其他矿工提供的API）

### 3. 我的Keys
**功能：**
- 创建新的API Key
- 查看/复制现有Key
- 设置Key的权限（允许访问的模型）
- 删除Key
- 查看Key使用统计

**Key类型：**
- 平台Key（使用平台提供的API）
- 自定义Key（用户使用自己的API Key）

### 4. 矿工中心
**功能：**
- 矿工API配置表单
- 提交自己的API端点
- 配置支持的模型列表
- 设置负载均衡权重
- 查看收益统计

## 数据模型

### Bifrost模型数据
```typescript
interface BifrostModel {
  id: string;           // 格式: "provider/model-name"
  created: number;
  owned_by: string;
}
```

### Provider配置
```typescript
interface ProviderConfig {
  name: string;                    // Provider名称
  type: 'official' | 'custom' | 'miner';  // 类型
  baseUrl: string;                 // API基础地址
  keys: ProviderKey[];             // API Keys
  status: 'active' | 'inactive' | 'error';
  models: string[];                // 支持的模型
  weight: number;                  // 负载均衡权重
  isDefault?: boolean;             // 是否平台保底
}
```

### 用户Key
```typescript
interface UserKey {
  id: string;
  name: string;
  key: string;           // 加密存储，只显示前几位
  provider: string;      // 关联的Provider
  allowedModels: string[];
  usage: {
    totalRequests: number;
    totalTokens: number;
  };
  createdAt: Date;
}
```

### 矿工配置
```typescript
interface MinerConfig {
  name: string;
  endpoint: string;
  apiKey: string;
  models: MinerModel[];
  weight: number;
  enabled: boolean;
}

interface MinerModel {
  name: string;
  description: string;
  price: number;         // 每1K tokens价格
}
```

## UI设计规范

### 颜色主题
- 背景：深色主题（slate-950）
- 主色调：蓝色渐变（blue-500 to purple-600）
- 成功：绿色（emerald-500）
- 警告：橙色（amber-500）
- 错误：红色（red-500）

### 卡片设计
- 玻璃态效果（backdrop-blur）
- 圆角（rounded-2xl）
- 悬浮效果（hover:border-white/20）
- 渐变边框

### 动画
- 页面进入：FadeIn + slideUp
- 卡片悬浮：scale + glow
- Tab切换：平滑过渡
- 数据加载：Skeleton加载态

## API接口

### 模型相关
- `GET /v1/models` - 获取所有模型
- `GET /api/providers` - 获取Providers列表

### Provider管理
- `POST /api/providers` - 添加Provider
- `PUT /api/providers/:name` - 更新Provider
- `DELETE /api/providers/:name` - 删除Provider

### Key管理（需要后端支持）
- `POST /api/keys` - 创建Key
- `GET /api/keys` - 获取Key列表
- `DELETE /api/keys/:id` - 删除Key

## 路由结构

```
/console/ai-model-market
├── /                    → 模型市场主页
├── /model/:id           → 模型详情页
├── /providers           → Provider管理
├── /keys                → Key管理
└── /miner               → 矿工中心
```

## 交互流程

### 用户首次使用
1. 进入AI模型市场 → 看到模型列表
2. 点击"添加Provider" → 填写API信息
3. 创建自己的API Key → 开始使用模型

### 矿工接入流程
1. 进入矿工中心Tab
2. 填写API端点和Key
3. 配置支持模型列表
4. 提交审核
5. 其他用户可以看到矿工的模型

### 模型使用流程
1. 浏览模型列表
2. 点击"使用此模型"
3. 选择使用哪个Provider（平台/自定义/矿工）
4. 系统自动路由到最优Provider
