# Talent Scoring 模块

## 模块概述

人才评分系统，基于多维度指标对人才进行综合评分。包括技能评估、项目经验、工作质量、信誉度等维度，为雇主提供客观的人才评价参考。

**核心特性**:
- 多维度评分体系
- 动态权重调整
- 历史数据分析
- 信誉度计算
- 排名系统

## 核心功能

### 1. 评分引擎
综合多个维度的数据，计算人才的综合评分。

**技术实现**:
```go
type ScoringEngine struct {
    weights map[string]float64
    repo    *TalentRepository
}

func (se *ScoringEngine) CalculateScore(ctx context.Context, talentID string) (float64, error) {
    metrics := se.collectMetrics(talentID)
    score := 0.0
    for dimension, value := range metrics {
        score += value * se.weights[dimension]
    }
    return score, nil
}
```

### 2. 技能评估
评估人才的技能水平，包括技能广度和深度。

### 3. 信誉系统
基于历史项目表现和客户评价计算信誉度。

## 技术架构

### 依赖模块
- backend/internal/talent/repository: 人才数据访问
- backend/internal/talent/project: 项目数据

### 被依赖模块
- frontend/src/features/console/talent: 人才市场前端
- backend/internal/talent/recruitment: 人才招聘

### 数据流
```
数据采集 → 指标计算 → 权重应用 → 综合评分 → 排名更新
```

## API 接口

### HTTP 接口
```
GET  /api/v1/talent/scoring/:talent_id
POST /api/v1/talent/scoring/recalculate
GET  /api/v1/talent/scoring/rankings
```

### 内部接口
```go
type ScoringService interface {
    CalculateScore(ctx context.Context, talentID string) (float64, error)
    GetScore(ctx context.Context, talentID string) (*TalentScore, error)
    RecalculateAll(ctx context.Context) error
    GetRankings(ctx context.Context, limit int) ([]*TalentRanking, error)
}
```

## 配置说明

```yaml
scoring:
  dimensions:
    skill_level: 0.3
    project_experience: 0.25
    work_quality: 0.25
    reputation: 0.2
  recalculation_interval: 24h
```

## 部署要求

- 端口: 8096
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 验证评分算法准确性
- 性能测试: 批量评分 1000 人才 < 10s

## 相关文档

- [Talent Repository 模块](../repository/.claude/CLAUDE.md)
- [Talent Monitoring 模块](../monitoring/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
