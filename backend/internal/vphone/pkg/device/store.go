package device

import (
	"context"

	"gaas-platform/backend/internal/vphone/pkg/models"
)

// Store 设备存储接口
type Store interface {
	// Create 创建设备
	Create(ctx context.Context, device *models.Device) error

	// GetByID 根据ID获取设备
	GetByID(ctx context.Context, id string) (*models.Device, error)

	// List 列出设备
	List(ctx context.Context, filter *ListFilter) ([]models.Device, error)

	// Update 更新设备
	Update(ctx context.Context, device *models.Device) error

	// UpdateStatus 更新设备状态
	UpdateStatus(ctx context.Context, id string, status models.DeviceStatus) error

	// UpdateCurrentTask 更新当前任务
	UpdateCurrentTask(ctx context.Context, id string, taskID *string, workbench *models.WorkbenchType) error

	// Delete 删除设备
	Delete(ctx context.Context, id string) error

	// Count 统计设备数量
	Count(ctx context.Context, filter *ListFilter) (int, error)
}

// ListFilter 列表过滤条件
type ListFilter struct {
	AgentID    string
	Status     models.DeviceStatus
	Workbench  models.WorkbenchType
	UserID     string
	Serial     string
	Limit      int
	Offset     int
}

// MemoryStore 内存存储实现 (用于测试)
type MemoryStore struct {
	devices map[string]*models.Device
}

// NewMemoryStore 创建内存存储
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		devices: make(map[string]*models.Device),
	}
}

// Create 创建设备
func (s *MemoryStore) Create(ctx context.Context, device *models.Device) error {
	s.devices[device.ID] = device
	return nil
}

// GetByID 根据ID获取设备
func (s *MemoryStore) GetByID(ctx context.Context, id string) (*models.Device, error) {
	device, ok := s.devices[id]
	if !ok {
		return nil, nil
	}
	return device, nil
}

// List 列出设备
func (s *MemoryStore) List(ctx context.Context, filter *ListFilter) ([]models.Device, error) {
	var result []models.Device
	for _, d := range s.devices {
		if filter != nil {
			if filter.AgentID != "" && d.AgentID != filter.AgentID {
				continue
			}
			if filter.Status != "" && d.Status != filter.Status {
				continue
			}
			if filter.Workbench != "" {
				found := false
				for _, wb := range d.BoundWorkbenches {
					if wb == filter.Workbench {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}
			if filter.Serial != "" && d.Serial != filter.Serial {
				continue
			}
		}
		result = append(result, *d)
	}
	return result, nil
}

// Update 更新设备
func (s *MemoryStore) Update(ctx context.Context, device *models.Device) error {
	s.devices[device.ID] = device
	return nil
}

// UpdateStatus 更新设备状态
func (s *MemoryStore) UpdateStatus(ctx context.Context, id string, status models.DeviceStatus) error {
	device, ok := s.devices[id]
	if !ok {
		return nil
	}
	device.Status = status
	return nil
}

// UpdateCurrentTask 更新当前任务
func (s *MemoryStore) UpdateCurrentTask(ctx context.Context, id string, taskID *string, workbench *models.WorkbenchType) error {
	device, ok := s.devices[id]
	if !ok {
		return nil
	}
	device.CurrentTaskID = taskID
	device.CurrentWorkbench = workbench
	return nil
}

// Delete 删除设备
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	delete(s.devices, id)
	return nil
}

// Count 统计设备数量
func (s *MemoryStore) Count(ctx context.Context, filter *ListFilter) (int, error) {
	devices, _ := s.List(ctx, filter)
	return len(devices), nil
}
