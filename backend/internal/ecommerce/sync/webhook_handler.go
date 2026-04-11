package sync

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// WebhookHandler Webhook处理器
type WebhookHandler struct {
	handlers   map[string]WebhookHandlerFunc
	secretKeys map[string]string // platform -> secret
}

type WebhookHandlerFunc func(ctx context.Context, event []byte) error

func NewWebhookHandler() *WebhookHandler {
	return &WebhookHandler{
		handlers:   make(map[string]WebhookHandlerFunc),
		secretKeys: make(map[string]string),
	}
}

// 注册Webhook处理器
func (h *WebhookHandler) RegisterHandler(platform string, handler WebhookHandlerFunc, secret string) {
	h.handlers[platform] = handler
	h.secretKeys[platform] = secret
}

// 验证Webhook签名
func (h *WebhookHandler) VerifySignature(platform string, signature string, body []byte) bool {
	secret, ok := h.secretKeys[platform]
	if !ok {
		return true // 没有配置secret时跳过验证
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := mac.Sum(nil)
	_ = hex.EncodeToString(expectedMAC)

	return hmac.Equal([]byte(signature), []byte(expectedMAC))
}

// 处理Webhook请求
func (h *WebhookHandler) HandleWebHook(c *gin.Context) {
	platform := c.Param("platform")

	handler, ok := h.handlers[platform]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported platform"})
		return
	}

	// 读取body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}

	// 验证签名
	signature := c.GetHeader("X-Signature")
	if signature != "" && !h.VerifySignature(platform, signature, body) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	// 处理事件
	ctx := c.Request.Context()
	if err := handler(ctx, body); err != nil {
		log.Printf("webhook handler error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// 各平台Webhook处理
func (s *Scheduler) handleShopifyWebhook(ctx context.Context, event []byte) error {
	var webhookEvent struct {
		Topic string          `json:"topic"`
		Data  json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(event, &webhookEvent); err != nil {
		return err
	}

	switch webhookEvent.Topic {
	case "orders/create", "orders/updated":
		var order Order
		if err := json.Unmarshal(webhookEvent.Data, &order); err != nil {
			return err
		}
		return s.orderSync.Process(ctx, "shopify", &OrderList{Items: []*Order{&order}})

	case "products/create", "products/updated":
		var product Product
		if err := json.Unmarshal(webhookEvent.Data, &product); err != nil {
			return err
		}
		return s.productSync.Process(ctx, "shopify", &ProductList{Items: []*Product{&product}})

	case "inventory_levels/update":
		// 触发库存同步
		return nil
	}

	return nil
}

func (s *Scheduler) handleAmazonWebhook(ctx context.Context, event []byte) error {
	// Amazon SP-API webhook处理
	var notification struct {
		NotificationType string          `json:"NotificationType"`
		Payload          json.RawMessage `json:"Payload"`
	}

	if err := json.Unmarshal(event, &notification); err != nil {
		return err
	}

	switch notification.NotificationType {
	case "ORDER_CHANGE", "ORDER_CREATED":
		var order Order
		if err := json.Unmarshal(notification.Payload, &order); err != nil {
			return err
		}
		return s.orderSync.Process(ctx, "amazon", &OrderList{Items: []*Order{&order}})
	}

	return nil
}

func (s *Scheduler) handleShopeeWebhook(ctx context.Context, event []byte) error {
	// Shopee webhook处理
	return nil
}

func (s *Scheduler) handleTiktokWebhook(ctx context.Context, event []byte) error {
	// TikTok Shop webhook处理
	return nil
}

func (s *Scheduler) handleTaobaoWebhook(ctx context.Context, event []byte) error {
	// 淘宝 webhook处理
	return nil
}
