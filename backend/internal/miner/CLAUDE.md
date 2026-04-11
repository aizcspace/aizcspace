# Miner 矿工中心

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Antigravity-Manager**: `../../references/Antigravity-Manager/`
  - 核心文件: `Antigravity-Manager/src-tauri/src/miner.rs` - 矿工管理后端
  - 核心文件: `Antigravity-Manager/src-tauri/src/k8s.rs` - K8S 集成
  - 用途: 桌面矿工管理后端 API（本模块为服务端版本）

### 架构对比

**Antigravity-Manager (桌面后端)**:
```
Antigravity Backend (Rust):
├── Miner Manager
│   ├── Local Model Deploy
│   └── Process Management
├── K8S Client
│   └── Basic Operations
└── Earnings Tracker
    └── Local Storage
```

**GAAS Miner Backend (服务端)**:
```
GAAS Miner (Go):
├── Miner Registry - 扩展
│   ├── Multi-Miner Support
│   └── Cloud Authentication
├── K8S Deployment - 参考 Antigravity
│   ├── Auto Scaling (扩展)
│   └── GPU Support (扩展)
├── Smart Router (新增)
│   └── 6 Routing Strategies
└── AIT Earnings (新增)
    ├── 30-Day Lock
    └── Blockchain Withdraw
```

### 代码示例

参考 `Antigravity-Manager/src-tauri/src/miner.rs:120-180`:
```go
// 我们的 K8S 模型部署实现
func (s *K8SDeploymentService) DeployModel(
    ctx context.Context,
    deployment *ModelDeployment,
) error {
    // 参考 Antigravity 的部署流程
    // 1. 创建 Deployment
    // 2. 创建 Service
    // 3. 创建 Ingress
    // 4. 健康检查
}
```

## 模块职责

Miner 模块负责矿工节点管理和 K8S 本地模型部署：
1. 矿工注册和认证
2. K8S 本地模型部署 - **参考 Antigravity-Manager K8S 集成**
3. 模型服务管理
4. AIT 收益管理（30天锁定）
5. 声誉评分系统（新增）
6. 智能路由和负载均衡（新增）

## 核心架构

```
┌─────────────────────────────────────────────────────────────┐
│                    矿工中心架构                              │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  矿工注册 → K8S部署模型 → 服务发现 → 智能路由 → AIT收益   │
│     ↓          ↓            ↓          ↓          ↓         │
│  身份验证  模型容器化   注册中心   负载均衡   30天锁定      │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         K8S 模型部署流程                              │  │
│  ├──────────────────────────────────────────────────────┤  │
│  │ 1. 矿工上传模型配置（模型名、镜像、资源需求）        │  │
│  │ 2. 系统创建 K8S Deployment                           │  │
│  │ 3. 自动配置 Service 和 Ingress                       │  │
│  │ 4. 健康检查和自动重启                                │  │
│  │ 5. 注册到服务发现（Consul/Etcd）                     │  │
│  │ 6. 加入智能路由池                                    │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
miner/
├── registry/            # 矿工注册
│   ├── miner.go        # 矿工管理
│   ├── auth.go         # 认证
│   └── profile.go      # 档案
├── deployment/          # K8S 部署
│   ├── k8s.go          # K8S 客户端
│   ├── model.go        # 模型部署
│   ├── service.go      # 服务管理
│   └── monitor.go      # 监控
├── router/              # 智能路由
│   ├── router.go       # 路由器
│   ├── strategy.go     # 路由策略
│   ├── loadbalancer.go # 负载均衡
│   └── failover.go     # 故障转移
├── earnings/            # 收益管理
│   ├── calculator.go   # 收益计算
│   ├── lock.go         # 30天锁定
│   ├── withdraw.go     # 提现
│   └── history.go      # 历史记录
└── reputation/          # 声誉系统
    ├── score.go        # 评分
    ├── rating.go       # 评价
    └── ranking.go      # 排行榜
```

## 核心功能

### 1. K8S 模型部署

```go
// 模型部署配置
type ModelDeployment struct {
    ID            string                 `json:"id"`
    MinerID       string                 `json:"miner_id"`
    ModelName     string                 `json:"model_name"`
    ModelType     string                 `json:"model_type"`      // llm, embedding, image
    Image         string                 `json:"image"`           // Docker镜像
    Resources     ResourceRequirements   `json:"resources"`
    Replicas      int32                  `json:"replicas"`
    Port          int32                  `json:"port"`
    HealthCheck   HealthCheckConfig      `json:"health_check"`
    Environment   map[string]string      `json:"environment"`
    Status        DeploymentStatus       `json:"status"`
    Endpoint      string                 `json:"endpoint"`
    CreatedAt     time.Time              `json:"created_at"`
}

// 资源需求
type ResourceRequirements struct {
    CPU       string `json:"cpu"`        // "2" or "2000m"
    Memory    string `json:"memory"`     // "4Gi"
    GPU       int    `json:"gpu"`        // GPU数量
    GPUType   string `json:"gpu_type"`   // "nvidia-tesla-t4"
}

// K8S 部署服务
type K8SDeploymentService struct {
    k8sClient kubernetes.Interface
    namespace string
}

// 部署模型
func (s *K8SDeploymentService) DeployModel(
    ctx context.Context,
    deployment *ModelDeployment,
) error {
    // 1. 创建 Deployment
    dep := &appsv1.Deployment{
        ObjectMeta: metav1.ObjectMeta{
            Name:      fmt.Sprintf("model-%s", deployment.ID),
            Namespace: s.namespace,
            Labels: map[string]string{
                "app":      "ai-model",
                "model":    deployment.ModelName,
                "miner":    deployment.MinerID,
            },
        },
        Spec: appsv1.DeploymentSpec{
            Replicas: &deployment.Replicas,
            Selector: &metav1.LabelSelector{
                MatchLabels: map[string]string{
                    "app":   "ai-model",
                    "model": deployment.ModelName,
                },
            },
            Template: corev1.PodTemplateSpec{
                ObjectMeta: metav1.ObjectMeta{
                    Labels: map[string]string{
                        "app":   "ai-model",
                        "model": deployment.ModelName,
                    },
                },
                Spec: corev1.PodSpec{
                    Containers: []corev1.Container{
                        {
                            Name:  "model",
                            Image: deployment.Image,
                            Ports: []corev1.ContainerPort{
                                {ContainerPort: deployment.Port},
                            },
                            Resources: corev1.ResourceRequirements{
                                Requests: corev1.ResourceList{
                                    corev1.ResourceCPU:    resource.MustParse(deployment.Resources.CPU),
                                    corev1.ResourceMemory: resource.MustParse(deployment.Resources.Memory),
                                },
                                Limits: corev1.ResourceList{
                                    corev1.ResourceCPU:    resource.MustParse(deployment.Resources.CPU),
                                    corev1.ResourceMemory: resource.MustParse(deployment.Resources.Memory),
                                },
                            },
                            Env: s.buildEnvVars(deployment.Environment),
                            LivenessProbe: &corev1.Probe{
                                ProbeHandler: corev1.ProbeHandler{
                                    HTTPGet: &corev1.HTTPGetAction{
                                        Path: deployment.HealthCheck.Path,
                                        Port: intstr.FromInt(int(deployment.Port)),
                                    },
                                },
                                InitialDelaySeconds: 30,
                                PeriodSeconds:       10,
                            },
                        },
                    },
                },
            },
        },
    }

    // GPU 配置
    if deployment.Resources.GPU > 0 {
        dep.Spec.Template.Spec.Containers[0].Resources.Limits["nvidia.com/gpu"] =
            resource.MustParse(fmt.Sprintf("%d", deployment.Resources.GPU))
    }

    _, err := s.k8sClient.AppsV1().Deployments(s.namespace).Create(ctx, dep, metav1.CreateOptions{})
    if err != nil {
        return err
    }

    // 2. 创建 Service
    svc := &corev1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name:      fmt.Sprintf("model-%s", deployment.ID),
            Namespace: s.namespace,
        },
        Spec: corev1.ServiceSpec{
            Selector: map[string]string{
                "app":   "ai-model",
                "model": deployment.ModelName,
            },
            Ports: []corev1.ServicePort{
                {
                    Port:       deployment.Port,
                    TargetPort: intstr.FromInt(int(deployment.Port)),
                },
            },
            Type: corev1.ServiceTypeClusterIP,
        },
    }

    _, err = s.k8sClient.CoreV1().Services(s.namespace).Create(ctx, svc, metav1.CreateOptions{})
    if err != nil {
        return err
    }

    // 3. 创建 Ingress
    ingress := &networkingv1.Ingress{
        ObjectMeta: metav1.ObjectMeta{
            Name:      fmt.Sprintf("model-%s", deployment.ID),
            Namespace: s.namespace,
            Annotations: map[string]string{
                "nginx.ingress.kubernetes.io/rewrite-target": "/",
            },
        },
        Spec: networkingv1.IngressSpec{
            Rules: []networkingv1.IngressRule{
                {
                    Host: fmt.Sprintf("%s.models.gaas.ai", deployment.ID),
                    IngressRuleValue: networkingv1.IngressRuleValue{
                        HTTP: &networkingv1.HTTPIngressRuleValue{
                            Paths: []networkingv1.HTTPIngressPath{
                                {
                                    Path:     "/",
                                    PathType: &pathTypePrefix,
                                    Backend: networkingv1.IngressBackend{
                                        Service: &networkingv1.IngressServiceBackend{
                                            Name: fmt.Sprintf("model-%s", deployment.ID),
                                            Port: networkingv1.ServiceBackendPort{
                                                Number: deployment.Port,
                                            },
                                        },
                                    },
                                },
                            },
                        },
                    },
                },
            },
        },
    }

    _, err = s.k8sClient.NetworkingV1().Ingresses(s.namespace).Create(ctx, ingress, metav1.CreateOptions{})
    return err
}
```

### 2. 智能路由

```go
// 智能路由器
type SmartRouter struct {
    miners    map[string]*MinerNode
    strategy  RoutingStrategy
    mu        sync.RWMutex
}

// 矿工节点
type MinerNode struct {
    ID            string    `json:"id"`
    Endpoint      string    `json:"endpoint"`
    ModelName     string    `json:"model_name"`
    Status        string    `json:"status"`
    Latency       int64     `json:"latency"`        // ms
    SuccessRate   float64   `json:"success_rate"`   // 0-1
    QPS           int       `json:"qps"`
    MaxQPS        int       `json:"max_qps"`
    Price         float64   `json:"price"`          // AIT per 1K tokens
    Reputation    float64   `json:"reputation"`     // 0-100
    LastHeartbeat time.Time `json:"last_heartbeat"`
}

// 路由策略
type RoutingStrategy string
const (
    StrategyLowestPrice      RoutingStrategy = "lowest_price"
    StrategyLowestLatency    RoutingStrategy = "lowest_latency"
    StrategyHighestAvailability RoutingStrategy = "highest_availability"
    StrategyBalanced         RoutingStrategy = "balanced"
)

// 选择最优节点
func (r *SmartRouter) SelectNode(modelName string, strategy RoutingStrategy) (*MinerNode, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // 筛选可用节点
    var candidates []*MinerNode
    for _, node := range r.miners {
        if node.ModelName == modelName &&
           node.Status == "online" &&
           node.QPS < node.MaxQPS &&
           time.Since(node.LastHeartbeat) < 30*time.Second {
            candidates = append(candidates, node)
        }
    }

    if len(candidates) == 0 {
        return nil, errors.New("no available nodes")
    }

    // 根据策略选择
    switch strategy {
    case StrategyLowestPrice:
        return r.selectByPrice(candidates), nil
    case StrategyLowestLatency:
        return r.selectByLatency(candidates), nil
    case StrategyHighestAvailability:
        return r.selectByAvailability(candidates), nil
    case StrategyBalanced:
        return r.selectBalanced(candidates), nil
    default:
        return candidates[0], nil
    }
}

// 综合评分选择
func (r *SmartRouter) selectBalanced(nodes []*MinerNode) *MinerNode {
    var best *MinerNode
    var bestScore float64

    for _, node := range nodes {
        // 五维评分
        priceScore := 1.0 - (node.Price / r.getMaxPrice(nodes))
        latencyScore := 1.0 - (float64(node.Latency) / float64(r.getMaxLatency(nodes)))
        availabilityScore := float64(node.MaxQPS-node.QPS) / float64(node.MaxQPS)
        successScore := node.SuccessRate
        reputationScore := node.Reputation / 100.0

        // 加权计算
        score := priceScore*0.3 +
                 latencyScore*0.2 +
                 availabilityScore*0.2 +
                 successScore*0.2 +
                 reputationScore*0.1

        if score > bestScore {
            bestScore = score
            best = node
        }
    }

    return best
}
```

### 3. AIT 收益管理

```go
// 收益计算器
type EarningsCalculator struct {
    aitService *token.AITService
    storage    storage.Storage
}

// 计算收益
func (c *EarningsCalculator) Calculate(
    ctx context.Context,
    minerID string,
    usage *ModelUsage,
) (int64, error) {
    // 1. 获取定价
    pricing, err := c.storage.GetMinerPricing(ctx, minerID, usage.ModelName)
    if err != nil {
        return 0, err
    }

    // 2. 计算费用
    inputCost := (usage.InputTokens * pricing.InputPrice) / 1000
    outputCost := (usage.OutputTokens * pricing.OutputPrice) / 1000
    totalCost := inputCost + outputCost

    // 3. 平台分账（80/20）
    minerEarnings := int64(float64(totalCost) * 0.8)
    platformFee := totalCost - minerEarnings

    // 4. 记录收益（30天锁定）
    if err := c.aitService.RewardMiner(ctx, minerID, minerEarnings, "model_call"); err != nil {
        return 0, err
    }

    return minerEarnings, nil
}

// 提现
func (c *EarningsCalculator) Withdraw(
    ctx context.Context,
    minerID string,
    amount int64,
    wallet *token.AptosWallet,
) error {
    // 检查可提现余额（已解锁部分）
    account, err := c.aitService.GetAccount(ctx, minerID)
    if err != nil {
        return err
    }

    if account.Balance < amount {
        return errors.New("insufficient unlocked balance")
    }

    // 转账到钱包
    return c.aitService.Withdraw(ctx, wallet, amount)
}
```

### 4. 声誉系统

```go
// 声誉评分
type ReputationScore struct {
    MinerID       string    `json:"miner_id"`
    Score         float64   `json:"score"`          // 0-100
    Uptime        float64   `json:"uptime"`         // 在线率
    SuccessRate   float64   `json:"success_rate"`   // 成功率
    AvgLatency    int64     `json:"avg_latency"`    // 平均延迟
    TotalCalls    int64     `json:"total_calls"`    // 总调用数
    Rating        float64   `json:"rating"`         // 用户评分 1-5
    ReviewCount   int       `json:"review_count"`   // 评价数
    UpdatedAt     time.Time `json:"updated_at"`
}

// 计算声誉分数
func CalculateReputation(stats *MinerStats, reviews []*Review) float64 {
    // 在线率 (30%)
    uptimeScore := stats.Uptime * 30

    // 成功率 (30%)
    successScore := stats.SuccessRate * 30

    // 延迟 (20%)
    latencyScore := math.Max(0, 20*(1-float64(stats.AvgLatency)/1000))

    // 用户评分 (20%)
    var avgRating float64
    for _, review := range reviews {
        avgRating += review.Rating
    }
    if len(reviews) > 0 {
        avgRating /= float64(len(reviews))
    }
    ratingScore := (avgRating / 5.0) * 20

    return uptimeScore + successScore + latencyScore + ratingScore
}
```

## API 端点

```
# 矿工管理
POST   /v2/miner/register              # 注册矿工
GET    /v2/miner/profile               # 获取档案
PUT    /v2/miner/profile               # 更新档案

# 模型部署
POST   /v2/miner/models/deploy         # 部署模型
GET    /v2/miner/models                # 获取模型列表
DELETE /v2/miner/models/:id            # 删除模型
POST   /v2/miner/models/:id/scale      # 扩缩容

# 收益管理
GET    /v2/miner/earnings              # 获取收益
GET    /v2/miner/earnings/locked       # 获取锁定收益
POST   /v2/miner/earnings/withdraw     # 提现

# 声誉系统
GET    /v2/miner/reputation            # 获取声誉
GET    /v2/miner/reviews               # 获取评价
GET    /v2/miner/leaderboard           # 排行榜
```

## 开发要点

1. **K8S 集成**
   - client-go SDK
   - 动态资源管理
   - 健康检查
   - 自动扩缩容

2. **智能路由**
   - 多策略支持
   - 负载均衡
   - 故障转移
   - 实时监控

3. **收益管理**
   - 精确计费
   - 30天锁定
   - 自动解锁
   - 链上提现

4. **声誉系统**
   - 多维度评分
   - 实时更新
   - 防刷机制
   - 排行榜
