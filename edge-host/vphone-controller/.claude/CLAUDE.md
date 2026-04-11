# 虚拟手机控制器

## 模块概述

AI 边缘服务器上的虚拟手机控制器，调用第三方虚拟手机平台 API 或云平台的操作手机 API 模型。

**核心特性**:
- 调用虚拟手机平台 API
- 调用云平台操作手机 API 模型
- AI 自动化引擎
- 屏幕控制
- 任务执行

## 核心功能

### 1. 虚拟手机 API 客户端
```go
type VPhoneClient struct {
    apiURL   string
    apiKey   string
    deviceID string
}

func (c *VPhoneClient) Tap(x, y int) error
func (c *VPhoneClient) Swipe(x1, y1, x2, y2 int) error
func (c *VPhoneClient) Input(text string) error
func (c *VPhoneClient) Screenshot() ([]byte, error)
```

### 2. 云平台操作手机 API 模型
```go
type PhoneOperationAPI struct {
    gatewayURL string
    token      string
}

// 调用云平台的操作手机 API 模型
func (p *PhoneOperationAPI) ExecuteOperation(ctx context.Context, req *OperationRequest) (*OperationResponse, error) {
    // 调用云平台 API: /api/v1/phone-operation/execute
    // 输入: 操作描述（自然语言）
    // 输出: 操作步骤和执行结果
}
```

### 3. AI 自动化引擎
```go
type AIAutomation struct {
    vphoneClient *VPhoneClient
    cloudAPI     *PhoneOperationAPI
    llmClient    *LLMClient
    ocrEngine    *OCREngine
}

func (a *AIAutomation) ExecuteTask(task *Task) error {
    // 1. 截图识别当前界面
    screenshot, _ := a.vphoneClient.Screenshot()

    // 2. OCR 识别文字
    text := a.ocrEngine.Recognize(screenshot)

    // 3. 调用云平台操作手机 API 或本地 LLM 决策
    if task.UseCloudAPI {
        return a.cloudAPI.ExecuteOperation(ctx, &OperationRequest{
            Task: task.Description,
            CurrentScreen: text,
        })
    } else {
        action := a.llmClient.DecideAction(task, text)
        return a.executeAction(action)
    }
}
```

## 虚拟手机平台

**推荐平台**:
- 红手指云手机
- 多多云手机
- 华为云手机

## 参考项目

- references/openclaw/ - AI 代理参考

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
