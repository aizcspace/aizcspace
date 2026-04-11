# GAAS Platform Kubernetes 部署指南

本指南详细介绍如何在 Kubernetes 集群上部署 GAAS Platform，包括 Helm Charts 使用、服务配置和自动扩缩容设置。

## 目录

- [前置要求](#前置要求)
- [集群准备](#集群准备)
- [Helm Charts 使用](#helm-charts-使用)
- [服务配置](#服务配置)
- [自动扩缩容](#自动扩缩容)
- [生产环境最佳实践](#生产环境最佳实践)
- [故障排查](#故障排查)

---

## 前置要求

### 集群要求

| 组件 | 最低配置 | 推荐配置 |
|------|----------|----------|
| Kubernetes | v1.25+ | v1.28+ |
| 节点数 | 3 | 5+ |
| CPU | 8 核 | 16 核+ |
| 内存 | 16 GB | 32 GB+ |
| 存储 | 100 GB | 500 GB+ |

### 必需工具

```bash
# kubectl
kubectl version --client

# Helm 3
helm version

# 可选: k9s (集群管理工具)
k9s version
```

### 安装 kubectl

```bash
# Linux
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl

# macOS
brew install kubectl

# 验证
kubectl version --client
```

### 安装 Helm

```bash
# 官方安装脚本
curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash

# 验证
helm version
```

---

## 集群准备

### 1. 创建命名空间

```bash
# 创建 gaas-platform 命名空间
kubectl apply -f - <<EOF
apiVersion: v1
kind: Namespace
metadata:
  name: gaas-platform
  labels:
    name: gaas-platform
    istio-injection: enabled
EOF

# 验证
kubectl get namespace gaas-platform
```

### 2. 配置存储类

```bash
# 查看可用的 StorageClass
kubectl get storageclass

# 创建默认 StorageClass (如使用 NFS)
kubectl apply -f - <<EOF
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: gaas-standard
  annotations:
    storageclass.kubernetes.io/is-default-class: "true"
provisioner: nfs-client
parameters:
  archiveOnDelete: "false"
EOF
```

### 3. 配置 Secrets

```bash
# 创建数据库凭证 Secret
kubectl create secret generic gaas-db-credentials \
  --namespace=gaas-platform \
  --from-literal=url="postgresql://postgres:password@postgres:5432/gaas?sslmode=disable" \
  --from-literal=username="postgres" \
  --from-literal=password="your-secure-password"

# 创建 Redis 凭证 Secret
kubectl create secret generic gaas-redis-credentials \
  --namespace=gaas-platform \
  --from-literal=url="redis://redis:6379/0" \
  --from-literal=password="your-redis-password"

# 创建 JWT Secret
kubectl create secret generic gaas-jwt-secret \
  --namespace=gaas-platform \
  --from-literal=secret="your-super-secret-jwt-key-min-32-chars"

# 创建 API Keys Secret
kubectl create secret generic gaas-api-keys \
  --namespace=gaas-platform \
  --from-literal=openai="sk-xxx" \
  --from-literal=anthropic="sk-ant-xxx"

# 验证 Secrets
kubectl get secrets -n gaas-platform
```

### 4. 配置 ConfigMap

```bash
# 创建应用配置 ConfigMap
kubectl apply -f - <<EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: gaas-config
  namespace: gaas-platform
data:
  SERVER_PORT: "8080"
  SERVER_MODE: "production"
  LOG_LEVEL: "info"
  nats.url: "nats://nats:4222"
  minio.endpoint: "minio:9000"
  bifrost.port: "7080"
  keycloak.url: "http://keycloak:8080"
EOF
```

---

## Helm Charts 使用

### 1. 添加 Helm 仓库

```bash
# 添加 GAAS Platform Helm 仓库
helm repo add gaas https://charts.gaas-platform.io
helm repo update

# 搜索可用 Chart
helm search repo gaas
```

### 2. 安装 GAAS Platform

```bash
# 使用默认配置安装
helm install gaas gaas/gaas-platform \
  --namespace gaas-platform \
  --create-namespace

# 使用自定义 values 文件安装
helm install gaas gaas/gaas-platform \
  --namespace gaas-platform \
  --values values-production.yaml

# 验证安装
helm list -n gaas-platform
kubectl get pods -n gaas-platform
```

### 3. 自定义 Values 文件

**values-production.yaml:**

```yaml
# GAAS Platform Production Values

global:
  domain: gaas.your-domain.com
  environment: production
  imageRegistry: registry.gaas-platform.io
  imageTag: v1.0.0

# Backend 配置
backend:
  replicaCount: 3

  image:
    repository: gaas-platform/backend
    tag: v1.0.0
    pullPolicy: IfNotPresent

  resources:
    requests:
      memory: "512Mi"
      cpu: "500m"
    limits:
      memory: "2Gi"
      cpu: "2000m"

  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10
    targetCPUUtilizationPercentage: 70
    targetMemoryUtilizationPercentage: 80

  service:
    type: ClusterIP
    port: 8080

  ingress:
    enabled: true
    className: nginx
    annotations:
      cert-manager.io/cluster-issuer: letsencrypt-prod
      nginx.ingress.kubernetes.io/rate-limit: "100"
    hosts:
      - host: api.gaas.your-domain.com
        paths:
          - path: /
            pathType: Prefix
    tls:
      - secretName: gaas-api-tls
        hosts:
          - api.gaas.your-domain.com

# Frontend 配置
frontend:
  replicaCount: 2

  image:
    repository: gaas-platform/frontend
    tag: v1.0.0
    pullPolicy: IfNotPresent

  resources:
    requests:
      memory: "256Mi"
      cpu: "250m"
    limits:
      memory: "512Mi"
      cpu: "500m"

  autoscaling:
    enabled: true
    minReplicas: 2
    maxReplicas: 5
    targetCPUUtilizationPercentage: 70

  service:
    type: ClusterIP
    port: 80

  ingress:
    enabled: true
    className: nginx
    annotations:
      cert-manager.io/cluster-issuer: letsencrypt-prod
    hosts:
      - host: gaas.your-domain.com
        paths:
          - path: /
            pathType: Prefix
    tls:
      - secretName: gaas-frontend-tls
        hosts:
          - gaas.your-domain.com

# Bifrost Gateway 配置
bifrost:
  enabled: true
  replicaCount: 2

  image:
    repository: gaas-platform/bifrost
    tag: v1.0.0

  service:
    type: ClusterIP
    ports:
      http: 7080
      ui: 7081
      metrics: 7090

  config:
    database:
      type: postgres
    cache:
      type: redis
    rateLimit:
      enabled: true
      requestsPerMinute: 60

# 数据库配置
postgresql:
  enabled: true
  auth:
    username: gaas
    password: "change-me"
    database: gaas
  primary:
    persistence:
      enabled: true
      size: 50Gi
      storageClass: gaas-standard
    resources:
      requests:
        memory: "1Gi"
        cpu: "500m"
      limits:
        memory: "2Gi"
        cpu: "1000m"

# Redis 配置
redis:
  enabled: true
  auth:
    enabled: true
    password: "change-me"
  master:
    persistence:
      enabled: true
      size: 10Gi
    resources:
      requests:
        memory: "512Mi"
        cpu: "250m"
      limits:
        memory: "1Gi"
        cpu: "500m"

# MinIO 配置
minio:
  enabled: true
  auth:
    rootUser: minioadmin
    rootPassword: "change-me"
  persistence:
    enabled: true
    size: 100Gi
  resources:
    requests:
      memory: "512Mi"
      cpu: "250m"
    limits:
      memory: "1Gi"
      cpu: "500m"

# NATS 配置
nats:
  enabled: true
  jetstream:
    enabled: true
    fileStore:
      pvc:
        enabled: true
        size: 20Gi

# 监控配置
monitoring:
  enabled: true
  prometheus:
    enabled: true
  grafana:
    enabled: true
    adminPassword: "change-me"
```

### 4. 升级和回滚

```bash
# 升级 Release
helm upgrade gaas gaas/gaas-platform \
  --namespace gaas-platform \
  --values values-production.yaml

# 查看历史版本
helm history gaas -n gaas-platform

# 回滚到指定版本
helm rollback gaas 2 -n gaas-platform

# 卸载
helm uninstall gaas -n gaas-platform
```

---

## 服务配置

### 1. 后端服务配置

**deployment.yaml:**

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gaas-backend
  namespace: gaas-platform
  labels:
    app: gaas-backend
    version: v1
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: gaas-backend
  template:
    metadata:
      labels:
        app: gaas-backend
        version: v1
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      serviceAccountName: gaas-backend
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000

      initContainers:
        - name: wait-for-db
          image: busybox:1.35
          command:
            - sh
            - -c
            - |
              until nc -z postgres 5432; do
                echo "Waiting for PostgreSQL..."
                sleep 2
              done

        - name: run-migrations
          image: gaas-platform/backend:v1.0.0
          command: ["./migrate", "up"]
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: gaas-db-credentials
                  key: url

      containers:
        - name: backend
          image: gaas-platform/backend:v1.0.0
          imagePullPolicy: IfNotPresent
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP
            - name: grpc
              containerPort: 9090
              protocol: TCP

          env:
            - name: SERVER_PORT
              value: "8080"
            - name: SERVER_MODE
              value: "production"
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: gaas-db-credentials
                  key: url
            - name: REDIS_URL
              valueFrom:
                secretKeyRef:
                  name: gaas-redis-credentials
                  key: url
            - name: JWT_SECRET
              valueFrom:
                secretKeyRef:
                  name: gaas-jwt-secret
                  key: secret

          resources:
            requests:
              memory: "512Mi"
              cpu: "500m"
            limits:
              memory: "2Gi"
              cpu: "2000m"

          livenessProbe:
            httpGet:
              path: /health
              port: http
            initialDelaySeconds: 30
            periodSeconds: 10
            timeoutSeconds: 5
            failureThreshold: 3

          readinessProbe:
            httpGet:
              path: /ready
              port: http
            initialDelaySeconds: 10
            periodSeconds: 5
            timeoutSeconds: 3
            failureThreshold: 3

          startupProbe:
            httpGet:
              path: /health
              port: http
            initialDelaySeconds: 10
            periodSeconds: 5
            failureThreshold: 30

          volumeMounts:
            - name: config
              mountPath: /app/config
              readOnly: true
            - name: tmp
              mountPath: /tmp

      volumes:
        - name: config
          configMap:
            name: gaas-backend-config
        - name: tmp
          emptyDir: {}

      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                labelSelector:
                  matchExpressions:
                    - key: app
                      operator: In
                      values:
                        - gaas-backend
                topologyKey: kubernetes.io/hostname
---
apiVersion: v1
kind: Service
metadata:
  name: gaas-backend
  namespace: gaas-platform
  labels:
    app: gaas-backend
spec:
  type: ClusterIP
  selector:
    app: gaas-backend
  ports:
    - name: http
      port: 8080
      targetPort: 8080
      protocol: TCP
    - name: grpc
      port: 9090
      targetPort: 9090
      protocol: TCP
```

### 2. Ingress 配置

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  namespace: gaas-platform
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/proxy-body-size: "50m"
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
spec:
  tls:
    - hosts:
        - gaas.your-domain.com
        - api.gaas.your-domain.com
      secretName: gaas-tls
  rules:
    - host: gaas.your-domain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: gaas-frontend
                port:
                  number: 80
    - host: api.gaas.your-domain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: gaas-backend
                port:
                  number: 8080
```

### 3. 网络策略

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: gaas-backend-network-policy
  namespace: gaas-platform
spec:
  podSelector:
    matchLabels:
      app: gaas-backend
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
        - podSelector:
            matchLabels:
              app: gaas-frontend
      ports:
        - protocol: TCP
          port: 8080
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: postgres
      ports:
        - protocol: TCP
          port: 5432
    - to:
        - podSelector:
            matchLabels:
              app: redis
      ports:
        - protocol: TCP
          port: 6379
    - to:
        - podSelector:
            matchLabels:
              app: nats
      ports:
        - protocol: TCP
          port: 4222
```

---

## 自动扩缩容

### 1. Horizontal Pod Autoscaler (HPA)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gaas-backend-hpa
  namespace: gaas-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gaas-backend
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
        - type: Percent
          value: 10
          periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
        - type: Percent
          value: 100
          periodSeconds: 15
        - type: Pods
          value: 4
          periodSeconds: 15
      selectPolicy: Max
```

### 2. Vertical Pod Autoscaler (VPA)

```yaml
apiVersion: autoscaling.k8s.io/v1
kind: VerticalPodAutoscaler
metadata:
  name: gaas-backend-vpa
  namespace: gaas-platform
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gaas-backend
  updatePolicy:
    updateMode: "Auto"
  resourcePolicy:
    containerPolicies:
      - containerName: backend
        minAllowed:
          cpu: 100m
          memory: 128Mi
        maxAllowed:
          cpu: 2000m
          memory: 2Gi
        controlledResources: ["cpu", "memory"]
```

### 3. 集群自动扩缩容 (Cluster Autoscaler)

```bash
# 安装 Cluster Autoscaler
helm install cluster-autoscaler stable/cluster-autoscaler \
  --namespace kube-system \
  --set autoDiscovery.clusterName=gaas-cluster \
  --set awsRegion=us-west-2

# 验证
kubectl get pods -n kube-system -l app=cluster-autoscaler
```

### 4. 自定义指标扩缩容

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gaas-backend-custom-hpa
  namespace: gaas-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gaas-backend
  minReplicas: 3
  maxReplicas: 20
  metrics:
    - type: Pods
      pods:
        metric:
          name: http_requests_per_second
        target:
          type: AverageValue
          averageValue: "100"
    - type: External
      external:
        metric:
          name: queue_messages_ready
          selector:
            matchLabels:
              queue: worker
        target:
          type: AverageValue
          averageValue: "30"
```

---

## 生产环境最佳实践

### 1. 资源配额

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: gaas-quota
  namespace: gaas-platform
spec:
  hard:
    requests.cpu: "20"
    requests.memory: 40Gi
    limits.cpu: "40"
    limits.memory: 80Gi
    pods: "50"
    services: "20"
    persistentvolumeclaims: "20"
```

### 2. 限制范围

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: gaas-limits
  namespace: gaas-platform
spec:
  limits:
    - default:
        cpu: "1000m"
        memory: "1Gi"
      defaultRequest:
        cpu: "100m"
        memory: "128Mi"
      type: Container
```

### 3. Pod 安全策略

```yaml
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: gaas-restricted
spec:
  privileged: false
  allowPrivilegeEscalation: false
  requiredDropCapabilities:
    - ALL
  volumes:
    - configMap
    - emptyDir
    - projected
    - secret
    - downwardAPI
    - persistentVolumeClaim
  runAsUser:
    rule: MustRunAsNonRoot
  seLinux:
    rule: RunAsAny
  fsGroup:
    rule: RunAsAny
  supplementalGroups:
    rule: RunAsAny
```

### 4. 备份策略

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: gaas-backup
  namespace: gaas-platform
spec:
  schedule: "0 2 * * *"
  jobTemplate:
    spec:
      template:
        spec:
          containers:
            - name: backup
              image: gaas-platform/backup:v1.0.0
              command:
                - /bin/sh
                - -c
                - |
                  pg_dump $DATABASE_URL > /backup/gaas-$(date +%Y%m%d).sql
                  aws s3 cp /backup/gaas-$(date +%Y%m%d).sql s3://gaas-backups/
              env:
                - name: DATABASE_URL
                  valueFrom:
                    secretKeyRef:
                      name: gaas-db-credentials
                      key: url
              volumeMounts:
                - name: backup
                  mountPath: /backup
          volumes:
            - name: backup
              emptyDir: {}
          restartPolicy: OnFailure
```

---

## 故障排查

### 常用命令

```bash
# 查看 Pod 状态
kubectl get pods -n gaas-platform

# 查看 Pod 详情
kubectl describe pod <pod-name> -n gaas-platform

# 查看日志
kubectl logs <pod-name> -n gaas-platform
kubectl logs <pod-name> -n gaas-platform --previous
kubectl logs <pod-name> -n gaas-platform -f

# 进入容器
kubectl exec -it <pod-name> -n gaas-platform -- /bin/sh

# 查看事件
kubectl get events -n gaas-platform --sort-by='.lastTimestamp'

# 查看资源使用
kubectl top pods -n gaas-platform
kubectl top nodes
```

### 常见问题

**Pod 处于 Pending 状态:**
```bash
# 检查资源限制
kubectl describe pod <pod-name> -n gaas-platform

# 检查节点资源
kubectl describe nodes

# 检查存储类
kubectl get storageclass
kubectl get pvc -n gaas-platform
```

**Pod 处于 CrashLoopBackOff:**
```bash
# 查看日志
kubectl logs <pod-name> -n gaas-platform

# 检查环境变量
kubectl get pod <pod-name> -n gaas-platform -o yaml | grep -A 20 env

# 检查资源限制
kubectl describe pod <pod-name> -n gaas-platform
```

**服务无法访问:**
```bash
# 检查 Service
kubectl get svc -n gaas-platform
kubectl describe svc gaas-backend -n gaas-platform

# 检查 Endpoints
kubectl get endpoints gaas-backend -n gaas-platform

# 检查 Ingress
kubectl get ingress -n gaas-platform
kubectl describe ingress gaas-ingress -n gaas-platform
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
