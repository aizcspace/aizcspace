// Package client provides streaming communication with AIZC Pods
package client

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gaas-platform/backend/internal/aizc/types"
)

// StreamClient handles streaming communication with AIZC Pods
type StreamClient struct {
	client *Client
}

// NewStreamClient creates a new streaming client
func NewStreamClient(client *Client) *StreamClient {
	return &StreamClient{client: client}
}

// ExecuteTaskStream executes a task with streaming response
func (sc *StreamClient) ExecuteTaskStream(ctx context.Context, podName string, req *types.TaskRequest) (<-chan types.StreamEvent, error) {
	// Get pod to ensure it exists and is running
	pod, err := sc.client.GetPod(ctx, podName)
	if err != nil {
		return nil, fmt.Errorf("failed to get pod %s: %w", podName, err)
	}

	if pod.Status.PodIP == "" {
		return nil, types.ErrPodNotRunning
	}

	// Build streaming request
	aizcReq := &types.AIZCTaskRequest{
		TaskType:    string(req.Type),
		Description: req.Description,
		Context:     req.Context,
		Preferences: req.Preferences,
		UserID:      req.UserID,
		WorkspaceID: req.WorkspaceID,
	}

	// Create SSE request
	endpoint := fmt.Sprintf("http://%s:%d/api/v1/tasks/stream", pod.Status.PodIP, aizcPort)

	body, err := json.Marshal(aizcReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Cache-Control", "no-cache")

	// Execute request
	resp, err := sc.client.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Create event channel
	eventChan := make(chan types.StreamEvent, 100)

	// Start goroutine to read SSE stream
	go func() {
		defer close(eventChan)
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			line, err := reader.ReadString('\n')
			if err != nil {
				if err.Error() != "EOF" {
					eventChan <- types.StreamEvent{
						Type:   "error",
						Data:   err.Error(),
						TaskID: req.ID,
					}
				}
				return
			}

			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			// Parse SSE format: "data: {...}"
			if strings.HasPrefix(line, "data: ") {
				data := strings.TrimPrefix(line, "data: ")

				// Check for stream end
				if data == "[DONE]" {
					eventChan <- types.StreamEvent{
						Type:   "done",
						TaskID: req.ID,
						Done:   true,
					}
					return
				}

				// Try to parse as JSON
				var event types.StreamEvent
				if err := json.Unmarshal([]byte(data), &event); err != nil {
					// If not JSON, treat as plain text
					event = types.StreamEvent{
						Type:   "message",
						Data:   data,
						TaskID: req.ID,
					}
				}

				select {
				case eventChan <- event:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return eventChan, nil
}

// ExecuteTaskStreamWithUser executes a task with streaming for a specific user
func (sc *StreamClient) ExecuteTaskStreamWithUser(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (<-chan types.StreamEvent, error) {
	podName := fmt.Sprintf("aizc-%s", userID)
	return sc.ExecuteTaskStream(ctx, podName, req)
}

// StreamReader provides a reader interface for streaming responses
type StreamReader struct {
	events <-chan types.StreamEvent
	ctx    context.Context
	cancel context.CancelFunc
}

// NewStreamReader creates a new stream reader
func NewStreamReader(events <-chan types.StreamEvent) *StreamReader {
	ctx, cancel := context.WithCancel(context.Background())
	return &StreamReader{
		events: events,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Read reads the next event from the stream
func (sr *StreamReader) Read() (types.StreamEvent, bool) {
	select {
	case event, ok := <-sr.events:
		return event, ok
	case <-sr.ctx.Done():
		return types.StreamEvent{}, false
	}
}

// Close closes the stream reader
func (sr *StreamReader) Close() {
	sr.cancel()
}

// CollectStream collects all events from a stream into a single response
func CollectStream(events <-chan types.StreamEvent) (*types.TaskResponse, error) {
	var result strings.Builder
	var taskID string
	var toolUsed string
	var confidence float64
	var done bool

	for event := range events {
		if event.TaskID != "" {
			taskID = event.TaskID
		}

		switch event.Type {
		case "message", "content":
			result.WriteString(event.Data)
		case "tool":
			toolUsed = event.Data
		case "confidence":
			// Try to parse confidence
			if c, err := parseFloat(event.Data); err == nil {
				confidence = c
			}
		case "done":
			done = true
		case "error":
			return nil, fmt.Errorf("stream error: %s", event.Data)
		}

		if event.Done {
			done = true
			break
		}
	}

	if !done {
		return nil, fmt.Errorf("stream ended unexpectedly")
	}

	return &types.TaskResponse{
		TaskID:     taskID,
		Result:     result.String(),
		ToolUsed:   toolUsed,
		Confidence: confidence,
	}, nil
}

// parseFloat attempts to parse a string as float64
func parseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}
