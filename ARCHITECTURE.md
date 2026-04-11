# GAAS Platform - 架构设计文档

> 基于 2026-01-24 架构分析的优化建议

## 📊 架构评分

**总体评分**: 7.5/10

### 评分详情
- **技术栈前瞻性**: 9/10 - Go 1.23+, React 19, TypeScript 5.8+
- **模块化设计**: 8/10 - 23+ 后端模块，清晰的职责划分
- **创新性**: 9/10 - 双代币经济、K8S 原生、AI 管理中枢
- **可扩展性**: 7/10 - 良好的模块化，但存在依赖复杂度问题
- **性能**: 6/10 - 需要数据库读写分离和缓存优化
- **安全性**: 6/10 - 缺少系统性的安全审计流程
- **测试覆盖**: 5/10 - 测试覆盖率不足，缺少集成测试
- **文档完整性**: 9/10 - 59 个 CLAUDE.md 文件完整覆盖

## 🎯 架构优化路线图

### 优先级 1 - 立即实施 (2-6周)

#### 1. 模块依赖管理优化
**目标**: 降低系统复杂度 30%，消除循环依赖

**当前问题**:
```
API → Token → Aptos SDK (Token 成为中心依赖)
API → Miner → K8S Client → ModelMarket
API → Workspace → K8S Client → AIZC
```

**优化方案**:
```
API → TokenService (统一代币操作)
API → K8SManager (统一 K8S 管理)
API → EventBus (模块间通信)
```

**实施步骤**:

1. **创建统一 K8S 管理层**
```go
// internal/common/k8s/manager.go
package k8s

import (
    "context"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/rest"
)

type Manager struct {
    clientset *kubernetes.Clientset
    config    *rest.Config
}

func NewManager(config *rest.Config) (*Manager, error) {
    clientset, err := kubernetes.NewForConfig(config)
    if err != nil {
        return nil, err
    }
    return &Manager{
        clientset: clientset,
        config:    config,
    }, nil
}

// 统一的 Pod 管理接口
func (m *Manager) CreatePod(ctx context.Context, namespace string, pod *corev1.Pod) error {
    _, err := m.clientset.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
    return err
}

func (m *Manager) DeletePod(ctx context.Context, namespace, name string) error {
    return m.clientset.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (m *Manager) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
    return m.clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
}
```

2. **创建统一代币服务层**
```go
// internal/common/token/service.go
package token

import (
    "context"
    "github.com/redis/go-redis/v9"
)

type Service struct {
    aptosClient AptosClient
    cache       *redis.Client
}

// 统一的代币操作接口
func (s *Service) Transfer(ctx context.Context, from, to string, amount uint64, tokenType string) error {
    // 统一的转账逻辑
    // 1. 验证余额
    // 2. 调用智能合约
    // 3. 更新缓存
    // 4. 记录交易
    return nil
}

func (s *Service) GetBalance(ctx context.Context, address string, tokenType string) (uint64, error) {
    // 统一的余额查询逻辑
    // 1. 先查缓存
    // 2. 缓存未命中则查链上
    // 3. 更新缓存
    return 0, nil
}

func (s *Service) LockTokens(ctx context.Context, address string, amount uint64, lockDays int) error {
    // 锁定代币逻辑
    return nil
}
```

3. **引入 EventBus 解耦模块**
```go
// internal/common/eventbus/bus.go
package eventbus

import (
    "encoding/json"
    "github.com/nats-io/nats.go"
)

type EventBus struct {
    nc *nats.Conn
    js nats.JetStreamContext
}

func NewEventBus(natsURL string) (*EventBus, error) {
    nc, err := nats.Connect(natsURL)
    if err != nil {
        return nil, err
    }

    js, err := nc.JetStream()
    if err != nil {
        return nil, err
    }

    return &EventBus{nc: nc, js: js}, nil
}

func (eb *EventBus) Publish(subject string, data interface{}) error {
    payload, err := json.Marshal(data)
    if err != nil {
        return err
    }
    _, err = eb.js.Publish(subject, payload)
    return err
}

func (eb *EventBus) Subscribe(subject string, handler func(msg *nats.Msg)) error {
    _, err := eb.js.Subscribe(subject, handler)
    return err
}
```

**验收标准**:
- [ ] 所有模块通过 `internal/common/` 访问共享资源
- [ ] 无循环依赖（使用 `go mod graph` 验证）
- [ ] 模块间通信通过 EventBus 实现
- [ ] 依赖图复杂度降低 30%

#### 2. 数据库读写分离
**目标**: 提升读查询性能 50%+

**当前问题**:
- 23+ 模块共享单个 PostgreSQL 实例
- 读写混合导致性能瓶颈
- 高并发场景下响应时间增加

**优化方案**:

1. **配置 PostgreSQL 主从复制**
```yaml
# helm/gaas-platform/values-prod.yaml
postgresql:
  architecture: replication
  primary:
    persistence:
      size: 100Gi
  readReplicas:
    replicaCount: 2
    persistence:
      size: 100Gi
```

2. **配置 GORM 读写分离**
```go
// internal/store/postgres/db.go
package postgres

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/plugin/dbresolver"
)

func NewDB(cfg *config.Database) (*gorm.DB, error) {
    db, err := gorm.Open(postgres.Open(cfg.Primary.DSN), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    // 配置读写分离
    db.Use(dbresolver.Register(dbresolver.Config{
        Sources:  []gorm.Dialector{postgres.Open(cfg.Primary.DSN)},
        Replicas: []gorm.Dialector{
            postgres.Open(cfg.Replicas[0].DSN),
            postgres.Open(cfg.Replicas[1].DSN),
        },
        Policy: dbresolver.RandomPolicy{}, // 随机负载均衡
    }))

    return db, nil
}
```

3. **优化连接池配置**
```go
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(100)              // 最大连接数
sqlDB.SetMaxIdleConns(10)               // 最大空闲连接
sqlDB.SetConnMaxLifetime(time.Hour)     // 连接最大生命周期
```

**验收标准**:
- [ ] 主从复制延迟 < 100ms
- [ ] 读查询性能提升 50%+
- [ ] 写查询性能不受影响
- [ ] 连接池利用率 < 80%

#### 3. 测试框架完善
**目标**: 测试覆盖率达到 80%+

**后端测试框架**:
```go
// internal/token/service_test.go
package token_test

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

type MockAptosClient struct {
    mock.Mock
}

func (m *MockAptosClient) Transfer(ctx context.Context, from, to string, amount uint64) error {
    args := m.Called(ctx, from, to, amount)
    return args.Error(0)
}

func TestTokenService_Transfer(t *testing.T) {
    // Arrange
    mockClient := new(MockAptosClient)
    service := token.NewService(mockClient)
    mockClient.On("Transfer", mock.Anything, "0x123", "0x456", uint64(100)).Return(nil)

    // Act
    err := service.Transfer(context.Background(), "0x123", "0x456", 100)

    // Assert
    assert.NoError(t, err)
    mockClient.AssertExpectations(t)
}
```

**前端测试框架**:
```typescript
// src/features/console/ai-model-market/__tests__/ModelCard.test.tsx
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect, vi } from 'vitest';
import { ModelCard } from '../components/ModelCard';

describe('ModelCard', () => {
  it('should render model information correctly', () => {
    const model = {
      id: '1',
      name: 'GPT-4',
      provider: 'OpenAI',
      price: 0.03,
    };

    render(<ModelCard model={model} />);

    expect(screen.getByText('GPT-4')).toBeInTheDocument();
    expect(screen.getByText('OpenAI')).toBeInTheDocument();
  });
});
```

**验收标准**:
- [ ] 后端单元测试覆盖率 > 80%
- [ ] 前端单元测试覆盖率 > 80%
- [ ] 集成测试覆盖核心 API
- [ ] E2E 测试覆盖关键用户流程

#### 4. 安全审计流程
**目标**: 建立系统性的安全审计机制

**实施步骤**:

1. **代码安全扫描**
```yaml
# .github/workflows/security.yml
name: Security Audit

on: [push, pull_request]

jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      # Go 安全扫描
      - name: Run Gosec
        run: |
          go install github.com/securego/gosec/v2/cmd/gosec@latest
          gosec -fmt json -out gosec-report.json ./...

      # 依赖漏洞扫描
      - name: Run Trivy
        uses: aquasecurity/trivy-action@master
        with:
          scan-type: 'fs'
          format: 'sarif'
          output: 'trivy-results.sarif'
```

2. **API 安全加固**
```go
// internal/api/middleware/security.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
)

// 限流中间件
func RateLimiter() gin.HandlerFunc {
    limiter := rate.NewLimiter(100, 200) // 100 req/s, burst 200

    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{"error": "Too many requests"})
            c.Abort()
            return
        }
        c.Next()
    }
}

// 安全头中间件
func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Strict-Transport-Security", "max-age=31536000")
        c.Next()
    }
}
```

**验收标准**:
- [ ] 每周自动安全扫描
- [ ] 所有 API 实施限流保护
- [ ] 密钥存储在 Vault 中
- [ ] 安全审计日志完整

### 优先级 2 - 中期优化 (3-6个月)

#### 5. 前端架构优化
- 实施虚拟滚动（长列表优化）
- 优化 Bundle 大小（代码分割）
- 实施 Service Worker（离线支持）
- 优化图片加载（WebP + 懒加载）

#### 6. API 版本管理
```go
// API 版本路由
router.Group("/api/v1")
router.Group("/api/v2")

// 版本兼容层
type VersionAdapter interface {
    AdaptRequest(v1 Request) v2.Request
    AdaptResponse(v2 Response) v1.Response
}
```

#### 7. 监控告警系统
- Prometheus + Grafana 监控
- ELK Stack 日志聚合
- Jaeger 分布式追踪
- PagerDuty 告警通知

### 优先级 3 - 长期规划 (6-12个月)

#### 8. 数据库分片
- 按租户分片（Tenant Sharding）
- 按时间分片（Time-based Sharding）
- 使用 Citus 扩展 PostgreSQL

#### 9. Service Mesh
- 引入 Istio
- 服务网格流量管理
- 熔断、限流、重试策略

#### 10. GitOps 部署
- ArgoCD 持续部署
- Flux CD 自动同步
- 声明式配置管理

## 📐 架构设计原则

### 1. 模块化设计
- 每个模块职责单一
- 模块间低耦合、高内聚
- 通过接口而非实现依赖

### 2. DDD 领域驱动
- Domain Layer: 领域模型和业务逻辑
- Repository Layer: 数据访问抽象
- Service Layer: 应用服务编排

### 3. 微服务架构
- 服务自治
- 数据隔离
- 独立部署

### 4. 云原生设计
- 容器化部署
- K8S 编排
- 弹性伸缩

## 🔒 安全最佳实践

### 1. 认证授权
- JWT Token 认证
- RBAC 权限控制
- OAuth2 第三方登录

### 2. 数据安全
- 敏感数据加密存储
- HTTPS 传输加密
- 定期密钥轮换

### 3. API 安全
- 限流保护
- 输入验证
- SQL 注入防护
- XSS 防护

### 4. 审计日志
- 操作日志记录
- 安全事件追踪
- 合规性审计

## 📊 性能优化指南

### 1. 数据库优化
- 索引优化
- 查询优化
- 连接池配置
- 读写分离

### 2. 缓存策略
- Redis 缓存热点数据
- 多级缓存（L1: 内存, L2: Redis）
- 缓存失效策略

### 3. API 优化
- 响应压缩
- 分页查询
- 批量操作
- 异步处理

### 4. 前端优化
- 代码分割
- 懒加载
- 虚拟滚动
- 图片优化

## 🧪 测试策略

### 1. 单元测试
- 覆盖率 > 80%
- Mock 外部依赖
- 测试边界条件

### 2. 集成测试
- API 端到端测试
- 数据库集成测试
- 第三方服务集成测试

### 3. E2E 测试
- 关键用户流程
- 跨浏览器测试
- 性能测试

### 4. 压力测试
- 并发测试
- 负载测试
- 稳定性测试

## 📚 开发最佳实践

### 1. 代码规范
- Go: Effective Go + golangci-lint
- TypeScript: ESLint + Prettier
- Git: Conventional Commits

### 2. 文档规范
- 每个模块必须有 CLAUDE.md
- API 文档使用 OpenAPI
- 架构图使用 Mermaid

### 3. 版本管理
- 语义化版本 (Semantic Versioning)
- Git Flow 工作流
- 代码审查必须

### 4. CI/CD
- 自动化测试
- 自动化部署
- 回滚机制

## 🎯 关键指标

### 性能指标
- API 响应时间 P95 < 200ms
- API 响应时间 P99 < 500ms
- 数据库查询时间 < 100ms
- 前端首屏加载 < 3s

### 可用性指标
- 系统可用性 > 99.9%
- 错误率 < 0.1%
- 平均恢复时间 < 5min

### 质量指标
- 测试覆盖率 > 80%
- 代码审查通过率 100%
- 安全漏洞数 = 0

## 📖 相关文档

- [项目概述](./CLAUDE.md)
- [API 文档](./api/openapi/)
- [部署指南](./deploy/README.md)
- [开发指南](./docs/development.md)

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**版本**: v2.0 (优化版)
