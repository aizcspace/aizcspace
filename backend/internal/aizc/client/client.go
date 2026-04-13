// Package client provides AIZC client for communicating with AIZC Pods
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"
	"gaas-platform/backend/internal/common/k8s"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const (
	defaultTimeout     = 30 * time.Second
	defaultNamespace = "gaas-aizc"
	aizcPort         = 8000
)

// Client manages communication with AIZC Pods
type Client struct {
	k8sClient  *kubernetes.Clientset
	namespace  string
	httpClient *http.Client
	mu         sync.RWMutex
}

// NewClient creates a new AIZC client
func NewClient() (*Client, error) {
	mgr, err := k8s.GetManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s manager: %w", err)
	}

	return &Client{
		k8sClient: mgr.Client(),
		namespace:   defaultNamespace,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}, nil
}

// NewClientWithNamespace creates a new AIZC client with custom namespace
func NewClientWithNamespace(namespace string) (*Client, error) {
	mgr, err := k8s.GetManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s manager: %w", err)
	}

	return &Client{
		k8sClient: mgr.Client(),
		namespace:   namespace,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}, nil
}

// ExecuteTask executes a task on an AIZC Pod
func (c *Client) ExecuteTask(ctx context.Context, podName string, req *types.TaskRequest) (*types.TaskResponse, error) {
	// Get pod to ensure it exists and is running
	pod, err := c.k8sClient.CoreV1().Pods(c.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod %s: %w", podName, err)
	}

	if pod.Status.Phase != corev1.PodRunning {
		return nil, types.ErrPodNotRunning
	}

	// Build AIZC request
	aizcReq := &types.AIZCTaskRequest{
		TaskType:        string(req.Type),
		Description:     req.Description,
		Context:         req.Context,
		Preferences:     req.Preferences,
		Strategy:        req.Strategy,
		ModelPreference: req.ModelPreference,
		WorkbenchType:   req.WorkbenchType,
		UserID:          req.UserID,
		WorkspaceID:     req.WorkspaceID,
	}

	// Send request to AIZC Pod
	endpoint := fmt.Sprintf("http://%s:%d/api/v1/tasks", pod.Status.PodIP, aizcPort)

	body, err := json.Marshal(aizcReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var aizcResp types.AIZCTaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&aizcResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &types.TaskResponse{
		TaskID:     req.ID,
		Result:     aizcResp.Result,
		ToolUsed:   aizcResp.ToolUsed,
		Confidence: aizcResp.Confidence,
		Feedback:   aizcResp.Feedback,
		Metadata:   aizcResp.Metadata,
		CreatedAt:  time.Now(),
	}, nil
}

// ExecuteTaskWithUser executes a task by ensuring the user's pod is running
func (c *Client) ExecuteTaskWithUser(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (*types.TaskResponse, error) {
	podName := fmt.Sprintf("aizc-%s", userID)

	// Ensure pod exists and is running
	pod, err := c.k8sClient.CoreV1().Pods(c.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get user pod: %w", err)
	}

	if pod.Status.Phase != corev1.PodRunning {
		return nil, types.ErrPodNotRunning
	}

	return c.ExecuteTask(ctx, podName, req)
}

// GetPod gets a pod by name
func (c *Client) GetPod(ctx context.Context, podName string) (*corev1.Pod, error) {
	return c.k8sClient.CoreV1().Pods(c.namespace).Get(ctx, podName, metav1.GetOptions{})
}

// ListPods lists all AIZC pods
func (c *Client) ListPods(ctx context.Context, labels map[string]string) (*corev1.PodList, error) {
	selector := metav1.ListOptions{}
	if len(labels) > 0 {
		labelSelector := ""
		for k, v := range labels {
			if labelSelector != "" {
				labelSelector += ","
			}
			labelSelector += fmt.Sprintf("%s=%s", k, v)
		}
		selector.LabelSelector = labelSelector
	}

	return c.k8sClient.CoreV1().Pods(c.namespace).List(ctx, selector)
}

// GetPodStatus gets the status of a pod
func (c *Client) GetPodStatus(ctx context.Context, podName string) (*types.PodStatus, error) {
	pod, err := c.GetPod(ctx, podName)
	if err != nil {
		return nil, err
	}

	return types.ToPodStatus(pod), nil
}

// CreatePod creates a new AIZC pod
func (c *Client) CreatePod(ctx context.Context, spec *types.PodSpec) (*corev1.Pod, error) {
	pod := c.buildPod(spec)
	return c.k8sClient.CoreV1().Pods(c.namespace).Create(ctx, pod, metav1.CreateOptions{})
}

// DeletePod deletes a pod
func (c *Client) DeletePod(ctx context.Context, podName string) error {
	return c.k8sClient.CoreV1().Pods(c.namespace).Delete(ctx, podName, metav1.DeleteOptions{})
}

// buildPod builds a pod specification
func (c *Client) buildPod(spec *types.PodSpec) *corev1.Pod {
	// Convert environment variables
	envVars := make([]corev1.EnvVar, 0, len(spec.Env))
	for k, v := range spec.Env {
		envVars = append(envVars, corev1.EnvVar{
			Name:  k,
			Value: v,
		})
	}

	// Default labels
	labels := map[string]string{
		"app":       "aizc",
		"user":      spec.UserID,
		"workspace": spec.WorkspaceID,
	}
	for k, v := range spec.Labels {
		labels[k] = v
	}

	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("aizc-%s", spec.UserID),
			Namespace: c.namespace,
			Labels:    labels,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "aizc-runtime",
					Image: spec.Image,
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    resourceQuantity(spec.Resources.CPURequest),
							corev1.ResourceMemory: resourceQuantity(spec.Resources.MemoryRequest),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    resourceQuantity(spec.Resources.CPULimit),
							corev1.ResourceMemory: resourceQuantity(spec.Resources.MemoryLimit),
						},
					},
					Env: envVars,
					Ports: []corev1.ContainerPort{
						{
							Name:          "http",
							ContainerPort: aizcPort,
							Protocol:      corev1.ProtocolTCP,
						},
					},
				},
			},
		},
	}
}

// resourceQuantity converts string to resource quantity
func resourceQuantity(s string) resource.Quantity {
	if s == "" {
		return resource.MustParse("0")
	}
	return resource.MustParse(s)
}

// Close closes the client
func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}
