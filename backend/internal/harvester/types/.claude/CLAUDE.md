# Harvester Types 模块

## 模块概述

Harvester 类型定义，提供所有 Harvester 相关的数据结构、接口和常量定义。

**核心特性**:
- 数据结构定义
- 接口定义
- 常量定义
- 枚举类型
- 验证规则

## 核心功能

### 1. 数据模型
定义核心数据结构。

**技术实现**:
```go
type VM struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Namespace string    `json:"namespace"`
    CPUs      int       `json:"cpus"`
    Memory    string    `json:"memory"`
    DiskSize  string    `json:"disk_size"`
    Status    VMStatus  `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}

type VMStatus string

const (
    VMStatusPending   VMStatus = "pending"
    VMStatusRunning   VMStatus = "running"
    VMStatusStopped   VMStatus = "stopped"
    VMStatusFailed    VMStatus = "failed"
)

type VMMetrics struct {
    CPUUsage    float64 `json:"cpu_usage"`
    MemoryUsage float64 `json:"memory_usage"`
    DiskUsage   float64 `json:"disk_usage"`
    NetworkIn   int64   `json:"network_in"`
    NetworkOut  int64   `json:"network_out"`
}
```

### 2. 接口定义
定义服务接口。

### 3. 验证器
数据验证规则。

## 技术架构

### 依赖模块
- 无外部依赖

### 被依赖模块
- backend/internal/harvester/*: 所有 Harvester 子模块

### 数据流
```
类型定义 → 各模块使用
```

## 类型定义

### 核心类型
```go
type VMTemplate struct {
    ID          string
    Name        string
    Description string
    CPUs        int
    Memory      string
    DiskSize    string
    Image       string
}

type VMConfig struct {
    Name      string
    CPUs      int
    Memory    string
    DiskSize  string
    Image     string
    CloudInit string
}
```

## 配置说明

无需配置，纯类型定义模块。

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
