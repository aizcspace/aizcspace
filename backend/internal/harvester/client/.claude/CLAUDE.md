# Harvester Client 模块

## 模块概述

Harvester 客户端 SDK，提供 Go 语言的 Harvester API 调用接口，封装 K8S CRD 操作细节。

**核心特性**:
- 简洁的 API 接口
- K8S CRD 封装
- 自动重试机制
- 错误处理
- 连接池管理

## 核心功能

### 1. K8S 客户端
封装 Harvester CRD 操作。

**技术实现**:
```go
type HarvesterClient struct {
    k8sClient *kubernetes.Clientset
    dynamic   dynamic.Interface
}

func (c *HarvesterClient) CreateVM(ctx context.Context, vm *VM) error {
    vmObj := c.toUnstructured(vm)
    gvr := schema.GroupVersionResource{
        Group:    "kubevirt.io",
        Version:  "v1",
        Resource: "virtualmachines",
    }
    _, err := c.dynamic.Resource(gvr).Namespace(vm.Namespace).Create(ctx, vmObj, metav1.CreateOptions{})
    return err
}
```

### 2. 资源转换
将业务对象转换为 K8S 资源。

### 3. 状态监听
监听虚拟机状态变化。

## 技术架构

### 依赖模块
- client-go: K8S 客户端
- kubevirt: 虚拟机 CRD

### 被依赖模块
- backend/internal/harvester/service: Harvester 服务

### 数据流
```
业务代码 → Client → K8S API → Harvester CRD
```

## API 接口

### 公共接口
```go
type HarvesterClient interface {
    CreateVM(ctx context.Context, vm *VM) error
    GetVM(ctx context.Context, namespace, name string) (*VM, error)
    DeleteVM(ctx context.Context, namespace, name string) error
    ListVMs(ctx context.Context, namespace string) ([]*VM, error)
}
```

## 配置说明

```yaml
client:
  kubeconfig: /root/.kube/config
  timeout: 30s
```

## 参考项目

- [harvester](../../../../references/harvester/) - Harvester 官方实现

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
