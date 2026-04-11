package agent

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/models"
)

// DeviceManager 设备管理器
type DeviceManager struct {
	adbPath string
	logger  *slog.Logger
	devices map[string]*models.Device
	mu      sync.RWMutex
}

// NewDeviceManager 创建设备管理器
func NewDeviceManager(adbPath string, logger *slog.Logger) *DeviceManager {
	if adbPath == "" {
		adbPath = "adb"
	}

	return &DeviceManager{
		adbPath: adbPath,
		logger:  logger,
		devices: make(map[string]*models.Device),
	}
}

// DiscoverDevices 发现ADB设备
func (m *DeviceManager) DiscoverDevices() ([]*models.Device, error) {
	cmd := exec.Command(m.adbPath, "devices", "-l")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute adb devices: %w", err)
	}

	var devices []*models.Device
	lines := strings.Split(string(output), "\n")

	// 跳过标题行
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}

		device := m.parseDeviceLine(line)
		if device != nil {
			// 获取设备详细信息
			m.enrichDeviceInfo(device)

			m.mu.Lock()
			if existing, ok := m.devices[device.ID]; ok {
				// 保留已有状态
				device.Status = existing.Status
				device.BoundWorkbenches = existing.BoundWorkbenches
			} else {
				// 新设备，默认状态为 online
				device.Status = models.DeviceStatusOnline
				// 默认绑定所有工作台
				device.BoundWorkbenches = []models.WorkbenchType{
					models.WorkbenchTypeDev,
					models.WorkbenchTypeVideo,
					models.WorkbenchTypeQuant,
					models.WorkbenchTypeEcommerce,
				}
			}
			m.devices[device.ID] = device
			m.mu.Unlock()

			devices = append(devices, device)
		}
	}

	return devices, nil
}

// parseDeviceLine 解析设备行
func (m *DeviceManager) parseDeviceLine(line string) *models.Device {
	// 格式: serial    device product:model device:device transport_id:x
	// 或:  serial    offline
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return nil
	}

	serial := fields[0]
	state := fields[1]

	// 只处理 online 状态的设备
	if state != "device" {
		return nil
	}

	device := &models.Device{
		ID:        serial,
		Serial:    serial,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 解析额外信息
	for _, field := range fields[2:] {
		parts := strings.SplitN(field, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key, value := parts[0], parts[1]
		switch key {
		case "model":
			device.Model = value
		case "device":
			device.Name = value
		case "product":
			if device.Model == "" {
				device.Model = value
			}
		}
	}

	// 如果 name 为空，使用 model
	if device.Name == "" {
		device.Name = device.Model
	}
	if device.Name == "" {
		device.Name = serial
	}

	return device
}

// enrichDeviceInfo 获取设备详细信息
func (m *DeviceManager) enrichDeviceInfo(device *models.Device) {
	// 获取 Android 版本
	version, _ := m.getProp(device.ID, "ro.build.version.release")
	device.AndroidVersion = version

	// 获取分辨率
	resolution, _ := m.getResolution(device.ID)
	device.Resolution = resolution

	// 设置 ADB 连接信息
	device.AdbHost = "localhost"
	device.AdbPort = 5555 // 默认端口，可能需要动态检测
}

// getProp 获取设备属性
func (m *DeviceManager) getProp(serial, prop string) (string, error) {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "getprop", prop)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// getResolution 获取屏幕分辨率
func (m *DeviceManager) getResolution(serial string) (string, error) {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "wm", "size")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// 解析输出: Physical size: 1080x1920
	re := regexp.MustCompile(`(\d+x\d+)`)
	matches := re.FindStringSubmatch(string(output))
	if len(matches) > 0 {
		return matches[0], nil
	}

	return "", fmt.Errorf("failed to parse resolution")
}

// ListDevices 列出所有设备
func (m *DeviceManager) ListDevices() []*models.Device {
	m.mu.RLock()
	defer m.mu.RUnlock()

	devices := make([]*models.Device, 0, len(m.devices))
	for _, d := range m.devices {
		devices = append(devices, d)
	}

	return devices
}

// GetDevice 获取设备
func (m *DeviceManager) GetDevice(id string) *models.Device {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.devices[id]
}

// UpdateDeviceStatus 更新设备状态
func (m *DeviceManager) UpdateDeviceStatus(id string, status models.DeviceStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if device, ok := m.devices[id]; ok {
		device.Status = status
		device.UpdatedAt = time.Now()
	}
}

// GetDeviceCount 获取设备数量
func (m *DeviceManager) GetDeviceCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.devices)
}

// ExecuteCommand 在设备上执行命令
func (m *DeviceManager) ExecuteCommand(ctx context.Context, serial string, args ...string) ([]byte, error) {
	cmdArgs := append([]string{"-s", serial}, args...)
	cmd := exec.CommandContext(ctx, m.adbPath, cmdArgs...)

	return cmd.Output()
}

// Tap 点击屏幕
func (m *DeviceManager) Tap(serial string, x, y int) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "input", "tap",
		fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
	return cmd.Run()
}

// Swipe 滑动屏幕
func (m *DeviceManager) Swipe(serial string, x1, y1, x2, y2 int, duration int) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "input", "swipe",
		fmt.Sprintf("%d", x1), fmt.Sprintf("%d", y1),
		fmt.Sprintf("%d", x2), fmt.Sprintf("%d", y2),
		fmt.Sprintf("%d", duration))
	return cmd.Run()
}

// InputText 输入文本
func (m *DeviceManager) InputText(serial, text string) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "input", "text", text)
	return cmd.Run()
}

// KeyEvent 发送按键事件
func (m *DeviceManager) KeyEvent(serial string, keyCode int) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "input", "keyevent", fmt.Sprintf("%d", keyCode))
	return cmd.Run()
}

// Screenshot 截图
func (m *DeviceManager) Screenshot(serial string) ([]byte, error) {
	cmd := exec.Command(m.adbPath, "-s", serial, "exec-out", "screencap", "-p")
	return cmd.Output()
}

// StartApp 启动应用
func (m *DeviceManager) StartApp(serial, packageName string) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "monkey", "-p", packageName, "1")
	return cmd.Run()
}

// StopApp 停止应用
func (m *DeviceManager) StopApp(serial, packageName string) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "shell", "am", "force-stop", packageName)
	return cmd.Run()
}

// StartScreenStream 启动屏幕流 (使用 scrcpy)
func (m *DeviceManager) StartScreenStream(serial string, port int, onFrame func([]byte)) error {
	// 先启动 adb forward
	forwardCmd := exec.Command(m.adbPath, "forward", fmt.Sprintf("tcp:%d", port), "localabstract:scrcpy")
	if err := forwardCmd.Run(); err != nil {
		return fmt.Errorf("failed to forward port: %w", err)
	}

	// 启动 scrcpy 服务器模式
	// 这是一个简化版本，实际实现需要更复杂的 scrcpy 协议处理
	go func() {
		// 这里应该实现 scrcpy 协议
		// 为了演示，使用简单的截图循环
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for range ticker.C {
			data, err := m.Screenshot(serial)
			if err == nil && onFrame != nil {
				onFrame(data)
			}
		}
	}()

	return nil
}

// StopScreenStream 停止屏幕流
func (m *DeviceManager) StopScreenStream(serial string) error {
	// 移除端口转发
	cmd := exec.Command(m.adbPath, "forward", "--remove-all")
	return cmd.Run()
}

// StreamLogcat 流式读取 logcat
func (m *DeviceManager) StreamLogcat(serial string, onLine func(string)) error {
	cmd := exec.Command(m.adbPath, "-s", serial, "logcat")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stdout)
	go func() {
		for scanner.Scan() {
			if onLine != nil {
				onLine(scanner.Text())
			}
		}
	}()

	return nil
}

// WaitForDevice 等待设备连接
func (m *DeviceManager) WaitForDevice(serial string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, m.adbPath, "-s", serial, "wait-for-device")
	return cmd.Run()
}
