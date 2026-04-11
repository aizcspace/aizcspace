# VPhone Service 模块

## 模块概述

虚拟电话核心服务，提供电话呼叫、短信、通话录音等核心业务逻辑。集成第三方电话服务提供商。

**核心特性**:
- 电话呼叫管理
- 短信收发
- 通话录音
- 号码管理
- 计费统计

## 核心功能

### 1. 呼叫管理器
管理电话呼叫的生命周期。

**技术实现**:
```go
type CallManager struct {
    provider TelephonyProvider
    recorder *CallRecorder
}

func (cm *CallManager) InitiateCall(ctx context.Context, from, to string) (*Call, error) {
    call := &Call{
        ID:     uuid.New().String(),
        From:   from,
        To:     to,
        Status: "initiated",
    }
    return cm.provider.MakeCall(ctx, call)
}
```

### 2. 短信服务
处理短信发送和接收。

### 3. 录音服务
录制和存储通话内容。

## 技术架构

### 依赖模块
- Twilio/Vonage: 电话服务提供商
- MinIO: 录音文件存储

### 被依赖模块
- backend/internal/vphone/api: API 层

### 数据流
```
呼叫请求 → 号码验证 → 提供商调用 → 状态更新 → 录音存储
```

## API 接口

### 内部接口
```go
type VPhoneService interface {
    InitiateCall(ctx context.Context, from, to string) (*Call, error)
    SendSMS(ctx context.Context, from, to, message string) error
    GetCallRecording(ctx context.Context, callID string) ([]byte, error)
}
```

## 配置说明

```yaml
service:
  provider: twilio
  twilio:
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
  recording:
    enabled: true
    format: mp3
```

## 部署要求

- 端口: 8112
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
