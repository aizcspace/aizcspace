# GAAS Platform - 架构总览

## 系统架构

GAAS Platform 是一个**云端-边缘协同**的 AI 服务平台，包含三大核心部分：

```
┌─────────────────────────────────────────────────────────────┐
│                    GAAS 云平台                               │
│  - 区块链计费系统 (Aptos)                                    │
│  - AI 模型网关                                               │
│  - 边缘主机管理服务                                          │
│  - 联邦学习聚合服务                                          │
│  - 统一资源市场                                              │
└─────────────────────────────────────────────────────────────┘
                           ↕ (FRPC 隧道 + HTTP 402)
┌─────────────────────────────────────────────────────────────┐
│              用户边缘主机 (MAX MINI)                         │
│  - CLIProxyAPI (AI API 路由网关)                            │
│  - OpenClaw (多用户 AI 代理 + 声纹识别)                     │
│  - 本地模型推理 (LLM + 声纹 + ASR + TTS)                    │
│  - 联邦学习客户端                                            │
└─────────────────────────────────────────────────────────────┘
                           ↕
┌─────────────────────────────────────────────────────────────┐
│              移动 APP (基于 Aptos 钱包)                      │
│  - 用户认证 (钱包地址 + 声纹)                               │
│  - 边缘主机管理                                              │
│  - API 销售管理                                              │
│  - 数据贡献统计                                              │
└─────────────────────────────────────────────────────────────┘
```

## 核心模块关系

### 云平台模块
- `backend/` - Go 后端服务
  - `internal/edge-host/` - **边缘主机管理服务** ⚠️ 需要创建
  - `internal/http402/` - **HTTP 402 计费中间件** ⚠️ 需要创建
  - `internal/federated/` - **联邦学习聚合服务** ⚠️ 需要创建
  - `internal/miner/` - 矿工管理
  - `internal/token/` - 双代币系统
  - `internal/marketplace/` - 统一资源市场

- `frontend/` - React Web 前端
- `frontend-mobile/` - React Native 移动端
- `contracts/` - Aptos 智能合约
- `sdk/` - TypeScript SDK

### 边缘主机模块
- `edge-host/` - 边缘主机完整系统
  - `cliproxyapi/` - AI API 路由网关
  - `openclaw/` - AI 代理框架
  - `frpc/` - 内网穿透客户端

### 参考项目
- `references/` - 33 个参考项目
  - `CLIProxyAPI/` - API 路由参考
  - `openclaw/` - AI 代理参考
  - `vertex/` - DEX 参考
  - `qlib/`, `finrobot/` - 量化交易参考

## 代币使用规范

### AIT (消费代币)
**用途**：AI API 调用和服务消费
- ✅ 用户共享 API 的销售收益
- ✅ 边缘主机调用云端模型支付
- ✅ 云端用户调用边缘 API 支付

### AIZC (治理代币)
**用途**：平台治理和数据贡献奖励
- ✅ 联邦学习数据贡献奖励
- ✅ 平台治理投票
- ✅ 质押挖矿
- ✅ 统一资源市场支付

## HTTP 402 协议

所有支付都支持 HTTP 402 Payment Required 协议：

```http
HTTP/1.1 402 Payment Required
X-Payment-Amount: 0.001 AIT
X-Payment-Address: 0x...
X-Payment-Chain: aptos
```

客户端发起 Aptos 链上支付后，携带交易哈希重试请求。

## 配置文件结构

```
gaas-platform/
├── .claude/
│   ├── CLAUDE.md                    # 主配置（权威）
│   ├── ARCHITECTURE_OVERVIEW.md     # 本文件
│   ├── TOKEN_USAGE.md               # 代币使用规范
│   └── HTTP402_PROTOCOL.md          # HTTP 402 协议说明
├── backend/.claude/CLAUDE.md        # 后端配置
├── frontend/.claude/CLAUDE.md       # 前端配置
├── edge-host/.claude/CLAUDE.md      # 边缘主机配置
├── contracts/.claude/CLAUDE.md      # 智能合约配置
└── references/CLAUDE.md             # 参考项目说明
```

## 关键集成点

### 1. 边缘主机注册
- 用户在移动 APP 中绑定边缘主机
- 边缘主机通过 FRPC 连接云平台
- 云平台验证边缘主机身份（Aptos 钱包签名）

### 2. API 共享
- 用户在边缘主机配置 API
- 边缘主机上报 API 到云平台
- 云平台聚合所有边缘 API
- 其他用户通过 HTTP 402 调用

### 3. 联邦学习
- 云平台下发全局模型
- 边缘主机本地训练
- 上传加密梯度
- 云平台聚合并分配 AIZC 奖励

### 4. 声纹识别
- 边缘主机本地训练声纹模型
- 实时识别家庭成员
- 数据完全本地化，不上传云端

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-02-12
**版本**: v1.0.0
