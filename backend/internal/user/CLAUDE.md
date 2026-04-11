# User - 用户系统

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 用户注册、认证、KYC、空投管理

**核心职责**:
1. 用户注册登录 (Email/OAuth)
2. KYC认证管理
3. 平台空投
4. 用户会话管理

## 📁 目录结构

```
user/
├── api/                    # HTTP接口层
│   ├── handler.go         # 用户接口处理
│   ├── middleware.go      # 用户中间件
│   ├── router.go         # 路由定义
│   └── types.go          # 请求/响应类型
│
├── service/               # 业务逻辑层
│   ├── user.go           # 用户服务
│   ├── oauth.go          # OAuth服务
│   ├── kyc.go           # KYC服务
│   ├── airdrop.go       # 空投服务
│   └── session.go        # 会话服务
│
├── repository/            # 数据访问层
│   ├── user_repo.go     # 用户仓储
│   ├── oauth_repo.go    # OAuth仓储
│   └── cache.go         # 缓存
│
├── module.go             # 模块定义
└── types.go             # 领域类型
```

## 🔄 业务流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        用户注册流程                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Email注册:                                                              │
│  POST /auth/register/email → 验证 → 创建用户 → 创建钱包 → 完成         │
│                                                                          │
│  OAuth注册:                                                              │
│  POST /auth/oauth/:provider → 跳转三方 → 回调 → 创建用户 → 创建钱包   │
│                                                                          │
│  KYC流程:                                                                │
│  POST /user/kyc/apply → 获取验证URL → 用户完成验证 → 回调 → 审核状态    │
│                                                                          │
│  空投领取:                                                               │
│  GET /user/airdrop/status → POST /user/airdrop/claim → 铸造AIZC → 完成    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📡 API接口

### 认证接口

```yaml
POST   /api/v1/auth/register/email       # Email注册
POST   /api/v1/auth/register/oauth       # OAuth注册 (Google/GitHub)
POST   /api/v1/auth/login                # 登录
POST   /api/v1/auth/logout              # 登出
POST   /api/v1/auth/refresh             # 刷新Token
GET    /api/v1/auth/me                  # 当前用户信息
```

### 用户接口

```yaml
GET    /api/v1/user/me                   # 获取用户信息
PUT    /api/v1/user/profile            # 更新个人信息
GET    /api/v1/user/settings           # 用户设置
PUT    /api/v1/user/settings           # 更新设置
```

### KYC接口

```yaml
POST   /api/v1/user/kyc/apply          # 申请KYC
GET    /api/v1/user/kyc/status          # KYC状态
GET    /api/v1/user/kyc/verify-url     # 获取验证URL
POST   /api/v1/user/kyc/callback       # KYC回调
```

### 空投接口

```yaml
GET    /api/v1/user/airdrop/status      # 空投状态
POST   /api/v1/user/airdrop/claim       # 领取空投
GET    /api/v1/user/airdrop/history     # 领取历史
```

## 🗄️ 数据库设计

```sql
-- 用户表
CREATE TABLE users (
    id              VARCHAR(64) PRIMARY KEY,
    email           VARCHAR(256) UNIQUE,
    password_hash   VARCHAR(256),
    oauth_provider  VARCHAR(32),
    oauth_id       VARCHAR(256),
    wallet_id     VARCHAR(64) UNIQUE,
    status         VARCHAR(16) DEFAULT 'active',
    kyc_status    VARCHAR(32) DEFAULT 'none', -- none/pending/approved/rejected
    kyc_level     VARCHAR(16),
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW()
);

-- OAuth绑定表
CREATE TABLE user_oauth (
    id              BIGSERIAL PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    provider        VARCHAR(32) NOT NULL, -- google/github
    oauth_id       VARCHAR(256) NOT NULL,
    access_token   TEXT,
    refresh_token  TEXT,
    expires_at     TIMESTAMP,
    created_at     TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE (provider, oauth_id)
);

-- KYC记录表
CREATE TABLE user_kyc (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL UNIQUE,
    provider        VARCHAR(32) NOT NULL, -- jumio/aliyun
    apply_id       VARCHAR(128),
    level           VARCHAR(32) NOT NULL,
    country_code    VARCHAR(8),
    status          VARCHAR(32) DEFAULT 'pending',
    name            VARCHAR(128),
    document_type   VARCHAR(32),
    document_num   VARCHAR(128),
    risk_level     VARCHAR(32),
    risk_score     INT,
    approved_at    TIMESTAMP,
    expires_at     TIMESTAMP,
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW()
);

-- 空投记录表
CREATE TABLE airdrops (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256),
    amount         BIGINT NOT NULL, -- AIZC数量 (精度10^8)
    total_limit    BIGINT NOT NULL,
    claimed        BIGINT DEFAULT 0,
    status         VARCHAR(16) DEFAULT 'pending',
    start_time    TIMESTAMP,
    end_time      TIMESTAMP,
    created_at    TIMESTAMP DEFAULT NOW()
);

-- 空投领取记录
CREATE TABLE airdrop_claims (
    id              BIGSERIAL PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    airdrop_id     VARCHAR(64) NOT NULL,
    amount         BIGINT NOT NULL,
    claimed_at     TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (airdrop_id) REFERENCES airdrops(id),
    UNIQUE (user_id, airdrop_id)
);

-- 用户会话表
CREATE TABLE user_sessions (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    token_hash      VARCHAR(256) NOT NULL,
    device_info    TEXT,
    ip_address    VARCHAR(64),
    expires_at     TIMESTAMP NOT NULL,
    created_at     TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

## 🔐 核心实现

### 用户注册

```go
// RegisterByEmail 邮箱注册
func (s *UserService) RegisterByEmail(ctx context.Context, req *RegisterRequest) (*User, error) {
    // 1. 验证邮箱格式
    if err := validation.ValidateEmail(req.Email); err != nil {
        return nil, err
    }
    
    // 2. 验证密码强度 (8位以上, 含大小写数字)
    if err := validation.ValidatePassword(req.Password); err != nil {
        return nil, err
    }
    
    // 3. 检查邮箱唯一性
    existing, _ := s.repo.GetByEmail(ctx, req.Email)
    if existing != nil {
        return nil, ErrEmailExists
    }
    
    // 4. 哈希密码
    hashedPwd := bcrypt.Hash(req.Password)
    
    // 5. 创建用户
    user := &User{
        ID:           uuid.New().String(),
        Email:        req.Email,
        PasswordHash: hashedPwd,
        Status:      "active",
        KYCStatus:  "none",
        CreatedAt:   time.Now(),
    }
    
    if err := s.repo.Create(ctx, user); err != nil {
        return nil, err
    }
    
    // 6. 自动创建钱包
    wallet, err := s.walletService.CreateWallet(ctx, user.ID)
    if err != nil {
        return nil, err
    }
    
    user.WalletID = wallet.ID
    s.repo.Update(ctx, user)
    
    return user, nil
}
```

### OAuth注册

```go
// RegisterByOAuth OAuth注册/登录
func (s *UserService) RegisterByOAuth(ctx context.Context, provider, token string) (*User, error) {
    // 1. 验证OAuth Token
    oauthUser, err := s.oauth.Verify(ctx, provider, token)
    if err != nil {
        return nil, ErrOAuthFailed
    }
    
    // 2. 检查是否已绑定
    existing, _ := s.repo.GetByOAuth(ctx, provider, oauthUser.ID)
    if existing != nil {
        return existing, nil // 已存在，返回
    }
    
    // 3. 创建新用户
    user := &User{
        ID:           uuid.New().String(),
        OAuthProvider: provider,
        OAuthID:      oauthUser.ID,
        Email:        oauthUser.Email,
        Status:      "active",
        KYCStatus:   "none",
    }
    
    if err := s.repo.Create(ctx, user); err != nil {
        return nil, err
    }
    
    // 4. 创建钱包
    wallet, _ := s.walletService.CreateWallet(ctx, user.ID)
    user.WalletID = wallet.ID
    s.repo.Update(ctx, user)
    
    return user, nil
}
```

### KYC申请

```go
// ApplyKYC 申请KYC
func (s *KYCService) ApplyKYC(ctx context.Context, userID string, req *KYCApplyRequest) (*KYCApplyResponse, error) {
    // 1. 选择KYC提供商
    var provider kyc.Provider
    if req.CountryCode == "CN" {
        provider = kyc.ProviderAliyun
    } else {
        provider = kyc.ProviderJumio
    }
    
    // 2. 调用KYC服务
    resp, err := s.kycManager.Apply(ctx, &kyc.KYCApplyRequest{
        UserID:     userID,
        Provider:   provider,
        Level:     kyc.KYCLevelStandard,
        CountryCode: req.CountryCode,
    })
    
    return resp, err
}
```

### 空投领取

```go
// ClaimAirdrop 领取空投
func (s *AirdropService) ClaimAirdrop(ctx context.Context, userID, airdropID string) error {
    // 1. 获取空投配置
    airdrop, err := s.airdropRepo.Get(ctx, airdropID)
    if err != nil {
        return err
    }
    
    // 2. 检查状态
    if airdrop.Status != "active" {
        return ErrAirdropNotActive
    }
    
    now := time.Now()
    if now.Before(airdrop.StartTime) || now.After(airdrop.EndTime) {
        return ErrAirdropNotInProgress
    }
    
    // 3. 检查是否已领取
    existing, _ := s.claimRepo.Get(ctx, userID, airdropID)
    if existing != nil {
        return ErrAlreadyClaimed
    }
    
    // 4. 检查总限额
    if airdrop.Claimed >= airdrop.TotalLimit {
        return ErrAirdropExhausted
    }
    
    // 5. 铸造AIZC
    user, _ := s.userRepo.Get(ctx, userID)
    if err := s.tokenService.MintTo(ctx, user.WalletID, airdrop.Amount); err != nil {
        return err
    }
    
    // 6. 记录
    claim := &AirdropClaim{
        ID:        uuid.New().String(),
        UserID:   userID,
        AirdropID: airdropID,
        Amount:   airdrop.Amount,
        ClaimedAt: now,
    }
    s.claimRepo.Create(ctx, claim)
    
    // 7. 更新已领取数
    airdrop.Claimed++
    s.airdropRepo.Update(ctx, airdrop)
    
    return nil
}
```

## ✅ 开发任务

- [x] 用户注册 (Email)
- [x] OAuth登录 (Google/GitHub)
- [x] KYC申请流程
- [x] 平台空投
- [x] 会话管理
- [ ] 密码重置
- [ ] 二次验证 (TOTP)
- [ ] 设备管理

## 🔗 相关文档

- [wallet](../wallet/CLAUDE.md) - 钱包系统
- [kyc](../kyc/CLAUDE.md) - KYC接口
- [token](../token/CLAUDE.md) - 代币系统
