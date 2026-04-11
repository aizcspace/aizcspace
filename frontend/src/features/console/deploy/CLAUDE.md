# Deploy Module - 部署模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Deploy 模块负责项目的部署管理：
- 🚀 部署应用
- 📦 镜像管理
- 📊 部署历史

## 类型

```typescript
interface Deployment {
  id: string;
  name: string;
  status: 'pending' | 'running' | 'stopped' | 'error';
  replicas: number;
  image: string;
  createdAt: number;
}
```

**最后更新**: 2026-03-29
