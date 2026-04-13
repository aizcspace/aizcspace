// Package client provides a reference Daemon client for the Multica-inspired
// local-runtime + cloud-task-queue architecture.
//
// This is a Go prototype intended for edge-host and local development scenarios.
// The production AIZC Coder Daemon may be implemented in Python.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/stream"
	"gaas-platform/backend/internal/aizc/task"
)

const (
	defaultPollInterval   = 2 * time.Second
	defaultHeartbeatInterval = 30 * time.Second
	defaultClaimTimeout   = 10 * time.Second
)

// DaemonClient represents a local Daemon that polls the cloud task queue.
type DaemonClient struct {
	id           string
	baseURL      string
	token        string
	httpClient   *http.Client
	pollInterval time.Duration
	heartbeatInterval time.Duration

	capabilities []string
	workdir      string
	hostname     string

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	running bool
	mu     sync.RWMutex

	// Handlers
	onTask   func(ctx context.Context, t *task.Task) (*task.TaskResult, error)
	onStream func(batch *stream.Batch) error
}

// DaemonOption configures the DaemonClient.
type DaemonOption func(*DaemonClient)

// WithPollInterval sets the task polling interval.
func WithPollInterval(d time.Duration) DaemonOption {
	return func(dc *DaemonClient) { dc.pollInterval = d }
}

// WithHeartbeatInterval sets the heartbeat interval.
func WithHeartbeatInterval(d time.Duration) DaemonOption {
	return func(dc *DaemonClient) { dc.heartbeatInterval = d }
}

// WithCapabilities sets the daemon capability list (e.g. "bash", "python", "docker").
func WithCapabilities(caps []string) DaemonOption {
	return func(dc *DaemonClient) { dc.capabilities = caps }
}

// WithWorkdir sets the daemon working directory.
func WithWorkdir(wd string) DaemonOption {
	return func(dc *DaemonClient) { dc.workdir = wd }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) DaemonOption {
	return func(dc *DaemonClient) { dc.httpClient = client }
}

// NewDaemonClient creates a new Daemon client.
func NewDaemonClient(id, baseURL, token string, opts ...DaemonOption) *DaemonClient {
	dc := &DaemonClient{
		id:           id,
		baseURL:      baseURL,
		token:        token,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		pollInterval: defaultPollInterval,
		heartbeatInterval: defaultHeartbeatInterval,
		capabilities: []string{"bash"},
		hostname:     mustHostname(),
		workdir:      "/tmp/aizc-daemon",
	}
	for _, opt := range opts {
		opt(dc)
	}
	return dc
}

// Register sets the task execution and stream handlers.
func (dc *DaemonClient) Register(onTask func(ctx context.Context, t *task.Task) (*task.TaskResult, error), onStream func(batch *stream.Batch) error) {
	dc.onTask = onTask
	dc.onStream = onStream
}

// Start begins the daemon loops: registration, heartbeat, and task polling.
func (dc *DaemonClient) Start(ctx context.Context) error {
	dc.mu.Lock()
	if dc.running {
		dc.mu.Unlock()
		return fmt.Errorf("daemon already running")
	}
	dc.ctx, dc.cancel = context.WithCancel(ctx)
	dc.running = true
	dc.mu.Unlock()

	// Register with cloud
	if err := dc.register(dc.ctx); err != nil {
		return fmt.Errorf("daemon registration failed: %w", err)
	}

	// Heartbeat loop
	dc.wg.Add(1)
	go dc.heartbeatLoop()

	// Task polling loop
	dc.wg.Add(1)
	go dc.pollLoop()

	return nil
}

// Stop gracefully shuts down the daemon.
func (dc *DaemonClient) Stop() error {
	dc.mu.Lock()
	if !dc.running {
		dc.mu.Unlock()
		return nil
	}
	dc.running = false
	dc.cancel()
	dc.mu.Unlock()

	dc.wg.Wait()
	return nil
}

// IsRunning returns true if the daemon is running.
func (dc *DaemonClient) IsRunning() bool {
	dc.mu.RLock()
	defer dc.mu.RUnlock()
	return dc.running
}

// ReportBatch sends a message batch upstream.
func (dc *DaemonClient) ReportBatch(batch *stream.Batch) error {
	if dc.onStream != nil {
		return dc.onStream(batch)
	}
	return dc.postJSON(dc.ctx, "/api/v1/aizc/stream/batch", batch)
}

// heartbeatLoop sends periodic heartbeats.
func (dc *DaemonClient) heartbeatLoop() {
	defer dc.wg.Done()
	ticker := time.NewTicker(dc.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-dc.ctx.Done():
			return
		case <-ticker.C:
			_ = dc.heartbeat(dc.ctx)
		}
	}
}

// pollLoop continuously claims and executes tasks.
func (dc *DaemonClient) pollLoop() {
	defer dc.wg.Done()
	ticker := time.NewTicker(dc.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-dc.ctx.Done():
			return
		case <-ticker.C:
			dc.claimAndRun(dc.ctx)
		}
	}
}

// claimAndRun attempts to claim a task and execute it.
func (dc *DaemonClient) claimAndRun(ctx context.Context) {
	t, err := dc.claimTask(ctx)
	if err != nil {
		return
	}
	if t == nil {
		return // no task available
	}

	// Execute the task
	execCtx, cancel := context.WithTimeout(dc.ctx, 10*time.Minute)
	defer cancel()

	result, err := dc.onTask(execCtx, t)
	if err != nil {
		_ = dc.completeTask(ctx, t.ID, &task.TaskResult{
			TaskID:   t.ID,
			Status:   task.StatusFailed,
			ErrorMsg: err.Error(),
		})
		return
	}

	_ = dc.completeTask(ctx, t.ID, result)
}

// --- HTTP helpers ---

func (dc *DaemonClient) register(ctx context.Context) error {
	payload := map[string]interface{}{
		"id":           dc.id,
		"hostname":     dc.hostname,
		"os":           runtime.GOOS,
		"version":      "0.1.0",
		"capabilities": dc.capabilities,
		"workdir":      dc.workdir,
		"status":       "online",
	}
	return dc.postJSON(ctx, "/api/v1/aizc/daemons/register", payload)
}

func (dc *DaemonClient) heartbeat(ctx context.Context) error {
	return dc.postJSON(ctx, fmt.Sprintf("/api/v1/aizc/daemons/%s/heartbeat", dc.id), nil)
}

func (dc *DaemonClient) claimTask(ctx context.Context) (*task.Task, error) {
	reqCtx, cancel := context.WithTimeout(ctx, defaultClaimTimeout)
	defer cancel()

	url := dc.baseURL + "/api/v1/aizc/tasks/claim"
	payload := map[string]string{"daemon_id": dc.id}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+dc.token)

	resp, err := dc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("claim task failed: %d", resp.StatusCode)
	}

	var t task.Task
	if err := json.NewDecoder(resp.Body).Decode(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (dc *DaemonClient) completeTask(ctx context.Context, taskID string, result *task.TaskResult) error {
	url := fmt.Sprintf("%s/api/v1/aizc/tasks/%s/complete", dc.baseURL, taskID)
	return dc.postJSON(ctx, url, result)
}

func (dc *DaemonClient) postJSON(ctx context.Context, path string, payload interface{}) error {
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			return err
		}
	}

	url := dc.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+dc.token)

	resp, err := dc.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("request to %s failed: %d", path, resp.StatusCode)
	}
	return nil
}

func mustHostname() string {
	h, err := "localhost", error(nil)
	if err != nil {
		return "unknown"
	}
	return h
}
