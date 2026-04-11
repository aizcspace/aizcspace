# VPhone 微服务 K8S 部署配置

## 概述

VPhone (Virtual Phone) 微服务为 GAAS Platform 提供完整的 Android 虚拟设备管理能力，支持远程控制、自动化操作、AI Agent 集成。

## 架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         VPhone 架构                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────────────┐    ┌─────────────────────┐            │
│  │   VPhone Service    │    │   VPhone Agent      │            │
│  │   (vphone-svc)      │◄──►│   (边缘节点)         │            │
│  │                     │    │                     │            │
│  │  • HTTP API (8080)  │    │  • ADB 设备管理      │            │
│  │  • gRPC (9090)      │    │  • 屏幕流传输        │            │
│  │  • NATS 事件总线    │    │  • 任务执行          │            │
│  └─────────────────────┘    └─────────────────────┘            │
│           │                            │                       │
│           ▼                            ▼                       │
│  ┌─────────────────────────────────────────────┐              │
│  │           Harvester / K8S                    │              │
│  │  (Android VM / Container 管理)              │              │
│  └─────────────────────────────────────────────┘              │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 已部署资源

### 1. VPhone Service (中心服务)

**文件**: `deployment.yaml`

| 资源类型 | 名称 | 说明 |
|---------|------|------|
| Deployment | `gaas-vphone-svc` | 2 副本，支持 HPA 自动扩缩容 |
| Service | `gaas-vphone-svc` | ClusterIP，暴露 8080(HTTP) 和 9090(gRPC) |
| HPA | `gaas-vphone-svc-hpa` | CPU 70%, Memory 80%，2-10 副本 |
| ServiceAccount | `gaas-vphone-svc` | 服务账号 |

### 2. VPhone Agent (边缘节点)

**文件**: `agent-daemonset.yaml`

| 资源类型 | 名称 | 说明 |
|---------|------|------|
| DaemonSet | `gaas-vphone-agent` | 在每个边缘节点运行 |
| ServiceAccount | `gaas-vphone-agent` | Agent 服务账号 |
| ClusterRole | `gaas-vphone-agent` | K8S API 访问权限 |

### 3. Ingress 和证书

**文件**: `ingress.yaml`, `certificate.yaml`

| 资源类型 | 名称 | 说明 |
|---------|------|------|
| IngressRoute (HTTP) | `gaas-vphone-svc-http` | HTTP 入口，自动重定向到 HTTPS |
| IngressRoute (HTTPS) | `gaas-vphone-svc-https` | HTTPS 入口，域名: vphone.aizcspace.com |
| IngressRoute (gRPC) | `gaas-vphone-svc-grpc` | gRPC over HTTPS 入口 |
| Certificate | `vphone-aizcspace-cert` | Let's Encrypt SSL 证书 |
| Middleware | `redirect-https` | HTTP 到 HTTPS 重定向 |
| Middleware | `vphone-cors` | CORS 跨域支持 |

## 域名和证书

- **域名**: `vphone.aizcspace.com`
- **证书**: 自动通过 Let's Encrypt 申请和续期
- **HTTP 入口**: 自动重定向到 HTTPS
- **HTTPS 入口**: 支持 HTTP/2 和 gRPC

## 端口说明

| 端口 | 协议 | 用途 |
|-----|------|------|
| 8080 | HTTP/1.1 | REST API |
| 9090 | HTTP/2 (gRPC) | gRPC API |

## 环境变量

### VPhone Service

| 变量 | 默认值 | 说明 |
|-----|-------|------|
| `PORT` | 8080 | HTTP 服务端口 |
| `GRPC_PORT` | 9090 | gRPC 服务端口 |
| `NATS_URL` | nats://gaas-nats:4222 | NATS 消息队列地址 |
| `DATABASE_URL` | - | PostgreSQL 连接字符串 (Secret) |
| `ADB_CORE_URL` | http://gaas-adb-core:8080 | ADB 核心服务地址 |
| `AUTOGLM_URL` | http://autoglm-server:8080 | AutoGLM AI 服务地址 |
| `ENABLE_GRPC_GATEWAY` | true | 启用 gRPC Gateway |

### VPhone Agent

| 变量 | 默认值 | 说明 |
|-----|-------|------|
| `VPHONE_AGENT_ID` | 节点名 | Agent 唯一标识 |
| `VPHONE_GATEWAY_URL` | http://gaas-vphone-svc:8080 | 网关服务地址 |
| `NATS_URL` | nats://gaas-nats:4222 | NATS 消息队列地址 |
| `AUTOGLM_URL` | http://autoglm-server:8080 | AutoGLM AI 服务地址 |
| `ADB_PATH` | /usr/bin/adb | ADB 可执行文件路径 |
| `VPHONE_DATA_DIR` | /var/lib/vphone | 数据目录 |
| `VPHONE_REGION` | default | 区域标识 |
| `VPHONE_NODE_TYPE` | edge | 节点类型 (edge/on-premise/cloud) |
| `VPHONE_MAX_DEVICES` | 10 | 最大设备数 |

## 部署命令

```bash
# 一键部署
./deploy.sh

# 或使用 kubectl 直接部署
kubectl apply -f deployment.yaml
kubectl apply -f certificate.yaml
kubectl apply -f ingress.yaml

# 部署 VPhone Agent（边缘节点）
kubectl apply -f agent-daemonset.yaml
```

## 检查状态

```bash
# 检查 Pod 状态
kubectl get pods -n gaas -l app=gaas-vphone-svc

# 检查服务状态
kubectl get svc -n gaas gaas-vphone-svc

# 检查证书状态
kubectl get certificate -n gaas

# 检查 IngressRoute
kubectl get ingressroute.traefik.io -n gaas

# 查看日志
kubectl logs -n gaas -l app=gaas-vphone-svc -f
```

## API 端点

### REST API (HTTP)

```
GET    /api/v1/vphone/devices              # 列出设备
POST   /api/v1/vphone/devices              # 创建设备
GET    /api/v1/vphone/devices/:id          # 获取设备
PUT    /api/v1/vphone/devices/:id          # 更新设备
DELETE /api/v1/vphone/devices/:id          # 删除设备
PATCH  /api/v1/vphone/devices/:id/status   # 更新设备状态
GET    /api/v1/vphone/devices/:id/workbenches    # 获取工作台
PUT    /api/v1/vphone/devices/:id/workbenches    # 更新工作台

GET    /api/v1/vphone/tasks                # 列出任务
POST   /api/v1/vphone/tasks                # 创建任务
GET    /api/v1/vphone/tasks/:id            # 获取任务
PATCH  /api/v1/vphone/tasks/:id/cancel     # 取消任务

GET    /api/v1/vphone/queue/status         # 队列状态
GET    /api/v1/vphone/devices/:id/stream   # WebSocket 屏幕流
POST   /api/v1/vphone/devices/:id/input    # 发送输入

GET    /health                             # 健康检查
GET    /health/ready                       # 就绪检查
GET    /metrics                            # Prometheus 指标
```

### gRPC API

```protobuf
service VPhoneService {
  // 设备管理
  rpc CreateDevice(CreateDeviceRequest) returns (Device);
  rpc GetDevice(GetDeviceRequest) returns (Device);
  rpc ListDevices(ListDevicesRequest) returns (ListDevicesResponse);
  rpc UpdateDevice(UpdateDeviceRequest) returns (Device);
  rpc DeleteDevice(DeleteDeviceRequest) returns (google.protobuf.Empty);
  rpc UpdateDeviceStatus(UpdateDeviceStatusRequest) returns (Device);

  // 任务管理
  rpc CreateTask(CreateTaskRequest) returns (Task);
  rpc GetTask(GetTaskRequest) returns (Task);
  rpc ListTasks(ListTasksRequest) returns (ListTasksResponse);
  rpc CancelTask(CancelTaskRequest) returns (Task);
  rpc GetQueueStatus(GetQueueStatusRequest) returns (QueueStatus);

  // 屏幕流
  rpc StreamScreen(StreamScreenRequest) returns (stream ScreenFrame);
  rpc SendInput(SendInputRequest) returns (google.protobuf.Empty);

  // 工作台管理
  rpc GetDeviceWorkbenches(GetDeviceWorkbenchesRequest) returns (WorkbenchesResponse);
  rpc UpdateDeviceWorkbenches(UpdateDeviceWorkbenchesRequest) returns (Device);

  // 事件订阅
  rpc SubscribeEvents(SubscribeEventsRequest) returns (stream VPhoneEvent);
}
```

## 后续步骤

1. **构建专属镜像**: 当前使用占位脚本，需要构建 `gaas-vphone-svc` 专属镜像
   ```bash
   # 构建命令示例
   docker build -t registry.aizcspace.com/gaas/gaas-vphone-svc:latest \
     -f Dockerfile.vphone-svc .
   docker push registry.aizcspace.com/gaas/gaas-vphone-svc:latest
   ```

2. **配置 DNS**: 确保 `vphone.aizcspace.com` 解析到集群入口 IP

3. **验证证书**: 等待 cert-manager 自动申请 SSL 证书

4. **部署 Agent**: 在边缘节点上部署 VPhone Agent
   ```bash
   kubectl apply -f agent-daemonset.yaml
   ```

5. **配置 Harvester**: 集成 Harvester 以支持 VM 管理

## 注意事项

- VPhone Service 依赖 PostgreSQL 和 NATS，请确保这些服务已部署并正常运行
- VPhone Agent 需要访问宿主机的 ADB，使用 `hostNetwork: true`
- SSL 证书由 cert-manager 自动管理，确保证书颁发者 (ClusterIssuer) 已配置
- 边缘节点需要打上标签以便 Agent 调度: `kubectl label node <node-name> vphone-agent=true`
