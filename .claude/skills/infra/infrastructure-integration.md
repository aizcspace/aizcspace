---
name: infrastructure-integration
name_zh: 基础设施对接集成
description: GAAS Platform 基础设施对接指南 - Harvester虚拟化管理、vPhone虚拟手机服务、电商对接。包含Harvester(192.168.15.99)和vPhone(192.168.15.136)的配置和API使用。
trigger:
  - "Harvester对接"
  - "vPhone对接"
  - "虚拟手机配置"
  - "部署Harvester"
  - "电商对接vPhone"
  - "KVM虚拟化"
  - "虚拟机管理"
type: skill
category: infrastructure
infrastructure:
  harvester:
    host: "192.168.15.99"
    admin_user: "admin"
    admin_password: "49483041aA!a"
    api_url: "https://192.168.15.99/v1"
    kubeconfig: "/etc/rancher/rke2/rke2.yaml"
  vphone:
    host: "192.168.15.136"
    api_port: 8080
    websocket_port: 8081
    adb_port: 5037
---

# 基础设施对接集成技能

## 概述

本技能文档描述 GAAS Platform 与以下基础设施的对接方式：

1. **Harvester** (192.168.15.99) - 云原生虚拟化管理平台
   - 管理员: admin / 49483041aA!a
   - 用途: 用户后端部署页对接

2. **vPhone** (192.168.15.136) - 虚拟手机服务
   - 用途: 电商功能对接
   - 支持: ADB控制、屏幕流、自动化操作

---

## 1. Harvester 虚拟化管理

### 1.1 基本信息

| 配置项 | 值 |
|--------|-----|
| 服务器地址 | https://192.168.15.99 |
| API地址 | https://192.168.15.99/v1 |
| 管理员账号 | admin |
| 管理员密码 | 49483041aA!a |
| Kubeconfig | /etc/rancher/rke2/rke2.yaml |

### 1.2 核心功能

Harvester 是基于 Kubernetes 的虚拟化管理平台，支持：
- 虚拟机生命周期管理（创建/启动/停止/删除）
- 虚拟网络和存储管理
- 镜像管理（ISO、云镜像）
- 备份和恢复
- 多租户资源隔离

### 1.3 API 认证

```bash
# 获取 Bearer Token
TOKEN=$(curl -k -X POST https://192.168.15.99/v3-public/localProviders/local?action=login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "49483041aA!a",
    "responseType": "token"
  }' | jq -r .token)

echo "Token: $TOKEN"
```

### 1.4 虚拟机管理

```go
// HarvesterClient Harvester客户端
type HarvesterClient struct {
    baseURL    string
    token      string
    httpClient *http.Client
}

// NewHarvesterClient 创建Harvester客户端
func NewHarvesterClient(baseURL, username, password string) (*HarvesterClient, error) {
    client := &HarvesterClient{
        baseURL:    baseURL,
        httpClient: &http.Client{Timeout: 30 * time.Second},
    }
    
    // 获取token
    if err := client.authenticate(username, password); err != nil {
        return nil, fmt.Errorf("authenticate: %w", err)
    }
    
    return client, nil
}

// authenticate 认证获取token
func (c *HarvesterClient) authenticate(username, password string) error {
    loginURL := fmt.Sprintf("%s/v3-public/localProviders/local?action=login", c.baseURL)
    
    payload := map[string]string{
        "username":     username,
        "password":     password,
        "responseType": "token",
    }
    
    resp, err := c.post(loginURL, payload)
    if err != nil {
        return err
    }
    
    var result struct {
        Token string `json:"token"`
    }
    if err := json.Unmarshal(resp, &result); err != nil {
        return err
    }
    
    c.token = result.Token
    return nil
}

// CreateVM 创建虚拟机
func (c *HarvesterClient) CreateVM(ctx context.Context, req *CreateVMRequest) (*VM, error) {
    url := fmt.Sprintf("%s/v1/harvester/kubevirt.io.virtualmachines", c.baseURL)
    
    // 构建VM配置
    vmConfig := map[string]interface{}{
        "apiVersion": "kubevirt.io/v1",
        "kind":       "VirtualMachine",
        "metadata": map[string]interface{}{
            "name":      req.Name,
            "namespace": req.Namespace,
            "labels": map[string]string{
                "harvesterhci.io/vmName": req.Name,
                "gaas.io/user-id":        req.UserID,
                "gaas.io/deployment-id":  req.DeploymentID,
            },
        },
        "spec": map[string]interface{}{
            "running": true,
            "template": map[string]interface{}{
                "metadata": map[string]interface{}{
                    "labels": map[string]string{
                        "harvesterhci.io/vmName": req.Name,
                    },
                },
                "spec": map[string]interface{}{
                    "domain": map[string]interface{}{
                        "cpu": map[string]interface{}{
                            "cores":   req.CPU,
                            "sockets": 1,
                            "threads": 1,
                        },
                        "memory": map[string]interface{}{
                            "guest": fmt.Sprintf("%dGi", req.MemoryGB),
                        },
                        "devices": map[string]interface{}{
                            "disks": []map[string]interface{}{
                                {
                                    "name": "disk-0",
                                    "disk": map[string]interface{}{
                                        "bus": "virtio",
                                    },
                                    "bootOrder": 1,
                                },
                            },
                            "interfaces": []map[string]interface{}{
                                {
                                    "name":  "default",
                                    "model": "virtio",
                                    "masquerade": map[string]interface{}{},
                                },
                            },
                        },
                    },
                    "volumes": []map[string]interface{}{
                        {
                            "name": "disk-0",
                            "persistentVolumeClaim": map[string]interface{}{
                                "claimName": req.VolumeClaimName,
                            },
                        },
                        {
                            "name": "cloudinitdisk",
                            "cloudInitNoCloud": map[string]interface{}{
                                "userData": req.CloudInit,
                            },
                        },
                    },
                    "networks": []map[string]interface{}{
                        {
                            "name": "default",
                            "pod":  map[string]interface{}{},
                        },
                    },
                },
            },
        },
    }
    
    resp, err := c.post(url, vmConfig)
    if err != nil {
        return nil, fmt.Errorf("create vm: %w", err)
    }
    
    var vm VM
    if err := json.Unmarshal(resp, &vm); err != nil {
        return nil, err
    }
    
    return &vm, nil
}

// GetVMStatus 获取虚拟机状态
func (c *HarvesterClient) GetVMStatus(ctx context.Context, namespace, name string) (*VMStatus, error) {
    url := fmt.Sprintf("%s/v1/harvester/kubevirt.io.virtualmachines/%s/%s", c.baseURL, namespace, name)
    
    resp, err := c.get(url)
    if err != nil {
        return nil, err
    }
    
    var status VMStatus
    if err := json.Unmarshal(resp, &status); err != nil {
        return nil, err
    }
    
    return &status, nil
}

// StartVM 启动虚拟机
func (c *HarvesterClient) StartVM(ctx context.Context, namespace, name string) error {
    url := fmt.Sprintf("%s/v1/harvester/kubevirt.io.virtualmachines/%s/%s?action=start", c.baseURL, namespace, name)
    _, err := c.post(url, nil)
    return err
}

// StopVM 停止虚拟机
func (c *HarvesterClient) StopVM(ctx context.Context, namespace, name string) error {
    url := fmt.Sprintf("%s/v1/harvester/kubevirt.io.virtualmachines/%s/%s?action=stop", c.baseURL, namespace, name)
    _, err := c.post(url, nil)
    return err
}

// DeleteVM 删除虚拟机
func (c *HarvesterClient) DeleteVM(ctx context.Context, namespace, name string) error {
    url := fmt.Sprintf("%s/v1/harvester/kubevirt.io.virtualmachines/%s/%s", c.baseURL, namespace, name)
    return c.delete(url)
}
```

### 1.5 镜像管理

```go
// UploadImage 上传镜像
func (c *HarvesterClient) UploadImage(ctx context.Context, req *UploadImageRequest) (*Image, error) {
    url := fmt.Sprintf("%s/v1/harvester/harvesterhci.io.virtualmachineimages", c.baseURL)
    
    imageConfig := map[string]interface{}{
        "apiVersion": "harvesterhci.io/v1beta1",
        "kind":       "VirtualMachineImage",
        "metadata": map[string]interface{}{
            "name":      req.Name,
            "namespace": req.Namespace,
            "annotations": map[string]string{
                "field.cattle.io/description": req.Description,
            },
        },
        "spec": map[string]interface{}{
            "url":          req.URL,
            "sourceType":   req.SourceType, // "download" or "upload"
            "displayName":  req.DisplayName,
            "osType":       req.OSType, // "linux", "windows", etc.
        },
    }
    
    resp, err := c.post(url, imageConfig)
    if err != nil {
        return nil, fmt.Errorf("upload image: %w", err)
    }
    
    var image Image
    if err := json.Unmarshal(resp, &image); err != nil {
        return nil, err
    }
    
    return &image, nil
}

// ListImages 列出镜像
func (c *HarvesterClient) ListImages(ctx context.Context, namespace string) ([]Image, error) {
    url := fmt.Sprintf("%s/v1/harvester/harvesterhci.io.virtualmachineimages", c.baseURL)
    if namespace != "" {
        url = fmt.Sprintf("%s/%s", url, namespace)
    }
    
    resp, err := c.get(url)
    if err != nil {
        return nil, err
    }
    
    var result struct {
        Data []Image `json:"data"`
    }
    if err := json.Unmarshal(resp, &result); err != nil {
        return nil, err
    }
    
    return result.Data, nil
}
```

### 1.6 部署页集成

```go
// DeploymentService 部署服务
type DeploymentService struct {
    harvester *HarvesterClient
    repo      DeploymentRepository
}

// CreateDeployment 创建部署
func (s *DeploymentService) CreateDeployment(ctx context.Context, req *CreateDeploymentRequest) (*Deployment, error) {
    // 1. 创建虚拟机
    vmReq := &CreateVMRequest{
        Name:            fmt.Sprintf("gaas-deploy-%s", req.ID),
        Namespace:       req.UserID,
        CPU:             req.CPU,
        MemoryGB:        req.Memory,
        VolumeClaimName: req.VolumeClaimName,
        UserID:          req.UserID,
        DeploymentID:    req.ID,
        CloudInit: fmt.Sprintf(`#cloud-config
hostname: gaas-deploy-%s
users:
  - name: gaas
    sudo: ALL=(ALL) NOPASSWD:ALL
    ssh_authorized_keys:
      - %s
package_update: true
packages:
  - docker.io
  - docker-compose
runcmd:
  - systemctl start docker
  - systemctl enable docker
`, req.ID, req.SSHPublicKey),
    }
    
    vm, err := s.harvester.CreateVM(ctx, vmReq)
    if err != nil {
        return nil, fmt.Errorf("create vm: %w", err)
    }
    
    // 2. 保存部署记录
    deployment := &Deployment{
        ID:          req.ID,
        UserID:      req.UserID,
        VMName:      vm.Name,
        VMNamespace: vm.Namespace,
        Status:      DeploymentStatusCreating,
        CPU:         req.CPU,
        Memory:      req.Memory,
        CreatedAt:   time.Now(),
    }
    
    if err := s.repo.Create(ctx, deployment); err != nil {
        return nil, fmt.Errorf("save deployment: %w", err)
    }
    
    // 3. 异步等待VM就绪
    go s.waitForVMReady(context.Background(), deployment.ID, vm.Namespace, vm.Name)
    
    return deployment, nil
}

// waitForVMReady 等待虚拟机就绪
func (s *DeploymentService) waitForVMReady(ctx context.Context, deploymentID, namespace, name string) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()
    
    timeout := time.After(5 * time.Minute)
    
    for {
        select {
        case <-ticker.C:
            status, err := s.harvester.GetVMStatus(ctx, namespace, name)
            if err != nil {
                log.Printf("get vm status failed: %v", err)
                continue
            }
            
            if status.Ready {
                // 获取IP地址
                if len(status.Interfaces) > 0 {
                    ip := status.Interfaces[0].IPAddress
                    s.repo.UpdateIP(ctx, deploymentID, ip)
                }
                s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusRunning)
                return
            }
            
        case <-timeout:
            s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusTimeout)
            return
            
        case <-ctx.Done():
            return
        }
    }
}
```

---

## 2. vPhone 虚拟手机服务

### 2.1 基本信息

| 配置项 | 值 |
|--------|-----|
| 服务器地址 | 192.168.15.136 |
| API端口 | 8080 |
| WebSocket端口 | 8081 |
| ADB端口 | 5037 |

### 2.2 核心功能

vPhone 提供虚拟化的Android手机环境，支持：
- 远程屏幕流（WebRTC/WebSocket）
- ADB远程调试
- 自动化操作（Appium/ADB）
- 多实例管理
- 电商自动化

### 2.3 API 接口

```go
// VPhoneClient vPhone客户端
type VPhoneClient struct {
    baseURL    string
    httpClient *http.Client
}

// NewVPhoneClient 创建vPhone客户端
func NewVPhoneClient(host string, port int) *VPhoneClient {
    return &VPhoneClient{
        baseURL:    fmt.Sprintf("http://%s:%d", host, port),
        httpClient: &http.Client{Timeout: 30 * time.Second},
    }
}

// CreateInstance 创建虚拟手机实例
func (c *VPhoneClient) CreateInstance(ctx context.Context, req *CreateInstanceRequest) (*Instance, error) {
    url := fmt.Sprintf("%s/api/v1/instances", c.baseURL)
    
    payload := map[string]interface{}{
        "name":         req.Name,
        "android_version": req.AndroidVersion, // "11", "12", "13"
        "resolution":   req.Resolution,       // "1080x1920", "720x1280"
        "memory":       req.Memory,          // MB
        "storage":      req.Storage,         // GB
        "user_id":      req.UserID,
        "tags":         req.Tags,
    }
    
    resp, err := c.post(url, payload)
    if err != nil {
        return nil, fmt.Errorf("create instance: %w", err)
    }
    
    var instance Instance
    if err := json.Unmarshal(resp, &instance); err != nil {
        return nil, err
    }
    
    return &instance, nil
}

// GetInstance 获取实例信息
func (c *VPhoneClient) GetInstance(ctx context.Context, instanceID string) (*Instance, error) {
    url := fmt.Sprintf("%s/api/v1/instances/%s", c.baseURL, instanceID)
    
    resp, err := c.get(url)
    if err != nil {
        return nil, err
    }
    
    var instance Instance
    if err := json.Unmarshal(resp, &instance); err != nil {
        return nil, err
    }
    
    return &instance, nil
}

// StartInstance 启动实例
func (c *VPhoneClient) StartInstance(ctx context.Context, instanceID string) error {
    url := fmt.Sprintf("%s/api/v1/instances/%s/start", c.baseURL, instanceID)
    _, err := c.post(url, nil)
    return err
}

// StopInstance 停止实例
func (c *VPhoneClient) StopInstance(ctx context.Context, instanceID string) error {
    url := fmt.Sprintf("%s/api/v1/instances/%s/stop", c.baseURL, instanceID)
    _, err := c.post(url, nil)
    return err
}

// GetScreenStreamURL 获取屏幕流地址
func (c *VPhoneClient) GetScreenStreamURL(instanceID string) string {
    // WebSocket地址用于实时屏幕流
    return fmt.Sprintf("ws://192.168.15.136:8081/ws/screen/%s", instanceID)
}

// ExecuteADB 执行ADB命令
func (c *VPhoneClient) ExecuteADB(ctx context.Context, instanceID string, command []string) (*ADBResult, error) {
    url := fmt.Sprintf("%s/api/v1/instances/%s/adb", c.baseURL, instanceID)
    
    payload := map[string]interface{}{
        "command": command,
    }
    
    resp, err := c.post(url, payload)
    if err != nil {
        return nil, fmt.Errorf("execute adb: %w", err)
    }
    
    var result ADBResult
    if err := json.Unmarshal(resp, &result); err != nil {
        return nil, err
    }
    
    return &result, nil
}

// TakeScreenshot 截图
func (c *VPhoneClient) TakeScreenshot(ctx context.Context, instanceID string) ([]byte, error) {
    url := fmt.Sprintf("%s/api/v1/instances/%s/screenshot", c.baseURL, instanceID)
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    return io.ReadAll(resp.Body)
}
```

### 2.4 电商自动化

```go
// ECommerceAutomation 电商自动化
type ECommerceAutomation struct {
    vphone *VPhoneClient
}

// InstallApp 安装电商APP
func (a *ECommerceAutomation) InstallApp(ctx context.Context, instanceID string, apkURL string) error {
    result, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
        "install", "-r", apkURL,
    })
    if err != nil {
        return err
    }
    
    if !result.Success {
        return fmt.Errorf("install failed: %s", result.Output)
    }
    
    return nil
}

// LaunchApp 启动APP
func (a *ECommerceAutomation) LaunchApp(ctx context.Context, instanceID, packageName string) error {
    _, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
        "shell", "am", "start", "-n", packageName,
    })
    return err
}

// PerformAction 执行UI操作
func (a *ECommerceAutomation) PerformAction(ctx context.Context, instanceID string, action UIAction) error {
    switch action.Type {
    case "tap":
        _, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
            "shell", "input", "tap",
            fmt.Sprintf("%d", action.X),
            fmt.Sprintf("%d", action.Y),
        })
        return err
        
    case "swipe":
        _, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
            "shell", "input", "swipe",
            fmt.Sprintf("%d", action.StartX),
            fmt.Sprintf("%d", action.StartY),
            fmt.Sprintf("%d", action.EndX),
            fmt.Sprintf("%d", action.EndY),
            fmt.Sprintf("%d", action.Duration),
        })
        return err
        
    case "text":
        _, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
            "shell", "input", "text", action.Text,
        })
        return err
        
    case "key":
        _, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
            "shell", "input", "keyevent", action.KeyCode,
        })
        return err
        
    default:
        return fmt.Errorf("unknown action type: %s", action.Type)
    }
}

// GetCurrentPackage 获取当前运行的APP
func (a *ECommerceAutomation) GetCurrentPackage(ctx context.Context, instanceID string) (string, error) {
    result, err := a.vphone.ExecuteADB(ctx, instanceID, []string{
        "shell", "dumpsys", "window", "windows", "|", "grep", "mCurrentFocus",
    })
    if err != nil {
        return "", err
    }
    
    // 解析输出获取包名
    return parsePackageName(result.Output), nil
}

// WaitForElement 等待元素出现
func (a *ECommerceAutomation) WaitForElement(ctx context.Context, instanceID string, selector string, timeout time.Duration) error {
    deadline := time.Now().Add(timeout)
    
    for time.Now().Before(deadline) {
        screenshot, err := a.vphone.TakeScreenshot(ctx, instanceID)
        if err != nil {
            time.Sleep(1 * time.Second)
            continue
        }
        
        // 使用图像识别查找元素
        found, err := a.findElementInScreenshot(screenshot, selector)
        if err != nil {
            time.Sleep(1 * time.Second)
            continue
        }
        
        if found {
            return nil
        }
        
        time.Sleep(500 * time.Millisecond)
    }
    
    return fmt.Errorf("element not found within timeout")
}
```

### 2.5 WebSocket 屏幕流

```javascript
// WebSocket屏幕流客户端
class VPhoneScreenClient {
  constructor(instanceId) {
    this.instanceId = instanceId;
    this.ws = null;
    this.canvas = null;
    this.ctx = null;
  }

  connect() {
    const wsUrl = `ws://192.168.15.136:8081/ws/screen/${this.instanceId}`;
    this.ws = new WebSocket(wsUrl);
    
    this.ws.onopen = () => {
      console.log('屏幕流连接成功');
      // 发送认证信息
      this.ws.send(JSON.stringify({
        type: 'auth',
        token: this.getAuthToken()
      }));
    };
    
    this.ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      
      switch(data.type) {
        case 'frame':
          // 接收H.264帧数据
          this.decodeFrame(data.payload);
          break;
        case 'touch':
          // 处理触摸事件响应
          console.log('触摸事件:', data);
          break;
      }
    };
    
    this.ws.onerror = (error) => {
      console.error('屏幕流错误:', error);
    };
    
    this.ws.onclose = () => {
      console.log('屏幕流连接关闭');
      // 自动重连
      setTimeout(() => this.connect(), 3000);
    };
  }

  // 发送触摸事件
  sendTouch(x, y, action) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({
        type: 'touch',
        x: x,
        y: y,
        action: action // 'down', 'move', 'up'
      }));
    }
  }

  // 发送滑动事件
  sendSwipe(startX, startY, endX, endY, duration) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({
        type: 'swipe',
        startX: startX,
        startY: startY,
        endX: endX,
        endY: endY,
        duration: duration
      }));
    }
  }
}
```

---

## 3. 电商对接vPhone

### 3.1 电商场景

```go
// ECommerceService 电商服务
type ECommerceService struct {
    vphone *VPhoneClient
    automation *ECommerceAutomation
}

// CreateShoppingInstance 创建购物实例
func (s *ECommerceService) CreateShoppingInstance(ctx context.Context, userID string) (*ShoppingInstance, error) {
    // 1. 创建vPhone实例
    instance, err := s.vphone.CreateInstance(ctx, &CreateInstanceRequest{
        Name:            fmt.Sprintf("shop-%s", userID),
        AndroidVersion:  "12",
        Resolution:      "1080x1920",
        Memory:          4096,
        Storage:         32,
        UserID:          userID,
        Tags:            []string{"ecommerce", "automation"},
    })
    if err != nil {
        return nil, fmt.Errorf("create instance: %w", err)
    }
    
    // 2. 启动实例
    if err := s.vphone.StartInstance(ctx, instance.ID); err != nil {
        return nil, fmt.Errorf("start instance: %w", err)
    }
    
    // 3. 等待实例就绪
    time.Sleep(10 * time.Second)
    
    // 4. 安装电商APP
    if err := s.automation.InstallApp(ctx, instance.ID, "https://example.com/app.apk"); err != nil {
        return nil, fmt.Errorf("install app: %w", err)
    }
    
    return &ShoppingInstance{
        ID:         instance.ID,
        UserID:     userID,
        VPhoneID:   instance.ID,
        Status:     ShoppingStatusReady,
        CreatedAt:  time.Now(),
    }, nil
}

// ExecutePurchaseFlow 执行购买流程
func (s *ECommerceService) ExecutePurchaseFlow(ctx context.Context, instanceID string, flow PurchaseFlow) (*PurchaseResult, error) {
    result := &PurchaseResult{
        Steps: []StepResult{},
    }
    
    for i, step := range flow.Steps {
        stepResult := StepResult{
            Order: i + 1,
            Name:  step.Name,
        }
        
        switch step.Action {
        case "launch":
            err := s.automation.LaunchApp(ctx, instanceID, step.PackageName)
            stepResult.Success = err == nil
            if err != nil {
                stepResult.Error = err.Error()
            }
            
        case "tap":
            err := s.automation.PerformAction(ctx, instanceID, UIAction{
                Type: "tap",
                X:    step.X,
                Y:    step.Y,
            })
            stepResult.Success = err == nil
            
        case "input":
            err := s.automation.PerformAction(ctx, instanceID, UIAction{
                Type: "text",
                Text: step.Text,
            })
            stepResult.Success = err == nil
            
        case "wait":
            time.Sleep(time.Duration(step.Duration) * time.Second)
            stepResult.Success = true
            
        case "screenshot":
            screenshot, err := s.vphone.TakeScreenshot(ctx, instanceID)
            stepResult.Success = err == nil
            if err == nil {
                stepResult.Screenshot = screenshot
            }
        }
        
        result.Steps = append(result.Steps, stepResult)
        
        if !stepResult.Success && step.Required {
            result.Success = false
            return result, fmt.Errorf("step %d failed: %s", i+1, step.Name)
        }
    }
    
    result.Success = true
    return result, nil
}
```

---

## 4. 配置参考

### 4.1 环境变量

```bash
# Harvester配置
export HARVESTER_HOST="192.168.15.99"
export HARVESTER_USERNAME="admin"
export HARVESTER_PASSWORD="49483041aA!a"
export HARVESTER_API_URL="https://192.168.15.99/v1"
export HARVESTER_KUBECONFIG="/etc/rancher/rke2/rke2.yaml"

# vPhone配置
export VPHONE_HOST="192.168.15.136"
export VPHONE_API_PORT="8080"
export VPHONE_WS_PORT="8081"
export VPHONE_ADB_PORT="5037"
```

### 4.2 配置文件

```yaml
# config/infrastructure.yaml
infrastructure:
  harvester:
    enabled: true
    host: "192.168.15.99"
    api_url: "https://192.168.15.99/v1"
    credentials:
      username: "admin"
      password: "49483041aA!a"
    defaults:
      namespace: "default"
      storage_class: "longhorn"
      network: "default"
      
  vphone:
    enabled: true
    host: "192.168.15.136"
    api_port: 8080
    websocket_port: 8081
    adb_port: 5037
    defaults:
      android_version: "12"
      resolution: "1080x1920"
      memory: 4096
      storage: 32
```

---

## 5. 故障排查

### 5.1 Harvester连接问题

```bash
# 检查Harvester API
curl -k https://192.168.15.99/v1

# 检查认证
curl -k -X POST https://192.168.15.99/v3-public/localProviders/local?action=login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"49483041aA!a","responseType":"token"}'

# 检查kubeconfig
kubectl --kubeconfig=/etc/rancher/rke2/rke2.yaml get nodes
```

### 5.2 vPhone连接问题

```bash
# 检查vPhone API
curl http://192.168.15.136:8080/api/v1/health

# 检查ADB连接
adb connect 192.168.15.136:5037
adb devices

# 检查WebSocket
curl -i -N \
  -H "Connection: Upgrade" \
  -H "Upgrade: websocket" \
  -H "Host: 192.168.15.136:8081" \
  -H "Origin: http://192.168.15.136" \
  http://192.168.15.136:8081/ws/test
```

---

## 6. 快捷命令

```bash
# Harvester操作
@gaas-backend-infra 连接到Harvester(192.168.15.99)
@gaas-backend-infra 创建虚拟机实例
@gaas-backend-infra 查看Harvester上的部署状态

# vPhone操作
@gaas-backend-infra 连接到vPhone(192.168.15.136)
@gaas-backend-infra 创建虚拟手机实例
@gaas-backend-infra 配置电商自动化

# 使用技能
/skill infrastructure-integration
```
