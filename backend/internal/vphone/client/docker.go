// Package client provides Docker container client for virtual phone instances
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// ContainerClient defines container management interface
type ContainerClient interface {
	CreateContainer(ctx context.Context, req *CreateContainerRequest) (*Container, error)
	StartContainer(ctx context.Context, containerID string) error
	StopContainer(ctx context.Context, containerID string, timeout int) error
	DeleteContainer(ctx context.Context, containerID string, force bool) error
	InspectContainer(ctx context.Context, containerID string) (*ContainerInfo, error)
}

// CreateContainerRequest represents a request to create a container
type CreateContainerRequest struct {
	Name        string
	Image       string
	CPU         int
	Memory      int // MB
	Env         map[string]string
	Ports       map[int]int // containerPort -> hostPort
	Labels      map[string]string
	Privileged  bool
}

// Container represents a created container
type Container struct {
	ID    string
	Name  string
	Image string
}

// ContainerInfo represents container inspection info
type ContainerInfo struct {
	ID      string
	Name    string
	State   ContainerState
	IP      string
	Ports   map[string][]PortBinding
}

// ContainerState represents container state
type ContainerState struct {
	Status   string
	Running  bool
	ExitCode int
}

// PortBinding represents a port binding
type PortBinding struct {
	HostIP   string
	HostPort string
}

// DockerClient implements ContainerClient using Docker Engine API
type DockerClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewDockerClient creates a new Docker client
func NewDockerClient(baseURL string) ContainerClient {
	if baseURL == "" {
		baseURL = os.Getenv("DOCKER_HOST")
	}
	if baseURL == "" {
		baseURL = "unix:///var/run/docker.sock"
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if strings.HasPrefix(baseURL, "unix://") {
				return net.Dial("unix", strings.TrimPrefix(baseURL, "unix://"))
			}
			return net.Dial(network, addr)
		},
	}

	return &DockerClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Transport: transport, Timeout: 60 * time.Second},
	}
}

// CreateContainer creates a new Docker container
func (c *DockerClient) CreateContainer(ctx context.Context, req *CreateContainerRequest) (*Container, error) {
	if req.Image == "" {
		req.Image = defaultAndroidImage()
	}

	// Build HostConfig
	hostConfig := map[string]interface{}{
		"Privileged": req.Privileged,
	}

	if req.CPU > 0 {
		hostConfig["CpuQuota"] = req.CPU * 100000
		hostConfig["CpuPeriod"] = 100000
	}

	if req.Memory > 0 {
		hostConfig["Memory"] = int64(req.Memory) * 1024 * 1024
	}

	// Port bindings
	portBindings := make(map[string][]map[string]string)
	exposedPorts := make(map[string]struct{})
	for containerPort, hostPort := range req.Ports {
		portKey := fmt.Sprintf("%d/tcp", containerPort)
		exposedPorts[portKey] = struct{}{}
		portBindings[portKey] = []map[string]string{
			{"HostIp": "0.0.0.0", "HostPort": fmt.Sprintf("%d", hostPort)},
		}
	}

	if len(exposedPorts) > 0 {
		hostConfig["PortBindings"] = portBindings
	}

	// Env vars
	var env []string
	for k, v := range req.Env {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	// Labels
	labels := make(map[string]string)
	for k, v := range req.Labels {
		labels[k] = v
	}

	body := map[string]interface{}{
		"Image":        req.Image,
		"Env":          env,
		"Labels":       labels,
		"ExposedPorts": exposedPorts,
		"HostConfig":   hostConfig,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal create request: %w", err)
	}

	url := "/containers/create"
	if req.Name != "" {
		url += "?name=" + req.Name
	}

	respBody, err := c.doRequest(ctx, "POST", url, jsonBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	var result struct {
		ID       string `json:"Id"`
		Warnings []string
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode create response: %w", err)
	}

	return &Container{
		ID:    result.ID,
		Name:  req.Name,
		Image: req.Image,
	}, nil
}

// StartContainer starts a Docker container
func (c *DockerClient) StartContainer(ctx context.Context, containerID string) error {
	_, err := c.doRequest(ctx, "POST", fmt.Sprintf("/containers/%s/start", containerID), nil)
	return err
}

// StopContainer stops a Docker container
func (c *DockerClient) StopContainer(ctx context.Context, containerID string, timeout int) error {
	url := fmt.Sprintf("/containers/%s/stop", containerID)
	if timeout > 0 {
		url += fmt.Sprintf("?t=%d", timeout)
	}
	_, err := c.doRequest(ctx, "POST", url, nil)
	return err
}

// DeleteContainer deletes a Docker container
func (c *DockerClient) DeleteContainer(ctx context.Context, containerID string, force bool) error {
	url := fmt.Sprintf("/containers/%s", containerID)
	if force {
		url += "?force=1"
	}
	_, err := c.doRequest(ctx, "DELETE", url, nil)
	return err
}

// InspectContainer inspects a Docker container
func (c *DockerClient) InspectContainer(ctx context.Context, containerID string) (*ContainerInfo, error) {
	respBody, err := c.doRequest(ctx, "GET", fmt.Sprintf("/containers/%s/json", containerID), nil)
	if err != nil {
		return nil, err
	}

	var raw struct {
		ID    string `json:"Id"`
		Name  string `json:"Name"`
		State struct {
			Status   string `json:"Status"`
			Running  bool   `json:"Running"`
			ExitCode int    `json:"ExitCode"`
		} `json:"State"`
		NetworkSettings struct {
			IPAddress string `json:"IPAddress"`
		} `json:"NetworkSettings"`
		HostConfig struct {
			PortBindings map[string][]struct {
				HostIP   string `json:"HostIp"`
				HostPort string `json:"HostPort"`
			} `json:"PortBindings"`
		} `json:"HostConfig"`
	}
	if err := json.Unmarshal(respBody, &raw); err != nil {
		return nil, fmt.Errorf("failed to decode inspect response: %w", err)
	}

	info := &ContainerInfo{
		ID:    raw.ID,
		Name:  strings.TrimPrefix(raw.Name, "/"),
		IP:    raw.NetworkSettings.IPAddress,
		Ports: make(map[string][]PortBinding),
		State: ContainerState{
			Status:   raw.State.Status,
			Running:  raw.State.Running,
			ExitCode: raw.State.ExitCode,
		},
	}

	for port, bindings := range raw.HostConfig.PortBindings {
		for _, b := range bindings {
			info.Ports[port] = append(info.Ports[port], PortBinding{
				HostIP:   b.HostIP,
				HostPort: b.HostPort,
			})
		}
	}

	return info, nil
}

func (c *DockerClient) doRequest(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	// Docker API version prefix
	apiPath := "/v1.41" + path

	req, err := http.NewRequestWithContext(ctx, method, "http://localhost"+apiPath, bodyReader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("docker API %s %s returned %d: %s", method, path, resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

func defaultAndroidImage() string {
	if img := os.Getenv("VPHONE_DOCKER_IMAGE"); img != "" {
		return img
	}
	return "budtmo/docker-android:emulator_11.0"
}
