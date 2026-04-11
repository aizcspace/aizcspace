package trigger

import (
	"log"
)

// Product represents a product for triggers
type Product struct {
	ProductID string
	Name      string
	Brand     string
	Price     int64
	Stock     int
	Rating    float64
	SalesCount int
	CategoryL1 string
	Tags      []string
	Embedding []float32
}

// Notification represents a notification
type Notification struct {
	UserID    string
	Type      string
	Title     string
	Content   string
	ProductID string
}

// MarketingType constants
const (
	MarketingTypeNewProduct = "new_product"
	MarketingTypeHotBoost   = "hot_product_boost"
	MarketingTypeCampaign   = "campaign"
)

// TriggerResult represents the result of a trigger
type TriggerResult struct {
	TriggerType string
	ProductID   string
	UsersNotified int
	Error       error
}

// NewProductTrigger handles new product triggers
type NewProductTrigger struct {
	engine *TriggerService
}

// OnNewProduct processes new product event
func (t *NewProductTrigger) OnNewProduct(ctx interface{}, product *Product) error {
	// Find potential buyers
	similarUsers, err := t.findPotentialBuyers(ctx, product)
	if err != nil {
		return err
	}

	// Generate and send notifications
	for _, user := range similarUsers {
		content, err := t.generateContent(ctx, user, product)
		if err != nil {
			continue
		}

		// Notification would be sent here in production
		_ = &Notification{
			UserID:    user.ID,
			Type:      "new_product_recommend",
			Title:     "新品推荐: " + product.Name,
			Content:   content,
			ProductID: product.ProductID,
		}

		log.Printf("[NewProductTrigger] Notify user %s about %s", user.ID, product.Name)
	}

	log.Printf("[NewProductTrigger] Notified %d users about new product %s", len(similarUsers), product.ProductID)
	return nil
}

// findPotentialBuyers finds users interested in similar products
func (t *NewProductTrigger) findPotentialBuyers(ctx interface{}, product *Product) ([]*User, error) {
	// In production: use vector search to find users with similar interest embeddings
	return []*User{}, nil
}

// generateContent generates personalized promotion content
func (t *NewProductTrigger) generateContent(ctx interface{}, user *User, product *Product) (string, error) {
	// In production: use LLM to generate personalized content
	return "发现一款适合您的新产品: " + product.Name, nil
}

// HotProductTrigger handles hot product triggers
type HotProductTrigger struct {
	engine *TriggerService
}

// OnProductHot processes hot product event
func (t *HotProductTrigger) OnProductHot(ctx interface{}, product *Product) error {
	log.Printf("[HotProductTrigger] Product %s is now hot (sales: %d)", product.ProductID, product.SalesCount)

	// Adjust product weight
	// In production: engine.AdjustProductWeight(productID, 1.5)

	// Trigger marketing boost
	// In production: increase marketing budget

	// Check stock
	if product.Stock < 10 {
		log.Printf("[HotProductTrigger] WARNING: Low stock for hot product %s", product.ProductID)
		// Notify seller
	}

	return nil
}

// LowStockTrigger handles low stock triggers
type LowStockTrigger struct {
	engine *TriggerService
}

// OnLowStock processes low stock event
func (t *LowStockTrigger) OnLowStock(ctx interface{}, productID string, quantity int) error {
	log.Printf("[LowStockTrigger] Product %s low stock: %d", productID, quantity)

	// Stop promotion
	// Notify seller

	return nil
}

// User represents a user for triggers
type User struct {
	ID string
}
