# Wallet - 钱包系统

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 用户多链钱包管理，支持主钱包+多资源子钱包

**核心职责**:
1. 主钱包创建与管理
2. 子钱包(API/MCP/Skill/Agent/工作流收款)
3. 转账与提现
4. 私钥安全管理

## 📁 目录结构

```
wallet/
├── api/                    # HTTP接口层
│   ├── handler.go         # 钱包处理（包含路由）
│   ├── middleware.go     # 认证中间件
│   └── types.go         # API类型定义
│
├── service/               # 业务逻辑层
│   ├── wallet.go        # 钱包服务
│   ├── transfer.go      # 转账服务
│   └── subwallet.go    # 子钱包服务
│
├── repository/            # 数据访问层
│   ├── wallet_repo.go  # 钱包仓储
│   ├── tx_repo.go     # 交易记录
│   └── cache.go      # 缓存
│
├── chain/                 # 链交互
│   ├── client.go        # Aptos客户端封装
│   ├── signer.go          # 签名器
│   └── aptospk/         # Aptos SDK封装
│
├── domain/                # 领域模型
│   └── types.go         # 领域类型定义
│
├── crypto/                # 加密模块
│   ├── encrypt.go        # AES-256加密
│   └── mnemonic.go       # 密钥生成
│
└── module.go              # 模块定义
```

## 🔄 核心业务流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        钱包业务流程                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【创建钱包】                                                           │
│  用户注册 → 自动生成密钥对 → 创建主钱包 → 存储加密私钥                     │
│                                                                          │
│  【子钱包创建】                                                         │
│  发布资源 → 资源类型 → 创建对应子钱包 → 独立地址                           │
│                                                                          │
│  【转账流程】                                                           │
│  请求 → 验证余额 → 签名 → 广播 → 更新状态                                 │
│                                                                          │
│  【提现流程】                                                          │
│  提现请求 → 验证KYC → 跨链转账 → 确认 → 完成                            │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📡 API接口

### 钱包管理

```yaml
GET    /api/v1/wallet                         # 获取我的钱包
GET    /api/v1/wallet/balance              # 余额查询
GET    /api/v1/wallet/transactions        # 交易历史

# 子钱包
GET    /api/v1/wallet/sub-wallets          # 子钱包列表
POST   /api/v1/wallet/sub-wallets          # 创建子钱包
GET    /api/v1/wallet/sub-wallets/:id     # 子钱包详情

# 转账
POST   /api/v1/wallet/transfer              # 转账
POST   /api/v1/wallet/withdraw             # 提现

# 安全
POST   /api/v1/wallet/export              # 导出私钥
POST   /api/v1/wallet/backup              # 钱包备份
```

## 🗄️ 数据库设计

```sql
-- 主钱包
CREATE TABLE wallets (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL UNIQUE,
    address         VARCHAR(128) NOT NULL UNIQUE,
    chain          VARCHAR(16) DEFAULT 'aptos',
    type           VARCHAR(16) DEFAULT 'main',
    status         VARCHAR(16) DEFAULT 'active',
    encrypted_key  TEXT, -- AES-256加密私钥
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW(),
    INDEX idx_user_id (user_id),
    INDEX idx_address (address)
);

-- 子钱包
CREATE TABLE sub_wallets (
    id              VARCHAR(64) PRIMARY KEY,
    wallet_id      VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL,
    address        VARCHAR(128) NOT NULL UNIQUE,
    resource_type  VARCHAR(32) NOT NULL, -- api/mcp/skill/agent/workflow
    type           VARCHAR(16) DEFAULT 'sub',
    encrypted_key  TEXT,
    status        VARCHAR(16) DEFAULT 'active',
    created_at    TIMESTAMP DEFAULT NOW(),
    INDEX idx_user_id (user_id),
    INDEX idx_resource_type (resource_type)
);

-- 交易记录
CREATE TABLE wallet_txs (
    id              VARCHAR(64) PRIMARY KEY,
    tx_hash        VARCHAR(128) UNIQUE,
    from_address   VARCHAR(128) NOT NULL,
    to_address     VARCHAR(128) NOT NULL,
    amount        BIGINT NOT NULL,
    token         VARCHAR(32) NOT NULL DEFAULT 'AIZC',
    fee            BIGINT DEFAULT 0,
    platform_fee  BIGINT DEFAULT 0, -- 10%
    status        VARCHAR(16) DEFAULT 'pending', -- pending/confirmed/failed
    type          VARCHAR(16) NOT NULL, -- transfer/withdraw/deposit
    memo         TEXT,
    created_at   TIMESTAMP DEFAULT NOW(),
    confirmed_at TIMESTAMP,
    INDEX idx_from (from_address),
    INDEX idx_to (to_address),
    INDEX idx_status (status)
);
```

## 🔐 私钥安全

### 加密方案

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        私钥安全管理                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【加密算法】                                                           │
│  AES-256-GCM + 平台主密钥                                              │
│                                                                          │
│  【存储方案】                                                           │
│  私钥加密后存储，解密仅在内存中                                             │
│                                                                          │
│  【导出方案】                                                           │
│  用户可导出明文私钥(需二次验证)                                            │
│                                                                          │
│  【备份方案】                                                           │
│  助记词 + 加密备份文件                                                  │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 加密实现

```go
// Encrypt 私钥加密
func (s *Vault) Encrypt(privateKey []byte) ([]byte, error) {
    // 1. 生成随机nonce
    nonce := make([]byte, gcm.NonceSize())
    io.ReadFull(rand.Reader, nonce)
    
    // 2. AES-256-GCM加密
    ciphertext := gcm.Seal(nonce, nonce, privateKey, nil)
    
    return ciphertext, nil
}

// Decrypt 私钥解密
func (s *Vault) Decrypt(encrypted []byte) ([]byte, error) {
    // 1. 分离nonce和密文
    nonce := encrypted[:gcm.NonceSize()]
    ciphertext := encrypted[gcm.NonceSize():]
    
    // 2. 解密
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return nil, ErrDecryptFailed
    }
    
    return plaintext, nil
}
```

## 💸 平台抽成

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        平台抽成规则                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【抽成比例】10% (治理可改)                                             │
│                                                                          │
│  【计算方式】                                                           │
│  转账金额100 AIZC → 收取10 AIZC → 90 AIZC到账                        │
│                                                                          │
│  【Gas费】单独计算                                                     │
│  区块链网络手续费，不包含在平台抽成内                                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## ✅ 开发任务

- [x] 钱包创建与查询
- [x] 子钱包管理
- [x] 转账功能
- [x] 提现功能
- [x] 私钥加密存储
- [x] 私钥导出
- [ ] 跨链充值/提现
- [ ] 硬件钱包集成
- [ ] 多签钱包

## 🔗 相关文档

- [user](../user/CLAUDE.md) - 用户系统
- [token](../token/CLAUDE.md) - 代币系统
- [payment](../payment/CLAUDE.md) - 支付
