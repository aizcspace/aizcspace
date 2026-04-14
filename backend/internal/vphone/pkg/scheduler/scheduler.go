package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/cluster"
	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"
)

// Scheduler 任务调度器
type Scheduler struct {
	deviceStore device.Store
	taskStore   TaskStore
	bus         cluster.MessageBus
	mu          sync.RWMutex

	// 每个设备的任务队列
	deviceQueues map[string]*DeviceQueue
}

// DeviceQueue 设备任务队列
type DeviceQueue struct {
	DeviceID string
	Tasks    []*models.Task
	mu       sync.Mutex
}

// NewScheduler 创建调度器
func NewScheduler(
	deviceStore device.Store,
	taskStore TaskStore,
	bus cluster.MessageBus,
) *Scheduler {
	return &Scheduler{
		deviceStore:  deviceStore,
		taskStore:    taskStore,
		bus:          bus,
		deviceQueues: make(map[string]*DeviceQueue),
	}
}

// Start 启动调度器
func (s *Scheduler) Start(ctx context.Context) error {
	// 订阅任务完成事件以更新设备状态
	go s.subscribeTaskResults(ctx)
	// 启动调度循环
	go s.scheduleLoop(ctx)
	return nil
}

// subscribeTaskResults 订阅任务结果事件
func (s *Scheduler) subscribeTaskResults(ctx context.Context) {
	// 使用通配符订阅所有任务的完成和失败事件
	subject := "vphone.task.*.completed"
	_, err := s.bus.Subscribe(subject, func(event *models.Event) error {
		return s.handleTaskCompleted(ctx, event, models.TaskStatusCompleted)
	})
	if err != nil {
		// 静默失败，调度器仍可继续工作
	}

	subjectFailed := "vphone.task.*.failed"
	_, err = s.bus.Subscribe(subjectFailed, func(event *models.Event) error {
		return s.handleTaskCompleted(ctx, event, models.TaskStatusFailed)
	})
	if err != nil {
		// 静默失败
	}

	<-ctx.Done()
}

// handleTaskCompleted 处理任务完成事件
func (s *Scheduler) handleTaskCompleted(ctx context.Context, event *models.Event, status models.TaskStatus) error {
	var payload models.TaskEventPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return err
	}

	task, err := s.taskStore.GetByID(ctx, payload.TaskID)
	if err != nil || task == nil {
		return nil
	}

	task.Status = status
	now := time.Now()
	task.CompletedAt = &now
	_ = s.taskStore.Update(ctx, task)

	// 释放设备状态
	_ = s.deviceStore.UpdateStatus(ctx, task.DeviceID, models.DeviceStatusOnline)
	return nil
}

// SubmitTask 提交任务
func (s *Scheduler) SubmitTask(ctx context.Context, task *models.Task) error {
	// 保存任务
	if err := s.taskStore.Create(ctx, task); err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	// 加入队列
	queue := s.getOrCreateQueue(task.DeviceID)
	queue.mu.Lock()
	queue.Tasks = append(queue.Tasks, task)
	queue.mu.Unlock()

	// 更新任务状态为排队中
	task.Status = models.TaskStatusQueued
	now := time.Now()
	task.QueuedAt = &now
	if err := s.taskStore.Update(ctx, task); err != nil {
		return err
	}

	// 发布任务排队事件
	event := &models.Event{
		ID:        generateID(),
		Type:      models.EventTypeTaskQueued,
		Timestamp: time.Now(),
		Payload:   mustMarshal(models.TaskEventPayload{
			TaskID:      task.ID,
			DeviceID:    task.DeviceID,
			WorkbenchID: string(task.WorkbenchID),
			UserID:      task.UserID,
			Status:      models.TaskStatusQueued,
		}),
	}
	return s.bus.Publish(ctx, cluster.TaskSubject(task.ID, models.EventTypeTaskQueued), event)
}

// GetQueueStatus 获取队列状态
func (s *Scheduler) GetQueueStatus(ctx context.Context, deviceID string, workbench models.WorkbenchType) (*models.QueueStatus, error) {
	queue := s.getOrCreateQueue(deviceID)

	queue.mu.Lock()
	defer queue.mu.Unlock()

	status := &models.QueueStatus{}
	for _, task := range queue.Tasks {
		if task.WorkbenchID == workbench {
			switch task.Status {
			case models.TaskStatusPending, models.TaskStatusQueued:
				status.Pending++
			case models.TaskStatusExecuting:
				status.Executing++
			case models.TaskStatusCompleted:
				status.Completed++
			}
		}
	}

	return status, nil
}

// scheduleLoop 调度循环
func (s *Scheduler) scheduleLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processQueues(ctx)
		}
	}
}

// processQueues 处理所有队列
func (s *Scheduler) processQueues(ctx context.Context) {
	s.mu.RLock()
	queues := make([]*DeviceQueue, 0, len(s.deviceQueues))
	for _, q := range s.deviceQueues {
		queues = append(queues, q)
	}
	s.mu.RUnlock()

	for _, queue := range queues {
		s.processDeviceQueue(ctx, queue)
	}
}

// processDeviceQueue 处理单个设备队列
func (s *Scheduler) processDeviceQueue(ctx context.Context, queue *DeviceQueue) {
	queue.mu.Lock()
	defer queue.mu.Unlock()

	// 检查设备是否忙
	dev, err := s.deviceStore.GetByID(ctx, queue.DeviceID)
	if err != nil || dev == nil {
		return
	}

	if dev.Status == models.DeviceStatusBusy {
		return
	}

	// 找到下一个待执行的任务
	for _, task := range queue.Tasks {
		if task.Status == models.TaskStatusQueued {
			// 执行任务
			go s.executeTask(ctx, task)
			break
		}
	}
}

// executeTask 执行任务
func (s *Scheduler) executeTask(ctx context.Context, task *models.Task) {
	// 更新任务状态
	task.Status = models.TaskStatusExecuting
	now := time.Now()
	task.StartedAt = &now
	if err := s.taskStore.Update(ctx, task); err != nil {
		return
	}

	// 更新设备状态
	if err := s.deviceStore.UpdateStatus(ctx, task.DeviceID, models.DeviceStatusBusy); err != nil {
		return
	}

	// 发布任务开始事件
	event := &models.Event{
		ID:        generateID(),
		Type:      models.EventTypeTaskStarted,
		Timestamp: time.Now(),
		Payload: mustMarshal(models.TaskEventPayload{
			TaskID:      task.ID,
			DeviceID:    task.DeviceID,
			WorkbenchID: string(task.WorkbenchID),
			UserID:      task.UserID,
			Status:      models.TaskStatusExecuting,
		}),
	}
	s.bus.Publish(ctx, cluster.TaskSubject(task.ID, models.EventTypeTaskStarted), event)

	// 通过消息总线将任务分发给Agent执行
	dispatchEvent := &models.Event{
		ID:        generateID(),
		Type:      models.EventTypeTaskQueued,
		Timestamp: time.Now(),
		Payload: mustMarshal(models.TaskEventPayload{
			TaskID:      task.ID,
			DeviceID:    task.DeviceID,
			WorkbenchID: string(task.WorkbenchID),
			UserID:      task.UserID,
			Status:      models.TaskStatusExecuting,
		}),
	}
	s.bus.Publish(ctx, cluster.AgentsTaskSubject(models.EventTypeTaskQueued), dispatchEvent)
}

// getOrCreateQueue 获取或创建设备队列
func (s *Scheduler) getOrCreateQueue(deviceID string) *DeviceQueue {
	s.mu.Lock()
	defer s.mu.Unlock()

	if queue, ok := s.deviceQueues[deviceID]; ok {
		return queue
	}

	queue := &DeviceQueue{
		DeviceID: deviceID,
		Tasks:    make([]*models.Task, 0),
	}
	s.deviceQueues[deviceID] = queue
	return queue
}

// generateID 生成唯一ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// mustMarshal JSON编码
func mustMarshal(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
