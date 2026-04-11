# VPhone API 模块

## 模块概述

虚拟电话 API 服务，提供电话呼叫、短信发送、通话记录等 RESTful API 接口。

**核心特性**:
- 呼叫管理 API
- 短信发送 API
- 通话记录查询
- Webhook 回调
- API 限流

## 核心功能

### 1. 呼叫 API
处理电话呼叫请求。

**技术实现**:
```go
type CallAPI struct {
    service *VPhoneService
}

func (api *CallAPI) MakeCall(ctx context.Context, req *CallRequest) (*CallResponse, error) {
    call := api.service.InitiateCall(ctx, req.From, req.To)
    return &CallResponse{CallID: call.ID}, nil
}
```

### 2. 短信 API
发送和接收短信。

### 3. Webhook 管理
管理事件回调通知。

## 技术架构

### 依赖模块
- backend/internal/vphone/service: 电话服务
- Gin: HTTP 框架

### 被依赖模块
- frontend/src/features/console: 前端控制台

### 数据流
```
HTTP 请求 → 参数验证 → 业务处理 → 响应返回
```

## API 接口

### HTTP 接口
```
POST /api/v1/vphone/calls
GET  /api/v1/vphone/calls/:call_id
POST /api/v1/vphone/sms
GET  /api/v1/vphone/sms/:sms_id
POST /api/v1/vphone/webhooks
```

## 配置说明

```yaml
api:
  rate_limit: 100/min
  webhook_timeout: 5s
```

## 部署要求

- 端口: 8111
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
