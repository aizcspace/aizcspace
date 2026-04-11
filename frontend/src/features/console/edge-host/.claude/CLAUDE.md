# 边缘主机管理前端

Web 端边缘主机管理界面。

## 核心功能

### 1. 主机列表
- 显示所有绑定的边缘主机
- 主机状态监控（在线/离线）
- 硬件信息展示（CPU、内存、存储）

### 2. 主机绑定
- 扫描二维码绑定主机
- 输入主机 ID 绑定
- Aptos 钱包签名验证

### 3. 用户管理
- 家庭成员列表
- 添加/删除成员
- 权限配置（API 共享、数据隔离）

### 4. API 管理
- 查看已配置的 API
- 上架/下架 API 销售
- 设置 API 价格（AIT）
- 查看 API 收益

### 5. 联邦学习
- 查看参与的学习任务
- 数据贡献度统计
- AIZC 奖励记录

### 6. 监控面板
- 实时资源使用率
- API 调用统计
- 收益统计图表

## 技术实现

```typescript
// 主机状态
interface EdgeHost {
  id: string;
  name: string;
  status: 'online' | 'offline';
  owner: string;
  members: FamilyMember[];
  hardware: HardwareInfo;
  apis: APIConfig[];
  federatedLearning: FederatedLearningStatus;
}

// API 配置
interface APIConfig {
  id: string;
  name: string;
  type: 'claude' | 'chatgpt' | 'gemini';
  shared: boolean;
  forSale: boolean;
  price: number; // AIT
  revenue: number; // AIT
}
```

## 页面路由

- `/console/edge-host` - 主机列表
- `/console/edge-host/:id` - 主机详情
- `/console/edge-host/:id/members` - 成员管理
- `/console/edge-host/:id/apis` - API 管理
- `/console/edge-host/:id/federated` - 联邦学习
- `/console/edge-host/:id/monitor` - 监控面板
