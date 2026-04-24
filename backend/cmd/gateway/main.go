// GAAS Platform API Gateway Service
//
// 路由规范（统一两套，不再有历史兼容前缀）：
//
//	外部请求（前端通过 https://gateway.aizcspace.com 调用）：
//	  /v1/*  → 重写为 /api/v1/*  → 代理到对应微服务
//	  /v2/*  → 重写为 /api/v2/*  → 代理到对应微服务
//
//	内部/直接调用（开发工具、内网服务间调用）：
//	  /api/v1/* → 直接代理到对应微服务
//	  /api/v2/* → 直接代理到对应微服务
package main

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/gateway/bifrost"
)

// serviceProxy 创建到后端微服务的反向代理处理器（路径不变）
func serviceProxy(targetBase string) gin.HandlerFunc {
	target, err := url.Parse(targetBase)
	if err != nil {
		log.Fatalf("invalid proxy target %s: %v", targetBase, err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		slog.Error("proxy error", "target", targetBase, "path", r.URL.Path, "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error":"upstream service unavailable","service":"%s"}`, targetBase)
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		resp.Header.Del("Access-Control-Allow-Credentials")
		resp.Header.Del("Access-Control-Max-Age")
		return nil
	}
	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

// serviceProxyRewrite 代理请求时将路径中的 fromPrefix 替换为 toPrefix
// 例如：/v1/auth/login → /api/v1/auth/login（fromPrefix="/v1", toPrefix="/api/v1"）
func serviceProxyRewrite(targetBase, fromPrefix, toPrefix string) gin.HandlerFunc {
	target, err := url.Parse(targetBase)
	if err != nil {
		log.Fatalf("invalid proxy target %s: %v", targetBase, err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		slog.Error("proxy error", "target", targetBase, "path", r.URL.Path, "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error":"upstream service unavailable","service":"%s"}`, targetBase)
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		resp.Header.Del("Access-Control-Allow-Credentials")
		resp.Header.Del("Access-Control-Max-Age")
		return nil
	}
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		if strings.HasPrefix(req.URL.Path, fromPrefix) {
			req.URL.Path = toPrefix + req.URL.Path[len(fromPrefix):]
		}
		req.Host = target.Host
	}
	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

// keycloakProxy 将请求直接转发给 Keycloak
func keycloakProxy(keycloakURL string) gin.HandlerFunc {
	target, err := url.Parse(keycloakURL)
	if err != nil {
		log.Fatalf("invalid keycloak url %s: %v", keycloakURL, err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	return func(c *gin.Context) {
		suffix := c.Param("suffix")
		targetURL := keycloakURL + suffix
		if c.Request.URL.RawQuery != "" {
			targetURL += "?" + c.Request.URL.RawQuery
		}

		req, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, targetURL, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		for k, vv := range c.Request.Header {
			if strings.ToLower(k) == "host" {
				continue
			}
			for _, v := range vv {
				req.Header.Add(k, v)
			}
		}
		req.Header.Set("X-Forwarded-Host", c.Request.Host)
		req.Header.Set("X-Forwarded-Proto", "https")
		_ = target

		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "keycloak unreachable"})
			return
		}
		defer resp.Body.Close()

		for k, vv := range resp.Header {
			for _, v := range vv {
				c.Writer.Header().Add(k, v)
			}
		}
		c.Writer.WriteHeader(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
	}
}

// registerV1Routes 注册 v1 路由到指定的 RouterGroup
// 用于同时挂载到 /api/v1（内部直接调用）和 /v1（外部通过 gateway domain 调用）
func registerV1Routes(g *gin.RouterGroup, userSvcURL, tokenSvcURL, minerSvcURL, marketplaceSvcURL, modelmarketSvcURL, workflowSvcURL, vphoneSvcURL, keycloakURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL string) {
	// ── 认证路由 (/auth/*) → user-svc ─────────────────────────────────────
	auth := g.Group("/auth")
	{
		// 使用 Any 方法支持所有 HTTP 方法（包括 CORS OPTIONS 预检）
		auth.Any("/login",                serviceProxy(userSvcURL))
		auth.Any("/register",             serviceProxy(userSvcURL))
		auth.Any("/refresh",              serviceProxy(userSvcURL))
		auth.Any("/logout",               serviceProxy(userSvcURL))
		auth.Any("/me",                   serviceProxy(userSvcURL))
		auth.Any("/sync-user",            serviceProxy(userSvcURL))
		auth.Any("/check-password-setup", serviceProxy(userSvcURL))
		auth.Any("/setup-password",       serviceProxy(userSvcURL))

		// 钱包登录 (MetaMask / Aptos)
		auth.Any("/wallet/nonce",         serviceProxy(userSvcURL))
		auth.Any("/wallet/login",         serviceProxy(userSvcURL))
		auth.Any("/wallet/link",          serviceProxy(userSvcURL))
		auth.Any("/wallet/unlink",        serviceProxy(userSvcURL))
		auth.Any("/wallet/create-user",   serviceProxy(userSvcURL))

		// Keycloak OIDC 直通
		auth.Any("/keycloak/*suffix", keycloakProxy(keycloakURL))
	}

	// ── 用户服务路由 → user-svc ────────────────────────────────────────────
	g.Any("/user",         serviceProxy(userSvcURL))
	g.Any("/user/*path",   serviceProxy(userSvcURL))
	g.Any("/users",        serviceProxy(userSvcURL))
	g.Any("/users/*path",  serviceProxy(userSvcURL))
	g.Any("/profile",      serviceProxy(userSvcURL))
	g.Any("/profile/*path", serviceProxy(userSvcURL))
	g.Any("/admin",        serviceProxy(userSvcURL))
	g.Any("/admin/*path",  serviceProxy(userSvcURL))
	g.Any("/agents",       serviceProxy(userSvcURL))
	g.Any("/agents/*path", serviceProxy(userSvcURL))
	g.Any("/agent",        serviceProxy(userSvcURL))
	g.Any("/agent/*path",  serviceProxy(userSvcURL))

	// ── 代币/钱包服务路由 → token-svc ─────────────────────────────────────
	g.Any("/tokens",       serviceProxy(tokenSvcURL))
	g.Any("/tokens/*path", serviceProxy(tokenSvcURL))
	g.Any("/wallet",       serviceProxy(tokenSvcURL))
	g.Any("/wallet/*path", serviceProxy(tokenSvcURL))
	g.Any("/aizc",         serviceProxy(tokenSvcURL))
	g.Any("/aizc/*path",   serviceProxy(tokenSvcURL))
	g.Any("/stake",        serviceProxy(tokenSvcURL))
	g.Any("/stake/*path",  serviceProxy(tokenSvcURL))

	// ── 矿工服务路由 → miner-svc ──────────────────────────────────────────
	g.Any("/miners",        serviceProxy(minerSvcURL))
	g.Any("/miners/*path",  serviceProxy(minerSvcURL))
	g.Any("/miner",         serviceProxy(minerSvcURL))
	g.Any("/miner/*path",   serviceProxy(minerSvcURL))
	g.Any("/earnings",      serviceProxy(minerSvcURL))
	g.Any("/earnings/*path", serviceProxy(minerSvcURL))
	g.Any("/gpu",           serviceProxy(minerSvcURL))
	g.Any("/gpu/*path",     serviceProxy(minerSvcURL))
	g.Any("/edge",          serviceProxy(minerSvcURL))
	g.Any("/edge/*path",    serviceProxy(minerSvcURL))

	// ── 市场服务路由 → marketplace-svc ────────────────────────────────────
	g.Any("/marketplace",        serviceProxy(marketplaceSvcURL))
	g.Any("/marketplace/*path",  serviceProxy(marketplaceSvcURL))
	g.Any("/skills",             serviceProxy(marketplaceSvcURL))
	g.Any("/skills/*path",       serviceProxy(marketplaceSvcURL))
	g.Any("/talent",             serviceProxy(marketplaceSvcURL))
	g.Any("/talent/*path",       serviceProxy(marketplaceSvcURL))
	g.Any("/mcp",                serviceProxy(marketplaceSvcURL))
	g.Any("/mcp/*path",          serviceProxy(marketplaceSvcURL))
	g.Any("/apis",               serviceProxy(marketplaceSvcURL))
	g.Any("/apis/*path",         serviceProxy(marketplaceSvcURL))

	// ── AI 模型市场 → modelmarket-svc + Bifrost ───────────────────────────
	g.GET("/models",       serviceProxy(modelmarketSvcURL))
	g.Any("/models/*path", serviceProxy(modelmarketSvcURL))

	bifrostClient := bifrost.DefaultClient()
	aiModels := g.Group("/ai-models")
	{
		aiModels.GET("", func(c *gin.Context) {
			bifrostResp, err := bifrostClient.ListModels(c.Request.Context())
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, gin.H{"models": bifrostResp.Data, "total": len(bifrostResp.Data)})
		})
		aiModels.POST("/chat", func(c *gin.Context) {
			var req bifrost.ChatCompletionRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}
			resp, err := bifrostClient.CreateChatCompletion(c.Request.Context(), &req)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, resp)
		})
	}

	// ── 工作流服务路由 → workflow-svc ─────────────────────────────────────
	g.Any("/workflows",       serviceProxy(workflowSvcURL))
	g.Any("/workflows/*path", serviceProxy(workflowSvcURL))
	g.Any("/runs",            serviceProxy(workflowSvcURL))
	g.Any("/runs/*path",      serviceProxy(workflowSvcURL))
	g.Any("/nodes",           serviceProxy(workflowSvcURL))
	g.Any("/nodes/*path",     serviceProxy(workflowSvcURL))

	// ── VPhone 虚拟手机服务路由 → vphone-svc ──────────────────────────────
	g.Any("/vphone/devices",        serviceProxy(vphoneSvcURL))
	g.Any("/vphone/devices/*path",  serviceProxy(vphoneSvcURL))
	g.Any("/vphone/tasks",          serviceProxy(vphoneSvcURL))
	g.Any("/vphone/tasks/*path",    serviceProxy(vphoneSvcURL))
	g.Any("/vphone/sessions",       serviceProxy(vphoneSvcURL))
	g.Any("/vphone/sessions/*path", serviceProxy(vphoneSvcURL))

	// ── Hub 集中管理服务路由 → hub-svc ────────────────────────────────────
	g.Any("/hub",              serviceProxy(hubSvcURL))
	g.Any("/hub/*path",        serviceProxy(hubSvcURL))
	g.Any("/skills",           serviceProxy(hubSvcURL))
	g.Any("/skills/*path",     serviceProxy(hubSvcURL))
	g.Any("/memories",         serviceProxy(hubSvcURL))
	g.Any("/memories/*path",   serviceProxy(hubSvcURL))
	g.Any("/mcp-servers",      serviceProxy(hubSvcURL))
	g.Any("/mcp-servers/*path", serviceProxy(hubSvcURL))
	g.Any("/workflows",        serviceProxy(hubSvcURL))
	g.Any("/workflows/*path",  serviceProxy(hubSvcURL))

	// ── 联邦学习服务路由 → federated-svc ───────────────────────────────────
	g.Any("/federated",              serviceProxy(federatedSvcURL))
	g.Any("/federated/*path",        serviceProxy(federatedSvcURL))
	g.Any("/fl",                     serviceProxy(federatedSvcURL))
	g.Any("/fl/*path",               serviceProxy(federatedSvcURL))
	g.Any("/fl-tasks",               serviceProxy(federatedSvcURL))
	g.Any("/fl-tasks/*path",         serviceProxy(federatedSvcURL))
	g.Any("/fl-clients",             serviceProxy(federatedSvcURL))
	g.Any("/fl-clients/*path",       serviceProxy(federatedSvcURL))
	g.Any("/fl-models",              serviceProxy(federatedSvcURL))
	g.Any("/fl-models/*path",        serviceProxy(federatedSvcURL))

	// ── C2M 供需撮合服务路由 → c2m-svc ────────────────────────────────────
	g.Any("/c2m",              serviceProxy(c2mSvcURL))
	g.Any("/c2m/*path",        serviceProxy(c2mSvcURL))
	g.Any("/demands",          serviceProxy(c2mSvcURL))
	g.Any("/demands/*path",    serviceProxy(c2mSvcURL))
	g.Any("/offers",           serviceProxy(c2mSvcURL))
	g.Any("/offers/*path",     serviceProxy(c2mSvcURL))
	g.Any("/matches",          serviceProxy(c2mSvcURL))
	g.Any("/matches/*path",    serviceProxy(c2mSvcURL))
	g.Any("/c2m-orders",       serviceProxy(c2mSvcURL))
	g.Any("/c2m-orders/*path", serviceProxy(c2mSvcURL))

	// ── 广告引擎服务路由 → ad-svc ───────────────────────────────────────────
	g.Any("/ad",               serviceProxy(adSvcURL))
	g.Any("/ad/*path",         serviceProxy(adSvcURL))
	g.Any("/ads",              serviceProxy(adSvcURL))
	g.Any("/ads/*path",        serviceProxy(adSvcURL))
	g.Any("/campaigns",        serviceProxy(adSvcURL))
	g.Any("/campaigns/*path",  serviceProxy(adSvcURL))
	g.Any("/rtb",              serviceProxy(adSvcURL))
	g.Any("/rtb/*path",        serviceProxy(adSvcURL))
	g.Any("/ad-rewards",       serviceProxy(adSvcURL))
	g.Any("/ad-rewards/*path", serviceProxy(adSvcURL))
	g.Any("/ad-targeting",     serviceProxy(adSvcURL))
	g.Any("/ad-targeting/*path", serviceProxy(adSvcURL))
}

// registerV2Routes 注册 v2 路由到指定的 RouterGroup
// 用于同时挂载到 /api/v2（内部直接调用）和 /v2（外部通过 gateway domain 调用）
func registerV2Routes(g *gin.RouterGroup, userSvcURL, workflowSvcURL, marketplaceSvcURL, minerSvcURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL string) {
	// ── 用户/个人设置相关 → user-svc ──────────────────────────────────────
	g.Any("/user",            serviceProxy(userSvcURL))
	g.Any("/user/*path",      serviceProxy(userSvcURL))
	g.Any("/users",           serviceProxy(userSvcURL))
	g.Any("/users/*path",     serviceProxy(userSvcURL))
	g.Any("/profile",         serviceProxy(userSvcURL))
	g.Any("/profile/*path",   serviceProxy(userSvcURL))

	// ── 知识库 → user-svc ─────────────────────────────────────────────────
	g.Any("/knowledge",       serviceProxy(userSvcURL))
	g.Any("/knowledge/*path", serviceProxy(userSvcURL))
	g.Any("/knowledges",      serviceProxy(userSvcURL))

	// ── 项目 → user-svc ───────────────────────────────────────────────────
	g.Any("/projects",        serviceProxy(userSvcURL))
	g.Any("/projects/*path",  serviceProxy(userSvcURL))

	// ── 工作空间 → user-svc ───────────────────────────────────────────────
	g.Any("/workspacehomes",      serviceProxy(userSvcURL))
	g.Any("/workspace",           serviceProxy(userSvcURL))
	g.Any("/workspace/*path",     serviceProxy(userSvcURL))

	// ── 市场 → user-svc ───────────────────────────────────────────────────
	g.Any("/market",              serviceProxy(userSvcURL))
	g.Any("/market/*path",        serviceProxy(userSvcURL))
	g.Any("/skillmarkets",        serviceProxy(userSvcURL))
	g.Any("/skillmarkets/*path",  serviceProxy(userSvcURL))
	g.Any("/talentmarkets",       serviceProxy(userSvcURL))
	g.Any("/talentmarkets/*path", serviceProxy(userSvcURL))

	// ── 管理后台 → user-svc ───────────────────────────────────────────────
	g.Any("/admin",           serviceProxy(userSvcURL))
	g.Any("/admin/*path",     serviceProxy(userSvcURL))

	// ── 工作流 → workflow-svc ─────────────────────────────────────────────
	g.Any("/workflows",       serviceProxy(workflowSvcURL))
	g.Any("/workflows/*path", serviceProxy(workflowSvcURL))

	// ── 矿工中心 v2 → miner-svc ───────────────────────────────────────────
	g.Any("/miner",           serviceProxy(minerSvcURL))
	g.Any("/miner/*path",     serviceProxy(minerSvcURL))

	// ── Oracle 价格 → marketplace-svc（路径映射到 v1 实现）─────────────────
	g.GET("/oracle/prices",              serviceProxyRewrite(marketplaceSvcURL, "/v2/oracle/prices",              "/api/v1/marketplace/oracle/prices"))
	g.GET("/oracle/prices/*path",        serviceProxyRewrite(marketplaceSvcURL, "/v2/oracle/prices",              "/api/v1/marketplace/oracle/prices"))
	g.GET("/api/v2/oracle/prices",       serviceProxyRewrite(marketplaceSvcURL, "/api/v2/oracle/prices",          "/api/v1/marketplace/oracle/prices"))
	g.GET("/ai-models/stats/summary",    serviceProxyRewrite(marketplaceSvcURL, "/v2/ai-models/stats/summary",    "/api/v1/marketplace/ai-models/stats/summary"))
	g.GET("/ai-models/meta/brands",      serviceProxyRewrite(marketplaceSvcURL, "/v2/ai-models/meta/brands",      "/api/v1/marketplace/ai-models/meta/brands"))
	g.GET("/ai-models/meta/categories",  serviceProxyRewrite(marketplaceSvcURL, "/v2/ai-models/meta/categories",  "/api/v1/marketplace/ai-models/meta/categories"))
	g.GET("/ai-models/preferences",      serviceProxyRewrite(marketplaceSvcURL, "/v2/ai-models/preferences",      "/api/v1/marketplace/ai-models/preferences"))
	g.Any("/ai-models/preferences/*path", serviceProxyRewrite(marketplaceSvcURL, "/v2/ai-models/preferences",     "/api/v1/marketplace/ai-models/preferences"))

	// ── 其他 → user-svc（兜底，覆盖前端调用的 /v2/billing、/v2/agents 等）──
	g.Any("/billing",         serviceProxy(userSvcURL))
	g.Any("/billing/*path",   serviceProxy(userSvcURL))
	g.Any("/agents",          serviceProxy(userSvcURL))
	g.Any("/agents/*path",    serviceProxy(userSvcURL))
	g.Any("/api-keys",        serviceProxy(userSvcURL))
	g.Any("/api-keys/*path",  serviceProxy(userSvcURL))
	g.Any("/integrations",    serviceProxy(userSvcURL))
	g.Any("/integrations/*path", serviceProxy(userSvcURL))
	g.Any("/notifications",   serviceProxy(userSvcURL))
	g.Any("/notifications/*path", serviceProxy(userSvcURL))
	g.Any("/runtime",         serviceProxy(userSvcURL))
	g.Any("/runtime/*path",   serviceProxy(userSvcURL))

	// ── Hub 集中管理服务路由 → hub-svc ────────────────────────────────────
	g.Any("/hub",              serviceProxy(hubSvcURL))
	g.Any("/hub/*path",        serviceProxy(hubSvcURL))

	// ── 联邦学习服务路由 → federated-svc ───────────────────────────────────
	g.Any("/federated",              serviceProxy(federatedSvcURL))
	g.Any("/federated/*path",        serviceProxy(federatedSvcURL))
	g.Any("/fl",                     serviceProxy(federatedSvcURL))
	g.Any("/fl/*path",               serviceProxy(federatedSvcURL))

	// ── C2M 供需撮合服务路由 → c2m-svc ────────────────────────────────────
	g.Any("/c2m",              serviceProxy(c2mSvcURL))
	g.Any("/c2m/*path",        serviceProxy(c2mSvcURL))

	// ── 广告引擎服务路由 → ad-svc ───────────────────────────────────────────
	g.Any("/ad",               serviceProxy(adSvcURL))
	g.Any("/ad/*path",         serviceProxy(adSvcURL))
	g.Any("/ads",              serviceProxy(adSvcURL))
	g.Any("/ads/*path",        serviceProxy(adSvcURL))
	g.Any("/campaigns",        serviceProxy(adSvcURL))
	g.Any("/campaigns/*path",  serviceProxy(adSvcURL))
}

func main() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger := slog.Default()

	// 读取各微服务地址
	userSvcURL        := getEnv("USER_SERVICE_URL",        "http://gaas-user-svc:8080")
	tokenSvcURL       := getEnv("TOKEN_SERVICE_URL",       "http://gaas-token-svc:8080")
	minerSvcURL       := getEnv("MINER_SERVICE_URL",       "http://gaas-miner-svc:8080")
	marketplaceSvcURL := getEnv("MARKETPLACE_SERVICE_URL", "http://gaas-marketplace-svc:8080")
	modelmarketSvcURL := getEnv("MODELMARKET_SERVICE_URL", "http://gaas-modelmarket-svc:8080")
	workflowSvcURL    := getEnv("WORKFLOW_SERVICE_URL",    "http://gaas-workflow-svc:8080")
	vphoneSvcURL      := getEnv("VPHONE_SERVICE_URL",      "http://gaas-vphone-svc:8080")
	hubSvcURL         := getEnv("HUB_SERVICE_URL",         "http://gaas-hub-svc:8080")
	federatedSvcURL   := getEnv("FEDERATED_SERVICE_URL",   "http://gaas-federated-svc:8080")
	c2mSvcURL         := getEnv("C2M_SERVICE_URL",         "http://gaas-c2m-svc:8080")
	adSvcURL          := getEnv("AD_SERVICE_URL",          "http://gaas-ad-svc:8080")
	keycloakURL       := getEnv("KEYCLOAK_URL",            "http://keycloak.gaas-platform.svc.cluster.local:8080")

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// ── CORS ──────────────────────────────────────────────────────────────
	allowedOrigins := map[string]bool{
		"https://aizcspace.com":     true,
		"https://www.aizcspace.com": true,
		"http://localhost:3003":     true,
		"http://localhost:3004":     true,
		"http://localhost:3005":     true,
		"http://localhost:5173":     true,
		"http://10.54.1.14":         true,
		"https://10.54.1.14":        true,
		"http://185.242.234.243":    true,
		"https://185.242.234.243":   true,
	}
	for _, o := range strings.Split(getEnv("CORS_EXTRA_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowedOrigins[o] = true
		}
	}

	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Request-ID")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// ── 健康检查 ──────────────────────────────────────────────────────────
	router.GET("/health",         func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "service": "gateway"}) })
	router.GET("/health/live",    func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready",   func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })
	router.GET("/health/startup", func(c *gin.Context) { c.JSON(200, gin.H{"status": "started"}) })
	router.GET("/metrics",        func(c *gin.Context) { c.String(200, "# Gateway metrics\ngateway_up 1\n") })

	// ══════════════════════════════════════════════════════════════════════
	// 外部路由：/v1/* 和 /v2/*
	// 前端通过 https://gateway.aizcspace.com 调用时使用此路径
	// gateway 内部将路径重写后转发给微服务（微服务监听 /api/v1/* /api/v2/*）
	// ══════════════════════════════════════════════════════════════════════

	// /v1/* → 重写为 /api/v1/* → 代理
	v1ext := router.Group("/v1")
	v1ext.Use(func(c *gin.Context) {
		// 重写路径：/v1/auth/login → /api/v1/auth/login
		c.Request.URL.Path = "/api" + c.Request.URL.Path
		c.Next()
	})
	registerV1Routes(v1ext, userSvcURL, tokenSvcURL, minerSvcURL, marketplaceSvcURL, modelmarketSvcURL, workflowSvcURL, vphoneSvcURL, keycloakURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL)

	// /v2/* → 重写为 /api/v2/* → 代理
	v2ext := router.Group("/v2")
	v2ext.Use(func(c *gin.Context) {
		c.Request.URL.Path = "/api" + c.Request.URL.Path
		c.Next()
	})
	registerV2Routes(v2ext, userSvcURL, workflowSvcURL, marketplaceSvcURL, minerSvcURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL)

	// ══════════════════════════════════════════════════════════════════════
	// 内部路由：/api/v1/* 和 /api/v2/*
	// 供内网直接调用、开发工具、服务间调用使用
	// ══════════════════════════════════════════════════════════════════════

	// /api/v1/*
	apiv1 := router.Group("/api/v1")
	registerV1Routes(apiv1, userSvcURL, tokenSvcURL, minerSvcURL, marketplaceSvcURL, modelmarketSvcURL, workflowSvcURL, vphoneSvcURL, keycloakURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL)

	// /api/v2/*
	apiv2 := router.Group("/api/v2")
	registerV2Routes(apiv2, userSvcURL, workflowSvcURL, marketplaceSvcURL, minerSvcURL, hubSvcURL, federatedSvcURL, c2mSvcURL, adSvcURL)

	// ── CLI Proxy stub（供边缘节点调用）──────────────────────────────────
	cliproxy := router.Group("/api/cliproxy")
	{
		cliproxy.GET("/user-info", func(c *gin.Context) {
			c.JSON(200, gin.H{"user_id": "stub", "username": "user", "avatar_url": ""})
		})
		cliproxy.GET("/user-token", func(c *gin.Context) {
			c.JSON(200, gin.H{"token": "stub-token", "expires_at": time.Now().Add(24 * time.Hour).Unix()})
		})
		cliproxy.POST("/refresh-token", func(c *gin.Context) {
			c.JSON(200, gin.H{"token": "stub-token", "expires_at": time.Now().Add(24 * time.Hour).Unix()})
		})
	}

	port     := getEnv("PORT",      "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	logger.Info("Gateway service starting",
		"port",             port,
		"grpc_port",        grpcPort,
		"user_svc",         userSvcURL,
		"token_svc",        tokenSvcURL,
		"miner_svc",        minerSvcURL,
		"marketplace_svc",  marketplaceSvcURL,
		"modelmarket_svc",  modelmarketSvcURL,
		"workflow_svc",     workflowSvcURL,
		"vphone_svc",       vphoneSvcURL,
		"hub_svc",          hubSvcURL,
		"federated_svc",    federatedSvcURL,
		"c2m_svc",          c2mSvcURL,
		"ad_svc",           adSvcURL,
	)

	// 启动 HTTP 服务器
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start gateway: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
