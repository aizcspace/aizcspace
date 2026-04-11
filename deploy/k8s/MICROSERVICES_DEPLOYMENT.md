# GAAS Platform 微服务部署指南

## 概述

本指南说明如何部署新拆分的微服务到 Kubernetes 集群。

## 微服务列表

| 服务 | 路径 | 端口 | 说明 |
|------|------|------|------|
| project-svc | `cmd/project-svc/` | 8080 | 项目管理服务 |
| workspace-svc | `cmd/workspace-svc/` | 8080 | 工作空间服务 |
| billing-svc | `cmd/billing-svc/` | 8080 | 计费服务 |
| admin-svc | `cmd/admin-svc/` | 8080 | 管理服务 |

## 部署前准备

### 1. 确保数据库已创建表

```bash
# 运行数据库迁移
cd backend/migrations
# 执行 SQL 文件:
# - 003_create_projects_table.sql
# - 004_create_workspace_tables.sql
# - 005_create_billing_tables.sql
# - 006_create_admin_tables.sql
```

### 2. 确保数据库密钥存在

```bash
# 检查 db-secret
kubectl get secret db-secret -n gaas

# 如果不存在，创建它
kubectl create secret generic db-secret \
  --from-literal=url="postgres://gaas:password@postgres:5432/gaas?sslmode=disable" \
  -n gaas
```

## 部署步骤

### 方法一：一键部署（推荐）

```bash
cd deploy/k8s
./deploy-all.sh
```

### 方法二：单独部署

```bash
cd deploy/k8s

# 部署 project-svc
kubectl apply -f project-svc/deployment.yaml -n gaas

# 部署 workspace-svc
kubectl apply -f workspace-svc/deployment.yaml -n gaas

# 部署 billing-svc
kubectl apply -f billing-svc/deployment.yaml -n gaas

# 部署 admin-svc
kubectl apply -f admin-svc/deployment.yaml -n gaas
```

## 镜像构建

### 本地构建

```bash
cd backend

# 构建 project-svc
docker build -f cmd/project-svc/Dockerfile -t registry.aizcspace.com/gaas/project-svc:latest .

# 构建 workspace-svc
docker build -f cmd/workspace-svc/Dockerfile -t registry.aizcspace.com/gaas/workspace-svc:latest .

# 构建 billing-svc
docker build -f cmd/billing-svc/Dockerfile -t registry.aizcspace.com/gaas/billing-svc:latest .

# 构建 admin-svc
docker build -f cmd/admin-svc/Dockerfile -t registry.aizcspace.com/gaas/admin-svc:latest .
```

### 推送镜像

```bash
docker push registry.aizcspace.com/gaas/project-svc:latest
docker push registry.aizcspace.com/gaas/workspace-svc:latest
docker push registry.aizcspace.com/gaas/billing-svc:latest
docker push registry.aizcspace.com/gaas/admin-svc:latest
```

## 验证部署

### 检查 Pod 状态

```bash
kubectl get pods -n gaas
```

### 检查服务

```bash
kubectl get svc -n gaas
```

### 检查 HPA

```bash
kubectl get hpa -n gaas
```

### 查看日志

```bash
# project-svc
kubectl logs -n gaas -l app=project-svc

# workspace-svc
kubectl logs -n gaas -l app=workspace-svc

# billing-svc
kubectl logs -n gaas -l app=billing-svc

# admin-svc
kubectl logs -n gaas -l app=admin-svc
```

### 健康检查

```bash
# 检查项目服务
kubectl exec -n gaas deploy/project-svc -- wget -qO- http://localhost:8080/health

# 检查工作空间服务
kubectl exec -n gaas deploy/workspace-svc -- wget -qO- http://localhost:8080/health

# 检查计费服务
kubectl exec -n gaas deploy/billing-svc -- wget -qO- http://localhost:8080/health

# 检查管理服务
kubectl exec -n gaas deploy/admin-svc -- wget -qO- http://localhost:8080/health
```

## 更新 API Gateway 路由

确保 API Gateway 配置了到这些微服务的路由：

```yaml
# Gateway 配置示例
routes:
  - path: /api/v2/projects
    service: project-svc
  
  - path: /api/v2/workspace
    service: workspace-svc
  
  - path: /api/v2/billing
    service: billing-svc
  
  - path: /api/v2/admin
    service: admin-svc
```

## 故障排查

### Pod 启动失败

```bash
# 查看事件
kubectl get events -n gaas --sort-by='.lastTimestamp'

# 查看 Pod 详情
kubectl describe pod -n gaas <pod-name>
```

### 数据库连接失败

1. 检查 db-secret 是否正确配置
2. 确认 PostgreSQL 服务可访问
3. 检查网络策略

### 镜像拉取失败

1. 确认镜像存在于 registry
2. 检查 imagePullSecret 配置
3. 验证 registry 访问权限

## 回滚

```bash
# 查看历史版本
kubectl rollout history deployment/project-svc -n gaas

# 回滚到上一个版本
kubectl rollout undo deployment/project-svc -n gaas

# 回滚到指定版本
kubectl rollout undo deployment/project-svc -n gaas --to-revision=2
```

## 资源限制

每个微服务配置了以下资源限制：

| 资源 | 请求 | 限制 |
|------|------|------|
| CPU | 100m | 500m |
| 内存 | 128Mi | 512Mi |
| 副本数 | 2 | 10 (HPA) |

## 监控

### 指标端点

每个服务都暴露了以下端点：

- `/health` - 健康状态
- `/health/live` - 存活检查
- `/health/ready` - 就绪检查

### Prometheus 指标（可选）

可以在每个服务中添加 Prometheus 指标导出器。

---

**最后更新**: 2026-04-08
**版本**: v1.0.0
