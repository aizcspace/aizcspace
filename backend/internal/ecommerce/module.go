// Package ecommerce provides the ecommerce module for GAAS Platform
package ecommerce

import (
	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
	"gaas-platform/backend/internal/ecommerce/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the ecommerce module
type Module struct {
	ProductService   service.ProductService
	OrderService     service.OrderService
	PaymentService   service.PaymentService
	MerchantService  service.MerchantService
	PromotionService service.PromotionService
	Handler          *Handler
}

// NewModule creates a new ecommerce module
func NewModule(db *gorm.DB, tokenService service.TokenServiceInterface) *Module {
	// Auto-migrate models
	db.AutoMigrate(
		&models.Product{},
		&models.ProductSKU{},
		&models.Category{},
		&models.Order{},
		&models.OrderItem{},
		&models.OrderAddress{},
		&models.Cart{},
		&models.CartItem{},
		&models.Payment{},
		&models.PaymentRecord{},
		&models.PaymentCallback{},
		&models.Shipment{},
		&models.TrackingEvent{},
		&models.LogisticsCarrier{},
		&models.ShippingTemplate{},
		&models.ShippingRule{},
		&models.Merchant{},
		&models.Settlement{},
		&models.MerchantDocument{},
		&models.Coupon{},
		&models.CouponUsage{},
		&models.FlashSale{},
		&models.DiscountActivity{},
	)

	// Create repositories
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	merchantRepo := repository.NewMerchantRepository(db)
	promotionRepo := repository.NewPromotionRepository(db)

	// Create services
	productService := service.NewProductService(productRepo)
	orderService := service.NewOrderService(orderRepo, productRepo)
	paymentService := service.NewPaymentService(paymentRepo, tokenService)
	merchantService := service.NewMerchantService(merchantRepo)
	promotionService := service.NewPromotionService(promotionRepo)

	// Create handler
	handler := NewHandler(productService, orderService, paymentService, merchantService, promotionService)

	return &Module{
		ProductService:   productService,
		OrderService:     orderService,
		PaymentService:   paymentService,
		MerchantService:  merchantService,
		PromotionService: promotionService,
		Handler:          handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// Public routes
	public := router.Group("/ecommerce")
	{
		// Products
		public.GET("/products", m.Handler.ListProducts)
		public.GET("/products/:id", m.Handler.GetProduct)
		public.GET("/products/slug/:slug", m.Handler.GetProductBySlug)
		public.GET("/categories", m.Handler.ListCategories)
		public.GET("/search", m.Handler.SearchProducts)

		// Merchants
		public.GET("/merchants", m.Handler.ListMerchants)
		public.GET("/merchants/:id", m.Handler.GetMerchant)

		// Promotions
		public.GET("/flash-sales", m.Handler.ListFlashSales)
		public.GET("/coupons/validate", m.Handler.ValidateCoupon)
	}

	// Protected routes (require authentication)
	protected := router.Group("/ecommerce")
	{
		// Cart
		protected.GET("/cart", m.Handler.GetCart)
		protected.POST("/cart/items", m.Handler.AddCartItem)
		protected.PUT("/cart/items", m.Handler.UpdateCartItem)
		protected.DELETE("/cart/items/:productID", m.Handler.RemoveCartItem)
		protected.DELETE("/cart", m.Handler.ClearCart)

		// Orders
		protected.POST("/orders", m.Handler.CreateOrder)
		protected.GET("/orders", m.Handler.ListOrders)
		protected.GET("/orders/:id", m.Handler.GetOrder)
		protected.POST("/orders/:id/cancel", m.Handler.CancelOrder)

		// Payments
		protected.POST("/payments", m.Handler.CreatePayment)
		protected.GET("/payments/:id", m.Handler.GetPayment)
		protected.POST("/payments/:id/callback", m.Handler.HandlePaymentCallback)

		// Merchant management (for merchants)
		protected.POST("/merchant/apply", m.Handler.ApplyMerchant)
		protected.GET("/merchant/profile", m.Handler.GetMerchantProfile)
		protected.PUT("/merchant/profile", m.Handler.UpdateMerchantProfile)

		// Merchant products
		protected.POST("/merchant/products", m.Handler.CreateProduct)
		protected.PUT("/merchant/products/:id", m.Handler.UpdateProduct)
		protected.DELETE("/merchant/products/:id", m.Handler.DeleteProduct)

		// Merchant orders
		protected.GET("/merchant/orders", m.Handler.ListMerchantOrders)
		protected.PUT("/merchant/orders/:id/status", m.Handler.UpdateOrderStatus)

		// Merchant promotions
		protected.POST("/merchant/coupons", m.Handler.CreateCoupon)
		protected.GET("/merchant/coupons", m.Handler.ListCoupons)
		protected.POST("/merchant/flash-sales", m.Handler.CreateFlashSale)
	}
}
