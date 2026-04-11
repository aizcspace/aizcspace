# Edge Host Module - 边缘节点模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Edge Host 模块负责 GAAS Platform 的边缘节点管理：
- 🖥️ 节点列表
- 📊 节点状态
- ⚙️ 节点配置
- 📈 性能监控

## 目录结构

```
edge-host/
├── pages/
│   ├── EdgeHostPage.tsx       # 边缘主机页面
│   ├── NodeDetailPage.tsx      # 节点详情
│   └── EdgeDashboard.tsx       # 边缘仪表盘
├── components/
│   ├── NodeCard.tsx
│   ├── MetricsDisplay.tsx
│   └── ConfigPanel.tsx
└── hooks/
    └── useEdgeHost.ts
```

## 类型

```typescript
interface EdgeNode {
  id: string;
  name: string;
  ip: string;
  location: string;
  status: 'online' | 'offline' | 'warning';
  cpu: number;
  memory: number;
  disk: number;
  lastHeartbeat: number;
}

interface NodeMetrics {
  nodeId: string;
  cpuUsage: number;
  memoryUsage: number;
  networkIn: number;
  networkOut: number;
}
```

## API

```typescript
// /api/edge-hosts
GET  /nodes             # 节点列表
GET  /nodes/:id        # 节点详情
POST /nodes/:id/config # 配置节点
GET  /nodes/:id/metrics # 性能指标
POST /nodes/:id/reboot  # 重启节点
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
