# Talent Reporting 模块

## 模块概述

人才市场报表生成服务，提供各类统计报表、数据分析和可视化图表。支持自定义报表和定时生成。

**核心特性**:
- 多维度数据统计
- 自定义报表模板
- 定时报表生成
- 数据导出 (PDF/Excel)
- 趋势分析

## 核心功能

### 1. 报表生成器
根据模板和数据源生成各类报表。

**技术实现**:
```go
type ReportGenerator struct {
    templates map[string]*ReportTemplate
    dataSource DataSource
}

func (rg *ReportGenerator) Generate(ctx context.Context, reportType string, params map[string]interface{}) (*Report, error) {
    template := rg.templates[reportType]
    data := rg.dataSource.Query(ctx, template.Query, params)
    return template.Render(data), nil
}
```

### 2. 数据聚合
从多个数据源聚合数据，进行统计分析。

### 3. 导出服务
支持将报表导出为 PDF、Excel 等格式。

## 技术架构

### 依赖模块
- backend/internal/talent/repository: 人才数据
- backend/internal/talent/monitoring: 监控数据
- PostgreSQL: 数据查询

### 被依赖模块
- frontend/src/features/console/talent: 人才市场前端

### 数据流
```
数据查询 → 数据聚合 → 报表渲染 → 格式转换 → 文件导出
```

## API 接口

### HTTP 接口
```
POST /api/v1/talent/reporting/generate
GET  /api/v1/talent/reporting/reports/:report_id
GET  /api/v1/talent/reporting/reports/:report_id/download
GET  /api/v1/talent/reporting/templates
```

### 内部接口
```go
type ReportingService interface {
    GenerateReport(ctx context.Context, req *GenerateReportRequest) (*Report, error)
    GetReport(ctx context.Context, reportID string) (*Report, error)
    ExportReport(ctx context.Context, reportID string, format string) ([]byte, error)
    ListTemplates(ctx context.Context) ([]*ReportTemplate, error)
}
```

## 配置说明

```yaml
reporting:
  templates_dir: /etc/gaas/report-templates
  output_dir: /var/gaas/reports
  retention_days: 30
  formats:
    - pdf
    - excel
    - csv
```

## 部署要求

- 端口: 8098
- 副本数: 2
- 资源限制: CPU 2 核, 内存 4GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 报表生成完整性测试
- 性能测试: 生成大型报表 < 30s

## 相关文档

- [Talent Monitoring 模块](../monitoring/.claude/CLAUDE.md)
- [Talent Repository 模块](../repository/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
