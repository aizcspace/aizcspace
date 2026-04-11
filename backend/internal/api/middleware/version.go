package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// VersionMiddleware API 版本控制中间件
func VersionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 或 URL 参数获取版本
		version := c.GetHeader("X-API-Version")
		if version == "" {
			version = c.Query("api_version")
		}
		if version == "" {
			// 从 URL 路径提取版本，如 /api/v1/users
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api/v") {
				parts := strings.Split(path, "/")
				if len(parts) >= 3 && strings.HasPrefix(parts[2], "v") {
					version = parts[2]
				}
			}
		}

		// 默认版本
		if version == "" {
			version = "v1"
		}

		// 设置版本到上下文
		c.Set("api_version", version)

		c.Next()
	}
}

// RequireVersion 要求特定版本
func RequireVersion(versions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.GetString("api_version")

		for _, v := range versions {
			if v == version {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusNotAcceptable, gin.H{
			"code":    406,
			"message": "API version not supported",
			"data": gin.H{
				"requested_version":  version,
				"supported_versions": versions,
			},
		})
		c.Abort()
	}
}
