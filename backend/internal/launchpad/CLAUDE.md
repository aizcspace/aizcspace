# Launchpad - 代币发行平台

> 版本: v2.1 | 更新: 2026-03-28

## 模块概述

**定位**: AI项目代币发行，强制KYC

**核心业务**:
1. KYC审核
2. 发行申请
3. 众筹管理
4. 代币释放(Vesting)
5. 合约部署自动化
6. 白名单管理
7. 代币分发

## 功能模块

### 1. Vesting合约集成 (service/vesting.go)

**功能**:
- 创建锁仓释放计划
- 线性释放计算
- 阶梯释放计算
- 指数释放计算
- 代币释放领取
- 释放进度查询
- 释放计划撤销

**释放类型**:
```go
const (
    VestingTypeLinear      = 1 // 线性释放
    VestingTypeStep        = 2 // 阶梯释放
    VestingTypeExponential = 3 // 指数释放
)
```

### 2. 合约部署自动化 (contract/deployer.go)

**功能**:
- TokenSale合约部署
- Vesting合约部署
- KYC合约部署
- 白名单合约部署
- 合约参数配置
- 部署记录管理
- 合约验证

### 3. 白名单管理 (crowd/whitelist.go)

**功能**:
- KYC状态查询
- 白名单导入/导出(CSV)
- 白名单验证
- 额度分配管理
- 批量操作

### 4. 众筹进度追踪 (crowd/tracker.go)

**功能**:
- 实时众筹统计
- 里程碑管理
- 进度历史记录
- 失败处理
- 排行榜
- 结束时间预测

### 5. 代币分发 (distribution/service.go)

**功能**:
- 自动分发代币
- 空投功能
- 分发记录
- 领取统计
- 批量操作

## 业务流程

### 完整发行流程
```
项目方申请
    ↓
KYC审核通过
    ↓
部署合约(TokenSale + Vesting + KYC)
    ↓
配置白名单
    ↓
开启众筹
    ↓
用户参与众筹
    ↓
众筹进度追踪
    ↓
众筹结束
    ↓
代币分发/释放
    ↓
用户领取代币
```

## 目录结构

```
launchpad/
├── api/
│   ├── handler.go           # HTTP接口处理
│   └── router.go            # 路由配置
├── service/
│   ├── project.go           # 项目管理
│   ├── kyc.go              # KYC审核
│   ├── vesting.go          # 锁仓释放
│   └── vesting_test.go     # Vesting测试
├── crowd/
│   ├── sale.go             # 销售
│   ├── contribution.go     # 贡献
│   ├── allocation.go       # 配额
│   ├── whitelist.go        # 白名单管理
│   ├── whitelist_test.go   # 白名单测试
│   ├── tracker.go          # 众筹追踪
│   └── tracker_test.go     # 追踪测试
├── contract/
│   └── deployer.go         # 合约部署
├── distribution/
│   └── service.go          # 代币分发
├── types.go                # 类型定义
├── module.go               # 模块入口
└── handler.go              # 处理器
```

## 开发任务

- [x] 项目申请
- [x] KYC审核
- [x] 众筹管理
- [x] Vesting合约
- [x] 合约部署
- [x] 白名单管理
- [x] 众筹进度追踪
- [x] 代币分发
- [x] 单元测试

## 测试覆盖

```
Vesting服务: 90%+
白名单服务: 85%+
众筹追踪: 80%+
```

## 相关

- [token](../token/CLAUDE.md)
- [kyc](../kyc/CLAUDE.md)
- [contracts](../../../contracts/sources/launchpad/CLAUDE.md)
