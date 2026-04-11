package scheduler

import (
	"context"

	"gaas-platform/backend/internal/vphone/pkg/models"
)

// TaskStore 任务存储接口
type TaskStore interface {
	// Create 创建任务
	Create(ctx context.Context, task *models.Task) error

	// GetByID 根据ID获取任务
	GetByID(ctx context.Context, id string) (*models.Task, error)

	// List 列出任务
	List(ctx context.Context, filter *TaskListFilter) ([]models.Task, error)

	// Update 更新任务
	Update(ctx context.Context, task *models.Task) error

	// UpdateStatus 更新任务状态
	UpdateStatus(ctx context.Context, id string, status models.TaskStatus) error

	// Delete 删除任务
	Delete(ctx context.Context, id string) error
}

// TaskListFilter 任务列表过滤条件
type TaskListFilter struct {
	DeviceID    string
	WorkbenchID models.WorkbenchType
	UserID      string
	Status      models.TaskStatus
	Limit       int
	Offset      int
}

// MemoryTaskStore 内存任务存储
type MemoryTaskStore struct {
	tasks map[string]*models.Task
}

// NewMemoryTaskStore 创建内存任务存储
func NewMemoryTaskStore() *MemoryTaskStore {
	return &MemoryTaskStore{
		tasks: make(map[string]*models.Task),
	}
}

// Create 创建任务
func (s *MemoryTaskStore) Create(ctx context.Context, task *models.Task) error {
	s.tasks[task.ID] = task
	return nil
}

// GetByID 根据ID获取任务
func (s *MemoryTaskStore) GetByID(ctx context.Context, id string) (*models.Task, error) {
	task, ok := s.tasks[id]
	if !ok {
		return nil, nil
	}
	return task, nil
}

// List 列出任务
func (s *MemoryTaskStore) List(ctx context.Context, filter *TaskListFilter) ([]models.Task, error) {
	var result []models.Task
	for _, t := range s.tasks {
		if filter != nil {
			if filter.DeviceID != "" && t.DeviceID != filter.DeviceID {
				continue
			}
			if filter.WorkbenchID != "" && t.WorkbenchID != filter.WorkbenchID {
				continue
			}
			if filter.UserID != "" && t.UserID != filter.UserID {
				continue
			}
			if filter.Status != "" && t.Status != filter.Status {
				continue
			}
		}
		result = append(result, *t)
	}
	return result, nil
}

// Update 更新任务
func (s *MemoryTaskStore) Update(ctx context.Context, task *models.Task) error {
	s.tasks[task.ID] = task
	return nil
}

// UpdateStatus 更新任务状态
func (s *MemoryTaskStore) UpdateStatus(ctx context.Context, id string, status models.TaskStatus) error {
	task, ok := s.tasks[id]
	if !ok {
		return nil
	}
	task.Status = status
	return nil
}

// Delete 删除任务
func (s *MemoryTaskStore) Delete(ctx context.Context, id string) error {
	delete(s.tasks, id)
	return nil
}
