# KYC - 身份认证模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 全球KYC认证集成，支持中美两大市场

**核心业务**:
1. Jumio集成 (美国/全球)
2. 阿里云实人认证 (中国)
3. KYC状态管理
4. 统一认证接口

## 📁 目录结构

```
kyc/
├── api/                    # HTTP接口
│   ├── handler.go           # 处理函数
│   ├── router.go          # 路由
│   └── types.go           # 类型
│
├── provider/                 # KYC提供商
│   ├── provider.go         # 提供商接口
│   ├── jumio.go          # Jumio实现
│   ├── aliyun.go         # 阿里云实现
│   └── mock.go           # 测试实现
│
├── service/                 # 业务层
│   ├── kyc.go            # 核心服务
│   ├── verification.go   # 验证服务
│   └── webhook.go        # 回调处理
│
├── types/                  # 类型定义
│   ├── level.go          # KYC级别
│   └── status.go         # 状态定义
│
└── module.go               # 模块定义
```

## 🔄 业务流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        KYC认证流程                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  用户申请 → 选择提供商 → 跳转到H5/SDK → 用户完成认证              │
│         → 回调通知 → 状态更新 → 结果查询                              │
│                                                                          │
│  【Jumio流程】                                                         │
│  申请 → 跳转Jumio H5 → 用户拍照/证件 → Jumio审核 → 回调           │
│                                                                          │
│  【阿里云流程】                                                        │
│  申请 → 获取Token → 跳转实人认证H5 → 结果回调                      │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📡 API接口

```yaml
# KYC申请
POST   /api/v1/kyc/apply           # 发起KYC申请
GET    /api/v1/kyc/status            # KYC状态
GET    /api/v1/kyc/verify-url        # 获取验证URL
POST   /api/v1/kyc/callback        # 回调处理

# 后台管理
GET    /api/v1/admin/kyc/list        # KYC列表
POST   /api/v1/admin/kyc/review      # 人工审核
GET    /api/v1/admin/kyc/:id        # KYC详情
```

## 🗄️ 数据库设计

```sql
CREATE TABLE kyc_applications (
    id              BIGSERIAL PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL UNIQUE,
    provider        VARCHAR(32) NOT NULL, -- jumio/aliyun
    level           VARCHAR(32) NOT NULL, -- basic/standard/advanced
    country_code    VARCHAR(8) NOT NULL,
    status          VARCHAR(32) DEFAULT 'pending',
    apply_id       VARCHAR(128), -- 第三方申请ID
    redirect_url    TEXT, -- 跳转URL
    
    -- 认证信息
    name            VARCHAR(128),
    id_card_type    VARCHAR(32),
    id_card_number  VARCHAR(128), -- 加密存储
    
    -- 风控
    risk_level     VARCHAR(16),
    risk_score      INT,
    
    -- 时间
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW(),
    approved_at    TIMESTAMP,
    expires_at     TIMESTAMP,
    
    -- 索引
    INDEX idx_user_id (user_id),
    INDEX idx_status (status)
);

-- KYC日志
CREATE TABLE kyc_logs (
    id              BIGSERIAL PRIMARY KEY,
    user_id         VARCHAR(64),
    apply_id        VARCHAR(128),
    action          VARCHAR(64) NOT NULL,
    request_data    JSONB,
    response_data   JSONB,
    error_msg       TEXT,
    created_at     TIMESTAMP DEFAULT NOW()
);
```

## 🔐 类型定义

```go
// KYCProvider KYC提供商
type KYCProvider interface {
    Apply(ctx context.Context, req *KYCApplyRequest) (*KYCApplyResponse, error)
    GetResult(ctx context.Context, applyID string) (*KYCResult, error)
    VerifyWebhook(ctx context.Context, payload []byte) error
}

// KYCLevel KYC级别
const (
    KYCLevelBasic   = "basic"   // 基础
    KYCLevelStandard = "standard" // 标准
    KYCLevelAdvanced = "advanced" // 高级
)

// KYCStatus 状态
const (
    KYCStatusPending   = "pending"   // 待认证
    KYCStatusProcessing = "processing" // 处理中
    KYCStatusApproved  = "approved"  // 通过
    KYCStatusRejected = "rejected"  // 拒绝
    KYCStatusExpired  = "expired"   // 过期
)
```

## ✅ 开发任务

- [x] Provider接口定义
- [x] Jumio集成
- [x] 阿里云集成
- [x] 回调处理
- [x] 状态管理
- [ ] 人工审核界面
- [ ] 风控规则
- [ ] 审计日志

## 🔗 相关文档

- [user](../user/CLAUDE.md) - 用户系统
- [wallet](../wallet/CLAUDE.md) - 钱包系统
