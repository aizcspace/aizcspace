package video

import (
	"fmt"
	"time"
)

// Task 基础任务
type Task struct {
	ID          string     `json:"id" gorm:"primaryKey"`
	UserID      string     `json:"user_id" gorm:"index"`
	Type        string     `json:"type"`
	Status      TaskStatus `json:"status"`
	Progress    float64    `json:"progress"`
	Input       string     `json:"input" gorm:"type:jsonb"`
	Output      string     `json:"output" gorm:"type:jsonb"`
	Error       string     `json:"error"`
	Metadata    string     `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time  `json:"created_at"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

// NewTask 创建新任务
func NewTask(userID string, taskType string) *Task {
	return &Task{
		ID:        generateTaskID(),
		UserID:    userID,
		Type:      taskType,
		Status:    TaskStatusPending,
		Progress:  0,
		CreatedAt: time.Now(),
	}
}

// generateTaskID 生成任务ID
func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// Start 标记任务开始
func (t *Task) Start() {
	t.Status = TaskStatusRunning
	t.StartedAt = &time.Time{}
	*t.StartedAt = time.Now()
}

// Complete 标记任务完成
func (t *Task) Complete(output string) {
	t.Status = TaskStatusCompleted
	t.Output = output
	t.Progress = 100
	t.CompletedAt = &time.Time{}
	*t.CompletedAt = time.Now()
}

// Fail 标记任务失败
func (t *Task) Fail(err string) {
	t.Status = TaskStatusFailed
	t.Error = err
}

// UpdateProgress 更新进度
func (t *Task) UpdateProgress(progress float64) {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	t.Progress = progress
}

// IsActive 检查任务是否活跃
func (t *Task) IsActive() bool {
	return t.Status == TaskStatusPending || t.Status == TaskStatusRunning
}

// IsCompleted 检查任务是否完成
func (t *Task) IsCompleted() bool {
	return t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled
}

// Duration 返回任务持续时间
func (t *Task) Duration() time.Duration {
	if t.StartedAt == nil {
		return 0
	}
	if t.CompletedAt != nil {
		return t.CompletedAt.Sub(*t.StartedAt)
	}
	return time.Since(*t.StartedAt)
}

// TaskQueue 任务队列
type TaskQueue struct {
	Tasks chan interface{}
}

// NewTaskQueue 创建任务队列
func NewTaskQueue(size int) *TaskQueue {
	return &TaskQueue{
		Tasks: make(chan interface{}, size),
	}
}

// Push 推送任务
func (q *TaskQueue) Push(task interface{}) error {
	select {
	case q.Tasks <- task:
		return nil
	default:
		return fmt.Errorf("task queue is full")
	}
}

// Pop 弹出任务
func (q *TaskQueue) Pop() (interface{}, error) {
	select {
	case task := <-q.Tasks:
		return task, nil
	default:
		return nil, fmt.Errorf("task queue is empty")
	}
}
