# Frontend Desktop 架构说明

## 架构概述

Frontend Desktop 是一个 **客户端应用**，通过 HTTP API 连接到 K8S 中部署的后端服务。

```
┌─────────────────────────────────────────────────────────────┐
│                    架构图                                    │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         Frontend Desktop (Tauri App)                  │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  React Frontend                                 │  │  │
│  │  │  - Dashboard UI                                 │  │  │
│  │  │  - Model Management                             │  │  │
│  │  │  - Earnings Charts                              │  │  │
│  │  │  - System Monitor                               │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  │                      ↕ IPC                            │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  Rust Backend                                   │  │  │
│  │  │  - HTTP Client (reqwest)                        │  │  │
│  │  │  - Local Cache (SQLite)                         │  │  │
│  │  │  - System Monitor (sysinfo)                     │  │  │
│  │  │  - Proxy Server (Axum)                          │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────────┘  │
│                           ↕ HTTPS                           │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         Backend API (K8S Deployment)                  │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  Go Backend Service                             │  │  │
│  │  │  - /api/v1/miners/me                            │  │  │
│  │  │  - /api/v1/miners/me/models                     │  │  │
│  │  │  - /api/v1/earnings                             │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  │                      ↕                                 │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  Kubernetes Cluster                             │  │  │
│  │  │  - Model Deployments                            │  │  │
│  │  │  - PostgreSQL                                   │  │  │
│  │  │  - Redis                                        │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 核心职责

### Frontend Desktop（本项目）

1. **用户界面**
   - 展示矿工信息、模型列表、收益统计
   - 系统资源监控（CPU、内存、GPU）
   - 模型部署配置界面

2. **本地功能**
   - 系统托盘集成
   - 开机自动启动
   - 本地数据缓存（SQLite）
   - 本地代理服务器（可选）

3. **API 客户端**
   - 调用后端 API 获取数据
   - 提交模型部署请求
   - 查询收益和统计信息
   - JWT Token 认证

### Backend API（K8S 中）

1. **业务逻辑**
   - 矿工注册和管理
   - 模型部署到 K8S
   - 收益计算和分配
   - 声誉评分系统

2. **K8S 集成**
   - 创建 Deployment/Service/Ingress
   - 监控 Pod 状态
   - 资源管理和调度

3. **数据存储**
   - PostgreSQL（主数据库）
   - Redis（缓存）
   - MinIO（对象存储）

## API 调用流程

### 1. 获取矿工信息

```
Desktop App                    Backend API                    K8S
    │                              │                           │
    ├─ GET /api/v1/miners/me ────>│                           │
    │  Authorization: Bearer xxx   │                           │
    │                              ├─ Query PostgreSQL ───────>│
    │                              │<─ Miner Data ─────────────┤
    │<─ 200 OK ────────────────────┤                           │
    │  { id, name, status, ... }   │                           │
    │                              │                           │
    ├─ Cache to SQLite             │                           │
    └─ Display in UI               │                           │
```

### 2. 部署模型

```
Desktop App                    Backend API                    K8S
    │                              │                           │
    ├─ POST /api/v1/miners/me/models ─>│                      │
    │  { name, image, cpu, ... }   │                           │
    │                              ├─ Create Deployment ──────>│
    │                              │                           ├─ Pull Image
    │                              │                           ├─ Start Pod
    │                              │<─ Pod Running ────────────┤
    │<─ 200 OK ────────────────────┤                           │
    │  { id, status: "deploying" } │                           │
    │                              │                           │
    └─ Poll status every 5s        │                           │
```

### 3. 查询收益

```
Desktop App                    Backend API                    K8S
    │                              │                           │
    ├─ GET /api/v1/earnings ──────>│                           │
    │                              ├─ Query PostgreSQL ───────>│
    │                              │  - Total earnings         │
    │                              │  - Locked amount          │
    │                              │  - Available amount       │
    │                              │<─ Earnings Data ──────────┤
    │<─ 200 OK ────────────────────┤                           │
    │  { total, locked, available }│                           │
    │                              │                           │
    └─ Display in Chart            │                           │
```

## 配置说明

### 环境变量

```bash
# .env 文件
BACKEND_URL=http://localhost:8080           # 本地开发
# BACKEND_URL=http://gaas-backend.gaas.svc.cluster.local:8080  # K8S 内部
# BACKEND_URL=https://api.gaas.ai           # 生产环境
```

### 认证

桌面应用使用 JWT Token 进行认证：

1. 用户首次登录时，通过 OAuth 或钱包登录获取 Token
2. Token 存储在本地 SQLite 数据库的 settings 表
3. 每次 API 请求都携带 `Authorization: Bearer <token>` Header
4. Token 过期时自动刷新

## 数据流

### 读取流程（获取数据）

```
1. Desktop App 发起 API 请求
2. Backend API 从 PostgreSQL 查询数据
3. Backend API 返回 JSON 响应
4. Desktop App 缓存到本地 SQLite
5. Desktop App 展示在 UI
```

### 写入流程（部署模型）

```
1. 用户在 Desktop App 填写模型配置
2. Desktop App 发送 POST 请求到 Backend API
3. Backend API 验证配置
4. Backend API 调用 K8S API 创建 Deployment
5. K8S 拉取镜像并启动 Pod
6. Backend API 返回模型 ID
7. Desktop App 轮询模型状态
```

## 本地缓存策略

为了提升性能和离线体验，Desktop App 使用 SQLite 缓存数据：

- **矿工信息**: 缓存 5 分钟
- **模型列表**: 缓存 1 分钟
- **收益数据**: 缓存 30 秒
- **系统信息**: 不缓存（实时获取）

## 与 K8S 的关系

**重要**: Desktop App **不直接**操作 K8S 集群，所有 K8S 操作都通过 Backend API 进行。

- ❌ Desktop App 不需要 kubeconfig
- ❌ Desktop App 不需要 K8S 客户端库
- ✅ Desktop App 只需要 HTTP 客户端（reqwest）
- ✅ Backend API 负责所有 K8S 操作

## 优势

1. **安全性**: 不暴露 K8S 集群访问权限给客户端
2. **简化**: 客户端只需要处理 HTTP 请求
3. **灵活性**: 可以轻松切换后端地址
4. **离线支持**: 本地缓存提供基本的离线功能
5. **跨平台**: 不依赖 K8S 工具，可在任何平台运行

---

**更新时间**: 2026-01-24
**架构类型**: 客户端-服务器架构
