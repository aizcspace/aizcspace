# Edge Host 管理服务

边缘主机注册、绑定、监控和管理服务。

## 核心功能

### 1. 边缘主机注册
- Aptos 钱包地址绑定
- 主机身份验证（签名验证）
- 主机信息注册（硬件配置、网络信息）
- 生成主机 Token

### 2. 边缘主机监控
- 健康检查和心跳
- 状态监控（在线/离线）
- 资源使用统计
- API 可用性监控

### 3. 多用户权限管理
- 家庭成员管理
- 用户权限配置
- API 共享权限
- 数据访问控制

### 4. API 聚合
- 边缘 API 上报
- API 元数据管理
- API 路由配置
- 负载均衡

## 目录结构

```
edge-host/
├── registration/      # 注册服务
├── monitor/          # 监控服务
├── permission/       # 权限管理
├── api_aggregator/   # API 聚合
└── store/            # 数据存储
```

## API 接口

### 注册边缘主机
```http
POST /api/v1/edge-host/register
Content-Type: application/json

{
  "wallet_address": "0x...",
  "signature": "0x...",
  "host_info": {
    "hardware": {...},
    "network": {...}
  }
}
```

### 心跳上报
```http
POST /api/v1/edge-host/heartbeat
Authorization: Bearer <edge_host_token>

{
  "host_id": "edge-xxx",
  "status": "online",
  "metrics": {...}
}
```

### API 上报
```http
POST /api/v1/edge-host/apis
Authorization: Bearer <edge_host_token>

{
  "apis": [
    {
      "name": "claude-api",
      "type": "claude",
      "price": 0.001,
      "available": true
    }
  ]
}
```

## 数据模型

```go
type EdgeHost struct {
    ID            string
    WalletAddress string
    HostToken     string
    Status        string // online, offline
    HardwareInfo  HardwareInfo
    NetworkInfo   NetworkInfo
    CreatedAt     time.Time
    LastHeartbeat time.Time
}

type EdgeAPI struct {
    ID          string
    EdgeHostID  string
    Name        string
    Type        string
    Price       float64
    Available   bool
}
```

## 参考项目

- FRPC 服务端实现
- 边缘主机配置：`../../edge-host/.claude/CLAUDE.md`

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-02-12
