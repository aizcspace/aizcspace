# VPhone Templates 模块

## 模块概述

虚拟电话模板管理，提供通话脚本、短信模板、语音提示等模板的管理和渲染功能。

**核心特性**:
- 模板管理
- 变量替换
- 多语言支持
- 模板版本控制
- 模板预览

## 核心功能

### 1. 模板引擎
渲染模板内容。

**技术实现**:
```go
type TemplateEngine struct {
    templates map[string]*template.Template
}

func (te *TemplateEngine) Render(templateName string, data map[string]interface{}) (string, error) {
    tmpl := te.templates[templateName]
    var buf bytes.Buffer
    err := tmpl.Execute(&buf, data)
    return buf.String(), err
}
```

### 2. 模板管理器
管理模板的 CRUD 操作。

### 3. 变量解析
解析和替换模板变量。

## 技术架构

### 依赖模块
- text/template: Go 模板引擎
- PostgreSQL: 模板存储

### 被依赖模块
- backend/internal/vphone/service: 电话服务

### 数据流
```
模板定义 → 变量注入 → 模板渲染 → 内容输出
```

## API 接口

### 内部接口
```go
type TemplateService interface {
    CreateTemplate(ctx context.Context, template *Template) error
    RenderTemplate(ctx context.Context, name string, data map[string]interface{}) (string, error)
    ListTemplates(ctx context.Context) ([]*Template, error)
}
```

## 配置说明

```yaml
templates:
  default_language: en
  cache_enabled: true
```

## 模板示例

```
Hello {{.Name}},

Your verification code is: {{.Code}}

This code will expire in {{.ExpiryMinutes}} minutes.
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
