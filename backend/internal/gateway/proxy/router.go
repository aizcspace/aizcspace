// Package proxy provides reverse proxy functionality for routing to microservices
package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// Service represents a microservice configuration
type Service struct {
	Name    string
	URL     *url.URL
	Prefix  string // API prefix that this service handles
}

// ProxyRouter manages reverse proxy routing to microservices
type ProxyRouter struct {
	services map[string]*Service
}

// NewProxyRouter creates a new proxy router
func NewProxyRouter() *ProxyRouter {
	return &ProxyRouter{
		services: make(map[string]*Service),
	}
}

// RegisterService registers a microservice for proxying
func (p *ProxyRouter) RegisterService(name, baseURL, prefix string) error {
	u, err := url.Parse(baseURL)
	if err != nil {
		return err
	}
	p.services[prefix] = &Service{
		Name:   name,
		URL:    u,
		Prefix: prefix,
	}
	return nil
}

// ProxyMiddleware creates a middleware that proxies requests to appropriate microservices
func (p *ProxyRouter) ProxyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		
		// Find matching service
		var target *Service
		var matchedPrefix string
		
		for prefix, svc := range p.services {
			if strings.HasPrefix(path, prefix) {
				target = svc
				matchedPrefix = prefix
				break
			}
		}
		
		if target == nil {
			// No matching service, let the next handler deal with it
			c.Next()
			return
		}
		
		// Rewrite path: remove the prefix and add the service's prefix
		newPath := strings.TrimPrefix(path, matchedPrefix)
		if !strings.HasPrefix(newPath, "/") {
			newPath = "/" + newPath
		}
		
		// Create reverse proxy
		proxy := httputil.NewSingleHostReverseProxy(target.URL)
		
		// Customize the director
		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			if originalDirector != nil {
				originalDirector(req)
			}
			req.URL = target.URL
			req.URL.Path = newPath
			req.Host = target.URL.Host
			
			// Forward auth headers
			if auth := c.GetHeader("Authorization"); auth != "" {
				req.Header.Set("Authorization", auth)
			}
		}
		
		// Error handler
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			w.WriteHeader(http.StatusBadGateway)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"error":"proxy_error","message":%q,"service":%q}`, err.Error(), target.Name)
		}
		
		// Proxy the request
		proxy.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

// DefaultServices returns a proxy router with default GAAS Platform microservices
func DefaultServices() (*ProxyRouter, error) {
	pr := NewProxyRouter()
	
	// Register microservices (adjust URLs based on environment)
	// In production, these should point to K8S service URLs
	baseURL := getEnv("MICROSERVICE_BASE_URL", "http://localhost")
	
	// Project Service
	pr.RegisterService("project-svc", baseURL+":8081", "/api/v2/projects")
	
	// User Service
	pr.RegisterService("user-svc", baseURL+":8082", "/api/v1/user")
	
	// Billing Service
	pr.RegisterService("billing-svc", baseURL+":8083", "/api/v1/billing")
	
	// Marketplace Service
	pr.RegisterService("marketplace-svc", baseURL+":8084", "/api/v1/marketplace")
	
	// Knowledge Service
	pr.RegisterService("knowledge-svc", baseURL+":8085", "/api/v1/knowledge")
	
	// Workflow Service
	pr.RegisterService("workflow-svc", baseURL+":8086", "/api/v1/workflows")
	
	// Miner Service
	pr.RegisterService("miner-svc", baseURL+":8087", "/api/v1/miners")
	
	// Token Service
	pr.RegisterService("token-svc", baseURL+":8088", "/api/v1/tokens")
	
	// Admin Service
	pr.RegisterService("admin-svc", baseURL+":8089", "/api/v1/admin")
	
	return pr, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
