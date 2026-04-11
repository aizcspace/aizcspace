# Domain 领域层模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **DDD (Domain-Driven Design)**: `../../references/ddd-examples/`
  - 核心文件: `ddd/domain/model/` - 领域模型
  - 核心文件: `ddd/domain/repository/` - 仓储接口
  - 核心文件: `ddd/domain/service/` - 领域服务
  - 用途: DDD 架构、领域建模、业务逻辑封装

- **go-ddd**: `../../references/go-ddd/`
  - 核心文件: `go-ddd/domain/entity/` - 实体定义
  - 核心文件: `go-ddd/domain/valueobject/` - 值对象
  - 核心文件: `go-ddd/domain/aggregate/` - 聚合根
  - 用途: Go 语言 DDD 实践、领域事件

- **CQRS**: `../../references/cqrs/`
  - 核心文件: `cqrs/command/` - 命令模式
  - 核心文件: `cqrs/query/` - 查询模式
  - 核心文件: `cqrs/event/` - 事件溯源
  - 用途: 命令查询职责分离、事件驱动

### 辅助参考
- **Event Sourcing**: `../../references/eventsourcing/`
  - 核心文件: `eventsourcing/eventstore/` - 事件存储
  - 用途: 事件溯源、事件回放

- **Specification Pattern**: `../../references/specification/`
  - 核心文件: `specification/specification.go` - 规约模式
  - 用途: 业务规则封装、查询条件组合

### 架构对比

**DDD 架构**:
```
DDD:
├── Domain Layer (领域层)
│   ├── Entity (实体)
│   ├── Value Object (值对象)
│   ├── Aggregate (聚合)
│   ├── Domain Service (领域服务)
│   ├── Domain Event (领域事件)
│   └── Repository Interface (仓储接口)
├── Application Layer (应用层)
│   ├── Application Service (应用服务)
│   ├── DTO (数据传输对象)
│   └── Use Cases (用例)
├── Infrastructure Layer (基础设施层)
│   ├── Repository Implementation (仓储实现)
│   ├── External Services (外部服务)
│   └── Persistence (持久化)
└── Interface Layer (接口层)
    ├── REST API (REST API)
    ├── GraphQL (GraphQL)
    └── gRPC (gRPC)
```

**CQRS 架构**:
```
CQRS:
├── Command Side (命令端)
│   ├── Commands (命令)
│   ├── Command Handlers (命令处理器)
│   ├── Write Model (写模型)
│   └── Event Store (事件存储)
├── Query Side (查询端)
│   ├── Queries (查询)
│   ├── Query Handlers (查询处理器)
│   ├── Read Model (读模型)
│   └── Projections (投影)
├── Event Bus (事件总线)
│   ├── Event Publisher (事件发布)
│   ├── Event Subscriber (事件订阅)
│   └── Event Handler (事件处理)
└── Synchronization (同步)
    ├── Eventual Consistency (最终一致性)
    └── Saga Pattern (Saga 模式)
```

**GAAS Domain 适配**:
```
GAAS Domain:
├── Models - 参考 DDD Entity
│   ├── User (用户实体)
│   ├── Workspace (工作空间聚合根)
│   ├── Workflow (工作流聚合根)
│   ├── Model (AI 模型实体)
│   ├── Credit (积分实体)
│   └── Investment (投资实体)
├── Value Objects - 参考 DDD Value Object
│   ├── Email (邮箱)
│   ├── Money (金额)
│   ├── Period (时间段)
│   └── Address (地址)
├── Repository - 参考 DDD Repository
│   ├── 仓储接口定义
│   ├── 查询规约
│   ├── 分页支持
│   └── 事务管理
├── Service - 参考 DDD Domain Service
│   ├── 跨聚合业务逻辑
│   ├── 复杂业务规则
│   ├── 领域计算
│   └── 策略模式
└── Event - 参考 CQRS Event
    ├── 领域事件定义
    ├── 事件发布
    ├── 事件订阅
    └── 事件溯源（可选）
```

### 代码示例

参考 `ddd/domain/model/aggregate.go:50-150`:
```go
// 工作空间聚合根（参考 DDD Aggregate Root）
type Workspace struct {
    // 实体标识
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    OwnerID   string    `json:"owner_id"`

    // 值对象
    Settings  WorkspaceSettings `json:"settings"`

    // 实体集合
    Members   []*Member         `json:"members"`

    // 审计字段
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty"`

    // 领域事件（参考 DDD Domain Event）
    events []DomainEvent
}

// 业务方法（参考 DDD Business Logic）
func (w *Workspace) AddMember(userID string, role MemberRole) error {
    // 1. 业务规则验证
    if w.HasMember(userID) {
        return errors.New("user already a member")
    }

    if len(w.Members) >= w.Settings.MaxMembers {
        return errors.New("workspace member limit reached")
    }

    // 2. 执行业务逻辑
    member := &Member{
        ID:          uuid.New().String(),
        UserID:      userID,
        WorkspaceID: w.ID,
        Role:        role,
        JoinedAt:    time.Now(),
    }

    w.Members = append(w.Members, member)
    w.UpdatedAt = time.Now()

    // 3. 发布领域事件（参考 DDD Domain Event）
    w.AddEvent(&MemberAddedEvent{
        WorkspaceID: w.ID,
        UserID:      userID,
        Role:        role,
        OccurredAt:  time.Now(),
    })

    return nil
}

// 移除成员
func (w *Workspace) RemoveMember(userID string) error {
    // 1. 业务规则：不能移除所有者
    if userID == w.OwnerID {
        return errors.New("cannot remove workspace owner")
    }

    // 2. 查找成员
    index := -1
    for i, m := range w.Members {
        if m.UserID == userID {
            index = i
            break
        }
    }

    if index == -1 {
        return errors.New("member not found")
    }

    // 3. 移除成员
    w.Members = append(w.Members[:index], w.Members[index+1:]...)
    w.UpdatedAt = time.Now()

    // 4. 发布事件
    w.AddEvent(&MemberRemovedEvent{
        WorkspaceID: w.ID,
        UserID:      userID,
        OccurredAt:  time.Now(),
    })

    return nil
}

// 领域事件管理（参考 DDD Event Handling）
func (w *Workspace) AddEvent(event DomainEvent) {
    w.events = append(w.events, event)
}

func (w *Workspace) GetEvents() []DomainEvent {
    return w.events
}

func (w *Workspace) ClearEvents() {
    w.events = nil
}
```

参考 `ddd/domain/valueobject/money.go:20-100`:
```go
// 值对象：金额（参考 DDD Value Object）
type Money struct {
    Amount   int64  `json:"amount"`   // 以分为单位
    Currency string `json:"currency"` // 货币代码
}

// 创建金额（参考 DDD Value Object Factory）
func NewMoney(amount float64, currency string) (Money, error) {
    // 验证货币代码
    if !isValidCurrency(currency) {
        return Money{}, errors.New("invalid currency")
    }

    // 转换为分
    cents := int64(amount * 100)

    return Money{
        Amount:   cents,
        Currency: currency,
    }, nil
}

// 值对象方法（参考 DDD Value Object Behavior）
func (m Money) Add(other Money) (Money, error) {
    // 业务规则：只能相同货币相加
    if m.Currency != other.Currency {
        return Money{}, errors.New("cannot add different currencies")
    }

    return Money{
        Amount:   m.Amount + other.Amount,
        Currency: m.Currency,
    }, nil
}

func (m Money) Subtract(other Money) (Money, error) {
    if m.Currency != other.Currency {
        return Money{}, errors.New("cannot subtract different currencies")
    }

    if m.Amount < other.Amount {
        return Money{}, errors.New("insufficient amount")
    }

    return Money{
        Amount:   m.Amount - other.Amount,
        Currency: m.Currency,
    }, nil
}

func (m Money) Multiply(factor float64) Money {
    return Money{
        Amount:   int64(float64(m.Amount) * factor),
        Currency: m.Currency,
    }
}

// 值对象相等性（参考 DDD Value Object Equality）
func (m Money) Equals(other Money) bool {
    return m.Amount == other.Amount && m.Currency == other.Currency
}

// 格式化显示
func (m Money) String() string {
    amount := float64(m.Amount) / 100
    return fmt.Sprintf("%.2f %s", amount, m.Currency)
}
```

参考 `ddd/domain/repository/repository.go:20-100`:
```go
// 仓储接口（参考 DDD Repository Pattern）
type WorkspaceRepository interface {
    // 基本 CRUD
    Save(ctx context.Context, workspace *Workspace) error
    FindByID(ctx context.Context, id string) (*Workspace, error)
    Delete(ctx context.Context, id string) error

    // 查询方法（参考 DDD Specification Pattern）
    FindByOwner(ctx context.Context, ownerID string) ([]*Workspace, error)
    FindByMember(ctx context.Context, userID string) ([]*Workspace, error)
    FindBySpec(ctx context.Context, spec Specification) ([]*Workspace, error)

    // 分页查询
    List(ctx context.Context, filter *WorkspaceFilter, page, pageSize int) ([]*Workspace, int64, error)

    // 事务支持
    WithTransaction(ctx context.Context, fn func(repo WorkspaceRepository) error) error
}

// 查询规约（参考 Specification Pattern）
type Specification interface {
    IsSatisfiedBy(workspace *Workspace) bool
    ToSQL() (string, []interface{})
}

// 组合规约
type AndSpecification struct {
    specs []Specification
}

func (s *AndSpecification) IsSatisfiedBy(workspace *Workspace) bool {
    for _, spec := range s.specs {
        if !spec.IsSatisfiedBy(workspace) {
            return false
        }
    }
    return true
}

func (s *AndSpecification) ToSQL() (string, []interface{}) {
    var conditions []string
    var args []interface{}

    for _, spec := range s.specs {
        sql, specArgs := spec.ToSQL()
        conditions = append(conditions, sql)
        args = append(args, specArgs...)
    }

    return strings.Join(conditions, " AND "), args
}
```

参考 `cqrs/event/event.go:20-100`:
```go
// 领域事件（参考 CQRS Domain Event）
type DomainEvent interface {
    EventID() string
    EventType() string
    OccurredAt() time.Time
    AggregateID() string
}

// 基础事件
type BaseEvent struct {
    ID          string    `json:"id"`
    Type        string    `json:"type"`
    AggregateId string    `json:"aggregate_id"`
    Timestamp   time.Time `json:"timestamp"`
}

func (e BaseEvent) EventID() string      { return e.ID }
func (e BaseEvent) EventType() string    { return e.Type }
func (e BaseEvent) OccurredAt() time.Time { return e.Timestamp }
func (e BaseEvent) AggregateID() string  { return e.AggregateId }

// 具体事件
type WorkspaceCreatedEvent struct {
    BaseEvent
    WorkspaceID string `json:"workspace_id"`
    OwnerID     string `json:"owner_id"`
    Name        string `json:"name"`
}

type MemberAddedEvent struct {
    BaseEvent
    WorkspaceID string     `json:"workspace_id"`
    UserID      string     `json:"user_id"`
    Role        MemberRole `json:"role"`
}

// 事件分发器（参考 CQRS Event Bus）
type EventDispatcher struct {
    handlers map[string][]EventHandler
    mu       sync.RWMutex
}

type EventHandler func(ctx context.Context, event DomainEvent) error

// 注册事件处理器
func (d *EventDispatcher) Register(eventType string, handler EventHandler) {
    d.mu.Lock()
    defer d.mu.Unlock()

    d.handlers[eventType] = append(d.handlers[eventType], handler)
}

// 分发事件
func (d *EventDispatcher) Dispatch(ctx context.Context, event DomainEvent) error {
    d.mu.RLock()
    handlers := d.handlers[event.EventType()]
    d.mu.RUnlock()

    for _, handler := range handlers {
        if err := handler(ctx, event); err != nil {
            slog.Error("event handler failed",
                "event_type", event.EventType(),
                "event_id", event.EventID(),
                "error", err,
            )
            // 继续处理其他处理器
        }
    }

    return nil
}
```

### 核心创新

**相比传统 DDD 的扩展**:
1. **事件溯源支持**: 可选的事件溯源机制，支持事件回放和审计
2. **多租户隔离**: 领域模型内置多租户支持，自动隔离数据
3. **软删除**: 所有聚合根支持软删除，保留历史数据
4. **乐观锁**: 使用版本号实现乐观锁，避免并发冲突
5. **审计日志**: 自动记录所有领域事件和状态变更
6. **规约模式**: 使用规约模式封装复杂查询条件
7. **CQRS 集成**: 命令和查询分离，提升性能和可扩展性

## 模块职责

Domain 模块是 DDD（领域驱动设计）的核心层，负责：
1. 定义领域模型和实体
2. 定义仓储接口
3. 定义领域服务
4. 定义领域事件
5. 封装业务规则和逻辑
6. 保持领域纯净性（不依赖外部框架）

## 目录结构

```
domain/
├── models/            # 领域模型
│   ├── user.go       # 用户实体
│   ├── workspace.go  # 工作空间实体
│   ├── workflow.go   # 工作流实体
│   ├── model.go      # AI 模型实体
│   ├── credit.go     # 积分实体
│   └── project.go    # 项目实体
├── repository/        # 仓储接口
│   ├── user.go       # 用户仓储
│   ├── workspace.go  # 工作空间仓储
│   ├── workflow.go   # 工作流仓储
│   ├── model.go      # 模型仓储
│   └── credit.go     # 积分仓储
├── service/           # 领域服务
│   ├── auth.go       # 认证服务
│   ├── credit.go     # 积分服务
│   ├── investment.go # 投资服务
│   └── workflow.go   # 工作流服务
├── event/             # 领域事件
│   ├── user.go       # 用户事件
│   ├── credit.go     # 积分事件
│   ├── workflow.go   # 工作流事件
│   └── dispatcher.go # 事件分发器
└── valueobject/       # 值对象
    ├── email.go      # 邮箱
    ├── money.go      # 金额
    └── period.go     # 时间段
```

## 领域模型

### 1. 用户实体

```go
// 用户实体
type User struct {
    ID            string    `json:"id"`
    Email         Email     `json:"email"`
    Username      string    `json:"username"`
    PasswordHash  string    `json:"-"`
    Status        UserStatus `json:"status"`
    Role          UserRole  `json:"role"`
    Profile       *UserProfile `json:"profile"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
    LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
}

// 用户状态
type UserStatus string
const (
    UserStatusActive    UserStatus = "active"
    UserStatusInactive  UserStatus = "inactive"
    UserStatusSuspended UserStatus = "suspended"
    UserStatusBanned    UserStatus = "banned"
)

// 用户角色
type UserRole string
const (
    UserRoleUser  UserRole = "user"
    UserRoleAdmin UserRole = "admin"
)

// 用户资料
type UserProfile struct {
    DisplayName string `json:"display_name"`
    Avatar      string `json:"avatar"`
    Bio         string `json:"bio"`
    Company     string `json:"company"`
    Location    string `json:"location"`
}

// 业务方法
func (u *User) Activate() error {
    if u.Status == UserStatusActive {
        return errors.New("user already active")
    }
    u.Status = UserStatusActive
    u.UpdatedAt = time.Now()
    return nil
}

func (u *User) Suspend(reason string) error {
    if u.Status == UserStatusSuspended {
        return errors.New("user already suspended")
    }
    u.Status = UserStatusSuspended
    u.UpdatedAt = time.Now()
    return nil
}

func (u *User) Ban(reason string) error {
    if u.Status == UserStatusBanned {
        return errors.New("user already banned")
    }
    u.Status = UserStatusBanned
    u.UpdatedAt = time.Now()
    return nil
}

func (u *User) UpdateLastLogin() {
    now := time.Now()
    u.LastLoginAt = &now
    u.UpdatedAt = now
}
```

### 2. 工作空间实体

```go
// 工作空间实体
type Workspace struct {
    ID          string           `json:"id"`
    Name        string           `json:"name"`
    Description string           `json:"description"`
    OwnerID     string           `json:"owner_id"`
    Members     []WorkspaceMember `json:"members"`
    Settings    WorkspaceSettings `json:"settings"`
    Status      WorkspaceStatus  `json:"status"`
    CreatedAt   time.Time        `json:"created_at"`
    UpdatedAt   time.Time        `json:"updated_at"`
}

// 工作空间成员
type WorkspaceMember struct {
    UserID    string              `json:"user_id"`
    Role      WorkspaceRole       `json:"role"`
    JoinedAt  time.Time           `json:"joined_at"`
}

// 工作空间角色
type WorkspaceRole string
const (
    WorkspaceRoleOwner  WorkspaceRole = "owner"
    WorkspaceRoleAdmin  WorkspaceRole = "admin"
    WorkspaceRoleMember WorkspaceRole = "member"
    WorkspaceRoleViewer WorkspaceRole = "viewer"
)

// 工作空间设置
type WorkspaceSettings struct {
    DefaultCLI      string            `json:"default_cli"`
    RAGEnabled      bool              `json:"rag_enabled"`
    MCPServers      []string          `json:"mcp_servers"`
    Skills          []string          `json:"skills"`
    CustomSettings  map[string]string `json:"custom_settings"`
}

// 业务方法
func (w *Workspace) AddMember(userID string, role WorkspaceRole) error {
    // 检查是否已存在
    for _, m := range w.Members {
        if m.UserID == userID {
            return errors.New("user already in workspace")
        }
    }

    w.Members = append(w.Members, WorkspaceMember{
        UserID:   userID,
        Role:     role,
        JoinedAt: time.Now(),
    })
    w.UpdatedAt = time.Now()
    return nil
}

func (w *Workspace) RemoveMember(userID string) error {
    for i, m := range w.Members {
        if m.UserID == userID {
            if m.Role == WorkspaceRoleOwner {
                return errors.New("cannot remove owner")
            }
            w.Members = append(w.Members[:i], w.Members[i+1:]...)
            w.UpdatedAt = time.Now()
            return nil
        }
    }
    return errors.New("user not found in workspace")
}

func (w *Workspace) HasPermission(userID string, permission string) bool {
    for _, m := range w.Members {
        if m.UserID == userID {
            return w.checkPermission(m.Role, permission)
        }
    }
    return false
}

func (w *Workspace) checkPermission(role WorkspaceRole, permission string) bool {
    // 权限检查逻辑
    switch role {
    case WorkspaceRoleOwner, WorkspaceRoleAdmin:
        return true
    case WorkspaceRoleMember:
        return permission != "delete" && permission != "manage_members"
    case WorkspaceRoleViewer:
        return permission == "read"
    }
    return false
}
```

### 3. 积分实体

```go
// 积分账户实体
type CreditAccount struct {
    ID              string              `json:"id"`
    UserID          string              `json:"user_id"`
    Type            CreditAccountType   `json:"type"`
    Balance         int64               `json:"balance"`
    FrozenBalance   int64               `json:"frozen_balance"`
    TotalEarned     int64               `json:"total_earned"`
    TotalSpent      int64               `json:"total_spent"`
    CreatedAt       time.Time           `json:"created_at"`
    UpdatedAt       time.Time           `json:"updated_at"`
}

// 积分账户类型
type CreditAccountType string
const (
    CreditAccountTypeConsumption CreditAccountType = "consumption" // 消费账户
    CreditAccountTypeRevenue     CreditAccountType = "revenue"     // 收益账户
)

// 业务方法
func (a *CreditAccount) Add(amount int64, reason string) error {
    if amount <= 0 {
        return errors.New("amount must be positive")
    }
    a.Balance += amount
    a.TotalEarned += amount
    a.UpdatedAt = time.Now()
    return nil
}

func (a *CreditAccount) Deduct(amount int64, reason string) error {
    if amount <= 0 {
        return errors.New("amount must be positive")
    }
    if a.Balance < amount {
        return errors.New("insufficient balance")
    }
    a.Balance -= amount
    a.TotalSpent += amount
    a.UpdatedAt = time.Now()
    return nil
}

func (a *CreditAccount) Freeze(amount int64) error {
    if amount <= 0 {
        return errors.New("amount must be positive")
    }
    if a.Balance < amount {
        return errors.New("insufficient balance")
    }
    a.Balance -= amount
    a.FrozenBalance += amount
    a.UpdatedAt = time.Now()
    return nil
}

func (a *CreditAccount) Unfreeze(amount int64) error {
    if amount <= 0 {
        return errors.New("amount must be positive")
    }
    if a.FrozenBalance < amount {
        return errors.New("insufficient frozen balance")
    }
    a.FrozenBalance -= amount
    a.Balance += amount
    a.UpdatedAt = time.Now()
    return nil
}

func (a *CreditAccount) AvailableBalance() int64 {
    return a.Balance
}
```

### 4. AI 模型实体

```go
// AI 模型实体
type AIModel struct {
    ID            string           `json:"id"`
    Name          string           `json:"name"`
    Description   string           `json:"description"`
    Provider      string           `json:"provider"`
    OwnerID       string           `json:"owner_id"`
    Type          ModelType        `json:"type"`
    Pricing       ModelPricing     `json:"pricing"`
    Status        ModelStatus      `json:"status"`
    Visibility    ModelVisibility  `json:"visibility"`
    Stats         ModelStats       `json:"stats"`
    CreatedAt     time.Time        `json:"created_at"`
    UpdatedAt     time.Time        `json:"updated_at"`
}

// 模型类型
type ModelType string
const (
    ModelTypeText  ModelType = "text"
    ModelTypeImage ModelType = "image"
    ModelTypeAudio ModelType = "audio"
    ModelTypeVideo ModelType = "video"
)

// 模型定价
type ModelPricing struct {
    InputPrice  int64  `json:"input_price"`   // 输入价格（积分/1K tokens）
    OutputPrice int64  `json:"output_price"`  // 输出价格（积分/1K tokens）
    MinCharge   int64  `json:"min_charge"`    // 最低消费
}

// 模型状态
type ModelStatus string
const (
    ModelStatusActive   ModelStatus = "active"
    ModelStatusInactive ModelStatus = "inactive"
    ModelStatusDeleted  ModelStatus = "deleted"
)

// 模型可见性
type ModelVisibility string
const (
    ModelVisibilityPrivate ModelVisibility = "private"
    ModelVisibilityShared  ModelVisibility = "shared"
    ModelVisibilityPublic  ModelVisibility = "public"
)

// 模型统计
type ModelStats struct {
    TotalCalls    int64 `json:"total_calls"`
    TotalTokens   int64 `json:"total_tokens"`
    TotalRevenue  int64 `json:"total_revenue"`
    AvgLatency    int64 `json:"avg_latency"`
    ErrorRate     float64 `json:"error_rate"`
}

// 业务方法
func (m *AIModel) Activate() error {
    if m.Status == ModelStatusActive {
        return errors.New("model already active")
    }
    m.Status = ModelStatusActive
    m.UpdatedAt = time.Now()
    return nil
}

func (m *AIModel) Deactivate() error {
    if m.Status == ModelStatusInactive {
        return errors.New("model already inactive")
    }
    m.Status = ModelStatusInactive
    m.UpdatedAt = time.Now()
    return nil
}

func (m *AIModel) UpdatePricing(inputPrice, outputPrice int64) error {
    if inputPrice < 0 || outputPrice < 0 {
        return errors.New("price cannot be negative")
    }
    m.Pricing.InputPrice = inputPrice
    m.Pricing.OutputPrice = outputPrice
    m.UpdatedAt = time.Now()
    return nil
}

func (m *AIModel) CalculateCost(inputTokens, outputTokens int64) int64 {
    inputCost := (inputTokens * m.Pricing.InputPrice) / 1000
    outputCost := (outputTokens * m.Pricing.OutputPrice) / 1000
    totalCost := inputCost + outputCost

    if totalCost < m.Pricing.MinCharge {
        return m.Pricing.MinCharge
    }
    return totalCost
}
```

## 仓储接口

```go
// 用户仓储接口
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id string) (*User, error)
    GetByEmail(ctx context.Context, email Email) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filter UserFilter) ([]*User, error)
}

// 工作空间仓储接口
type WorkspaceRepository interface {
    Create(ctx context.Context, workspace *Workspace) error
    GetByID(ctx context.Context, id string) (*Workspace, error)
    GetByOwner(ctx context.Context, ownerID string) ([]*Workspace, error)
    Update(ctx context.Context, workspace *Workspace) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filter WorkspaceFilter) ([]*Workspace, error)
}

// 积分仓储接口
type CreditRepository interface {
    GetAccount(ctx context.Context, userID string, accountType CreditAccountType) (*CreditAccount, error)
    UpdateAccount(ctx context.Context, account *CreditAccount) error
    CreateTransaction(ctx context.Context, tx *CreditTransaction) error
    GetTransactions(ctx context.Context, userID string, filter TransactionFilter) ([]*CreditTransaction, error)
}

// 模型仓储接口
type ModelRepository interface {
    Create(ctx context.Context, model *AIModel) error
    GetByID(ctx context.Context, id string) (*AIModel, error)
    Update(ctx context.Context, model *AIModel) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filter ModelFilter) ([]*AIModel, error)
    Search(ctx context.Context, query string) ([]*AIModel, error)
}
```

## 领域服务

```go
// 积分领域服务
type CreditService struct {
    creditRepo CreditRepository
    eventBus   EventDispatcher
}

// 转账
func (s *CreditService) Transfer(ctx context.Context, fromUserID, toUserID string, amount int64, reason string) error {
    // 1. 获取源账户
    fromAccount, err := s.creditRepo.GetAccount(ctx, fromUserID, CreditAccountTypeRevenue)
    if err != nil {
        return err
    }

    // 2. 获取目标账户
    toAccount, err := s.creditRepo.GetAccount(ctx, toUserID, CreditAccountTypeRevenue)
    if err != nil {
        return err
    }

    // 3. 扣除源账户
    if err := fromAccount.Deduct(amount, reason); err != nil {
        return err
    }

    // 4. 增加目标账户
    if err := toAccount.Add(amount, reason); err != nil {
        return err
    }

    // 5. 更新账户
    if err := s.creditRepo.UpdateAccount(ctx, fromAccount); err != nil {
        return err
    }
    if err := s.creditRepo.UpdateAccount(ctx, toAccount); err != nil {
        return err
    }

    // 6. 发布事件
    s.eventBus.Dispatch(ctx, &CreditTransferredEvent{
        FromUserID: fromUserID,
        ToUserID:   toUserID,
        Amount:     amount,
        Reason:     reason,
        Timestamp:  time.Now(),
    })

    return nil
}
```

## 领域事件

```go
// 事件接口
type DomainEvent interface {
    EventName() string
    OccurredAt() time.Time
}

// 用户创建事件
type UserCreatedEvent struct {
    UserID    string    `json:"user_id"`
    Email     string    `json:"email"`
    Timestamp time.Time `json:"timestamp"`
}

func (e *UserCreatedEvent) EventName() string { return "user.created" }
func (e *UserCreatedEvent) OccurredAt() time.Time { return e.Timestamp }

// 积分转账事件
type CreditTransferredEvent struct {
    FromUserID string    `json:"from_user_id"`
    ToUserID   string    `json:"to_user_id"`
    Amount     int64     `json:"amount"`
    Reason     string    `json:"reason"`
    Timestamp  time.Time `json:"timestamp"`
}

func (e *CreditTransferredEvent) EventName() string { return "credit.transferred" }
func (e *CreditTransferredEvent) OccurredAt() time.Time { return e.Timestamp }

// 事件分发器
type EventDispatcher interface {
    Dispatch(ctx context.Context, event DomainEvent) error
    Subscribe(eventName string, handler EventHandler) error
}

type EventHandler func(ctx context.Context, event DomainEvent) error
```

## 值对象

```go
// 邮箱值对象
type Email struct {
    value string
}

func NewEmail(email string) (Email, error) {
    if !isValidEmail(email) {
        return Email{}, errors.New("invalid email format")
    }
    return Email{value: strings.ToLower(email)}, nil
}

func (e Email) String() string {
    return e.value
}

// 金额值对象
type Money struct {
    amount   int64
    currency string
}

func NewMoney(amount int64, currency string) Money {
    return Money{amount: amount, currency: currency}
}

func (m Money) Add(other Money) (Money, error) {
    if m.currency != other.currency {
        return Money{}, errors.New("currency mismatch")
    }
    return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

func (m Money) Amount() int64 {
    return m.amount
}
```

## 开发要点

1. **领域纯净性**
   - 不依赖外部框架
   - 不包含基础设施代码
   - 专注业务逻辑
   - 使用接口隔离

2. **实体设计**
   - 唯一标识
   - 业务方法
   - 不变性保护
   - 状态一致性

3. **仓储模式**
   - 接口定义在领域层
   - 实现在基础设施层
   - 聚合根访问
   - 事务边界

4. **领域事件**
   - 异步解耦
   - 事件溯源
   - 最终一致性
   - 事件版本化
