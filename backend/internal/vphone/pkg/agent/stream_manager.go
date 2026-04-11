package agent

import (
	"log/slog"
	"sync"
	"time"
)

// StreamManager 屏幕流管理器
type StreamManager struct {
	deviceManager *DeviceManager
	logger        *slog.Logger

	// 活跃的流会话
	sessions map[string]*StreamSession
	mu       sync.RWMutex
}

// StreamSession 流会话
type StreamSession struct {
	DeviceID   string
	StartedAt  time.Time
	FrameCount int
	OnFrame    func([]byte)
	StopChan   chan struct{}
}

// NewStreamManager 创建流管理器
func NewStreamManager(deviceManager *DeviceManager, logger *slog.Logger) *StreamManager {
	return &StreamManager{
		deviceManager: deviceManager,
		logger:        logger,
		sessions:      make(map[string]*StreamSession),
	}
}

// StartStream 启动屏幕流
func (m *StreamManager) StartStream(deviceID string, onFrame func([]byte)) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已存在
	if _, exists := m.sessions[deviceID]; exists {
		return nil // 已经在流式传输
	}

	device := m.deviceManager.GetDevice(deviceID)
	if device == nil {
		return nil // 设备不存在
	}

	session := &StreamSession{
		DeviceID:  deviceID,
		StartedAt: time.Now(),
		OnFrame:   onFrame,
		StopChan:  make(chan struct{}),
	}

	m.sessions[deviceID] = session

	// 启动流式传输
	go m.streamLoop(session)

	m.logger.Info("Screen stream started", "device_id", deviceID)

	return nil
}

// StopStream 停止屏幕流
func (m *StreamManager) StopStream(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if session, exists := m.sessions[deviceID]; exists {
		close(session.StopChan)
		delete(m.sessions, deviceID)
		m.logger.Info("Screen stream stopped", "device_id", deviceID)
	}
}

// StopAll 停止所有流
func (m *StreamManager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for deviceID, session := range m.sessions {
		close(session.StopChan)
		delete(m.sessions, deviceID)
		m.logger.Info("Screen stream stopped", "device_id", deviceID)
	}
}

// GetSession 获取会话
func (m *StreamManager) GetSession(deviceID string) *StreamSession {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.sessions[deviceID]
}

// streamLoop 流循环
func (m *StreamManager) streamLoop(session *StreamSession) {
	ticker := time.NewTicker(100 * time.Millisecond) // 10 FPS
	defer ticker.Stop()

	for {
		select {
		case <-session.StopChan:
			return
		case <-ticker.C:
			// 截图
			data, err := m.deviceManager.Screenshot(session.DeviceID)
			if err != nil {
				m.logger.Error("Failed to take screenshot", "device_id", session.DeviceID, "error", err)
				continue
			}

			session.FrameCount++

			// 回调
			if session.OnFrame != nil {
				session.OnFrame(data)
			}
		}
	}
}

// GetStats 获取流统计
func (m *StreamManager) GetStats(deviceID string) map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.sessions[deviceID]
	if !exists {
		return nil
	}

	duration := time.Since(session.StartedAt).Seconds()
	fps := 0.0
	if duration > 0 {
		fps = float64(session.FrameCount) / duration
	}

	return map[string]interface{}{
		"device_id":   deviceID,
		"started_at":  session.StartedAt,
		"frame_count": session.FrameCount,
		"duration":    duration,
		"fps":         fps,
	}
}

// IsStreaming 是否正在流式传输
func (m *StreamManager) IsStreaming(deviceID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.sessions[deviceID]
	return exists
}

// ListActiveStreams 列出活跃的流
func (m *StreamManager) ListActiveStreams() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	deviceIDs := make([]string, 0, len(m.sessions))
	for deviceID := range m.sessions {
		deviceIDs = append(deviceIDs, deviceID)
	}

	return deviceIDs
}
