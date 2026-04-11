# 技能共享机制

## 架构设计

技能在工作台间共享，支持版本管理和依赖管理。

## 技能定义

```yaml
skill:
  id: code-generation
  name: 代码生成
  version: 1.0.0
  description: 根据需求生成代码

  # 支持的工具
  tools:
    - claude
    - gemini
    - openai

  # 输入参数
  inputs:
    - name: requirement
      type: string
      required: true
    - name: language
      type: string
      default: go

  # 输出
  outputs:
    - name: code
      type: string
    - name: explanation
      type: string

  # 依赖技能
  dependencies:
    - skill: code-review
      version: ^1.0.0
```

## 技能执行

```go
executor := skill.NewExecutor(toolManager, skillRegistry)

result, err := executor.Execute(ctx, "code-generation", map[string]interface{}{
    "requirement": "实现用户登录",
    "language":    "go",
})
```

## 技能市场

- 技能发布和下载
- 版本管理
- 评分和评论
- 使用统计

## 共享配置

```yaml
shared_skills:
  - code-generation
  - code-review
  - refactoring
  - documentation
  - testing
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
