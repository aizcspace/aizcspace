# GAAS Platform 部署运维文档

本文档集提供 GAAS Platform 完整的部署、配置、监控和运维指南。

## 文档列表

| 文档 | 说明 | 适用场景 |
|------|------|----------|
| [快速部署指南](./quickstart.md) | Docker Compose 快速部署、本地开发环境搭建 | 开发测试、快速体验 |
| [Kubernetes 部署指南](./kubernetes.md) | Helm Charts、K8S 服务配置、自动扩缩容 | 生产环境部署 |
| [配置说明](./configuration.md) | 环境变量、配置文件、密钥管理 | 配置管理 |
| [监控指南](./monitoring.md) | Prometheus、Grafana、告警规则 | 系统监控 |
| [故障排查](./troubleshooting.md) | 常见问题、日志分析、性能调优 | 问题诊断 |
| [安全指南](./security.md) | 网络安全、数据安全、访问控制 | 安全加固 |

## 快速开始

### 本地开发环境

```bash
# 1. 克隆仓库
git clone https://github.com/your-org/gaas-platform.git
cd gaas-platform

# 2. 启动服务
docker compose up -d

# 3. 验证安装
curl http://localhost:8080/health
```

详细步骤请参考 [快速部署指南](./quickstart.md)。

### 生产环境部署

```bash
# 1. 配置 Kubernetes 集群
kubectl apply -f deploy/k8s/base/namespace.yaml

# 2. 安装 Helm Chart
helm install gaas ./helm/gaas-platform \
  --namespace gaas-platform \
  --values values-production.yaml

# 3. 验证部署
kubectl get pods -n gaas-platform
```

详细步骤请参考 [Kubernetes 部署指南](./kubernetes.md)。

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                        用户访问层                            │
│         CDN / WAF / Load Balancer                           │
└─────────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────┐
│                        网关层                                │
│              Ingress Controller / API Gateway               │
└─────────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────┐
│                        应用层                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Frontend   │  │   Backend    │  │   Bifrost    │      │
│  │   (React)    │  │    (Go)      │  │   Gateway    │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────┐
│                        数据层                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  PostgreSQL  │  │    Redis     │  │    MinIO     │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
```

## 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| Frontend | 3000 | Web 前端 |
| Backend API | 8080 | API 服务 |
| Backend gRPC | 9090 | gRPC 服务 |
| Bifrost Gateway | 7080 | AI Gateway |
| Bifrost UI | 7081 | Gateway 管理界面 |
| Bifrost Metrics | 7090 | 监控指标 |
| Keycloak | 7082 | 认证服务 |
| PostgreSQL | 5432 | 数据库 |
| Redis | 6379 | 缓存 |
| MinIO API | 9000 | 对象存储 API |
| MinIO Console | 9001 | 对象存储控制台 |
| NATS | 4222 | 消息队列 |
| Prometheus | 9090 | 监控数据 |
| Grafana | 3001 | 监控仪表盘 |

## 环境要求

### 开发环境

- Docker 20.10+
- Docker Compose 2.0+
- Git 2.30+
- 4 CPU / 8GB RAM / 50GB Disk

### 生产环境

- Kubernetes 1.25+
- Helm 3.0+
- 8 CPU / 16GB RAM / 100GB Disk (每节点)
- 3+ 节点集群

## 配置管理

### 环境变量

核心环境变量:

```bash
# 基础配置
GAAS_ENV=production
GAAS_DOMAIN=your-domain.com

# 数据库
DATABASE_URL=postgresql://user:pass@host:5432/gaas
REDIS_URL=redis://host:6379/0

# 安全
JWT_SECRET=your-super-secret-key

# AI 服务
OPENAI_API_KEY=sk-xxx
ANTHROPIC_API_KEY=sk-ant-xxx
```

详细配置请参考 [配置说明](./configuration.md)。

## 监控告警

### 核心指标

- **可用性**: HTTP 请求成功率 > 99.9%
- **性能**: P99 延迟 < 500ms
- **错误率**: 5xx 错误率 < 0.1%
- **资源**: CPU < 70%, 内存 < 80%

### 告警渠道

- Slack
- Email
- PagerDuty
- Webhook

详细配置请参考 [监控指南](./monitoring.md)。

## 安全建议

### 网络安全

- 启用 TLS 1.2+
- 配置 WAF 规则
- 实施网络策略
- 启用 DDoS 防护

### 数据安全

- 数据库加密 (TLS + TDE)
- 敏感字段加密
- 备份加密
- 密钥轮换

### 访问控制

- JWT 认证
- RBAC 授权
- API Key 管理
- MFA 多因素认证

详细配置请参考 [安全指南](./security.md)。

## 故障排查

### 常用命令

```bash
# 查看服务状态
docker compose ps
kubectl get pods -n gaas-platform

# 查看日志
docker logs gaas-backend
kubectl logs -f deployment/gaas-backend -n gaas-platform

# 性能分析
curl http://localhost:8080/debug/pprof/heap
curl http://localhost:8080/metrics
```

详细排查方法请参考 [故障排查](./troubleshooting.md)。

## 获取支持

- **文档**: https://docs.gaas-platform.io
- **GitHub Issues**: https://github.com/your-org/gaas-platform/issues
- **Discord**: https://discord.gg/gaas-platform
- **邮件**: support@gaas-platform.io

## 贡献指南

欢迎提交 Issue 和 PR 来改进文档。

1. Fork 仓库
2. 创建特性分支
3. 提交更改
4. 创建 Pull Request

## 许可证

本文档采用 [MIT License](../LICENSE) 许可证。

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
