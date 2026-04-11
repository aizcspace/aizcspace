# VPhone Types 模块

## 模块概述

虚拟电话类型定义，提供所有 VPhone 相关的数据结构、接口和常量定义。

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
type Call struct {
    ID         string    `json:"id"`
    FromNumber string    `json:"from_number"`
    ToNumber   string    `json:"to_number"`
    Status     CallStatus `json:"status"`
    Duration   int       `json:"duration"`
    StartTime  time.Time `json:"start_time"`
    EndTime    *time.Time `json:"end_time,omitempty"`
}

type CallStatus string

const (
    CallStatusInitiated CallStatus = "initiated"
    CallStatusRinging   CallStatus = "ringing"
    CallStatusAnswered  CallStatus = "answered"
    CallStatusEnded     CallStatus = "ended"
    CallStatusFailed    CallStatus = "failed"
)
```

### 2. 接口定义
定义服务接口。

### 3. 验证器
数据验证规则。

## 技术架构

### 依赖模块
- 无外部依赖

### 被依赖模块
- backend/internal/vphone/*: 所有 VPhone 子模块

### 数据流
```
类型定义 → 各模块使用
```

## 类型定义

### 核心类型
```go
type SMS struct {
    ID         string
    FromNumber string
    ToNumber   string
    Message    string
    Status     SMSStatus
    SentAt     time.Time
}

type PhoneNumber struct {
    Number      string
    Country     string
    Type        NumberType
    IsVerified  bool
}
```

## 配置说明

无需配置，纯类型定义模块。

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
