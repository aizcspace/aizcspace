# Ad - 广告系统

> 版本: v2.1 | 更新: 2026-03-28 | 同步实际代码

## 📋 模块概述

**定位**: 精准广告投放，AIZC/稳定币/AIT充值

**核心业务**:
1. 广告投放管理
2. 联邦学习(FL)支持
3. 实时竞价(RTB)
4. 精准匹配
5. 用户奖励

## 📁 实际目录结构

```
ad/
├── api/
│   └── handler.go           # HTTP接口处理器
│
├── service/
│   └── ad.go                # 业务层 (FL/Matching/Bidding/Reward/Campaign)
│
├── repository/
│   └── ad.go                # GORM数据访问层
│
├── types/
│   └── ad.go                # 核心类型定义
│
├── fl/                      # 联邦学习引擎
│   └── types.go             # FL接口定义
│
├── bidding/                 # 实时竞价系统
│   └── types.go             # OpenRTB类型定义
│
├── matching/                # 广告匹配引擎
│   └── types.go             # 匹配/排序/评分接口
│
├── reward/                  # 奖励分发系统
│   └── types.go             # 奖励/提现/归因接口
│
└── module.go                # 模块初始化
```

## 🔄 业务流程

```
商家入驻 → 充值AIZC/稳定币/AIT → 创建广告活动 → 创建广告
                                              ↓
广告请求 → 精准匹配(Matching) → 实时竞价(Bidding) → 竞价胜出
                                                    ↓
广告展示 → 用户点击 → 计费(CPM/CPC/CPA) → 收益分配(70%用户/30%平台)
                                                              ↓
                                                    用户奖励发放 → 提现
```

## 📡 实际API路由

### 联邦学习 (FL)

```yaml
POST   /ad/fl/join           # FL客户端注册
GET    /ad/fl/status/:id     # 获取FL客户端状态
POST   /ad/fl/upload/:id     # 上传模型更新
GET    /ad/fl/clients        # 列出FL客户端
```

### 广告匹配

```yaml
POST   /ad/match             # 获取匹配广告
GET    /ad/profile/:user_id  # 获取用户画像
```

### 实时竞价 (Bidding)

```yaml
POST   /ad/bid/request       # 处理竞价请求
POST   /ad/bid/win           # 竞价胜出通知
```

### 奖励

```yaml
GET    /ad/reward/balance    # 获取奖励余额
GET    /ad/reward/history    # 奖励历史
POST   /ad/reward/withdraw   # 提现
```

### 广告商

```yaml
POST   /ad/advertiser/campaigns  # 创建广告活动
GET    /ad/advertiser/campaigns # 列出广告活动
POST   /ad/advertiser/ads        # 创建广告
GET    /ad/advertiser/ads        # 列出广告
```

## 计费模式

```
CPM: 每千次展示成本
CPC: 每次点击成本
CPA: 每次转化成本

收益分配: 70%用户 / 30%平台
```

## 联邦学习 (FL)

```go
// FL客户端注册
client, _ := service.JoinFL(ctx, userID)

// 模型更新上传
service.UploadModelUpdate(ctx, clientID, update)

// 聚合器接口
type Aggregator interface {
    FedAvg(globalModel, updates)     // 联邦平均
    FedProx(globalModel, updates, mu) // FedProx
    FedNova(globalModel, updates)     // FedNova
}
```

## 实时竞价 (Bidding)

```go
// OpenRTB 2.5 兼容
type BidRequest struct {
    ID    string   `json:"id"`
    Imp   []Imp    `json:"imp"`
    Site  *Site    `json:"site,omitempty"`
    App   *App     `json:"app,omitempty"`
    Device *Device `json:"device,omitempty"`
    User  *User    `json:"user,omitempty"`
    TMax  int      `json:"tmax"`
}
```

## 匹配引擎 (Matching)

```go
// 用户画像构建
type UserProfileBuilder interface {
    Build(ctx, userID, context) (*UserProfile, error)
    BuildColdStart(context) *UserProfile
    GetEmbedding(ctx, userID) ([]float32, error)
}

// 广告检索
type AdRetriever interface {
    Retrieve(ctx, req) ([]*Ad, error)
    Index(ctx, ad) error
}

// CTR/CVR预测
type CTRModel interface {
    Predict(ctx, features) (float64, error)
}
```

## 奖励系统 (Reward)

```go
// 奖励配置
RewardConfig {
    UserShare:     0.70,  // 70%用户
    PlatformShare: 0.30,  // 30%平台
    CPMRate:       0.01,
    CPCRate:       0.05,
    CPARate:       0.50,
}

// 提现状态
WithdrawalStatus: pending → processing → completed/failed
```

## 开发任务

- [x] 广告CRUD (基本实现)
- [x] 联邦学习FL (接口定义)
- [x] 实时竞价Bidding (OpenRTB类型)
- [x] 广告匹配Matching (接口定义)
- [x] 奖励系统Reward (接口定义)
- [x] Repository层 (GORM实现)
- [ ] 充值接口 (deposit)
- [ ] 定向条件接口 (targets)
- [ ] 点击跟踪接口 (click)
- [ ] AI审核模块 (intelligence/)
- [ ] 违规处罚逻辑
- [ ] 展示转化追踪
- [ ] 报表统计

## 相关

- [user](../user/CLAUDE.md)
- [federated](../federated/CLAUDE.md)
