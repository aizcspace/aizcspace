# Helm Charts 配置说明

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Helm**: `../../references/helm/`
  - 核心文件: `pkg/chart/chart.go` - Chart 定义
  - 核心文件: `pkg/chartutil/values.go` - Values 处理
  - 核心文件: `pkg/engine/engine.go` - 模板引擎
  - 用途: Kubernetes 包管理器、应用部署

- **Bitnami Charts**: `../../references/bitnami-charts/`
  - 核心文件: `bitnami/postgresql/` - PostgreSQL Chart
  - 核心文件: `bitnami/redis/` - Redis Chart
  - 核心文件: `bitnami/common/` - 通用模板库
  - 用途: 生产级 Helm Charts 参考

### 辅助参考
- **Kubernetes**: `../../references/kubernetes/`
  - 核心文件: `staging/src/k8s.io/api/` - K8S API 定义
  - 用途: Kubernetes 资源定义

- **Kustomize**: `../../references/kustomize/`
  - 核心文件: `api/types/` - 配置类型
  - 用途: 配置管理和覆盖

### 架构对比

**Helm 架构**:
```
Helm:
├── Chart (应用包)
│   ├── Chart.yaml (元数据)
│   ├── values.yaml (默认配置)
│   ├── templates/ (K8S 模板)
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── ingress.yaml
│   │   └── _helpers.tpl
│   └── charts/ (依赖 Charts)
├── Release (部署实例)
│   ├── Name (发布名称)
│   ├── Namespace (命名空间)
│   ├── Version (版本号)
│   └── Status (状态)
└── Repository (Chart 仓库)
    ├── Index (索引文件)
    └── Charts (Chart 包)
```

**Bitnami Charts 架构**:
```
Bitnami Charts:
├── Common Library
│   ├── _helpers.tpl (通用辅助函数)
│   ├── _labels.tpl (标签模板)
│   ├── _names.tpl (命名模板)
│   └── _validation.tpl (验证模板)
├── Application Charts
│   ├── PostgreSQL
│   │   ├── Primary/Replica (主从架构)
│   │   ├── Persistence (持久化)
│   │   ├── Backup (备份)
│   │   └── Metrics (监控)
│   ├── Redis
│   │   ├── Master/Replica (主从架构)
│   │   ├── Sentinel (哨兵)
│   │   └── Cluster (集群)
│   └── MinIO
│       ├── Distributed (分布式)
│       ├── Gateway (网关)
│       └── Console (控制台)
└── Best Practices
    ├── Security (安全配置)
    ├── Resource Limits (资源限制)
    ├── Health Checks (健康检查)
    └── Monitoring (监控集成)
```

**GAAS Helm Charts 适配**:
```
GAAS Helm Charts:
├── Chart Structure - 参考 Helm + Bitnami
│   ├── Chart.yaml (GAAS 元数据)
│   ├── values.yaml (默认配置)
│   ├── values-dev.yaml (开发环境)
│   ├── values-staging.yaml (预发布)
│   ├── values-prod.yaml (生产环境)
│   └── templates/
│       ├── _helpers.tpl (参考 Bitnami Common)
│       ├── backend/ (Go 后端)
│       ├── frontend/ (React 前端)
│       ├── miner/ (矿工 RBAC)
│       ├── ingress.yaml
│       └── networkpolicy.yaml
├── Dependencies - 参考 Bitnami
│   ├── PostgreSQL (主数据库)
│   ├── Redis (缓存)
│   ├── MinIO (对象存储)
│   ├── NATS (消息队列)
│   └── Prometheus (监控)
├── Multi-Environment - 扩展
│   ├── Development (单副本、小资源)
│   ├── Staging (多副本、中等资源)
│   └── Production (高可用、大资源)
└── GAAS Specific - 创新
    ├── Miner RBAC (矿工权限)
    ├── Token Economy (代币系统)
    ├── Model Deployment (模型部署)
    └── Network Isolation (网络隔离)
```

### 代码示例

参考 `helm/pkg/chartutil/values.go:1-100`:
```yaml
# Chart.yaml（参考 Helm Chart Metadata）
apiVersion: v2
name: gaas-platform
description: GAAS Platform - 全球化 AI 服务平台
type: application
version: 1.0.0
appVersion: "1.0.0"

# 依赖 Charts（参考 Bitnami）
dependencies:
  - name: postgresql
    version: 12.x.x
    repository: https://charts.bitnami.com/bitnami
    condition: postgresql.enabled

  - name: redis
    version: 17.x.x
    repository: https://charts.bitnami.com/bitnami
    condition: redis.enabled

  - name: minio
    version: 12.x.x
    repository: https://charts.bitnami.com/bitnami
    condition: minio.enabled

keywords:
  - ai
  - blockchain
  - kubernetes
  - gaas

maintainers:
  - name: GAAS Team
    email: team@gaas.ai
```

参考 `bitnami/common/templates/_helpers.tpl:1-100`:
```yaml
# templates/_helpers.tpl（参考 Bitnami Common Library）

{{/*
生成应用名称（参考 Bitnami common.names.fullname）
*/}}
{{- define "gaas.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
生成标签（参考 Bitnami common.labels.standard）
*/}}
{{- define "gaas.labels" -}}
helm.sh/chart: {{ include "gaas.chart" . }}
{{ include "gaas.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
选择器标签（参考 Bitnami）
*/}}
{{- define "gaas.selectorLabels" -}}
app.kubernetes.io/name: {{ include "gaas.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
生成 Service Account 名称（参考 Bitnami）
*/}}
{{- define "gaas.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "gaas.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}
```

参考 `bitnami/postgresql/templates/primary/statefulset.yaml:1-200`:
```yaml
# templates/backend/deployment.yaml（参考 Bitnami + K8S Deployment）
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "gaas.fullname" . }}-backend
  labels:
    {{- include "gaas.labels" . | nindent 4 }}
    app.kubernetes.io/component: backend
spec:
  {{- if not .Values.backend.autoscaling.enabled }}
  replicas: {{ .Values.backend.replicaCount }}
  {{- end }}
  selector:
    matchLabels:
      {{- include "gaas.selectorLabels" . | nindent 6 }}
      app.kubernetes.io/component: backend

  # 滚动更新策略（参考 K8S Rolling Update）
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: {{ .Values.backend.updateStrategy.maxSurge }}
      maxUnavailable: {{ .Values.backend.updateStrategy.maxUnavailable }}

  template:
    metadata:
      annotations:
        checksum/config: {{ include (print $.Template.BasePath "/backend/configmap.yaml") . | sha256sum }}
        checksum/secret: {{ include (print $.Template.BasePath "/secrets.yaml") . | sha256sum }}
      labels:
        {{- include "gaas.selectorLabels" . | nindent 8 }}
        app.kubernetes.io/component: backend

    spec:
      # Service Account（参考 Bitnami RBAC）
      serviceAccountName: {{ include "gaas.serviceAccountName" . }}

      # 安全上下文（参考 Bitnami Security）
      securityContext:
        {{- toYaml .Values.backend.podSecurityContext | nindent 8 }}

      # Init Containers（参考 Bitnami Init）
      initContainers:
        - name: wait-for-db
          image: busybox:1.35
          command: ['sh', '-c', 'until nc -z {{ .Values.postgresql.host }} {{ .Values.postgresql.port }}; do sleep 2; done']

      containers:
        - name: backend
          image: "{{ .Values.backend.image.repository }}:{{ .Values.backend.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.backend.image.pullPolicy }}

          # 端口配置
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP

          # 健康检查（参考 Bitnami Health Checks）
          livenessProbe:
            httpGet:
              path: /health
              port: http
            initialDelaySeconds: {{ .Values.backend.livenessProbe.initialDelaySeconds }}
            periodSeconds: {{ .Values.backend.livenessProbe.periodSeconds }}
            timeoutSeconds: {{ .Values.backend.livenessProbe.timeoutSeconds }}
            failureThreshold: {{ .Values.backend.livenessProbe.failureThreshold }}

          readinessProbe:
            httpGet:
              path: /ready
              port: http
            initialDelaySeconds: {{ .Values.backend.readinessProbe.initialDelaySeconds }}
            periodSeconds: {{ .Values.backend.readinessProbe.periodSeconds }}
            timeoutSeconds: {{ .Values.backend.readinessProbe.timeoutSeconds }}
            failureThreshold: {{ .Values.backend.readinessProbe.failureThreshold }}

          # 资源限制（参考 Bitnami Resources）
          resources:
            {{- toYaml .Values.backend.resources | nindent 12 }}

          # 环境变量（参考 Bitnami Env）
          env:
            - name: SERVER_PORT
              value: "8080"
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: {{ include "gaas.fullname" . }}-secrets
                  key: database-url
            - name: REDIS_URL
              valueFrom:
                secretKeyRef:
                  name: {{ include "gaas.fullname" . }}-secrets
                  key: redis-url

          # 配置文件挂载（参考 Bitnami Volumes）
          volumeMounts:
            - name: config
              mountPath: /app/config
              readOnly: true

      # 卷定义
      volumes:
        - name: config
          configMap:
            name: {{ include "gaas.fullname" . }}-backend-config
```

### 核心创新

**相比标准 Helm Charts 的扩展**:
1. **多环境配置**: dev/staging/prod 三套完整配置，一键切换
2. **矿工 RBAC**: 专门的 K8S 权限配置，支持矿工动态部署模型
3. **网络隔离**: 细粒度 NetworkPolicy，保证安全性
4. **代币系统集成**: Chart 包含代币经济相关配置
5. **智能扩缩容**: 基于业务指标（模型调用量、收益）的 HPA
6. **完整监控**: Prometheus + Grafana 开箱即用
7. **灾难恢复**: 自动备份和恢复策略

## 目录结构

```
helm/
└── gaas-platform/
    ├── Chart.yaml              # Chart 元数据
    ├── values.yaml             # 默认配置值
    ├── values-dev.yaml         # 开发环境配置
    ├── values-staging.yaml     # 预发布环境配置
    ├── values-prod.yaml        # 生产环境配置
    ├── README.md               # 使用文档
    └── templates/              # K8S 资源模板
        ├── _helpers.tpl        # 模板辅助函数
        ├── backend/            # Backend 相关
        │   ├── deployment.yaml
        │   ├── service.yaml
        │   ├── hpa.yaml
        │   └── configmap.yaml
        ├── frontend/           # Frontend 相关
        │   ├── deployment.yaml
        │   ├── service.yaml
        │   └── configmap.yaml
        ├── miner/              # Miner 相关
        │   ├── rbac.yaml       # K8S 权限
        │   └── serviceaccount.yaml
        ├── ingress.yaml        # Ingress 配置
        ├── networkpolicy.yaml  # 网络策略
        └── secrets.yaml        # 密钥配置
```

## 环境配置

### 开发环境 (values-dev.yaml)

```yaml
global:
  environment: development
  domain: dev.gaas.local

backend:
  replicaCount: 1
  resources:
    requests:
      cpu: 100m
      memory: 256Mi

postgresql:
  primary:
    persistence:
      size: 10Gi

monitoring:
  enabled: false
```

### 生产环境 (values-prod.yaml)

```yaml
global:
  environment: production
  domain: gaas.ai

backend:
  replicaCount: 5
  autoscaling:
    minReplicas: 5
    maxReplicas: 20

postgresql:
  primary:
    persistence:
      size: 500Gi
    resources:
      requests:
        cpu: 4000m
        memory: 16Gi

monitoring:
  enabled: true
  prometheus:
    retention: 90d
```

## 部署命令

### 开发环境

```bash
helm install gaas ./helm/gaas-platform \
  --namespace gaas-dev \
  --create-namespace \
  --values helm/gaas-platform/values-dev.yaml
```

### 生产环境

```bash
helm install gaas ./helm/gaas-platform \
  --namespace gaas-prod \
  --create-namespace \
  --values helm/gaas-platform/values-prod.yaml
```

## 模板说明

### Backend Deployment

关键配置：
- HPA 自动扩缩容
- 健康检查
- 资源限制
- 环境变量注入
- 配置文件挂载

### Miner RBAC

矿工需要的 K8S 权限：
- 创建/删除 Deployment
- 创建/删除 Service
- 创建/删除 Ingress
- 查看 Pod 状态
- 查看日志

### Network Policy

网络隔离策略：
- Backend 只能被 Ingress 访问
- Frontend 只能被 Ingress 访问
- 数据库只能被 Backend 访问
- Redis 只能被 Backend 访问

## 升级策略

### 滚动更新

```yaml
strategy:
  type: RollingUpdate
  rollingUpdate:
    maxSurge: 1
    maxUnavailable: 0
```

### 蓝绿部署

```bash
# 部署新版本
helm install gaas-v2 ./helm/gaas-platform \
  --namespace gaas-prod \
  --values values-prod.yaml

# 切换流量
kubectl patch ingress gaas-ingress -n gaas-prod \
  --type='json' \
  -p='[{"op": "replace", "path": "/spec/rules/0/http/paths/0/backend/service/name", "value":"backend-v2"}]'

# 删除旧版本
helm uninstall gaas -n gaas-prod
```

## 监控和告警

### Prometheus 指标

- `gaas_backend_requests_total` - 请求总数
- `gaas_backend_request_duration_seconds` - 请求延迟
- `gaas_miner_earnings_total` - 矿工收益
- `gaas_token_balance` - 代币余额

### Grafana 仪表板

- GAAS Overview - 系统总览
- Backend Performance - 后端性能
- Miner Dashboard - 矿工监控
- Token Economy - 代币经济

## 故障排查

### 常见问题

1. **Pod 无法启动**
   ```bash
   kubectl describe pod <pod-name> -n gaas
   kubectl logs <pod-name> -n gaas
   ```

2. **数据库连接失败**
   ```bash
   kubectl exec -it <backend-pod> -n gaas -- \
     psql -h postgresql -U gaas -d gaas
   ```

3. **Ingress 无法访问**
   ```bash
   kubectl get ingress -n gaas
   kubectl describe ingress gaas-ingress -n gaas
   ```

## 最佳实践

1. **使用 Secrets 管理敏感信息**
2. **启用 Resource Limits**
3. **配置 Health Checks**
4. **使用 Network Policies**
5. **启用监控和日志**
6. **定期备份数据**
7. **使用 HPA 自动扩缩容**
8. **配置 Pod Disruption Budget**
