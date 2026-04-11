# VPhone Client 模块

## 模块概述

虚拟电话客户端 SDK，提供 Go 语言的电话服务调用接口，封装 HTTP API 调用细节。

**核心特性**:
- 简洁的 API 接口
- 自动重试机制
- 错误处理
- 连接池管理
- 日志记录

## 核心功能

### 1. HTTP 客户端
封装 HTTP 请求。

**技术实现**:
```go
type VPhoneClient struct {
    baseURL    string
    httpClient *http.Client
    apiKey     string
}

func (c *VPhoneClient) MakeCall(from, to string) (*Call, error) {
    req := &CallRequest{From: from, To: to}
    resp, err := c.post("/calls", req)
    if err != nil {
        return nil, err
    }
    return parseCallResponse(resp)
}
```

### 2. 重试机制
自动重试失败的请求。

### 3. 错误处理
统一的错误处理和转换。

## 技术架构

### 依赖模块
- net/http: HTTP 客户端

### 被依赖模块
- 其他后端服务

### 数据流
```
业务代码 → Client → HTTP 请求 → VPhone API → 响应解析
```

## API 接口

### 公共接口
```go
type VPhoneClient interface {
    MakeCall(from, to string) (*Call, error)
    SendSMS(from, to, message string) error
    GetCall(callID string) (*Call, error)
    ListCalls(filter *CallFilter) ([]*Call, error)
}
```

## 配置说明

```yaml
client:
  base_url: http://vphone-api:8111
  api_key: ${VPHONE_API_KEY}
  timeout: 30s
  max_retries: 3
```

## 使用示例

```go
client := vphone.NewClient("http://api.example.com", "api-key")
call, err := client.MakeCall("+1234567890", "+0987654321")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Call ID: %s\n", call.ID)
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
