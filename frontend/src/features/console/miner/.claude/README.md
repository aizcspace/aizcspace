# 矿工控制台开发指南

## 📋 模块概述

矿工控制台是一个**多用户 AI 模型服务提供平台**，允许用户：
- 上传和管理 AI Provider API Keys
- 设置差异化定价策略（全局/模型/时间段三层折扣）
- 管理配额和自动限流
- 控制服务时间段
- 查看使用统计和日志
- 通过 AI 模型网关对外提供服务获取收益

**核心特点**：
- 🔐 多用户数据完全隔离（基于 Keycloak JWT）
- 🔌 深度集成 CLIProxyAPI 项目
- 📊 参考 cliproxyapi-management 前端设计
- 💰 灵活的三层定价体系

---

## 🏗️ 技术栈

### 前端
- **框架**: React 18 + TypeScript
- **UI 库**: shadcn/ui + Tailwind CSS
- **图表**: Chart.js (react-chartjs-2)
- **编辑器**: CodeMirror (YAML 配置编辑)
- **图标**: Lucide React
- **状态管理**: React Hooks + Context

### 后端对接
- **Gateway**: Node.js Express (backend/gateway/routes/miner/)
- **CLIProxyAPI**: Python FastAPI (外部项目)
- **认证**: Keycloak JWT

---

## 📁 目录结构

```
src/features/console/miner/
├── api/
│   ├── cliproxyApiClient.ts      # CLIProxyAPI 客户端（核心）
│   ├── cliproxyAdapter.ts        # API 适配器
│   └── minerConfigApi.ts         # 配置管理 API
├── components/
│   ├── MinerLayout.tsx           # 布局和导航
│   ├── MinerDashboard.tsx        # 仪表盘（概览）
│   ├── MinerConfigPage.tsx       # YAML 配置编辑器
│   ├── MinerLogsPage.tsx         # 日志查看器
│   ├── MinerSettingsPage.tsx     # 基础设置
│   ├── MinerAiProvidersPage.tsx  # Provider 管理
│   ├── MinerApiKeysPage.tsx      # API Keys 管理
│   ├── MinerPricingStrategyPage.tsx  # 定价策略
│   ├── MinerQuotaManagementPage.tsx  # 配额管理
│   ├── MinerTimeSlotControlPage.tsx  # 时间段控制
│   └── MinerUsageStatsPage.tsx   # 使用统计
└── .claude/
    ├── README.md                 # 本文件
    ├── API_INTEGRATION.md        # API 对接详细说明
    └── COMPONENT_GUIDE.md        # 组件开发指南
```

---

## 🔌 API 对接架构

### 数据流

```
前端组件
  ↓
cliproxyApiClient.ts (统一客户端)
  ↓
backend/gateway/routes/miner/index.js (代理层)
  ↓
CLIProxyAPI (Python FastAPI)
  ↓
数据库 / 配置文件
```

### 关键 API 方法

#### 用户管理
```typescript
// 获取/创建用户 API Token
const token = await getUserToken();

// 获取用户信息（配额、使用量）
const userInfo = await getUserInfo();
```

#### 使用统计
```typescript
// 获取使用统计（支持时间范围）
const stats = await getUsageStats({
  start_date: '2026-01-01',
  end_date: '2026-01-31'
});
```

#### 日志查询
```typescript
// 获取日志（支持分页和过滤）
const logs = await getLogs({
  page: 1,
  page_size: 50,
  level: 'error'
});
```

#### 配置管理
```typescript
// 获取 YAML 配置
const config = await getConfig();

// 更新配置
await updateConfig(yamlContent);
```

#### Provider 凭证
```typescript
// 保存 Provider 凭证
await saveCredentials({
  provider: 'openai',
  api_key: 'sk-...',
  base_url: 'https://api.openai.com/v1'
});
```

**详细 API 文档**: 参见 [API_INTEGRATION.md](./API_INTEGRATION.md)

---

## 🎨 组件开发规范

### 命名规范

#### 组件命名
- **格式**: `Miner<功能名>Page.tsx`
- **示例**: `MinerDashboard.tsx`, `MinerApiKeysPage.tsx`
- **原因**: 与 cliproxyapi-management 保持一致

#### API 方法命名
- **格式**: camelCase
- **示例**: `getUserToken()`, `getUsageStats()`

#### 类型定义
- **格式**: PascalCase + 描述性后缀
- **示例**: `UsageStats`, `LogEntry`, `PricingConfig`

### 组件结构模板

```typescript
import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { getUserInfo } from '../api/cliproxyApiClient';

export default function MinerExamplePage() {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      const result = await getUserInfo();
      setData(result);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  if (loading) return <div>加载中...</div>;
  if (error) return <div>错误: {error}</div>;

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>页面标题</CardTitle>
        </CardHeader>
        <CardContent>
          {/* 内容 */}
        </CardContent>
      </Card>
    </div>
  );
}
```

### 错误处理

```typescript
try {
  const result = await apiCall();
  // 成功处理
} catch (error) {
  console.error('API 调用失败:', error);

  // 用户友好的错误提示
  if (error.response?.status === 401) {
    setError('认证失败，请重新登录');
  } else if (error.response?.status === 403) {
    setError('权限不足');
  } else {
    setError('操作失败，请稍后重试');
  }
}
```

---

## 🔐 多用户架构

### 数据隔离

每个用户的数据完全隔离：
- API Keys 独立存储
- 配额独立计算
- 日志独立查询
- 配置独立管理

### 认证机制

```typescript
// JWT Token 从 Keycloak 获取
const token = localStorage.getItem('keycloak_token');

// 所有 API 请求自动携带 Token
axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
```

### Channel 标签格式

```
user_<uuid>_<provider>

示例:
user_123e4567-e89b-12d3-a456-426614174000_openai
user_123e4567-e89b-12d3-a456-426614174000_anthropic
```

---

## 💰 定价策略系统

### 三层定价体系

#### 层级 1: 全局折扣率
- 所有模型的默认折扣率
- 范围: 0.1 - 1.0 (如 0.8 = 8折)

#### 层级 2: 按模型折扣率
- 每个模型可单独设置折扣率
- 支持批量设置
- 实时预览最终价格

#### 层级 3: 按时间段折扣率
- 每个时间段（4小时）可设置不同折扣率
- 实现差异化定价（如夜间更便宜）

### 价格计算公式

```
最终价格 = 官方价格 × 模型折扣率 × 时间段折扣率
```

**示例**:
```
官方价格: $0.01/1M tokens
模型折扣率: 0.8 (8折)
时间段折扣率: 0.6 (深夜6折)
最终价格: $0.01 × 0.8 × 0.6 = $0.0048/1M tokens
```

---

## 📊 配额管理

### 自动限流机制

- **配额充足 (<70%)**: 正常提供服务
- **配额较高 (70-90%)**: 发送告警通知
- **配额耗尽 (≥90%)**: 自动停止服务

### 配额监控

```typescript
const quotaPercentage = (used / total) * 100;

if (quotaPercentage >= 90) {
  // 自动停止服务
  await stopService();
} else if (quotaPercentage >= 70) {
  // 发送告警
  sendAlert('配额即将耗尽');
}
```

---

## 🧪 测试

### 运行测试

```bash
# 类型检查
npm run type-check

# 单元测试
npm run test

# E2E 测试
npm run test:e2e
```

### 测试要点

1. **API 对接测试**: 确保所有 API 调用正常
2. **多用户隔离测试**: 验证数据隔离
3. **定价计算测试**: 验证价格计算准确性
4. **配额限流测试**: 验证自动限流逻辑

---

## 📚 参考文档

### 项目文档
- [MINER_CONSOLE_COMPLETE_SUMMARY.md](../../../../MINER_CONSOLE_COMPLETE_SUMMARY.md) - 完整功能总结
- [MINER_CLIPROXYAPI_INTEGRATION_COMPLETE.md](../../../../MINER_CLIPROXYAPI_INTEGRATION_COMPLETE.md) - API 集成说明
- [MINER_MULTIUSER_ARCHITECTURE.md](../../../../MINER_MULTIUSER_ARCHITECTURE.md) - 多用户架构
- [MINER_DATABASE_SCHEMA.sql](../../../../MINER_DATABASE_SCHEMA.sql) - 数据库结构

### 外部项目参考
- **CLIProxyAPI**: 后端 API 服务（Python FastAPI）
- **cliproxyapi-management**: 前端参考项目（React）

---

## 🚀 快速开始

### 1. 安装依赖

```bash
npm install
```

### 2. 配置环境变量

```bash
# .env.local
VITE_API_BASE_URL=http://localhost:3001
VITE_CLIPROXY_API_URL=http://localhost:8000
```

### 3. 启动开发服务器

```bash
npm run dev
```

### 4. 访问矿工控制台

```
http://localhost:5173/console/miner
```

---

## 🐛 常见问题

### Q: API 调用返回 401 错误
**A**: 检查 Keycloak Token 是否过期，尝试重新登录

### Q: 配置更新不生效
**A**: 确保 YAML 格式正确，检查后端日志

### Q: 定价计算不准确
**A**: 检查三层折扣率是否正确设置，查看价格计算公式

### Q: 日志查询很慢
**A**: 使用分页和时间范围过滤，避免一次查询过多数据

---

## 📝 开发检查清单

- [ ] 组件命名符合规范（Miner<功能名>Page.tsx）
- [ ] 使用 cliproxyApiClient.ts 统一调用 API
- [ ] 实现错误处理和加载状态
- [ ] 添加 TypeScript 类型定义
- [ ] 使用 shadcn/ui 组件
- [ ] 响应式设计（支持移动端）
- [ ] 添加必要的注释
- [ ] 通过类型检查和测试

---

## 👥 维护者

- AI Innovation Hub Team
- 参考项目: CLIProxyAPI, cliproxyapi-management

---

**最后更新**: 2026-01-18
**版本**: v1.0
