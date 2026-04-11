---
name: go-coding-rules
description: Go 代码规范和最佳实践
---

# Go 代码规范

## 命名规范

### 包名
- 使用小写单词，不使用下划线或驼峰
- 简短、清晰、有意义
- 避免使用通用名称如 `util`, `common`, `helper`

```go
// Good
package user
package orderrepository
package httphandler

// Bad
package userUtils
package common
package helpers
```

### 变量名
- 驼峰命名法
- 简短但有意义
- 局部变量用短名，全局变量用长名

```go
// 局部变量 - 短
for i := 0; i < n; i++ {}
for _, v := range users {}

// 全局变量 - 长
var UserRepository repository.UserRepository
var HTTPClient *http.Client
```

### 常量名
- 驼峰命名法
- 导出常量首字母大写

```go
const MaxRetries = 3
const defaultTimeout = 30 * time.Second
```

### 接口名
- 方法名 + "er" 后缀
- 或多个方法组合描述

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type WriteCloser interface {
    Write(p []byte) (n int, err error)
    Close() error
}
```

## 代码结构

### 包组织
```
internal/
├── domain/          # 领域模型和接口
│   ├── model/       # 领域模型
│   ├── repository/  # 仓储接口
│   └── service/     # 领域服务接口
├── application/     # 应用层
│   ├── dto/         # 数据传输对象
│   └── service/     # 应用服务
├── infrastructure/  # 基础设施层
│   ├── persistence/ # 持久化实现
│   └── http/        # HTTP 处理
└── interfaces/      # 接口适配层
    └── http/        # HTTP 控制器
```

### 错误处理
```go
// 创建错误
var ErrUserNotFound = errors.New("user not found")

// 包装错误
if err != nil {
    return fmt.Errorf("failed to get user: %w", err)
}

// 错误判断
if errors.Is(err, ErrUserNotFound) {
    // 处理用户不存在
}
```

### 上下文使用
```go
// 函数第一个参数
func GetUser(ctx context.Context, id string) (*User, error) {
    // 传递 context
    row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = ?", id)
    // ...
}

// 不要存储 context
// Bad
type UserService struct {
    ctx context.Context  // 不要这样做
}
```

## 最佳实践

### 接口设计
- 小接口优于大接口
- 接口定义在使用方
- 不要提前抽象

```go
// Good - 小接口
type Stringer interface {
    String() string
}

// 接口定义在使用方
func Print(s Stringer) {
    fmt.Println(s.String())
}
```

### 并发模式
```go
// 使用 errgroup 管理 goroutine
g, ctx := errgroup.WithContext(ctx)

for _, task := range tasks {
    task := task // 避免闭包陷阱
    g.Go(func() error {
        return processTask(ctx, task)
    })
}

if err := g.Wait(); err != nil {
    return err
}
```

### 资源管理
```go
// 使用 defer 关闭资源
f, err := os.Open(file)
if err != nil {
    return err
}
defer f.Close()

// 检查关闭错误
func processFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer func() {
        if cerr := f.Close(); cerr != nil {
            err = errors.Join(err, cerr)
        }
    }()
    // ...
    return err
}
```

## 测试规范

### 表驱动测试
```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive", 1, 2, 3},
        {"negative", -1, -2, -3},
        {"zero", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### Mock 生成
```go
//go:generate mockgen -source=repository.go -destination=mock_repository.go -package=mock

type UserRepository interface {
    GetByID(ctx context.Context, id string) (*User, error)
    Create(ctx context.Context, user *User) error
}
```

## 性能优化

### 避免不必要的分配
```go
// Bad - 每次都会分配
func sum(nums []int) int {
    var result *int = new(int)
    for _, n := range nums {
        *result += n
    }
    return *result
}

// Good
func sum(nums []int) int {
    var result int
    for _, n := range nums {
        result += n
    }
    return result
}
```

### 使用 sync.Pool
```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func process() {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer bufferPool.Put(buf)

    buf.Reset()
    // 使用 buffer
}
```

## 日志规范

### 结构化日志
```go
// 使用 slog
slog.Info("user created",
    "user_id", user.ID,
    "email", user.Email,
    "created_at", user.CreatedAt,
)

slog.Error("failed to create user",
    "error", err,
    "user_email", email,
)
```

### 日志级别
- Debug: 开发调试信息
- Info: 正常操作信息
- Warn: 警告，需要注意但不影响功能
- Error: 错误，功能受影响
