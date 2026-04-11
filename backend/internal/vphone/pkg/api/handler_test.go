package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gaas-platform/backend/internal/vphone/pkg/cluster"
	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"
	"gaas-platform/backend/internal/vphone/pkg/scheduler"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestHandler() (*Handler, *Gateway) {
	// 创建内存存储
	deviceStore := device.NewMemoryStore()
	taskStore := scheduler.NewMemoryTaskStore()
	settingsStore := NewMemorySettingsStore()
	bus := cluster.NewMockBus()

	config := DefaultConfig()
	gateway := NewGatewayWithStores(config, nil, deviceStore, taskStore, settingsStore, bus)

	handler := NewHandler(gateway, nil)
	return handler, gateway
}

func TestCreateDevice(t *testing.T) {
	handler, _ := setupTestHandler()

	reqBody := CreateDeviceRequest{
		Name:           "Test Device",
		Model:          "Pixel 6",
		SerialNumber:   "emulator-5554",
		Resolution:     "1080x1920",
		AndroidVersion: "12",
		BoundWorkbenches: []models.WorkbenchType{
			models.WorkbenchTypeDev,
			models.WorkbenchTypeVideo,
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateDevice(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)

	var response models.Device
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotEmpty(t, response.ID)
	assert.Equal(t, reqBody.Name, response.Name)
	assert.Equal(t, reqBody.SerialNumber, response.Serial)
	assert.Equal(t, models.DeviceStatusOffline, response.Status)
}

func TestListDevices(t *testing.T) {
	handler, gateway := setupTestHandler()

	// 创建测试设备
	for i := 0; i < 3; i++ {
		device := &models.Device{
			ID:     fmt.Sprintf("dev_%d", i),
			Name:   fmt.Sprintf("Device %d", i),
			Status: models.DeviceStatusOnline,
		}
		gateway.DeviceStore.Create(nil, device)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil)
	rr := httptest.NewRecorder()

	handler.ListDevices(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response DeviceListResponse
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, 3, response.Total)
	assert.Len(t, response.Devices, 3)
}

func TestGetDevice(t *testing.T) {
	handler, gateway := setupTestHandler()

	// 创建测试设备
	testDevice := &models.Device{
		ID:   "test_dev_001",
		Name: "Test Device",
	}
	gateway.DeviceStore.Create(nil, testDevice)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/devices/test_dev_001", nil)
	rr := httptest.NewRecorder()

	// 使用 mux 路由器设置路径参数
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/devices/{id}", handler.GetDevice).Methods("GET")
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response models.Device
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "test_dev_001", response.ID)
	assert.Equal(t, "Test Device", response.Name)
}

func TestUpdateDevice(t *testing.T) {
	handler, gateway := setupTestHandler()

	// 创建测试设备
	testDevice := &models.Device{
		ID:   "test_dev_002",
		Name: "Old Name",
	}
	gateway.DeviceStore.Create(nil, testDevice)

	reqBody := UpdateDeviceRequest{
		Name: "New Name",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/devices/test_dev_002", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/devices/{id}", handler.UpdateDevice).Methods("PUT")
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response models.Device
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "New Name", response.Name)
}

func TestDeleteDevice(t *testing.T) {
	handler, gateway := setupTestHandler()

	// 创建测试设备
	testDevice := &models.Device{
		ID:   "test_dev_003",
		Name: "Device to Delete",
	}
	gateway.DeviceStore.Create(nil, testDevice)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/test_dev_003", nil)
	rr := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/devices/{id}", handler.DeleteDevice).Methods("DELETE")
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	// 验证设备已被删除
	device, _ := gateway.DeviceStore.GetByID(nil, "test_dev_003")
	assert.Nil(t, device)
}

func TestCreateTask(t *testing.T) {
	handler, gateway := setupTestHandler()

	// 创建测试设备
	testDevice := &models.Device{
		ID:     "test_dev_004",
		Name:   "Test Device",
		Status: models.DeviceStatusOnline,
	}
	gateway.DeviceStore.Create(nil, testDevice)

	reqBody := CreateTaskRequest{
		DeviceID:    "test_dev_004",
		WorkbenchID: models.WorkbenchTypeDev,
		UserID:      "user_001",
		Type:        models.TaskTypeAutoGLM,
		Instruction: "打开设置",
		Timeout:     300,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateTask(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)

	var response models.Task
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotEmpty(t, response.ID)
	assert.Equal(t, reqBody.DeviceID, response.DeviceID)
	assert.Equal(t, models.TaskStatusQueued, response.Status)
}

func TestGetUserSettings(t *testing.T) {
	handler, _ := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/user_001/settings", nil)
	rr := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/users/{userId}/settings", handler.GetUserSettings).Methods("GET")
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response models.Settings
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "user_001", response.UserID)
	assert.NotNil(t, response.Execution)
	assert.NotNil(t, response.Notification)
	assert.NotNil(t, response.Streaming)
}

func TestUpdateUserSettings(t *testing.T) {
	handler, _ := setupTestHandler()

	reqBody := UpdateUserSettingsRequest{
		Execution: &models.ExecutionSettings{
			DefaultTimeout: 600,
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/user_001/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/users/{userId}/settings", handler.UpdateUserSettings).Methods("PUT")
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response models.Settings
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, 600, response.Execution.DefaultTimeout)
}

func TestHealthCheck(t *testing.T) {
	handler, _ := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	handler.HealthCheck(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "v1.0.0", response["version"])
}
