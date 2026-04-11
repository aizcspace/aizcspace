# Context Generator - AI 上下文自动生成

## 📋 模块概述

Context Generator 是 GAAS Platform 的智能上下文生成模块，通过交互式问卷收集项目需求，AI 自动生成项目上下文文件（类似 CLAUDE.md），支持多 CLI 工具共享（Claude Code、Cursor、Windsurf、VS Code Copilot）。

**核心价值**:
- 🤖 **AI 自动生成** - 根据问卷自动生成完整上下文
- 🔄 **多 CLI 共享** - 一次生成，多工具使用
- 📝 **交互式问卷** - 引导式收集项目信息
- 🔧 **智能推荐** - 根据项目类型推荐最佳实践
- 📊 **版本管理** - 上下文文件版本控制和同步

## 技术架构

```
┌─────────────────────────────────────────────────────────────┐
│                    上下文生成流程                            │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  用户                                                        │
│     ↓                                                        │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  交互式问卷 (Interactive Questionnaire)              │  │
│  │  • 项目类型 (Web/Mobile/Desktop/CLI/Library)         │  │
│  │  • 技术栈 (React/Vue/Go/Python/Rust...)             │  │
│  │  • 项目规模 (Small/Medium/Large)                     │  │
│  │  • 团队规模 (Solo/Small/Large)                       │  │
│  │  • 开发阶段 (Planning/Development/Production)        │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  需求分析 (Requirement Analysis)                      │  │
│  │  • 解析用户输入                                       │  │
│  │  • 识别项目特征                                       │  │
│  │  • 提取关键信息                                       │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  模板选择 (Template Selection)                        │  │
│  │  • 根据项目类型选择模板                               │  │
│  │  • 加载最佳实践                                       │  │
│  │  • 自定义配置                                         │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  AI 生成 (AI Generation)                             │  │
│  │  • 使用 LLM 生成上下文                                │  │
│  │  • 填充项目信息                                       │  │
│  │  • 生成代码规范                                       │  │
│  │  • 生成开发指南                                       │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  多 CLI 适配 (Multi-CLI Adaptation)                  │  │
│  │  • Claude Code: .claude/CLAUDE.md                    │  │
│  │  • Cursor: .cursorrules                              │  │
│  │  • Windsurf: .windsurfrules                          │  │
│  │  • VS Code Copilot: .github/copilot-instructions.md │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  版本管理 (Version Control)                          │  │
│  │  • Git 提交                                           │  │
│  │  • 版本标记                                           │  │
│  │  • 同步到工作空间                                     │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
contextgen/
├── questionnaire/        # 问卷系统
│   ├── questions.go     # 问题定义
│   ├── flow.go          # 问卷流程
│   ├── validation.go    # 答案验证
│   └── storage.go       # 答案存储
├── analyzer/             # 需求分析
│   ├── analyzer.go      # 分析器
│   ├── extractor.go     # 信息提取
│   └── classifier.go    # 项目分类
├── template/             # 模板管理
│   ├── templates/       # 模板文件
│   │   ├── web.yaml
│   │   ├── mobile.yaml
│   │   ├── desktop.yaml
│   │   ├── cli.yaml
│   │   └── library.yaml
│   ├── loader.go        # 模板加载
│   └── renderer.go      # 模板渲染
├── generator/            # AI 生成
│   ├── generator.go     # 生成器
│   ├── llm.go           # LLM 调用
│   ├── prompt.go        # 提示词构建
│   └── formatter.go     # 格式化
├── adapter/              # CLI 适配器
│   ├── claude.go        # Claude Code
│   ├── cursor.go        # Cursor
│   ├── windsurf.go      # Windsurf
│   └── copilot.go       # VS Code Copilot
└── version/              # 版本管理
    ├── git.go           # Git 操作
    ├── sync.go          # 同步管理
    └── history.go       # 历史记录
```

## 核心功能

### 1. 交互式问卷

```go
// 问题类型
type QuestionType string

const (
    QuestionTypeSingleChoice   QuestionType = "single_choice"
    QuestionTypeMultipleChoice QuestionType = "multiple_choice"
    QuestionTypeText           QuestionType = "text"
    QuestionTypeNumber         QuestionType = "number"
)

// 问题定义
type Question struct {
    ID          string       `json:"id"`
    Type        QuestionType `json:"type"`
    Text        string       `json:"text"`
    Description string       `json:"description"`
    Required    bool         `json:"required"`
    Options     []Option     `json:"options,omitempty"`
    Validation  *Validation  `json:"validation,omitempty"`
    DependsOn   *Dependency  `json:"depends_on,omitempty"`
}

// 选项
type Option struct {
    Value       string `json:"value"`
    Label       string `json:"label"`
    Description string `json:"description,omitempty"`
}

// 验证规则
type Validation struct {
    MinLength int    `json:"min_length,omitempty"`
    MaxLength int    `json:"max_length,omitempty"`
    Pattern   string `json:"pattern,omitempty"`
    Min       int    `json:"min,omitempty"`
    Max       int    `json:"max,omitempty"`
}

// 依赖条件
type Dependency struct {
    QuestionID string   `json:"question_id"`
    Values     []string `json:"values"`
}

// 问卷服务
type QuestionnaireService struct {
    questions []Question
    storage   storage.Storage
}

// 预定义问题
func (s *QuestionnaireService) GetQuestions() []Question {
    return []Question{
        {
            ID:          "project_type",
            Type:        QuestionTypeSingleChoice,
            Text:        "What type of project are you building?",
            Description: "This helps us provide relevant context and best practices",
            Required:    true,
            Options: []Option{
                {Value: "web", Label: "Web Application", Description: "React, Vue, Angular, etc."},
                {Value: "mobile", Label: "Mobile Application", Description: "React Native, Flutter, Swift, Kotlin"},
                {Value: "desktop", Label: "Desktop Application", Description: "Electron, Tauri, Qt"},
                {Value: "cli", Label: "CLI Tool", Description: "Command-line interface"},
                {Value: "library", Label: "Library/Package", Description: "Reusable code library"},
                {Value: "api", Label: "API/Backend", Description: "REST API, GraphQL, gRPC"},
            },
        },
        {
            ID:          "tech_stack",
            Type:        QuestionTypeMultipleChoice,
            Text:        "What technologies are you using?",
            Description: "Select all that apply",
            Required:    true,
            Options: []Option{
                {Value: "react", Label: "React"},
                {Value: "vue", Label: "Vue"},
                {Value: "angular", Label: "Angular"},
                {Value: "go", Label: "Go"},
                {Value: "python", Label: "Python"},
                {Value: "rust", Label: "Rust"},
                {Value: "typescript", Label: "TypeScript"},
                {Value: "javascript", Label: "JavaScript"},
            },
        },
        {
            ID:          "project_scale",
            Type:        QuestionTypeSingleChoice,
            Text:        "What is the scale of your project?",
            Required:    true,
            Options: []Option{
                {Value: "small", Label: "Small", Description: "< 10k lines of code"},
                {Value: "medium", Label: "Medium", Description: "10k - 100k lines"},
                {Value: "large", Label: "Large", Description: "> 100k lines"},
            },
        },
        {
            ID:          "team_size",
            Type:        QuestionTypeSingleChoice,
            Text:        "How large is your team?",
            Required:    true,
            Options: []Option{
                {Value: "solo", Label: "Solo", Description: "Just me"},
                {Value: "small", Label: "Small Team", Description: "2-5 people"},
                {Value: "medium", Label: "Medium Team", Description: "6-20 people"},
                {Value: "large", Label: "Large Team", Description: "20+ people"},
            },
        },
        {
            ID:          "dev_stage",
            Type:        QuestionTypeSingleChoice,
            Text:        "What stage is your project in?",
            Required:    true,
            Options: []Option{
                {Value: "planning", Label: "Planning", Description: "Just starting"},
                {Value: "development", Label: "Development", Description: "Actively coding"},
                {Value: "production", Label: "Production", Description: "Live and deployed"},
            },
        },
        {
            ID:          "coding_style",
            Type:        QuestionTypeSingleChoice,
            Text:        "What coding style do you prefer?",
            Required:    false,
            Options: []Option{
                {Value: "functional", Label: "Functional"},
                {Value: "oop", Label: "Object-Oriented"},
                {Value: "mixed", Label: "Mixed"},
            },
        },
        {
            ID:          "test_coverage",
            Type:        QuestionTypeSingleChoice,
            Text:        "What is your target test coverage?",
            Required:    false,
            Options: []Option{
                {Value: "none", Label: "No tests"},
                {Value: "basic", Label: "Basic (> 50%)"},
                {Value: "good", Label: "Good (> 80%)"},
                {Value: "excellent", Label: "Excellent (> 90%)"},
            },
        },
        {
            ID:          "documentation",
            Type:        QuestionTypeSingleChoice,
            Text:        "How detailed should the documentation be?",
            Required:    false,
            Options: []Option{
                {Value: "minimal", Label: "Minimal", Description: "Just the basics"},
                {Value: "standard", Label: "Standard", Description: "README + API docs"},
                {Value: "comprehensive", Label: "Comprehensive", Description: "Full documentation site"},
            },
        },
    }
}

// 提交答案
func (s *QuestionnaireService) SubmitAnswers(
    ctx context.Context,
    userID string,
    answers map[string]interface{},
) error {
    // 1. 验证答案
    if err := s.validateAnswers(answers); err != nil {
        return err
    }

    // 2. 保存答案
    return s.storage.SaveAnswers(ctx, userID, answers)
}

// 验证答案
func (s *QuestionnaireService) validateAnswers(answers map[string]interface{}) error {
    for _, question := range s.questions {
        answer, exists := answers[question.ID]
        
        // 检查必填
        if question.Required && !exists {
            return fmt.Errorf("question %s is required", question.ID)
        }

        if !exists {
            continue
        }

        // 检查依赖
        if question.DependsOn != nil {
            depAnswer, depExists := answers[question.DependsOn.QuestionID]
            if !depExists {
                continue
            }
            
            satisfied := false
            for _, value := range question.DependsOn.Values {
                if depAnswer == value {
                    satisfied = true
                    break
                }
            }
            
            if !satisfied {
                continue
            }
        }

        // 类型验证
        switch question.Type {
        case QuestionTypeSingleChoice:
            // 验证是否在选项中
            valid := false
            for _, opt := range question.Options {
                if answer == opt.Value {
                    valid = true
                    break
                }
            }
            if !valid {
                return fmt.Errorf("invalid answer for question %s", question.ID)
            }
        case QuestionTypeText:
            str, ok := answer.(string)
            if !ok {
                return fmt.Errorf("answer for question %s must be string", question.ID)
            }
            if question.Validation != nil {
                if len(str) < question.Validation.MinLength {
                    return fmt.Errorf("answer too short for question %s", question.ID)
                }
                if question.Validation.MaxLength > 0 && len(str) > question.Validation.MaxLength {
                    return fmt.Errorf("answer too long for question %s", question.ID)
                }
            }
        }
    }

    return nil
}
```

### 2. AI 生成器

```go
// 上下文生成器
type ContextGenerator struct {
    llm      *openai.Client
    template *TemplateLoader
}

// 生成上下文
func (g *ContextGenerator) Generate(
    ctx context.Context,
    answers map[string]interface{},
) (*GeneratedContext, error) {
    // 1. 加载模板
    projectType := answers["project_type"].(string)
    template, err := g.template.Load(projectType)
    if err != nil {
        return nil, err
    }

    // 2. 构建提示词
    prompt := g.buildPrompt(template, answers)

    // 3. 调用 LLM 生成
    resp, err := g.llm.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
        Model: "gpt-4",
        Messages: []openai.ChatCompletionMessage{
            {
                Role:    "system",
                Content: "You are an expert software architect. Generate a comprehensive project context file based on the user's requirements.",
            },
            {
                Role:    "user",
                Content: prompt,
            },
        },
        Temperature: 0.7,
        MaxTokens:   4000,
    })

    if err != nil {
        return nil, err
    }

    content := resp.Choices[0].Message.Content

    // 4. 解析和格式化
    context := &GeneratedContext{
        ProjectType:  projectType,
        TechStack:    answers["tech_stack"].([]string),
        Content:      content,
        GeneratedAt:  time.Now(),
    }

    return context, nil
}

// 构建提示词
func (g *ContextGenerator) buildPrompt(
    template *Template,
    answers map[string]interface{},
) string {
    var prompt strings.Builder

    prompt.WriteString("Generate a project context file with the following information:\n\n")
    
    prompt.WriteString("## Project Information\n")
    prompt.WriteString(fmt.Sprintf("- Type: %s\n", answers["project_type"]))
    prompt.WriteString(fmt.Sprintf("- Tech Stack: %v\n", answers["tech_stack"]))
    prompt.WriteString(fmt.Sprintf("- Scale: %s\n", answers["project_scale"]))
    prompt.WriteString(fmt.Sprintf("- Team Size: %s\n", answers["team_size"]))
    prompt.WriteString(fmt.Sprintf("- Development Stage: %s\n", answers["dev_stage"]))
    prompt.WriteString("\n")

    prompt.WriteString("## Requirements\n")
    prompt.WriteString("Please generate a comprehensive context file that includes:\n")
    prompt.WriteString("1. Project Overview\n")
    prompt.WriteString("2. Technology Stack Details\n")
    prompt.WriteString("3. Code Organization and Structure\n")
    prompt.WriteString("4. Coding Standards and Best Practices\n")
    prompt.WriteString("5. Testing Strategy\n")
    prompt.WriteString("6. Documentation Requirements\n")
    prompt.WriteString("7. Development Workflow\n")
    prompt.WriteString("8. Common Commands\n")
    prompt.WriteString("\n")

    prompt.WriteString("## Template\n")
    prompt.WriteString("Use this template as a guide:\n")
    prompt.WriteString(template.Content)

    return prompt.String()
}

// 生成的上下文
type GeneratedContext struct {
    ProjectType string    `json:"project_type"`
    TechStack   []string  `json:"tech_stack"`
    Content     string    `json:"content"`
    GeneratedAt time.Time `json:"generated_at"`
}
```

### 3. 多 CLI 适配器

```go
// CLI 适配器接口
type CLIAdapter interface {
    GetFilePath() string
    Format(content string) string
    Validate(content string) error
}

// Claude Code 适配器
type ClaudeAdapter struct{}

func (a *ClaudeAdapter) GetFilePath() string {
    return ".claude/CLAUDE.md"
}

func (a *ClaudeAdapter) Format(content string) string {
    // Claude Code 使用 Markdown 格式
    return content
}

func (a *ClaudeAdapter) Validate(content string) error {
    // 验证 Markdown 格式
    return nil
}

// Cursor 适配器
type CursorAdapter struct{}

func (a *CursorAdapter) GetFilePath() string {
    return ".cursorrules"
}

func (a *CursorAdapter) Format(content string) string {
    // Cursor 使用简化格式
    var formatted strings.Builder
    
    // 提取关键部分
    formatted.WriteString("# Project Rules\n\n")
    formatted.WriteString(content)
    
    return formatted.String()
}

func (a *CursorAdapter) Validate(content string) error {
    return nil
}

// Windsurf 适配器
type WindsurfAdapter struct{}

func (a *WindsurfAdapter) GetFilePath() string {
    return ".windsurfrules"
}

func (a *WindsurfAdapter) Format(content string) string {
    // Windsurf 格式
    return content
}

func (a *WindsurfAdapter) Validate(content string) error {
    return nil
}

// VS Code Copilot 适配器
type CopilotAdapter struct{}

func (a *CopilotAdapter) GetFilePath() string {
    return ".github/copilot-instructions.md"
}

func (a *CopilotAdapter) Format(content string) string {
    // Copilot 使用 Markdown 格式
    return content
}

func (a *CopilotAdapter) Validate(content string) error {
    return nil
}

// 适配器管理器
type AdapterManager struct {
    adapters map[string]CLIAdapter
}

func NewAdapterManager() *AdapterManager {
    return &AdapterManager{
        adapters: map[string]CLIAdapter{
            "claude":   &ClaudeAdapter{},
            "cursor":   &CursorAdapter{},
            "windsurf": &WindsurfAdapter{},
            "copilot":  &CopilotAdapter{},
        },
    }
}

// 生成所有 CLI 配置文件
func (m *AdapterManager) GenerateAll(
    ctx context.Context,
    workspaceDir string,
    content string,
) error {
    for name, adapter := range m.adapters {
        // 1. 格式化内容
        formatted := adapter.Format(content)

        // 2. 验证内容
        if err := adapter.Validate(formatted); err != nil {
            return fmt.Errorf("validation failed for %s: %w", name, err)
        }

        // 3. 写入文件
        filePath := filepath.Join(workspaceDir, adapter.GetFilePath())
        if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
            return err
        }

        if err := os.WriteFile(filePath, []byte(formatted), 0644); err != nil {
            return err
        }
    }

    return nil
}
```

### 4. 版本管理

```go
// 版本管理服务
type VersionService struct {
    git     *git.Repository
    storage storage.Storage
}

// 提交上下文文件
func (s *VersionService) CommitContext(
    ctx context.Context,
    workspaceDir string,
    message string,
) error {
    // 1. 打开 Git 仓库
    repo, err := git.PlainOpen(workspaceDir)
    if err != nil {
        return err
    }

    // 2. 添加文件
    worktree, err := repo.Worktree()
    if err != nil {
        return err
    }

    files := []string{
        ".claude/CLAUDE.md",
        ".cursorrules",
        ".windsurfrules",
        ".github/copilot-instructions.md",
    }

    for _, file := range files {
        if _, err := worktree.Add(file); err != nil {
            // 文件可能不存在，忽略错误
            continue
        }
    }

    // 3. 提交
    _, err = worktree.Commit(message, &git.CommitOptions{
        Author: &object.Signature{
            Name:  "GAAS Context Generator",
            Email: "context@gaas.ai",
            When:  time.Now(),
        },
    })

    return err
}

// 同步到工作空间
func (s *VersionService) SyncToWorkspace(
    ctx context.Context,
    userID string,
    workspaceID string,
) error {
    // 1. 获取最新上下文
    context, err := s.storage.GetLatestContext(ctx, userID)
    if err != nil {
        return err
    }

    // 2. 推送到工作空间 Pod
    // 实际实现需要调用 K8S API
    
    return nil
}
```

## API 接口

```
# 问卷
GET    /v2/contextgen/questions          # 获取问卷
POST   /v2/contextgen/answers            # 提交答案

# 生成
POST   /v2/contextgen/generate           # 生成上下文
GET    /v2/contextgen/preview            # 预览生成结果

# 版本管理
GET    /v2/contextgen/versions           # 获取版本列表
POST   /v2/contextgen/commit             # 提交版本
POST   /v2/contextgen/sync               # 同步到工作空间
```

## 使用示例

### 1. 完整流程

```bash
# 1. 获取问卷
curl -X GET https://api.gaas.ai/v2/contextgen/questions

# 2. 提交答案
curl -X POST https://api.gaas.ai/v2/contextgen/answers \
  -H "Authorization: Bearer TOKEN" \
  -d '{
    "project_type": "web",
    "tech_stack": ["react", "typescript", "go"],
    "project_scale": "medium",
    "team_size": "small",
    "dev_stage": "development"
  }'

# 3. 生成上下文
curl -X POST https://api.gaas.ai/v2/contextgen/generate \
  -H "Authorization: Bearer TOKEN"

# 4. 同步到工作空间
curl -X POST https://api.gaas.ai/v2/contextgen/sync \
  -H "Authorization: Bearer TOKEN" \
  -d '{"workspace_id": "ws-123"}'
```

## 开发要点

1. **问卷设计**
   - 问题简洁明了
   - 提供清晰的选项说明
   - 支持条件显示
   - 验证用户输入

2. **AI 生成**
   - 使用高质量提示词
   - 提供充足的上下文
   - 验证生成结果
   - 支持人工修改

3. **多 CLI 兼容**
   - 了解各 CLI 的格式要求
   - 保持核心内容一致
   - 适配特定格式
   - 定期更新适配器

4. **版本管理**
   - Git 集成
   - 版本标记
   - 变更追踪
   - 回滚支持

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0
