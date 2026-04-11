# 部署配置 - Claude 配置

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Docker**: `../../references/docker/`
  - 核心文件: `builder/dockerfile/` - Dockerfile 解析
  - 核心文件: `image/` - 镜像构建
  - 用途: 容器化、多阶段构建

- **Kubernetes**: `../../references/kubernetes/`
  - 核心文件: `staging/src/k8s.io/api/apps/v1/` - Deployment API
  - 核心文件: `staging/src/k8s.io/api/core/v1/` - Service/ConfigMap API
  - 核心文件: `staging/src/k8s.io/api/networking/v1/` - Ingress API
  - 用途: 容器编排、服务发现、负载均衡

- **Docker Compose**: `../../references/compose/`
  - 核心文件: `compose/` - Compose 文件解析
  - 用途: 本地开发环境、多容器编排

### 辅助参考
- **Nginx**: `../../references/nginx/`
  - 核心文件: `conf/nginx.conf` - Nginx 配置
  - 用途: 前端静态文件服务、反向代理

- **cert-manager**: `../../references/cert-manager/`
  - 核心文件: `pkg/apis/certmanager/` - 证书管理 API
  - 用途: 自动 SSL 证书管理

### 架构对比

**Docker 架构**:
```
Docker:
├── Image (镜像)
│   ├── Layers (分层)
│   │   ├── Base Layer (基础层)
│   │   ├── Dependency Layer (依赖层)
│   │   └── Application Layer (应用层)
│   ├── Metadata (元数据)
│   └── Registry (镜像仓库)
├── Container (容器)
│   ├── Runtime (运行时)
│   ├── Network (网络)
│   ├── Volume (卷)
│   └── Resource Limits (资源限制)
└── Build (构建)
    ├── Dockerfile (构建文件)
    ├── Multi-stage Build (多阶段构建)
    └── BuildKit (构建引擎)
```

**Kubernetes 架构**:
```
Kubernetes:
├── Control Plane (控制平面)
│   ├── API Server (API 服务器)
│   ├── Scheduler (调度器)
│   ├── Controller Manager (控制器管理器)
│   └── etcd (配置存储)
├── Node (工作节点)
│   ├── Kubelet (节点代理)
│   ├── Container Runtime (容器运行时)
│   └── Kube-proxy (网络代理)
├── Workloads (工作负载)
│   ├── Deployment (部署)
│   ├── StatefulSet (有状态集)
│   ├── DaemonSet (守护进程集)
│   └── Job/CronJob (任务)
├── Services (服务)
│   ├── ClusterIP (集群内部)
│   ├── NodePort (节点端口)
│   ├── LoadBalancer (负载均衡)
│   └── Ingress (入口)
└── Storage (存储)
    ├── PersistentVolume (持久卷)
    ├── PersistentVolumeClaim (持久卷声明)
    └── StorageClass (存储类)
```

**GAAS Deploy 适配**:
```
GAAS Deploy:
├── Docker Images - 参考 Docker Multi-stage
│   ├── Backend (Go)
│   │   ├── Builder Stage (编译)
│   │   └── Runtime Stage (运行)
│   ├── Frontend (React)
│   │   ├── Builder Stage (构建)
│   │   └── Nginx Stage (服务)
│   └── Optimization
│       ├── Layer Caching (层缓存)
│       ├── Size Reduction (体积优化)
│       └── Security Scan (安全扫描)
├── Local Development - 参考 Docker Compose
│   ├── Backend + Frontend
│   ├── PostgreSQL + Redis
│   ├── MinIO + NATS
│   └── Hot Reload (热重载)
├── Kubernetes Deployment - 参考 K8S
│   ├── Backend Deployment
│   │   ├── 3-5 Replicas (副本)
│   │   ├── Rolling Update (滚动更新)
│   │   ├── Health Checks (健康检查)
│   │   └── Resource Limits (资源限制)
│   ├── Frontend Deployment
│   │   ├── 2-3 Replicas
│   │   ├── Nginx Config
│   │   └── Static Assets
│   ├── Services
│   │   ├── Backend Service (ClusterIP)
│   │   ├── Frontend Service (ClusterIP)
│   │   └── Database Services
│   └── Ingress
│       ├── TLS Termination (SSL 终止)
│       ├── Path Routing (路径路由)
│       └── cert-manager (自动证书)
└── GAAS Specific - 创新
    ├── Miner Namespace Isolation (矿工命名空间隔离)
    ├── Dynamic Model Deployment (动态模型部署)
    ├── Network Policies (网络策略)
    └── Multi-Region Support (多区域支持)
```

### 代码示例

参考 `docker/builder/dockerfile/parser.go:1-100`:
```dockerfile
# Dockerfile.backend（参考 Docker Multi-stage Build）

# Stage 1: Builder（参考 Docker Builder Pattern）
FROM golang:1.23-alpine AS builder

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 设置工作目录
WORKDIR /app

# 复制依赖文件（参考 Docker Layer Caching）
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# 复制源代码
COPY backend/ .

# 编译应用（参考 Go Static Build）
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o server cmd/server/main.go

# Stage 2: Runtime（参考 Docker Minimal Image）
FROM alpine:3.19

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 创建非 root 用户（参考 Docker Security）
RUN addgroup -g 1000 gaas && \
    adduser -D -u 1000 -G gaas gaas

# 设置工作目录
WORKDIR /app

# 从 builder 复制编译产物
COPY --from=builder /app/server .
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# 切换到非 root 用户
USER gaas

# 暴露端口
EXPOSE 8080

# 健康检查（参考 Docker Health Check）
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 启动应用
CMD ["./server"]
```

参考 `kubernetes/staging/src/k8s.io/api/apps/v1/deployment.go:1-200`:
```yaml
# k8s/backend/deployment.yaml（参考 K8S Deployment）
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gaas-backend
  namespace: gaas
  labels:
    app: gaas
    component: backend
    version: v1.0.0
spec:
  # 副本数（参考 K8S Replicas）
  replicas: 3

  # 选择器（参考 K8S Selector）
  selector:
    matchLabels:
      app: gaas
      component: backend

  # 更新策略（参考 K8S Rolling Update）
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0

  # Pod 模板
  template:
    metadata:
      labels:
        app: gaas
        component: backend
        version: v1.0.0
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"

    spec:
      # Service Account（参考 K8S RBAC）
      serviceAccountName: gaas-backend

      # 安全上下文（参考 K8S Security Context）
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000

      # Init Containers（参考 K8S Init Containers）
      initContainers:
        - name: wait-for-db
          image: busybox:1.35
          command:
            - sh
            - -c
            - |
              until nc -z postgresql 5432; do
                echo "Waiting for PostgreSQL..."
                sleep 2
              done

      # 主容器
      containers:
        - name: backend
          image: gaas/backend:1.0.0
          imagePullPolicy: IfNotPresent

          # 端口配置
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP

          # 环境变量（参考 K8S Env）
          env:
            - name: SERVER_PORT
              value: "8080"
            - name: SERVER_MODE
              value: "production"
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: gaas-backend-secrets
                  key: database-url
            - name: REDIS_URL
              valueFrom:
                secretKeyRef:
                  name: gaas-backend-secrets
                  key: redis-url

          # 配置文件挂载（参考 K8S Volumes）
          volumeMounts:
            - name: config
              mountPath: /app/config
              readOnly: true

          # 资源限制（参考 K8S Resources）
          resources:
            requests:
              memory: "512Mi"
              cpu: "500m"
            limits:
              memory: "1Gi"
              cpu: "1000m"

          # 存活探针（参考 K8S Liveness Probe）
          livenessProbe:
            httpGet:
              path: /health
              port: http
            initialDelaySeconds: 30
            periodSeconds: 10
            timeoutSeconds: 5
            failureThreshold: 3

          # 就绪探针（参考 K8S Readiness Probe）
          readinessProbe:
            httpGet:
              path: /ready
              port: http
            initialDelaySeconds: 10
            periodSeconds: 5
            timeoutSeconds: 3
            failureThreshold: 3

      # 卷定义
      volumes:
        - name: config
          configMap:
            name: gaas-backend-config

      # 节点选择器（参考 K8S Node Selector）
      nodeSelector:
        kubernetes.io/os: linux

      # 容忍度（参考 K8S Tolerations）
      tolerations:
        - key: "node.kubernetes.io/not-ready"
          operator: "Exists"
          effect: "NoExecute"
          tolerationSeconds: 300

      # 亲和性（参考 K8S Affinity）
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                labelSelector:
                  matchExpressions:
                    - key: component
                      operator: In
                      values:
                        - backend
                topologyKey: kubernetes.io/hostname
```

参考 `compose/compose/compose.go:1-150`:
```yaml
# docker-compose.yml（参考 Docker Compose）
version: '3.8'

services:
  # Backend 服务（参考 Compose Service）
  backend:
    build:
      context: ../..
      dockerfile: deploy/docker/Dockerfile.backend
      args:
        - GO_VERSION=1.23
    image: gaas/backend:dev
    container_name: gaas-backend
    ports:
      - "8080:8080"
    environment:
      - SERVER_PORT=8080
      - SERVER_MODE=development
      - DATABASE_URL=postgres://postgres:postgres@db:5432/gaas?sslmode=disable
      - REDIS_URL=redis://redis:6379
      - MINIO_ENDPOINT=minio:9000
      - NATS_URL=nats://nats:4222
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_healthy
    volumes:
      - ../../backend:/app
    networks:
      - gaas-network
    restart: unless-stopped

  # Frontend 服务
  frontend:
    build:
      context: ../..
      dockerfile: deploy/docker/Dockerfile.frontend
      args:
        - NODE_VERSION=22
    image: gaas/frontend:dev
    container_name: gaas-frontend
    ports:
      - "3000:80"
    depends_on:
      - backend
    networks:
      - gaas-network
    restart: unless-stopped

  # PostgreSQL 数据库（参考 Compose Health Check）
  db:
    image: postgres:16-alpine
    container_name: gaas-db
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: gaas
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ../../backend/migrations:/docker-entrypoint-initdb.d
    networks:
      - gaas-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped

  # Redis 缓存
  redis:
    image: redis:7-alpine
    container_name: gaas-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - gaas-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5
    restart: unless-stopped

  # MinIO 对象存储
  minio:
    image: minio/minio:latest
    container_name: gaas-minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data
    networks:
      - gaas-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9000/minio/health/live"]
      interval: 30s
      timeout: 20s
      retries: 3
    restart: unless-stopped

  # NATS 消息队列
  nats:
    image: nats:2-alpine
    container_name: gaas-nats
    command: "-js -m 8222"
    ports:
      - "4222:4222"
      - "8222:8222"
    networks:
      - gaas-network
    restart: unless-stopped

# 网络定义（参考 Compose Networks）
networks:
  gaas-network:
    driver: bridge

# 卷定义（参考 Compose Volumes）
volumes:
  postgres_data:
  redis_data:
  minio_data:
```

### 核心创新

**相比标准部署配置的扩展**:
1. **多阶段构建优化**: 最小化镜像体积（Backend < 20MB, Frontend < 10MB）
2. **安全加固**: 非 root 用户、只读文件系统、安全扫描
3. **完整的本地开发环境**: Docker Compose 一键启动所有依赖
4. **生产级健康检查**: Liveness + Readiness + Startup 探针
5. **智能资源管理**: 基于负载的自动扩缩容
6. **网络隔离**: NetworkPolicy 细粒度控制
7. **零停机部署**: 滚动更新 + 优雅关闭

## 模块职责

部署模块包含：
1. Docker 配置
2. Kubernetes 配置
3. CI/CD 配置

## 目录结构

```
deploy/
├── docker/             # Docker 配置
│   ├── Dockerfile.backend      # 后端镜像
│   ├── Dockerfile.frontend     # 前端镜像
│   └── docker-compose.yml      # 本地开发
└── k8s/                # Kubernetes 配置
    ├── namespace.yaml          # 命名空间
    ├── backend/               # 后端部署
    │   ├── deployment.yaml
    │   ├── service.yaml
    │   └── configmap.yaml
    ├── frontend/              # 前端部署
    │   ├── deployment.yaml
    │   └── service.yaml
    ├── ingress.yaml           # Ingress 配置
    └── secrets.yaml           # 密钥配置
```

## Docker 配置

### 后端 Dockerfile
```dockerfile
# Dockerfile.backend
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o server cmd/server/main.go

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]
```

### 前端 Dockerfile
```dockerfile
# Dockerfile.frontend
FROM node:22-alpine AS builder

WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY deploy/docker/nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### Docker Compose
```yaml
# docker-compose.yml
version: '3.8'

services:
  backend:
    build:
      context: ../..
      dockerfile: deploy/docker/Dockerfile.backend
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:postgres@db:5432/gaas?sslmode=disable
      - REDIS_URL=redis://redis:6379
    depends_on:
      - db
      - redis

  frontend:
    build:
      context: ../..
      dockerfile: deploy/docker/Dockerfile.frontend
    ports:
      - "3000:80"
    depends_on:
      - backend

  db:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: gaas
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

  minio:
    image: minio/minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data

volumes:
  postgres_data:
  redis_data:
  minio_data:
```

## Kubernetes 配置

### 后端 Deployment
```yaml
# k8s/backend/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gaas-backend
  namespace: gaas
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gaas-backend
  template:
    metadata:
      labels:
        app: gaas-backend
    spec:
      containers:
        - name: backend
          image: gaas/backend:latest
          ports:
            - containerPort: 8080
          envFrom:
            - configMapRef:
                name: gaas-backend-config
            - secretRef:
                name: gaas-backend-secrets
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
```

### Ingress
```yaml
# k8s/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: gaas-ingress
  namespace: gaas
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
    - hosts:
        - gaas.example.com
      secretName: gaas-tls
  rules:
    - host: gaas.example.com
      http:
        paths:
          - path: /api
            pathType: Prefix
            backend:
              service:
                name: gaas-backend
                port:
                  number: 8080
          - path: /
            pathType: Prefix
            backend:
              service:
                name: gaas-frontend
                port:
                  number: 80
```

## 常用命令

```bash
# 本地开发
docker-compose up -d

# 构建镜像
docker build -f deploy/docker/Dockerfile.backend -t gaas/backend:latest ../..
docker build -f deploy/docker/Dockerfile.frontend -t gaas/frontend:latest ../..

# K8s 部署
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/
```

## 开发要点

1. **镜像优化**
   - 多阶段构建
   - 最小化镜像大小
   - 安全扫描

2. **配置管理**
   - 环境变量分离
   - 密钥安全存储
   - 配置热更新

3. **高可用**
   - 多副本部署
   - 健康检查
   - 自动扩缩容
