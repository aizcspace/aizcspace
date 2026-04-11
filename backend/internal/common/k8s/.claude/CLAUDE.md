# Common K8S 模块

## 模块概述

提供 Kubernetes 集群管理的通用功能，包括资源创建、更新、删除、监控等操作。封装 K8S Client-Go SDK，为上层服务提供统一的 K8S 操作接口。

**核心特性**:
- K8S 资源 CRUD 操作
- 动态资源管理
- 集群健康监控
- 资源配额管理
- 命名空间隔离

## 核心功能

### 1. 资源管理器
负责 K8S 资源的生命周期管理，支持 Pod、Deployment、Service、ConfigMap 等资源类型。

**技术实现**:
```go
type ResourceManager struct {
    clientset *kubernetes.Clientset
    dynamic   dynamic.Interface
}

func (rm *ResourceManager) CreatePod(ctx context.Context, namespace string, pod *corev1.Pod) error {
    _, err := rm.clientset.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
    return err
}
```

### 2. 动态客户端
使用 Dynamic Client 支持任意 K8S 资源类型的操作，无需预定义结构体。

### 3. 资源监听器
监听 K8S 资源变化事件，实现资源状态同步和自动化运维。

## 技术架构

### 依赖模块
- client-go: K8S 官方 Go 客户端
- apimachinery: K8S API 类型定义
- backend/internal/config: 配置管理

### 被依赖模块
- backend/internal/workspace: 工作空间管理
- backend/internal/miner: 矿工节点管理
- backend/internal/harvester: 虚拟机管理

### 数据流
```
上层服务 → ResourceManager → K8S API Server → 集群资源
```

## API 接口

### 内部接口
```go
// 资源管理接口
type K8SManager interface {
    CreateResource(ctx context.Context, gvr schema.GroupVersionResource, namespace string, obj *unstructured.Unstructured) error
    UpdateResource(ctx context.Context, gvr schema.GroupVersionResource, namespace string, obj *unstructured.Unstructured) error
    DeleteResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string) error
    GetResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string) (*unstructured.Unstructured, error)
    ListResources(ctx context.Context, gvr schema.GroupVersionResource, namespace string) (*unstructured.UnstructuredList, error)
}
```

## 配置说明

```yaml
k8s:
  kubeconfig: /root/.kube/config
  in_cluster: false
  namespace: default
  resource_limits:
    cpu: "2"
    memory: "4Gi"
```

## 部署要求

- K8S 集群版本: >= 1.24
- RBAC 权限: 需要集群管理员权限
- 网络: 可访问 K8S API Server

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 使用 Kind 本地集群
- 性能测试: 资源操作响应时间 < 500ms

## 参考项目

- [harvester](../../../references/harvester/) - K8S 虚拟机管理参考

## 相关文档

- [Workspace 模块](../../workspace/.claude/CLAUDE.md)
- [Miner 模块](../../miner/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
