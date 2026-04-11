# Launchpad 模块 - 代币发行平台

## 模块概述

Launchpad 模块提供代币发行和众筹平台，支持项目方发行新代币、设置销售参数、管理白名单和释放计划。集成链上合约实现公平透明的代币分发机制。

**核心特性**:
- 代币销售管理
- 白名单和 KYC
- 代币释放计划
- 众筹资金托管
- 项目审核机制

## 核心功能

### 1. 项目创建
项目方创建代币发行项目。

**技术实现**:
```go
type ProjectService struct {
    repo     repository.ProjectRepository
    contract *aptos.LaunchpadContract
}

func (s *ProjectService) CreateProject(ctx context.Context, req *CreateProjectRequest) (*Project, error) {
    project := &Project{
        Name:        req.Name,
        Symbol:      req.Symbol,
        TotalSupply: req.TotalSupply,
        SalePrice:   req.SalePrice,
        SoftCap:     req.SoftCap,
        HardCap:     req.HardCap,
        StartTime:   req.StartTime,
        EndTime:     req.EndTime,
        Status:      ProjectStatusPending,
    }

    return s.repo.Create(project)
}
```

### 2. 代币销售
用户参与代币销售。

### 3. 释放管理
管理代币的锁定和释放。

### 4. 资金托管
托管众筹资金直到项目完成。

### 5. 项目审核
平台审核项目的合规性。

## 技术架构

### 依赖模块
- token: 代币管理
- contracts/launchpad: Launchpad 合约
- domain: 项目模型

### 被依赖模块
- frontend/launchpad: Launchpad 界面
- api/gateway: API 网关

### 数据流
```
创建项目 → 审核 → 开启销售 → 用户购买 → 销售结束 → 代币分发
```

## API 接口

### HTTP 接口
```
POST   /api/v1/launchpad/projects        创建项目
GET    /api/v1/launchpad/projects        查询项目列表
GET    /api/v1/launchpad/projects/:id    查询项目详情
POST   /api/v1/launchpad/projects/:id/participate  参与销售
GET    /api/v1/launchpad/vesting/:id     查询释放计划
```

## 配置说明

```yaml
launchpad:
  platform_fee: "0.02"  # 2% 平台费用
  min_sale_amount: "10000"
  max_sale_amount: "10000000"
  kyc_required: true
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 项目创建、销售流程、释放计划
- 安全测试: 资金安全、权限控制

## 相关文档

- [Launchpad 合约](../../../contracts/sources/launchpad/.claude/CLAUDE.md)
- [前端 Launchpad 界面](../../../frontend/src/features/console/launchpad/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
