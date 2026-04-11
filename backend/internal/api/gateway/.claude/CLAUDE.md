# API 网关

统一 API 路由、限流、认证和熔断器。

## 核心功能

### 1. 统一路由
- 所有后端模块通过网关暴露
- 路由规则配置化
- 支持路径重写

### 2. 限流保护
- 基于 IP 的限流（100 req/s, burst 200）
- 基于用户的限流
- 动态限流配置

### 3. 认证中间件
- JWT Token 验证
- Aptos 钱包签名验证
- 多租户隔离

### 4. 熔断器
- 服务故障自动熔断
- 失败阈值：5 次
- 熔断超时：30 秒
- 自动恢复

### 5. 监控和日志
- 请求日志记录
- 性能指标收集
- 错误追踪

## 技术实现

```go
// 网关配置
type Config struct {
    Port           string
    RateLimit      int
    CircuitBreaker CircuitBreakerConfig
    Auth           AuthConfig
}

// 路由配置
type Route struct {
    Path    string
    Service string
    Methods []string
}
```

## 路由规则

```yaml
routes:
  - path: /api/v1/token/*
    service: token-service:8080
  - path: /api/v1/marketplace/*
    service: marketplace-service:8081
  - path: /api/v1/dex/*
    service: dex-service:8082
  - path: /api/v1/edge-host/*
    service: edge-host-service:8083
```

## 部署

- 端口：8080
- 副本数：3
- 健康检查：/health
