# Talent Recruitment 模块

## 模块概述

人才招聘服务，提供职位发布、人才匹配、面试安排、合同签订等完整招聘流程。支持智能推荐和自动化筛选。

**核心特性**:
- 职位发布管理
- 智能人才匹配
- 面试流程管理
- 合同模板系统
- 招聘数据分析

## 核心功能

### 1. 智能匹配引擎
基于职位要求和人才技能进行智能匹配，推荐最合适的候选人。

**技术实现**:
```go
type MatchingEngine struct {
    scorer *ScoringService
    repo   *TalentRepository
}

func (me *MatchingEngine) FindCandidates(ctx context.Context, jobID string) ([]*Candidate, error) {
    job := me.getJob(jobID)
    talents := me.repo.FindBySkills(ctx, job.RequiredSkills)

    candidates := make([]*Candidate, 0)
    for _, talent := range talents {
        score := me.calculateMatchScore(job, talent)
        if score > 0.7 {
            candidates = append(candidates, &Candidate{
                Talent: talent,
                MatchScore: score,
            })
        }
    }
    return candidates, nil
}
```

### 2. 面试管理
管理面试流程，包括面试安排、视频面试、面试评价等。

### 3. 合同管理
提供标准合同模板，支持在线签署和存档。

## 技术架构

### 依赖模块
- backend/internal/talent/repository: 人才数据
- backend/internal/talent/scoring: 人才评分
- backend/internal/auth: 用户认证

### 被依赖模块
- frontend/src/features/console/talent: 人才市场前端

### 数据流
```
职位发布 → 人才匹配 → 面试安排 → 合同签订 → 项目启动
```

## API 接口

### HTTP 接口
```
POST /api/v1/talent/recruitment/jobs
GET  /api/v1/talent/recruitment/jobs/:job_id
POST /api/v1/talent/recruitment/jobs/:job_id/match
POST /api/v1/talent/recruitment/interviews
GET  /api/v1/talent/recruitment/contracts/:contract_id
```

### 内部接口
```go
type RecruitmentService interface {
    CreateJob(ctx context.Context, job *Job) error
    FindCandidates(ctx context.Context, jobID string) ([]*Candidate, error)
    ScheduleInterview(ctx context.Context, req *InterviewRequest) error
    CreateContract(ctx context.Context, contract *Contract) error
}
```

## 配置说明

```yaml
recruitment:
  matching:
    min_score: 0.7
    max_candidates: 20
  interview:
    duration: 60m
    reminder_before: 1h
```

## 部署要求

- 端口: 8097
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 完整招聘流程测试
- 性能测试: 匹配算法响应时间 < 1s

## 相关文档

- [Talent Scoring 模块](../scoring/.claude/CLAUDE.md)
- [Talent Repository 模块](../repository/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
