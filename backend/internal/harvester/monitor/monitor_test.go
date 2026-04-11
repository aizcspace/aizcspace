// Package monitor provides resource monitoring for the harvester module
package monitor

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/harvester/types"
)

func TestInMemoryMetricsStore(t *testing.T) {
	store := NewInMemoryMetricsStore()
	ctx := context.Background()

	t.Run("Store", func(t *testing.T) {
		metrics := &VMMetrics{
			VMID:        "vm-1",
			Timestamp:   time.Now(),
			CPUUsage:    25.5,
			MemoryUsage: 40.0,
			MemoryUsed:  2147483648,
			MemoryTotal: 4294967296,
		}

		err := store.Store(ctx, metrics)
		if err != nil {
			t.Errorf("failed to store metrics: %v", err)
		}
	})

	t.Run("GetLatest", func(t *testing.T) {
		// Store multiple metrics
		now := time.Now()
		for i := 0; i < 5; i++ {
			metrics := &VMMetrics{
				VMID:      "vm-latest",
				Timestamp: now.Add(time.Duration(i) * time.Minute),
				CPUUsage:  float64(i * 10),
			}
			store.Store(ctx, metrics)
		}

		latest, err := store.GetLatest(ctx, "vm-latest")
		if err != nil {
			t.Errorf("failed to get latest metrics: %v", err)
		}

		if latest == nil {
			t.Fatal("expected metrics, got nil")
		}

		if latest.CPUUsage != 40.0 {
			t.Errorf("expected CPU usage 40.0, got %f", latest.CPUUsage)
		}
	})

	t.Run("GetHistory", func(t *testing.T) {
		// Clear store and add new metrics
		store = NewInMemoryMetricsStore()
		now := time.Now()

		for i := 0; i < 10; i++ {
			metrics := &VMMetrics{
				VMID:      "vm-history",
				Timestamp: now.Add(time.Duration(i) * time.Minute),
				CPUUsage:  float64(i * 5),
			}
			store.Store(ctx, metrics)
		}

		start := now.Add(2 * time.Minute)
		end := now.Add(7 * time.Minute)

		history, err := store.GetHistory(ctx, "vm-history", start, end)
		if err != nil {
			t.Errorf("failed to get history: %v", err)
		}

		// Should get 5 metrics (indices 2-6)
		if len(history) != 5 {
			t.Errorf("expected 5 metrics, got %d", len(history))
		}
	})
}

func TestCPUMonitor(t *testing.T) {
	store := NewInMemoryMetricsStore()
	monitor := NewCPUMonitor(store, nil)
	ctx := context.Background()

	t.Run("GetCPUUsage", func(t *testing.T) {
		// Store metrics
		metrics := &VMMetrics{
			VMID:      "vm-cpu",
			Timestamp: time.Now(),
			CPUUsage:  35.5,
		}
		store.Store(ctx, metrics)

		usage, err := monitor.GetCPUUsage(ctx, "vm-cpu")
		if err != nil {
			t.Errorf("failed to get CPU usage: %v", err)
		}

		if usage != 35.5 {
			t.Errorf("expected CPU usage 35.5, got %f", usage)
		}
	})

	t.Run("GetCPUHistory", func(t *testing.T) {
		// Store multiple metrics
		now := time.Now()
		for i := 0; i < 10; i++ {
			metrics := &VMMetrics{
				VMID:      "vm-cpu-history",
				Timestamp: now.Add(time.Duration(i) * time.Minute),
				CPUUsage:  float64(i * 5),
				CPUTime:   int64(i * 1000000000),
			}
			store.Store(ctx, metrics)
		}

		history, err := monitor.GetCPUHistory(ctx, "vm-cpu-history", 30*time.Minute)
		if err != nil {
			t.Errorf("failed to get CPU history: %v", err)
		}

		if len(history) != 10 {
			t.Errorf("expected 10 history points, got %d", len(history))
		}
	})
}

func TestMemoryMonitor(t *testing.T) {
	store := NewInMemoryMetricsStore()
	monitor := NewMemoryMonitor(store, nil)
	ctx := context.Background()

	t.Run("GetMemoryUsage", func(t *testing.T) {
		metrics := &VMMetrics{
			VMID:        "vm-mem",
			Timestamp:   time.Now(),
			MemoryUsage: 45.0,
			MemoryUsed:  2147483648,
			MemoryTotal: 4294967296,
		}
		store.Store(ctx, metrics)

		usage, err := monitor.GetMemoryUsage(ctx, "vm-mem")
		if err != nil {
			t.Errorf("failed to get memory usage: %v", err)
		}

		if usage.Usage != 45.0 {
			t.Errorf("expected memory usage 45.0, got %f", usage.Usage)
		}

		if usage.Used != 2147483648 {
			t.Errorf("expected memory used 2147483648, got %d", usage.Used)
		}
	})
}

func TestDiskMonitor(t *testing.T) {
	store := NewInMemoryMetricsStore()
	monitor := NewDiskMonitor(store, nil)
	ctx := context.Background()

	t.Run("GetDiskIO", func(t *testing.T) {
		metrics := &VMMetrics{
			VMID:           "vm-disk",
			Timestamp:      time.Now(),
			DiskReadBytes:  10485760,
			DiskWriteBytes: 5242880,
			DiskReadIOPS:   100,
			DiskWriteIOPS:  50,
			DiskUsage:      60.0,
		}
		store.Store(ctx, metrics)

		io, err := monitor.GetDiskIO(ctx, "vm-disk")
		if err != nil {
			t.Errorf("failed to get disk I/O: %v", err)
		}

		if io.ReadBytes != 10485760 {
			t.Errorf("expected read bytes 10485760, got %d", io.ReadBytes)
		}

		if io.WriteIOPS != 50 {
			t.Errorf("expected write IOPS 50, got %d", io.WriteIOPS)
		}
	})
}

func TestNetworkMonitor(t *testing.T) {
	store := NewInMemoryMetricsStore()
	monitor := NewNetworkMonitor(store, nil)
	ctx := context.Background()

	t.Run("GetNetworkTraffic", func(t *testing.T) {
		metrics := &VMMetrics{
			VMID:             "vm-net",
			Timestamp:        time.Now(),
			NetworkRxBytes:   1048576,
			NetworkTxBytes:   2097152,
			NetworkRxPackets: 1000,
			NetworkTxPackets: 2000,
			NetworkRxErrors:  0,
			NetworkTxErrors:  1,
		}
		store.Store(ctx, metrics)

		traffic, err := monitor.GetNetworkTraffic(ctx, "vm-net")
		if err != nil {
			t.Errorf("failed to get network traffic: %v", err)
		}

		if traffic.RxBytes != 1048576 {
			t.Errorf("expected RX bytes 1048576, got %d", traffic.RxBytes)
		}

		if traffic.TxPackets != 2000 {
			t.Errorf("expected TX packets 2000, got %d", traffic.TxPackets)
		}

		if traffic.TxErrors != 1 {
			t.Errorf("expected TX errors 1, got %d", traffic.TxErrors)
		}
	})
}

func TestResourceMonitor(t *testing.T) {
	store := NewInMemoryMetricsStore()
	monitor := NewResourceMonitor(store, nil)
	ctx := context.Background()

	t.Run("GetVMStats", func(t *testing.T) {
		// Store comprehensive metrics
		metrics := &VMMetrics{
			VMID:             "vm-stats",
			Timestamp:        time.Now(),
			CPUUsage:         30.0,
			MemoryUsage:      50.0,
			MemoryUsed:       2147483648,
			MemoryTotal:      4294967296,
			DiskReadBytes:    10485760,
			DiskWriteBytes:   5242880,
			NetworkRxBytes:   1048576,
			NetworkTxBytes:   2097152,
		}
		store.Store(ctx, metrics)

		stats, err := monitor.GetVMStats(ctx, "vm-stats")
		if err != nil {
			t.Errorf("failed to get VM stats: %v", err)
		}

		if stats == nil {
			t.Fatal("expected stats, got nil")
		}

		if stats.CPU != 30.0 {
			t.Errorf("expected CPU 30.0, got %f", stats.CPU)
		}

		if stats.Memory.Usage != 50.0 {
			t.Errorf("expected memory usage 50.0, got %f", stats.Memory.Usage)
		}

		if stats.Disk.ReadBytes != 10485760 {
			t.Errorf("expected disk read bytes 10485760, got %d", stats.Disk.ReadBytes)
		}

		if stats.Network.RxBytes != 1048576 {
			t.Errorf("expected network RX bytes 1048576, got %d", stats.Network.RxBytes)
		}
	})
}

func TestVMStatusMethods(t *testing.T) {
	t.Run("IsRunning", func(t *testing.T) {
		vm := &types.VM{Status: types.VMStatusRunning}
		if !vm.IsRunning() {
			t.Error("expected VM to be running")
		}

		vm.Status = types.VMStatusStopped
		if vm.IsRunning() {
			t.Error("expected VM not to be running")
		}
	})

	t.Run("IsStopped", func(t *testing.T) {
		vm := &types.VM{Status: types.VMStatusStopped}
		if !vm.IsStopped() {
			t.Error("expected VM to be stopped")
		}

		vm.Status = types.VMStatusRunning
		if vm.IsStopped() {
			t.Error("expected VM not to be stopped")
		}
	})

	t.Run("CanStart", func(t *testing.T) {
		tests := []struct {
			status types.VMStatus
			can    bool
		}{
			{types.VMStatusRunning, false},
			{types.VMStatusStopped, true},
			{types.VMStatusPaused, true},
			{types.VMStatusPending, false},
		}

		for _, test := range tests {
			vm := &types.VM{Status: test.status}
			if vm.CanStart() != test.can {
				t.Errorf("CanStart() for status %s: expected %v, got %v", test.status, test.can, vm.CanStart())
			}
		}
	})

	t.Run("CanStop", func(t *testing.T) {
		tests := []struct {
			status types.VMStatus
			can    bool
		}{
			{types.VMStatusRunning, true},
			{types.VMStatusStopped, false},
			{types.VMStatusPaused, false},
			{types.VMStatusPending, false},
		}

		for _, test := range tests {
			vm := &types.VM{Status: test.status}
			if vm.CanStop() != test.can {
				t.Errorf("CanStop() for status %s: expected %v, got %v", test.status, test.can, vm.CanStop())
			}
		}
	})
}

func TestVolumeStatusMethods(t *testing.T) {
	t.Run("IsAttached", func(t *testing.T) {
		volume := &types.Volume{
			Status: types.VolumeStatusAttached,
			VMID:   "vm-1",
		}
		if !volume.IsAttached() {
			t.Error("expected volume to be attached")
		}

		volume.Status = types.VolumeStatusActive
		if volume.IsAttached() {
			t.Error("expected volume not to be attached")
		}
	})

	t.Run("CanAttach", func(t *testing.T) {
		volume := &types.Volume{
			Status: types.VolumeStatusActive,
			VMID:   "",
		}
		if !volume.CanAttach() {
			t.Error("expected volume can be attached")
		}

		volume.VMID = "vm-1"
		if volume.CanAttach() {
			t.Error("expected volume cannot be attached")
		}
	})

	t.Run("CanDetach", func(t *testing.T) {
		volume := &types.Volume{
			Status: types.VolumeStatusAttached,
			VMID:   "vm-1",
		}
		if !volume.CanDetach() {
			t.Error("expected volume can be detached")
		}

		volume.Status = types.VolumeStatusActive
		if volume.CanDetach() {
			t.Error("expected volume cannot be detached")
		}
	})
}
