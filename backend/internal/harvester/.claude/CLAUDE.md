# Harvester 模块 - 云原生基础设施

## 模块概述

Harvester 模块集成 Harvester HCI (超融合基础设施)，提供虚拟机管理、存储管理和网络管理功能。为平台提供云原生的基础设施能力。

**核心特性**:
- 虚拟机生命周期管理
- 存储卷管理
- 网络配置
- 镜像管理
- 资源监控

## 核心功能

### 1. 虚拟机管理
管理虚拟机的创建、启动、停止和删除。

**技术实现**:
```go
type HarvesterService struct {
    client *harvester.Client
}

func (s *HarvesterService) CreateVM(ctx context.Context, req *CreateVMRequest) (*VM, error) {
    // 创建虚拟机配置
    // 分配资源
    // 启动虚拟机
    // 返回虚拟机信息
}
```

### 2. 存储管理
管理持久化存储卷。

### 3. 网络管理
配置虚拟机网络。

### 4. 镜像管理
管理虚拟机镜像。

### 5. 资源监控
监控基础设施资源使用。

## 技术架构

### 依赖模块
- common/k8s: Kubernetes 集成

### 被依赖模块
- vphone: 虚拟手机服务
- edge-host: 边缘主机

### 数据流
```
创建请求 → Harvester API → 虚拟机创建 → 资源分配 → 监控
```

## API 接口

### HTTP 接口
```
POST   /api/v1/harvester/vms           创建虚拟机
GET    /api/v1/harvester/vms           查询虚拟机列表
GET    /api/v1/harvester/vms/:id       查询虚拟机详情
DELETE /api/v1/harvester/vms/:id       删除虚拟机
POST   /api/v1/harvester/volumes       创建存储卷
```

## 配置说明

```yaml
harvester:
  api_url: https://harvester.example.com
  namespace: default
  default_storage_class: longhorn
  default_network: default
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB
- 需要: Harvester 集群

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 虚拟机管理、存储管理

## 参考项目

- [references/harvester/](../../../references/harvester/) - Harvester HCI 参考

## 相关文档

- [VPhone 模块](../vphone/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
