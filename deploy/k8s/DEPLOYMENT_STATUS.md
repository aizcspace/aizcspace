# GAAS Platform 微服务部署状态

## 部署时间
2026-04-08

## 部署概览

### 已部署服务

| 服务 | 命名空间 | 状态 | 问题 |
|------|----------|------|------|
| gaas-project-svc | gaas-platform | ImagePullBackOff | 镜像未推送 |
| gaas-workspace-svc | gaas-platform | ImagePullBackOff | 镜像未推送 |
| gaas-billing-svc | gaas-platform | ImagePullBackOff | 镜像未推送 |
| gaas-admin-svc | gaas-platform | ImagePullBackOff | 镜像未推送 |

### 已配置资源

✅ **ConfigMap**: `gaas-services-config`
- 包含所有微服务的服务发现配置
- 包含超时、重试、健康检查配置

✅ **NetworkPolicy**: 
- `gaas-services-network-policy` (project-svc)
- `gaas-workspace-network-policy` (workspace-svc)
- `gaas-billing-network-policy` (billing-svc)
- `gaas-admin-network-policy` (admin-svc)

✅ **Service**: 每个服务都有对应的ClusterIP服务
- `gaas-project-svc:8080`
- `gaas-workspace-svc:8080`
- `gaas-billing-svc:8080`
- `gaas-admin-svc:8080`

✅ **HPA**: 每个服务都配置了自动扩缩容
- 最小副本: 2
- 最大副本: 10
- CPU阈值: 70%
- 内存阈值: 80%

## 服务间连接配置

### 环境变量配置

每个服务都配置了以下服务间调用URL：

```yaml
USER_SVC_URL: "http://gaas-user-svc:8080"
PROJECT_SVC_URL: "http://gaas-project-svc:8080"
WORKSPACE_SVC_URL: "http://gaas-workspace-svc:8080"
BILLING_SVC_URL: "http://gaas-billing-svc:8080"
ADMIN_SVC_URL: "http://gaas-admin-svc:8080"
WORKFLOW_SVC_URL: "http://gaas-workflow-svc:8080"
MINER_SVC_URL: "http://gaas-miner-svc:8080"
TOKEN_SVC_URL: "http://gaas-token-svc:8080"
GATEWAY_SVC_URL: "http://gaas-gateway:8080"
KEYCLOAK_SVC_URL: "http://keycloak:8080"
```

### 网络策略

服务间通信已配置NetworkPolicy：
- **Ingress**: 允许从gaas-gateway和指定服务访问
- **Egress**: 允许访问postgresql(5432)、redis(6379)和其他服务

## 待完成步骤

### 1. 配置镜像拉取密钥 (必需)

Registry需要认证才能拉取镜像。

```bash
cd /home/anzhe/gaas-platform/deploy/k8s
./setup-image-pull-secret.sh <registry用户名> <registry密码>
```

### 2. 构建并推送镜像 (必需)

```bash
cd /home/anzhe/gaas-platform/deploy/k8s
./build-and-push.sh
```

**注意**: 构建需要Docker环境和registry访问权限。

### 3. 重启部署

配置imagePullSecret后，重启Pod：

```bash
kubectl rollout restart deployment gaas-project-svc -n gaas-platform
kubectl rollout restart deployment gaas-workspace-svc -n gaas-platform
kubectl rollout restart deployment gaas-billing-svc -n gaas-platform
kubectl rollout restart deployment gaas-admin-svc -n gaas-platform
```

### 4. 验证部署

```bash
# 检查Pod状态
kubectl get pods -n gaas-platform -l "app in (gaas-project-svc, gaas-workspace-svc, gaas-billing-svc, gaas-admin-svc)"

# 检查服务
kubectl get svc -n gaas-platform | grep -E "(project|workspace|billing|admin)"

# 检查日志
kubectl logs -n gaas-platform -l app=gaas-project-svc --tail=50
kubectl logs -n gaas-platform -l app=gaas-workspace-svc --tail=50
kubectl logs -n gaas-platform -l app=gaas-billing-svc --tail=50
kubectl logs -n gaas-platform -l app=gaas-admin-svc --tail=50
```

## 服务发现配置

### DNS访问

Pod可以通过以下DNS名称访问其他服务：

```
<service-name>.<namespace>.svc.cluster.local
```

例如：
- `gaas-project-svc.gaas-platform.svc.cluster.local:8080`
- `gaas-billing-svc.gaas-platform.svc.cluster.local:8080`

### 简化访问

在同一namespace内，可以直接使用服务名：
- `http://gaas-project-svc:8080`
- `http://gaas-billing-svc:8080`

## API Gateway 路由配置

建议的Gateway路由配置：

```yaml
routes:
  # 项目服务
  - path: /api/v2/projects
    service: gaas-project-svc:8080
  
  # 工作空间服务
  - path: /api/v2/workspace
    service: gaas-workspace-svc:8080
  
  # 计费服务
  - path: /api/v2/billing
    service: gaas-billing-svc:8080
  - path: /api/v2/wallet
    service: gaas-billing-svc:8080
  
  # 管理服务
  - path: /api/v2/admin
    service: gaas-admin-svc:8080
```

## 故障排查

### 镜像拉取失败

**症状**: Pod状态为 `ImagePullBackOff` 或 `ErrImagePull`

**解决**:
1. 配置imagePullSecret: `./setup-image-pull-secret.sh <user> <pass>`
2. 推送镜像: `./build-and-push.sh`
3. 重启部署: `kubectl rollout restart deployment <name> -n gaas-platform`

### 服务无法访问

**症状**: 服务间调用超时或失败

**解决**:
1. 检查服务是否存在: `kubectl get svc -n gaas-platform`
2. 检查Pod是否就绪: `kubectl get pods -n gaas-platform`
3. 检查NetworkPolicy: `kubectl get networkpolicy -n gaas-platform`
4. 查看Pod日志: `kubectl logs -n gaas-platform -l app=<service-name>`

### 数据库连接失败

**症状**: Pod启动但无法连接数据库

**解决**:
1. 检查secret: `kubectl get secret gaas-db-credentials -n gaas-platform`
2. 检查数据库服务: `kubectl get svc postgresql -n gaas-platform`
3. 查看日志: `kubectl logs -n gaas-platform -l app=<service-name>`

## 文件清单

### 部署文件
- `project-svc/deployment.yaml` - Project服务部署
- `workspace-svc/deployment.yaml` - Workspace服务部署
- `billing-svc/deployment.yaml` - Billing服务部署
- `admin-svc/deployment.yaml` - Admin服务部署

### 配置文件
- `services-configmap.yaml` - 服务间连接配置
- `network-policies.yaml` - 网络策略配置

### 脚本
- `deploy-all.sh` - 一键部署所有服务
- `build-and-push.sh` - 构建并推送镜像
- `setup-image-pull-secret.sh` - 配置镜像拉取密钥

---

**最后更新**: 2026-04-08
