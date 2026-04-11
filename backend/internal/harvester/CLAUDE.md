# Harvester - 云资源管理

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: K8S/Harvester虚拟机管理平台

**核心业务**:
1. VM完整生命周期管理
2. 存储卷管理
3. 网络配置管理
4. 镜像管理
5. 资源监控

## 📁 目录结构

```
harvester/
├── api/                    # HTTP接口
│   └── handler.go          # 请求处理器
│
├── service/                # 业务层
│   ├── vm.go              # 虚拟机生命周期管理
│   ├── volume.go          # 存储卷管理
│   └── network.go         # 网络配置管理
│
├── client/                 # 客户端
│   ├── k8s.go            # K8s/KubeVirt客户端
│   └── image.go          # 镜像管理客户端
│
├── repository/             # 数据访问层
│   └── gorm.go           # GORM实现
│
├── monitor/                # 资源监控
│   └── metrics.go        # 指标收集
│
├── types/                  # 类型定义
│   ├── vm.go             # 虚拟机类型
│   ├── volume.go         # 存储卷类型
│   ├── network.go        # 网络类型
│   └── image.go          # 镜像类型
│
└── templates/              # 配置模板
    └── vm/               # VM配置模板
```

## 📡 API 接口

### 虚拟机管理
```yaml
GET    /api/v1/harvester/vms              # 虚拟机列表
POST   /api/v1/harvester/vms              # 创建虚拟机
GET    /api/v1/harvester/vms/:id          # 虚拟机详情
PUT    /api/v1/harvester/vms/:id          # 更新虚拟机
DELETE /api/v1/harvester/vms/:id          # 删除虚拟机
POST   /api/v1/harvester/vms/:id/start    # 启动虚拟机
POST   /api/v1/harvester/vms/:id/stop     # 停止虚拟机
POST   /api/v1/harvester/vms/:id/restart  # 重启虚拟机
POST   /api/v1/harvester/vms/:id/pause    # 暂停虚拟机
POST   /api/v1/harvester/vms/:id/resume   # 恢复虚拟机
POST   /api/v1/harvester/vms/:id/resize   # 调整配置
```

### 快照管理
```yaml
POST   /api/v1/harvester/vms/:id/snapshots        # 创建快照
GET    /api/v1/harvester/vms/:id/snapshots        # 列出快照
POST   /api/v1/harvester/snapshots/:id/restore    # 恢复快照
DELETE /api/v1/harvester/snapshots/:id            # 删除快照
```

### 迁移与克隆
```yaml
POST   /api/v1/harvester/vms/:id/migrate         # 迁移虚拟机
POST   /api/v1/harvester/vms/:id/clone           # 克隆虚拟机
```

### VNC远程访问
```yaml
GET    /api/v1/harvester/vms/:id/vnc             # 获取VNC连接
```

### 存储卷管理
```yaml
GET    /api/v1/harvester/volumes                 # 存储卷列表
POST   /api/v1/harvester/volumes                 # 创建存储卷
GET    /api/v1/harvester/volumes/:id             # 存储卷详情
PUT    /api/v1/harvester/volumes/:id             # 更新存储卷
DELETE /api/v1/harvester/volumes/:id             # 删除存储卷
POST   /api/v1/harvester/volumes/:id/attach      # 挂载存储卷
POST   /api/v1/harvester/volumes/:id/detach      # 卸载存储卷
POST   /api/v1/harvester/volumes/:id/resize      # 扩容存储卷
```

### 存储卷备份
```yaml
POST   /api/v1/harvester/volumes/:id/backups     # 创建备份
GET    /api/v1/harvester/volumes/:id/backups     # 列出备份
POST   /api/v1/harvester/backups/:id/restore     # 恢复备份
DELETE /api/v1/harvester/backups/:id             # 删除备份
```

### 网络管理
```yaml
GET    /api/v1/harvester/networks                # 网络列表
POST   /api/v1/harvester/networks                # 创建网络
GET    /api/v1/harvester/networks/:id            # 网络详情
PUT    /api/v1/harvester/networks/:id            # 更新网络
DELETE /api/v1/harvester/networks/:id            # 删除网络
```

### 防火墙规则
```yaml
GET    /api/v1/harvester/networks/:id/firewall   # 防火墙规则列表
POST   /api/v1/harvester/networks/:id/firewall   # 创建防火墙规则
PUT    /api/v1/harvester/firewall/:id            # 更新防火墙规则
DELETE /api/v1/harvester/firewall/:id            # 删除防火墙规则
```

### 负载均衡
```yaml
GET    /api/v1/harvester/loadbalancers           # 负载均衡列表
POST   /api/v1/harvester/loadbalancers           # 创建负载均衡
GET    /api/v1/harvester/loadbalancers/:id       # 负载均衡详情
PUT    /api/v1/harvester/loadbalancers/:id       # 更新负载均衡
DELETE /api/v1/harvester/loadbalancers/:id       # 删除负载均衡
```

### 镜像管理
```yaml
GET    /api/v1/harvester/images                  # 镜像列表
POST   /api/v1/harvester/images                  # 上传镜像
GET    /api/v1/harvester/images/:id              # 镜像详情
DELETE /api/v1/harvester/images/:id              # 删除镜像
POST   /api/v1/harvester/images/:id/convert      # 转换格式
POST   /api/v1/harvester/images/:id/clone        # 克隆镜像
GET    /api/v1/harvester/images/:id/download     # 下载镜像
```

### 资源监控
```yaml
GET    /api/v1/harvester/vms/:id/metrics         # 获取虚拟机指标
GET    /api/v1/harvester/vms/:id/metrics/cpu     # CPU使用率
GET    /api/v1/harvester/vms/:id/metrics/memory  # 内存使用率
GET    /api/v1/harvester/vms/:id/metrics/disk    # 磁盘IO
GET    /api/v1/harvester/vms/:id/metrics/network # 网络流量
```

## 🏗️ 架构设计

### 虚拟机生命周期
```
创建请求 → 参数验证 → 资源分配 → K8s创建 → 状态同步
启动请求 → 状态检查 → KubeVirt启动 → 运行状态
停止请求 → 状态检查 → KubeVirt停止 → 停止状态
删除请求 → 资源清理 → K8s删除 → 数据库删除
```

### 存储卷管理
```
创建卷 → PVC创建 → 存储分配 → 可用状态
挂载卷 → 设备分配 → VM配置更新 → 挂载状态
卸载卷 → VM配置更新 → 可用状态
扩容卷 → PVC扩容 → 容量更新
```

### 网络配置
```
创建网络 → NetworkAttachmentDefinition → IP池分配
分配IP → IP地址池 → 绑定VM → MAC地址生成
防火墙规则 → NetworkPolicy → 流量控制
负载均衡 → Service → 后端健康检查
```

## 🧩 核心组件

### VMService
提供虚拟机完整生命周期管理：
- CreateVM: 创建虚拟机
- StartVM: 启动虚拟机
- StopVM: 停止虚拟机
- RestartVM: 重启虚拟机
- DeleteVM: 删除虚拟机
- PauseVM/ResumeVM: 暂停/恢复
- ResizeVM: 调整资源配置
- 快照管理
- 迁移与克隆
- VNC远程访问

### VolumeService
提供存储卷管理：
- CreateVolume: 创建存储卷
- DeleteVolume: 删除存储卷
- AttachVolume: 挂载到VM
- DetachVolume: 从VM卸载
- ResizeVolume: 扩容存储卷
- 备份管理
- 存储类管理

### NetworkService
提供网络配置管理：
- CreateNetwork: 创建VPC网络
- IPAllocation: IP地址分配
- FirewallRule: 防火墙规则
- LoadBalancer: 负载均衡

### ImageClient
提供镜像管理：
- UploadImage: 上传镜像
- DownloadImage: 下载镜像
- ConvertImage: 格式转换
- CloneImage: 克隆镜像
- ImportImage: 从URL导入
- ImageMarket: 镜像市场

### MetricsCollector
提供资源监控：
- CPU监控
- 内存监控
- 磁盘IO监控
- 网络流量监控

## 📊 状态机

### 虚拟机状态
```
Pending → Creating → Running → Stopped → Deleting → Deleted
             ↓           ↓          ↓
            Error      Paused     Error
```

状态转换规则：
- Running → Stopped: 停止操作
- Stopped → Running: 启动操作
- Running → Paused: 暂停操作
- Paused → Running: 恢复操作
- 任意状态 → Deleting: 删除操作

### 存储卷状态
```
Pending → Creating → Active → Attaching → Attached → Detaching → Active
                                      ↓
                                   Deleting → Deleted
```

### 网络状态
```
Active ↔ Inactive
```

## ⚙️ 配置说明

```yaml
harvester:
  # K8s配置
  kubeconfig: /root/.kube/config
  namespace: default

  # 存储配置
  storage:
    default_class: longhorn
    upload_path: /var/lib/harvester/images

  # 网络配置
  network:
    default_bridge: bridge0
    vlan_range: 100-200

  # 监控配置
  monitoring:
    enabled: true
    interval: 30s
    retention: 7d
```

## 🧪 测试策略

### 单元测试
```bash
cd backend/internal/harvester
go test ./service/... -v
go test ./repository/... -v
go test ./monitor/... -v
```

### 测试覆盖
- VM生命周期管理: 90%+
- 存储卷管理: 85%+
- 网络配置: 80%+
- 镜像管理: 80%+
- 资源监控: 85%+

### 测试文件
- service/service_test.go: 业务逻辑测试
- repository/gorm_test.go: 数据访问测试
- monitor/monitor_test.go: 监控测试

## 📚 数据模型

### VM 模型
```go
type VM struct {
    ID          string    // 虚拟机ID
    UserID      string    // 所属用户
    Name        string    // 名称
    CPU         int       // CPU核心数
    Memory      int64     // 内存(MB)
    DiskSize    int64     // 磁盘大小(GB)
    ImageID     string    // 镜像ID
    NetworkID   string    // 网络ID
    IP          string    // IP地址
    Status      VMStatus  // 状态
    NodeName    string    // 运行节点
    Namespace   string    // K8s命名空间
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### Volume 模型
```go
type Volume struct {
    ID           string        // 卷ID
    UserID       string        // 所属用户
    Name         string        // 名称
    Size         int64         // 大小(GB)
    StorageClass string        // 存储类
    VMID         string        // 挂载的VM
    DeviceName   string        // 设备名
    Status       VolumeStatus  // 状态
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

### Network 模型
```go
type Network struct {
    ID          string      // 网络ID
    UserID      string      // 所属用户
    Name        string      // 名称
    Type        NetworkType // 类型
    CIDR        string      // CIDR
    Gateway     string      // 网关
    DNSServers  []string    // DNS服务器
    DHCPEnabled bool        // DHCP启用
    IsActive    bool        // 是否激活
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

## 🔧 开发任务

- [x] K8S客户端
- [x] VM完整生命周期管理
- [x] 存储卷管理
- [x] 网络配置管理
- [x] 镜像管理
- [x] 资源监控
- [x] 单元测试
- [x] 文档更新

## 📖 参考文档

- [KubeVirt Documentation](https://kubevirt.io/user-guide/)
- [Harvester HCI](https://docs.harvesterhci.io/)
- [Kubernetes Networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/)
- [Longhorn Storage](https://longhorn.io/docs/)

---

**最后更新**: 2026-03-28
**维护者**: GAAS Platform Team
**版本**: v2.0.0
