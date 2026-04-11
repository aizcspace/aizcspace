# Frontend Desktop 架构修正总结

## 🔄 架构调整

根据您的说明，桌面版应该是**连接 K8S 中的后端服务**，而不是直接管理 K8S 集群。

### 修正前的架构（错误）❌
```
Desktop App → 直接操作 K8S 集群
- 需要 kubeconfig
- 需要 kube 客户端库
- 直接创建 Deployment
```

### 修正后的架构（正确）✅
```
Desktop App → HTTP API → Backend Service (K8S) → K8S 集群
- 只需要 HTTP 客户端（reqwest）
- 通过 REST API 与后端通信
- 后端负责所有 K8S 操作
```

## 📝 已修改的文件

### 1. `src-tauri/src/modules/miner.rs`
**主要变更**:
- ❌ 移除 `kube::Client` 依赖
- ✅ 添加 `reqwest::Client` HTTP 客户端
- ✅ 添加 `backend_url` 配置
- ✅ 所有操作改为调用后端 API

**修改的方法**:
```rust
// 之前：直接操作 K8S
pub async fn deploy_model(&self, config: ModelConfig) -> Result<String> {
    let deployment = self.create_deployment(&config)?;
    let api: Api<Deployment> = Api::namespaced(client, "gaas");
    api.create(&Default::default(), &deployment).await?;
}

// 现在：调用后端 API
pub async fn deploy_model(&self, config: ModelConfig) -> Result<String> {
    let url = format!("{}/api/v1/miners/me/models", self.backend_url);
    let response = self.http_client
        .post(&url)
        .header("Authorization", self.get_auth_token()?)
        .json(&config)
        .send()
        .await?;
    // ...
}
```

### 2. `src-tauri/Cargo.toml`
**变更**:
```toml
# 移除
- kube = { version = "0.97", features = ["client", "rustls-tls"] }
- k8s-openapi = { version = "0.23", features = ["v1_28"] }

# 添加
+ reqwest = { version = "0.12", features = ["json"] }
```

### 3. `src-tauri/src/modules/db.rs`
**变更**:
- 移除 `kubeconfig` 字段（不再需要）
- 简化 miners 表结构

### 4. 新增文件

#### `ARCHITECTURE.md`
详细的架构说明文档，包括：
- 架构图
- 数据流说明
- API 调用流程
- 配置说明
- 与 K8S 的关系

## 🔧 配置方式

### 环境变量
```bash
# 本地开发
BACKEND_URL=http://localhost:8080

# K8S 内部服务
BACKEND_URL=http://gaas-backend.gaas.svc.cluster.local:8080

# 生产环境
BACKEND_URL=https://api.gaas.ai
```

### 认证方式
- 使用 JWT Token 认证
- Token 存储在本地 SQLite
- 每次请求携带 `Authorization: Bearer <token>` Header

## 📊 API 端点映射

| 桌面功能 | API 端点 | 方法 |
|---------|---------|------|
| 获取矿工信息 | `/api/v1/miners/me` | GET |
| 注册矿工 | `/api/v1/miners` | POST |
| 更新矿工 | `/api/v1/miners/:id` | PUT |
| 删除矿工 | `/api/v1/miners/:id` | DELETE |
| 部署模型 | `/api/v1/miners/me/models` | POST |
| 停止模型 | `/api/v1/miners/me/models/:id` | DELETE |
| 模型列表 | `/api/v1/miners/me/models` | GET |
| 模型状态 | `/api/v1/miners/me/models/:id` | GET |
| 获取收益 | `/api/v1/earnings` | GET |
| 收益历史 | `/api/v1/earnings/history` | GET |
| 提现 | `/api/v1/earnings/withdraw` | POST |

## 🎯 核心职责划分

### Desktop App（客户端）
- ✅ 用户界面展示
- ✅ 本地数据缓存
- ✅ 系统托盘集成
- ✅ 系统资源监控
- ✅ HTTP API 调用
- ❌ 不操作 K8S

### Backend API（K8S 中）
- ✅ 业务逻辑处理
- ✅ K8S 集群管理
- ✅ 数据库操作
- ✅ 权限验证
- ✅ 模型部署

## 🔐 安全优势

1. **不暴露 K8S 访问权限** - 客户端无法直接访问集群
2. **统一权限控制** - 所有操作通过后端 API 验证
3. **审计日志** - 后端记录所有操作
4. **Token 管理** - 集中式 Token 管理和刷新

## 📦 依赖简化

**之前**:
- tauri (2.0)
- kube (0.97) ❌
- k8s-openapi (0.23) ❌
- reqwest (0.12)
- tokio (1.43)
- axum (0.7)
- rusqlite (0.32)
- sysinfo (0.33)

**现在**:
- tauri (2.0)
- reqwest (0.12) ✅ (HTTP 客户端)
- tokio (1.43)
- axum (0.7)
- rusqlite (0.32)
- sysinfo (0.33)

## ✅ 修正完成

所有代码已修正为正确的客户端-服务器架构：
- ✅ 移除 K8S 客户端依赖
- ✅ 添加 HTTP 客户端
- ✅ 所有操作改为 API 调用
- ✅ 添加认证 Token 管理
- ✅ 添加本地缓存机制
- ✅ 创建架构文档

---

**修正时间**: 2026-01-24
**架构类型**: 客户端-服务器（C/S）架构
