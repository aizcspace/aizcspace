# Harvester Service 模块

## 模块概述

Harvester 核心服务，提供虚拟机管理的业务逻辑。集成 Harvester 云原生超融合基础设施，实现虚拟机的完整生命周期管理。

**核心特性**:
- 虚拟机生命周期管理
- 资源配额管理
- 快照和备份
- 实时监控
- 自动扩缩容

## 核心功能

### 1. 虚拟机管理器
管理虚拟机的创建、启动、停止、删除等操作。

**技术实现**:
```go
type VMManager struct {
    client *HarvesterClient
    repo   *HarvesterRepository
}

func (vm *VMManager) CreateVM(ctx context.Context, req *CreateVMRequest) (*VM, error) {
    // 检查配额
    if err := vm.checkQuota(ctx, req.UserID); err != nil {
        return nil, err
    }

    // 创建虚拟机
    vm := &VM{
        Name:      req.Name,
        CPUs:      req.CPUs,
        Memory:    req.Memory,
        DiskSize:  req.DiskSize,
    }
    return vm.client.CreateVM(ctx, vm)
}
```

### 2. 资源监控
实时监控虚拟机的 CPU、内存、磁盘使用情况。

### 3. 快照管理
创建和恢复虚拟机快照。

## 技术架构

### 依赖模块
- backend/internal/harvester/client: Harvester 客户端
- backend/internal/common/k8s: K8S 管理

### 被依赖模块
- backend/internal/harvester/api: API 层

### 数据流
```
业务请求 → 配额检查 → 虚拟机创建 → 状态监控 → 计费统计
```

## API 接口

### 内部接口
```go
type HarvesterService interface {
    CreateVM(ctx context.Context, req *CreateVMRequest) (*VM, error)
    StartVM(ctx context.Context, vmID string) error
    StopVM(ctx context.Context, vmID string) error
    DeleteVM(ctx context.Context, vmID string) error
    GetVMMetrics(ctx context.Context, vmID string) (*VMMetrics, error)
}
```

## 配置说明

```yaml
service:
  default_cpu: 2
  default_memory: 4Gi
  default_disk: 50Gi
  max_vms_per_user: 10
```

## 部署要求

- 端口: 8121
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB

## 参考项目

- [harvester](../../../../references/harvester/) - Harvester 官方实现

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
