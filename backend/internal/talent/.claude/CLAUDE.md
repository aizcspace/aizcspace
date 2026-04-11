# Talent 模块 - 人才市场

## 模块概述

Talent 模块提供 AI 人才招聘和项目外包平台，支持人才注册、技能认证、项目发布、智能匹配、合同管理和支付结算。集成区块链实现信任和透明的交易机制。

**核心特性**:
- 人才技能认证
- 智能匹配算法
- 项目管理
- 里程碑支付
- 信誉评分系统

## 核心功能

### 1. 人才注册和认证
人才注册和技能认证。

**技术实现**:
```go
type TalentService struct {
    repo       repository.TalentRepository
    scoringService *scoring.Service
}

func (s *TalentService) RegisterTalent(ctx context.Context, req *RegisterTalentRequest) (*Talent, error) {
    // 创建人才档案
    talent := &Talent{
        UserID:      req.UserID,
        Skills:      req.Skills,
        Experience:  req.Experience,
        Portfolio:   req.Portfolio,
        HourlyRate:  req.HourlyRate,
        Status:      TalentStatusPending,
    }

    // 初始化信誉分数
    talent.ReputationScore = s.scoringService.InitialScore()

    return s.repo.Create(talent)
}
```

### 2. 项目发布和匹配
雇主发布项目，系统智能匹配人才。

**技术实现**:
```go
type ProjectService struct {
    repo           repository.ProjectRepository
    matchingService *matching.Service
}

func (s *ProjectService) PublishProject(ctx context.Context, req *PublishProjectRequest) (*Project, error) {
    // 创建项目
    project := &Project{
        EmployerID:  req.EmployerID,
        Title:       req.Title,
        Description: req.Description,
        Skills:      req.RequiredSkills,
        Budget:      req.Budget,
        Deadline:    req.Deadline,
        Status:      ProjectStatusOpen,
    }

    // 智能匹配人才
    matches := s.matchingService.FindMatches(project)
    project.RecommendedTalents = matches

    return s.repo.Create(project)
}
```

### 3. 合同管理
管理雇主和人才之间的合同。

### 4. 里程碑支付
基于里程碑的分期支付。

### 5. 信誉评分
基于历史表现的信誉评分系统。

## 技术架构

### 依赖模块
- token: 代币支付
- contracts/marketplace: 市场合约
- scoring: 信誉评分
- monitoring: 项目监控
- domain: 人才模型

### 被依赖模块
- frontend/talent: 人才市场界面
- api/gateway: API 网关

### 数据流
```
人才注册 → 技能认证 → 项目匹配 → 签订合同 → 里程碑支付 → 项目完成 → 评价
```

## API 接口

### HTTP 接口
```
POST   /api/v1/talent/register          注册人才
GET    /api/v1/talent/profiles          查询人才列表
GET    /api/v1/talent/profiles/:id      查询人才详情
POST   /api/v1/talent/projects          发布项目
GET    /api/v1/talent/projects          查询项目列表
POST   /api/v1/talent/projects/:id/apply  申请项目
POST   /api/v1/talent/contracts         创建合同
POST   /api/v1/talent/contracts/:id/milestone  完成里程碑
```

### 内部接口
```go
type TalentService interface {
    RegisterTalent(ctx context.Context, req *RegisterTalentRequest) (*Talent, error)
    PublishProject(ctx context.Context, req *PublishProjectRequest) (*Project, error)
    CreateContract(ctx context.Context, req *CreateContractRequest) (*Contract, error)
    CompleteMilestone(ctx context.Context, contractID, milestoneID string) error
}
```

## 配置说明

```yaml
talent:
  # 匹配配置
  matching:
    algorithm: ml_based  # rule_based, ml_based
    max_matches: 10
    min_score: 0.7

  # 支付配置
  payment:
    platform_fee: "0.1"  # 10% 平台费用
    escrow_enabled: true

  # 信誉配置
  reputation:
    initial_score: 50
    max_score: 100
    decay_rate: 0.01
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB
- 数据库: PostgreSQL (talents, projects, contracts 表)
- 搜索引擎: Elasticsearch (人才和项目搜索)

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 人才注册、项目发布、合同管理、支付流程
- 性能测试: 匹配算法 < 500ms
- 准确性测试: 匹配准确率 > 80%

## 参考项目

- [Upwork](https://www.upwork.com/) - 自由职业平台参考
- [Toptal](https://www.toptal.com/) - 高端人才平台参考

## 相关文档

- [信誉评分模块](./scoring/.claude/CLAUDE.md)
- [项目监控模块](./monitoring/.claude/CLAUDE.md)
- [前端人才界面](../../../frontend/src/features/console/talent/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
