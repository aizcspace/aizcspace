# Harvester API 模块

## 模块概述

Harvester 虚拟机管理 API 服务，提供虚拟机创建、管理、监控等 RESTful API 接口。基于 Harvester 云原生超融合基础设施。

**核心特性**:
- 虚拟机生命周期管理
- 存储卷管理
- 网络配置
- 镜像管理
- 资源监控

## 核心功能

### 1. 虚拟机 API
管理虚拟机的创建、启动、停止、删除等操作。

**技术实现**:
```go
type VMAPI struct {
    service *VMService
}

func (api *VMAPI) CreateVM(ctx context.Context, req *CreateVMRequest) (*VM, error) {
    vm := &VM{
        Name:   req.Name,
        CPUs:   req.CPUs,
        Memory: req.Memory,
    }
    return api.service.Create(ctx, vm)
}
```

### 2. 存储 API
管理持久化存储卷。

### 3. 网络 API
配置虚拟机网络。

## 技术架构

### 依赖模块
- backend/internal/harvester/service: Harvester 服务
- Gin: HTTP 框架

### 被依赖模块
- frontend/src/features/console: 前端控制台

### 数据流
```
HTTP 请求 → 参数验证 → 业务处理 → K8S 操作 → 响应返回
```

## API 接口

### HTTP 接口
```
POST /api/v1/harvester/vms
GET  /api/v1/harvester/vms/:vm_id
PUT  /api/v1/harvester/vms/:vm_id
DELETE /api/v1/harvester/vms/:vm_id
POST /api/v1/harvester/vms/:vm_id/start
POST /api/v1/harvester/vms/:vm_id/stop
```

## 配置说明

```yaml
api:
  rate_limit: 100/min
  max_vms_per_user: 10
```

## 部署要求

- 端口: 8120
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

## 参考项目

- [harvester](../../../../references/harvester/) - Harvester 官方实现

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
