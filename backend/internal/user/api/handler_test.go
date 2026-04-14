// Package api provides HTTP handlers for user-related operations
package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockProjectService is a mock implementation of ProjectService for testing
type MockProjectService struct {
	countByOwner          int64
	countByOwnerAndStatus int64
	statusCounts          map[string]int64
	err                   error
}

func (m *MockProjectService) CountByOwner(ctx interface{}, ownerID string) (int64, error) {
	return m.countByOwner, m.err
}

func (m *MockProjectService) CountByOwnerAndStatus(ctx interface{}, ownerID string, status string) (int64, error) {
	if m.statusCounts != nil {
		if v, ok := m.statusCounts[status]; ok {
			return v, m.err
		}
	}
	return m.countByOwnerAndStatus, m.err
}

// MockWalletService is a mock implementation of WalletService for testing
type MockWalletService struct {
	balance  float64
	currency string
	err      error
}

func (m *MockWalletService) GetBalance(ctx interface{}, userID string) (float64, string, error) {
	return m.balance, m.currency, m.err
}

func TestGetUserHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		userID         string
		mockTotal      int64
		mockApproved   int64
		mockPending    int64
		expectedStatus int
		checkResponse  func(t *testing.T, resp *UserHeaderResponse)
	}{
		{
			name:           "with authenticated user",
			userID:         "user_123",
			mockTotal:      10,
			mockApproved:   5,
			mockPending:    3,
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *UserHeaderResponse) {
				assert.Equal(t, int64(10), resp.Projects.Total)
				assert.Equal(t, int64(5), resp.Projects.ApprovedCount)
				assert.Equal(t, int64(3), resp.Projects.PendingCount)
				assert.Equal(t, "AIZC", resp.Wallet.Currency)
				assert.True(t, resp.System.GPUAvailable)
				assert.Equal(t, "running", resp.System.Runtime.Status)
			},
		},
		{
			name:           "without authentication - returns 401",
			userID:         "",
			expectedStatus: http.StatusUnauthorized,
			checkResponse: func(t *testing.T, resp *UserHeaderResponse) {
				// No response body to check for 401
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock service
			mockService := &MockProjectService{
				countByOwner:          tt.mockTotal,
				countByOwnerAndStatus: tt.mockApproved,
				statusCounts: map[string]int64{
					"approved": tt.mockApproved,
					"pending":  tt.mockPending,
				},
			}

			// Create handler
			mockWallet := &MockWalletService{balance: 100.0, currency: "AIZC"}
			handler := NewHandler(mockService, mockWallet)

			// Create router
			router := gin.New()

			// Add user ID to context if provided
			if tt.userID != "" {
				router.Use(func(c *gin.Context) {
					c.Set("userID", tt.userID)
					c.Next()
				})
			}

			v1 := router.Group("/api/v1")
			handler.RegisterRoutes(v1)

			// Create request
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/api/v1/user/header", nil)

			// Perform request
			router.ServeHTTP(w, req)

			// Check status
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Parse response
			var resp UserHeaderResponse
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err)

			// Check response
			if tt.checkResponse != nil {
				tt.checkResponse(t, &resp)
			}
		})
	}
}

func TestGetUserHeaderResponseStructure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &MockProjectService{
		countByOwner:          15,
		countByOwnerAndStatus: 8,
	}

	mockWallet := &MockWalletService{balance: 100.0, currency: "AIZC"}
	handler := NewHandler(mockService, mockWallet)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("userID", "user_123")
		c.Next()
	})
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/user/header", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp UserHeaderResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)

	// Verify all fields are present
	assert.NotNil(t, resp.Projects)
	assert.NotNil(t, resp.Wallet)
	assert.NotNil(t, resp.System)
	assert.NotNil(t, resp.System.Runtime)
	assert.NotNil(t, resp.System.Runtime.CPU)
	assert.NotNil(t, resp.System.Runtime.Memory)
	assert.NotNil(t, resp.System.Runtime.GPU)

	// Verify data types
	assert.IsType(t, int64(0), resp.Projects.Total)
	assert.IsType(t, float64(0), resp.Wallet.Balance)
	assert.IsType(t, "", resp.Wallet.Currency)
	assert.IsType(t, true, resp.System.GPUAvailable)
	assert.IsType(t, "", resp.System.Runtime.Status)
}
