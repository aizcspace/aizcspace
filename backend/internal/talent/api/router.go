// Package api provides HTTP routing for the talent module
package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter sets up all talent module routes
func SetupRouter(db *gorm.DB) *gin.RouterGroup {
	handler := NewHandler(db)
	router := gin.Default().Group("/api/v1/talent")
	handler.RegisterRoutes(router)
	return router
}
