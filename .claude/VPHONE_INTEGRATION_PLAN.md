# GAAS-PLATFORM 虚拟手机集成方案

## 分析日期
2026-02-12

## 核心理解

**虚拟手机系统**: 使用现成的第三方虚拟手机平台（如云手机服务）
**GAAS 职责**:
- AI 边缘服务器：调用虚拟手机 API 进行自动化操作
- 移动端 APP：提供远程控制界面

## 架构设计

### 1. 虚拟手机平台选型

**推荐方案**:
- **红手指云手机** - 提供 API 接口
- **多多云手机** - 支持自动化操作
- **华为云手机** - 企业级方案
- **自建方案** - 基于 Android-x86 + Appium

### 2. AI 边缘服务器集成

```
edge-host/
└── vphone-controller/          # 虚拟手机控制器 ⭐ 简化
    ├── api-client/             # 虚拟手机平台 API 客户端
    │   ├── client.go          # HTTP 客户端
    │   └── auth.go            # 认证管理
    ├── ai-automation/          # AI 自动化引擎
    │   ├── task-executor.go   # 任务执行器
    │   ├── wechat-bot.go      # 微信自动化
    │   ├── alipay-bot.go      # 支付宝自动化
    │   └── shopping-bot.go    # 购物自动化
    └── screen-control/         # 屏幕控制
        ├── touch.go           # 触摸操作
        ├── swipe.go           # 滑动操作
        └── input.go           # 输入操作
```

**核心功能**:
```go
// 虚拟手机 API 客户端
type VPhoneClient struct {
    apiURL    string
    apiKey    string
    deviceID  string
}

// 基础操作
func (c *VPhoneClient) Tap(x, y int) error
func (c *VPhoneClient) Swipe(x1, y1, x2, y2 int) error
func (c *VPhoneClient) Input(text string) error
func (c *VPhoneClient) Screenshot() ([]byte, error)
func (c *VPhoneClient) GetScreen() (io.Reader, error) // 屏幕流

// AI 自动化
type AIAutomation struct {
    client    *VPhoneClient
    llmClient *LLMClient
    ocrEngine *OCREngine
}

func (a *AIAutomation) ExecuteTask(task *Task) error {
    // 1. 截图识别当前界面
    screenshot, _ := a.client.Screenshot()

    // 2. OCR 识别文字
    text := a.ocrEngine.Recognize(screenshot)

    // 3. LLM 决策下一步操作
    action := a.llmClient.DecideAction(task, text)

    // 4. 执行操作
    return a.executeAction(action)
}
```

### 3. 移动端 APP 集成

```
frontend-mobile/src/
├── screens/vphone/             # 虚拟手机控制 ⭐ 简化
│   ├── VPhoneList.tsx         # 虚拟手机列表
│   ├── VPhoneControl.tsx      # 远程控制界面
│   ├── TaskConfig.tsx         # 任务配置
│   └── TaskMonitor.tsx        # 任务监控
└── services/vphone/
    ├── vphoneService.ts       # 虚拟手机服务
    └── streamService.ts       # 屏幕流服务
```

**核心功能**:
```typescript
// 虚拟手机服务
class VPhoneService {
    // 获取虚拟手机列表
    async getDevices(): Promise<VPhoneDevice[]>

    // 远程控制
    async tap(deviceId: string, x: number, y: number): Promise<void>
    async swipe(deviceId: string, x1: number, y1: number, x2: number, y2: number): Promise<void>
    async input(deviceId: string, text: string): Promise<void>

    // 屏幕流
    async getScreenStream(deviceId: string): Promise<MediaStream>

    // 任务管理
    async createTask(task: AutomationTask): Promise<string>
    async getTaskStatus(taskId: string): Promise<TaskStatus>
}

// 自动化任务
interface AutomationTask {
    type: 'wechat' | 'alipay' | 'shopping';
    action: string;
    params: Record<string, any>;
}
```

### 4. 云平台后端支持

```
backend/internal/
└── vphone/                     # 虚拟手机管理 ⭐ 简化
    ├── device.go              # 设备管理
    ├── task.go                # 任务管理
    ├── proxy.go               # API 代理
    └── billing.go             # 计费管理
```

**核心功能**:
```go
// 设备管理
type DeviceManager struct {
    vphoneClient *VPhoneClient
    repo         *Repository
}

func (dm *DeviceManager) RegisterDevice(userID, deviceID string) error
func (dm *DeviceManager) GetDevices(userID string) ([]*Device, error)
func (dm *DeviceManager) GetDeviceStatus(deviceID string) (*DeviceStatus, error)

// 任务管理
type TaskManager struct {
    executor *AIAutomation
    repo     *Repository
}

func (tm *TaskManager) CreateTask(task *Task) (string, error)
func (tm *TaskManager) ExecuteTask(taskID string) error
func (tm *TaskManager) GetTaskStatus(taskID string) (*TaskStatus, error)
```

## 使用场景

### 场景 1: 淘宝自动购物

**用户操作**:
1. 在 APP 中配置购物任务
2. 设置商品关键词、价格范围
3. 提交任务

**系统执行**:
```
APP → 云平台 → AI 边缘服务器 → 虚拟手机 API
                                    ↓
                            1. 打开淘宝 APP
                            2. 搜索商品
                            3. 比价筛选
                            4. 自动下单
                            5. 支付宝支付
                            6. 通知用户
```

### 场景 2: 微信自动回复

**用户操作**:
1. 在 APP 中设置自动回复规则
2. 配置关键词和回复内容

**系统执行**:
```
AI 边缘服务器定时检查
    ↓
虚拟手机 API 截图
    ↓
OCR 识别新消息
    ↓
LLM 生成回复
    ↓
虚拟手机 API 发送消息
```

### 场景 3: 远程控制

**用户操作**:
1. 在 APP 中打开虚拟手机控制界面
2. 实时查看屏幕
3. 触摸操作

**系统执行**:
```
APP 触摸事件
    ↓
云平台 API
    ↓
AI 边缘服务器
    ↓
虚拟手机 API 执行操作
    ↓
屏幕流返回 APP
```

## 技术实现

### 1. 虚拟手机 API 集成

**以红手指云手机为例**:
```go
type RedFingerClient struct {
    apiURL string
    apiKey string
}

// 基础操作
func (c *RedFingerClient) Tap(deviceID string, x, y int) error {
    return c.request("POST", "/device/tap", map[string]interface{}{
        "device_id": deviceID,
        "x": x,
        "y": y,
    })
}

func (c *RedFingerClient) Screenshot(deviceID string) ([]byte, error) {
    resp, err := c.request("GET", "/device/screenshot", map[string]interface{}{
        "device_id": deviceID,
    })
    return resp, err
}
```

### 2. AI 视觉识别

**使用 OCR + LLM**:
```go
type AIVision struct {
    ocrClient *OCRClient
    llmClient *LLMClient
}

func (v *AIVision) AnalyzeScreen(screenshot []byte) (*ScreenAnalysis, error) {
    // 1. OCR 识别文字
    text := v.ocrClient.Recognize(screenshot)

    // 2. LLM 分析界面
    prompt := fmt.Sprintf("分析这个手机界面，识别当前在哪个 APP，有哪些可点击元素：\n%s", text)
    analysis := v.llmClient.Analyze(prompt)

    return analysis, nil
}
```

### 3. 屏幕流式传输

**使用 WebRTC**:
```typescript
class ScreenStreamService {
    private peerConnection: RTCPeerConnection;

    async startStream(deviceId: string): Promise<MediaStream> {
        // 1. 建立 WebRTC 连接
        this.peerConnection = new RTCPeerConnection();

        // 2. 请求屏幕流
        const response = await fetch(`/api/vphone/${deviceId}/stream`);
        const { sdp } = await response.json();

        // 3. 设置远程描述
        await this.peerConnection.setRemoteDescription(new RTCSessionDescription(sdp));

        // 4. 返回媒体流
        return this.peerConnection.getRemoteStreams()[0];
    }
}
```

## 工作量评估

### 简化后的工作量

| 模块 | 工作量 | 说明 |
|------|--------|------|
| 虚拟手机 API 客户端 | 1 周 | 封装第三方 API |
| AI 自动化引擎 | 2-3 周 | OCR + LLM 决策 |
| 移动端控制界面 | 1-2 周 | 屏幕流 + 触摸控制 |
| 云平台后端 | 1 周 | 设备和任务管理 |
| **总计** | **5-7 周** | 比自建虚拟机节省 3-5 周 |

## 成本分析

### 虚拟手机平台成本

**红手指云手机**:
- 单设备：30-50 元/月
- 企业版：可议价

**华为云手机**:
- 按小时计费：0.5-1 元/小时
- 包月：200-500 元/月

**自建成本**:
- 服务器：1000-2000 元/月
- 维护成本：高

**建议**: 使用第三方云手机平台，成本可控且维护简单

## 法律合规性

### 风险评估

**低风险操作**:
- ✅ 远程控制（用户主动操作）
- ✅ 屏幕截图和查看

**中风险操作**:
- ⚠️ 自动化购物（需要用户授权）
- ⚠️ 自动化支付（需要用户确认）

**高风险操作**:
- ❌ 微信/支付宝自动化（可能违反服务条款）
- ❌ 批量操作（可能被封号）

**建议**:
1. 所有自动化操作需要用户明确授权
2. 敏感操作（支付）需要用户二次确认
3. 添加操作日志和审计
4. 咨询法律顾问

## 总结

### 架构优势

**使用第三方虚拟手机平台**:
- ✅ 开发周期短（5-7 周 vs 8-12 周）
- ✅ 维护成本低
- ✅ 稳定性高
- ✅ 可扩展性好

**GAAS 平台职责**:
- ✅ API 封装和代理
- ✅ AI 自动化引擎
- ✅ 移动端控制界面
- ✅ 任务管理和调度

### 实施建议

1. **Phase 1**（2 周）：虚拟手机 API 集成
2. **Phase 2**（2 周）：移动端控制界面
3. **Phase 3**（2-3 周）：AI 自动化引擎
4. **Phase 4**（1 周）：云平台后端

**总工作量**: 5-7 周

---

**分析完成时间**: 2026-02-12
**方案版本**: v3.0 - 简化版（使用第三方虚拟手机平台）
