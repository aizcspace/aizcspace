// Package monitor provides resource monitoring for the harvester module
package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/repository"
)

// MetricsCollector collects resource metrics from VMs
type MetricsCollector struct {
	vmRepo    repository.VMRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
	interval  time.Duration
	stopCh    chan struct{}
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(vmRepo repository.VMRepository, k8sClient *client.K8sClient, logger *slog.Logger) *MetricsCollector {
	if logger == nil {
		logger = slog.Default()
	}
	return &MetricsCollector{
		vmRepo:    vmRepo,
		k8sClient: k8sClient,
		logger:    logger,
		interval:  30 * time.Second,
		stopCh:    make(chan struct{}),
	}
}

// SetInterval sets the collection interval
func (c *MetricsCollector) SetInterval(interval time.Duration) {
	c.interval = interval
}

// Start starts the metrics collection loop
func (c *MetricsCollector) Start(ctx context.Context) {
	c.logger.Info("starting metrics collector", "interval", c.interval)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("stopping metrics collector")
			return
		case <-c.stopCh:
			c.logger.Info("stopping metrics collector")
			return
		case <-ticker.C:
			if err := c.collectAllMetrics(ctx); err != nil {
				c.logger.Error("failed to collect metrics", "error", err)
			}
		}
	}
}

// Stop stops the metrics collection loop
func (c *MetricsCollector) Stop() {
	close(c.stopCh)
}

// collectAllMetrics collects metrics from all running VMs
func (c *MetricsCollector) collectAllMetrics(ctx context.Context) error {
	// Get all running VMs
	vms, _, err := c.vmRepo.ListByStatus(ctx, "running", 0, 1000)
	if err != nil {
		return fmt.Errorf("failed to list running VMs: %w", err)
	}

	for _, vm := range vms {
		if err := c.collectVMMetrics(ctx, vm.ID); err != nil {
			c.logger.Error("failed to collect VM metrics", "vm", vm.ID, "error", err)
		}
	}

	return nil
}

// collectVMMetrics collects metrics for a single VM
func (c *MetricsCollector) collectVMMetrics(ctx context.Context, vmID string) error {
	// Get metrics from K8s/KubeVirt
	metrics, err := c.k8sClient.GetVMMetrics(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM metrics: %w", err)
	}

	// Store metrics
	// In production, this would store to time-series database
	c.logger.Debug("collected VM metrics",
		"vm", vmID,
		"cpu_usage", metrics.CPUUsage,
		"memory_usage", metrics.MemoryUsage,
	)

	return nil
}

// VMMetrics represents VM resource metrics
type VMMetrics struct {
	VMID        string    `json:"vm_id"`
	Timestamp   time.Time `json:"timestamp"`

	// CPU metrics
	CPUUsage    float64   `json:"cpu_usage"`    // Percentage (0-100)
	CPUTime     int64     `json:"cpu_time"`     // Nanoseconds
	CPUCount    int       `json:"cpu_count"`

	// Memory metrics
	MemoryUsage float64   `json:"memory_usage"` // Percentage (0-100)
	MemoryUsed  int64     `json:"memory_used"`  // Bytes
	MemoryTotal int64     `json:"memory_total"` // Bytes

	// Disk metrics
	DiskReadBytes  int64  `json:"disk_read_bytes"`
	DiskWriteBytes int64  `json:"disk_write_bytes"`
	DiskReadIOPS   int64  `json:"disk_read_iops"`
	DiskWriteIOPS  int64  `json:"disk_write_iops"`
	DiskUsage      float64 `json:"disk_usage"` // Percentage

	// Network metrics
	NetworkRxBytes    int64 `json:"network_rx_bytes"`
	NetworkTxBytes    int64 `json:"network_tx_bytes"`
	NetworkRxPackets  int64 `json:"network_rx_packets"`
	NetworkTxPackets  int64 `json:"network_tx_packets"`
	NetworkRxErrors   int64 `json:"network_rx_errors"`
	NetworkTxErrors   int64 `json:"network_tx_errors"`
	NetworkRxDropped  int64 `json:"network_rx_dropped"`
	NetworkTxDropped  int64 `json:"network_tx_dropped"`
}

// MetricsStore stores VM metrics
type MetricsStore interface {
	Store(ctx context.Context, metrics *VMMetrics) error
	GetLatest(ctx context.Context, vmID string) (*VMMetrics, error)
	GetHistory(ctx context.Context, vmID string, start, end time.Time) ([]*VMMetrics, error)
}

// InMemoryMetricsStore is an in-memory implementation of MetricsStore
type InMemoryMetricsStore struct {
	data map[string][]*VMMetrics
}

// NewInMemoryMetricsStore creates a new in-memory metrics store
func NewInMemoryMetricsStore() *InMemoryMetricsStore {
	return &InMemoryMetricsStore{
		data: make(map[string][]*VMMetrics),
	}
}

// Store stores metrics
func (s *InMemoryMetricsStore) Store(ctx context.Context, metrics *VMMetrics) error {
	s.data[metrics.VMID] = append(s.data[metrics.VMID], metrics)

	// Keep only last 1000 entries per VM
	if len(s.data[metrics.VMID]) > 1000 {
		s.data[metrics.VMID] = s.data[metrics.VMID][len(s.data[metrics.VMID])-1000:]
	}

	return nil
}

// GetLatest gets the latest metrics for a VM
func (s *InMemoryMetricsStore) GetLatest(ctx context.Context, vmID string) (*VMMetrics, error) {
	metrics, ok := s.data[vmID]
	if !ok || len(metrics) == 0 {
		return nil, fmt.Errorf("no metrics found for VM %s", vmID)
	}

	return metrics[len(metrics)-1], nil
}

// GetHistory gets historical metrics for a VM
func (s *InMemoryMetricsStore) GetHistory(ctx context.Context, vmID string, start, end time.Time) ([]*VMMetrics, error) {
	metrics, ok := s.data[vmID]
	if !ok {
		return nil, nil
	}

	var result []*VMMetrics
	for _, m := range metrics {
		if !m.Timestamp.Before(start) && m.Timestamp.Before(end) {
			result = append(result, m)
		}
	}

	return result, nil
}

// CPUMonitor provides CPU monitoring
type CPUMonitor struct {
	store  MetricsStore
	logger *slog.Logger
}

// NewCPUMonitor creates a new CPU monitor
func NewCPUMonitor(store MetricsStore, logger *slog.Logger) *CPUMonitor {
	if logger == nil {
		logger = slog.Default()
	}
	return &CPUMonitor{
		store:  store,
		logger: logger,
	}
}

// GetCPUUsage gets CPU usage for a VM
func (m *CPUMonitor) GetCPUUsage(ctx context.Context, vmID string) (float64, error) {
	metrics, err := m.store.GetLatest(ctx, vmID)
	if err != nil {
		return 0, err
	}

	return metrics.CPUUsage, nil
}

// GetCPUHistory gets CPU usage history for a VM
func (m *CPUMonitor) GetCPUHistory(ctx context.Context, vmID string, duration time.Duration) ([]*CPUMetricPoint, error) {
	end := time.Now()
	if latest, err := m.store.GetLatest(ctx, vmID); err == nil {
		end = latest.Timestamp.Add(time.Millisecond)
	}
	start := end.Add(-duration)

	metrics, err := m.store.GetHistory(ctx, vmID, start, end)
	if err != nil {
		return nil, err
	}

	var result []*CPUMetricPoint
	for _, m := range metrics {
		result = append(result, &CPUMetricPoint{
			Timestamp: m.Timestamp,
			Usage:     m.CPUUsage,
			Time:      m.CPUTime,
		})
	}

	return result, nil
}

// CPUMetricPoint represents a CPU metric data point
type CPUMetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Usage     float64   `json:"usage"`
	Time      int64     `json:"time"`
}

// MemoryMonitor provides memory monitoring
type MemoryMonitor struct {
	store  MetricsStore
	logger *slog.Logger
}

// NewMemoryMonitor creates a new memory monitor
func NewMemoryMonitor(store MetricsStore, logger *slog.Logger) *MemoryMonitor {
	if logger == nil {
		logger = slog.Default()
	}
	return &MemoryMonitor{
		store:  store,
		logger: logger,
	}
}

// GetMemoryUsage gets memory usage for a VM
func (m *MemoryMonitor) GetMemoryUsage(ctx context.Context, vmID string) (*MemoryUsage, error) {
	metrics, err := m.store.GetLatest(ctx, vmID)
	if err != nil {
		return nil, err
	}

	return &MemoryUsage{
		Used:  metrics.MemoryUsed,
		Total: metrics.MemoryTotal,
		Usage: metrics.MemoryUsage,
	}, nil
}

// GetMemoryHistory gets memory usage history for a VM
func (m *MemoryMonitor) GetMemoryHistory(ctx context.Context, vmID string, duration time.Duration) ([]*MemoryMetricPoint, error) {
	end := time.Now()
	if latest, err := m.store.GetLatest(ctx, vmID); err == nil {
		end = latest.Timestamp.Add(time.Millisecond)
	}
	start := end.Add(-duration)

	metrics, err := m.store.GetHistory(ctx, vmID, start, end)
	if err != nil {
		return nil, err
	}

	var result []*MemoryMetricPoint
	for _, m := range metrics {
		result = append(result, &MemoryMetricPoint{
			Timestamp: m.Timestamp,
			Used:      m.MemoryUsed,
			Total:     m.MemoryTotal,
			Usage:     m.MemoryUsage,
		})
	}

	return result, nil
}

// MemoryUsage represents memory usage
type MemoryUsage struct {
	Used  int64   `json:"used"`
	Total int64   `json:"total"`
	Usage float64 `json:"usage"`
}

// MemoryMetricPoint represents a memory metric data point
type MemoryMetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Used      int64     `json:"used"`
	Total     int64     `json:"total"`
	Usage     float64   `json:"usage"`
}

// DiskMonitor provides disk I/O monitoring
type DiskMonitor struct {
	store  MetricsStore
	logger *slog.Logger
}

// NewDiskMonitor creates a new disk monitor
func NewDiskMonitor(store MetricsStore, logger *slog.Logger) *DiskMonitor {
	if logger == nil {
		logger = slog.Default()
	}
	return &DiskMonitor{
		store:  store,
		logger: logger,
	}
}

// GetDiskIO gets disk I/O metrics for a VM
func (m *DiskMonitor) GetDiskIO(ctx context.Context, vmID string) (*DiskIO, error) {
	metrics, err := m.store.GetLatest(ctx, vmID)
	if err != nil {
		return nil, err
	}

	return &DiskIO{
		ReadBytes:  metrics.DiskReadBytes,
		WriteBytes: metrics.DiskWriteBytes,
		ReadIOPS:   metrics.DiskReadIOPS,
		WriteIOPS:  metrics.DiskWriteIOPS,
		Usage:      metrics.DiskUsage,
	}, nil
}

// GetDiskIOHistory gets disk I/O history for a VM
func (m *DiskMonitor) GetDiskIOHistory(ctx context.Context, vmID string, duration time.Duration) ([]*DiskIOMetricPoint, error) {
	end := time.Now()
	if latest, err := m.store.GetLatest(ctx, vmID); err == nil {
		end = latest.Timestamp.Add(time.Millisecond)
	}
	start := end.Add(-duration)

	metrics, err := m.store.GetHistory(ctx, vmID, start, end)
	if err != nil {
		return nil, err
	}

	var result []*DiskIOMetricPoint
	for _, m := range metrics {
		result = append(result, &DiskIOMetricPoint{
			Timestamp:  m.Timestamp,
			ReadBytes:  m.DiskReadBytes,
			WriteBytes: m.DiskWriteBytes,
			ReadIOPS:   m.DiskReadIOPS,
			WriteIOPS:  m.DiskWriteIOPS,
		})
	}

	return result, nil
}

// DiskIO represents disk I/O metrics
type DiskIO struct {
	ReadBytes  int64   `json:"read_bytes"`
	WriteBytes int64   `json:"write_bytes"`
	ReadIOPS   int64   `json:"read_iops"`
	WriteIOPS  int64   `json:"write_iops"`
	Usage      float64 `json:"usage"`
}

// DiskIOMetricPoint represents a disk I/O metric data point
type DiskIOMetricPoint struct {
	Timestamp  time.Time `json:"timestamp"`
	ReadBytes  int64     `json:"read_bytes"`
	WriteBytes int64     `json:"write_bytes"`
	ReadIOPS   int64     `json:"read_iops"`
	WriteIOPS  int64     `json:"write_iops"`
}

// NetworkMonitor provides network traffic monitoring
type NetworkMonitor struct {
	store  MetricsStore
	logger *slog.Logger
}

// NewNetworkMonitor creates a new network monitor
func NewNetworkMonitor(store MetricsStore, logger *slog.Logger) *NetworkMonitor {
	if logger == nil {
		logger = slog.Default()
	}
	return &NetworkMonitor{
		store:  store,
		logger: logger,
	}
}

// GetNetworkTraffic gets network traffic metrics for a VM
func (m *NetworkMonitor) GetNetworkTraffic(ctx context.Context, vmID string) (*NetworkTraffic, error) {
	metrics, err := m.store.GetLatest(ctx, vmID)
	if err != nil {
		return nil, err
	}

	return &NetworkTraffic{
		RxBytes:   metrics.NetworkRxBytes,
		TxBytes:   metrics.NetworkTxBytes,
		RxPackets: metrics.NetworkRxPackets,
		TxPackets: metrics.NetworkTxPackets,
		RxErrors:  metrics.NetworkRxErrors,
		TxErrors:  metrics.NetworkTxErrors,
		RxDropped: metrics.NetworkRxDropped,
		TxDropped: metrics.NetworkTxDropped,
	}, nil
}

// GetNetworkTrafficHistory gets network traffic history for a VM
func (m *NetworkMonitor) GetNetworkTrafficHistory(ctx context.Context, vmID string, duration time.Duration) ([]*NetworkTrafficPoint, error) {
	end := time.Now()
	if latest, err := m.store.GetLatest(ctx, vmID); err == nil {
		end = latest.Timestamp.Add(time.Millisecond)
	}
	start := end.Add(-duration)

	metrics, err := m.store.GetHistory(ctx, vmID, start, end)
	if err != nil {
		return nil, err
	}

	var result []*NetworkTrafficPoint
	for _, m := range metrics {
		result = append(result, &NetworkTrafficPoint{
			Timestamp: m.Timestamp,
			RxBytes:   m.NetworkRxBytes,
			TxBytes:   m.NetworkTxBytes,
			RxPackets: m.NetworkRxPackets,
			TxPackets: m.NetworkTxPackets,
		})
	}

	return result, nil
}

// NetworkTraffic represents network traffic metrics
type NetworkTraffic struct {
	RxBytes   int64 `json:"rx_bytes"`
	TxBytes   int64 `json:"tx_bytes"`
	RxPackets int64 `json:"rx_packets"`
	TxPackets int64 `json:"tx_packets"`
	RxErrors  int64 `json:"rx_errors"`
	TxErrors  int64 `json:"tx_errors"`
	RxDropped int64 `json:"rx_dropped"`
	TxDropped int64 `json:"tx_dropped"`
}

// NetworkTrafficPoint represents a network traffic data point
type NetworkTrafficPoint struct {
	Timestamp time.Time `json:"timestamp"`
	RxBytes   int64     `json:"rx_bytes"`
	TxBytes   int64     `json:"tx_bytes"`
	RxPackets int64     `json:"rx_packets"`
	TxPackets int64     `json:"tx_packets"`
}

// ResourceMonitor combines all resource monitors
type ResourceMonitor struct {
	CPU     *CPUMonitor
	Memory  *MemoryMonitor
	Disk    *DiskMonitor
	Network *NetworkMonitor
	Store   MetricsStore
}

// NewResourceMonitor creates a new combined resource monitor
func NewResourceMonitor(store MetricsStore, logger *slog.Logger) *ResourceMonitor {
	return &ResourceMonitor{
		CPU:     NewCPUMonitor(store, logger),
		Memory:  NewMemoryMonitor(store, logger),
		Disk:    NewDiskMonitor(store, logger),
		Network: NewNetworkMonitor(store, logger),
		Store:   store,
	}
}

// GetVMStats gets all stats for a VM
func (m *ResourceMonitor) GetVMStats(ctx context.Context, vmID string) (*VMStats, error) {
	cpuUsage, err := m.CPU.GetCPUUsage(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU usage: %w", err)
	}

	memUsage, err := m.Memory.GetMemoryUsage(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get memory usage: %w", err)
	}

	diskIO, err := m.Disk.GetDiskIO(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get disk I/O: %w", err)
	}

	networkTraffic, err := m.Network.GetNetworkTraffic(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get network traffic: %w", err)
	}

	return &VMStats{
		VMID:    vmID,
		CPU:     cpuUsage,
		Memory:  memUsage,
		Disk:    diskIO,
		Network: networkTraffic,
	}, nil
}

// VMStats represents all VM statistics
type VMStats struct {
	VMID    string           `json:"vm_id"`
	CPU     float64          `json:"cpu"`
	Memory  *MemoryUsage     `json:"memory"`
	Disk    *DiskIO          `json:"disk"`
	Network *NetworkTraffic  `json:"network"`
}
