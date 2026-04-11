// Package payment provides payment processing for GAAS Platform
package payment

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Payment represents a payment transaction
type Payment struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	UserID        string    `json:"user_id" gorm:"index"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency" gorm:"default:AIZC"`
	Type          string    `json:"type"` // deposit, withdrawal, purchase, refund
	Status        string    `json:"status" gorm:"default:pending"` // pending, completed, failed, cancelled
	Provider      string    `json:"provider"` // stripe, paypal, crypto, internal
	ProviderTxID  string    `json:"provider_tx_id"`
	Description   string    `json:"description"`
	ReferenceID   string    `json:"reference_id" gorm:"index"`
	ReferenceType string    `json:"reference_type"` // agent, service, subscription
	Metadata      string    `json:"metadata"` // JSON
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Wallet represents user wallet
type Wallet struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"uniqueIndex"`
	Balance   float64   `json:"balance" gorm:"default:0"`
	Currency  string    `json:"currency" gorm:"default:AIZC"`
	Frozen    float64   `json:"frozen" gorm:"default:0"`
	Status    string    `json:"status" gorm:"default:active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Transaction represents wallet transaction
type Transaction struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	WalletID    string    `json:"wallet_id" gorm:"index"`
	Type        string    `json:"type"` // credit, debit
	Amount      float64   `json:"amount"`
	Balance     float64   `json:"balance"` // balance after transaction
	Description string    `json:"description"`
	ReferenceID string    `json:"reference_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// Repository defines the repository interface
type Repository interface {
	// Payments
	CreatePayment(ctx context.Context, payment *Payment) error
	GetPaymentByID(ctx context.Context, id string) (*Payment, error)
	GetPaymentsByUser(ctx context.Context, userID string, limit, offset int) ([]*Payment, int64, error)
	UpdatePayment(ctx context.Context, payment *Payment) error

	// Wallets
	CreateWallet(ctx context.Context, wallet *Wallet) error
	GetWalletByUser(ctx context.Context, userID string) (*Wallet, error)
	UpdateWallet(ctx context.Context, wallet *Wallet) error

	// Transactions
	CreateTransaction(ctx context.Context, tx *Transaction) error
	GetTransactionsByWallet(ctx context.Context, walletID string, limit, offset int) ([]*Transaction, int64, error)
}

// GormRepository implements Repository
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates new repository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreatePayment(ctx context.Context, payment *Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

func (r *GormRepository) GetPaymentByID(ctx context.Context, id string) (*Payment, error) {
	var payment Payment
	err := r.db.WithContext(ctx).First(&payment, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *GormRepository) GetPaymentsByUser(ctx context.Context, userID string, limit, offset int) ([]*Payment, int64, error) {
	var payments []*Payment
	var count int64

	err := r.db.WithContext(ctx).Model(&Payment{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&payments).Error
	return payments, count, err
}

func (r *GormRepository) UpdatePayment(ctx context.Context, payment *Payment) error {
	return r.db.WithContext(ctx).Save(payment).Error
}

func (r *GormRepository) CreateWallet(ctx context.Context, wallet *Wallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

func (r *GormRepository) GetWalletByUser(ctx context.Context, userID string) (*Wallet, error) {
	var wallet Wallet
	err := r.db.WithContext(ctx).First(&wallet, "user_id = ?", userID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create default wallet
			wallet = Wallet{
				ID:        generateID(),
				UserID:    userID,
				Balance:   0,
				Currency:  "AIZC",
				Status:    "active",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			if err := r.db.WithContext(ctx).Create(&wallet).Error; err != nil {
				return nil, err
			}
			return &wallet, nil
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *GormRepository) UpdateWallet(ctx context.Context, wallet *Wallet) error {
	return r.db.WithContext(ctx).Save(wallet).Error
}

func (r *GormRepository) CreateTransaction(ctx context.Context, tx *Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

func (r *GormRepository) GetTransactionsByWallet(ctx context.Context, walletID string, limit, offset int) ([]*Transaction, int64, error) {
	var transactions []*Transaction
	var count int64

	err := r.db.WithContext(ctx).Model(&Transaction{}).Where("wallet_id = ?", walletID).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("wallet_id = ?", walletID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error
	return transactions, count, err
}

// Service provides business logic
type Service struct {
	repo Repository
}

// NewService creates new service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreatePayment(ctx context.Context, userID string, amount float64, currency, paymentType, description, referenceID, referenceType string) (*Payment, error) {
	payment := &Payment{
		ID:            generateID(),
		UserID:        userID,
		Amount:        amount,
		Currency:      currency,
		Type:          paymentType,
		Status:        "pending",
		Description:   description,
		ReferenceID:   referenceID,
		ReferenceType: referenceType,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *Service) CompletePayment(ctx context.Context, paymentID, providerTxID string) error {
	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return err
	}

	payment.Status = "completed"
	payment.ProviderTxID = providerTxID
	now := time.Now()
	payment.CompletedAt = &now
	payment.UpdatedAt = now

	if err := s.repo.UpdatePayment(ctx, payment); err != nil {
		return err
	}

	// Credit wallet for deposits
	if payment.Type == "deposit" {
		wallet, err := s.repo.GetWalletByUser(ctx, payment.UserID)
		if err != nil {
			return err
		}

		wallet.Balance += payment.Amount
		wallet.UpdatedAt = time.Now()

		if err := s.repo.UpdateWallet(ctx, wallet); err != nil {
			return err
		}

		// Record transaction
		tx := &Transaction{
			ID:          generateID(),
			WalletID:    wallet.ID,
			Type:        "credit",
			Amount:      payment.Amount,
			Balance:     wallet.Balance,
			Description: payment.Description,
			ReferenceID: payment.ID,
			CreatedAt:   time.Now(),
		}
		if err := s.repo.CreateTransaction(ctx, tx); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) GetWallet(ctx context.Context, userID string) (*Wallet, error) {
	return s.repo.GetWalletByUser(ctx, userID)
}

func (s *Service) DeductBalance(ctx context.Context, userID string, amount float64, description, referenceID string) error {
	wallet, err := s.repo.GetWalletByUser(ctx, userID)
	if err != nil {
		return err
	}

	if wallet.Balance < amount {
		return context.Canceled // Insufficient balance
	}

	wallet.Balance -= amount
	wallet.UpdatedAt = time.Now()

	if err := s.repo.UpdateWallet(ctx, wallet); err != nil {
		return err
	}

	// Record transaction
	tx := &Transaction{
		ID:          generateID(),
		WalletID:    wallet.ID,
		Type:        "debit",
		Amount:      amount,
		Balance:     wallet.Balance,
		Description: description,
		ReferenceID: referenceID,
		CreatedAt:   time.Now(),
	}

	return s.repo.CreateTransaction(ctx, tx)
}

// Handler handles HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates new handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	payments := router.Group("/payments")
	{
		payments.POST("", h.CreatePayment)
		payments.GET("", h.ListPayments)
		payments.GET("/:id", h.GetPayment)
		payments.POST("/:id/complete", h.CompletePayment)

		payments.GET("/wallet", h.GetWallet)
		payments.GET("/transactions", h.ListTransactions)
	}
}

type CreatePaymentRequest struct {
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Currency      string  `json:"currency"`
	Type          string  `json:"type" binding:"required"`
	Description   string  `json:"description"`
	ReferenceID   string  `json:"reference_id"`
	ReferenceType string  `json:"reference_type"`
}

func (h *Handler) CreatePayment(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.Currency == "" {
		req.Currency = "AIZC"
	}

	payment, err := h.service.CreatePayment(c.Request.Context(), userID, req.Amount, req.Currency, req.Type, req.Description, req.ReferenceID, req.ReferenceType)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": payment})
}

func (h *Handler) ListPayments(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	payments, total, err := h.service.repo.GetPaymentsByUser(c.Request.Context(), userID, 20, 0)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": payments,
		"meta": gin.H{"total": total},
	})
}

func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "payment id required"})
		return
	}

	payment, err := h.service.repo.GetPaymentByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": payment})
}

type CompletePaymentRequest struct {
	ProviderTxID string `json:"provider_tx_id"`
}

func (h *Handler) CompletePayment(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "payment id required"})
		return
	}

	var req CompletePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.CompletePayment(c.Request.Context(), id, req.ProviderTxID); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "payment completed"})
}

func (h *Handler) GetWallet(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	wallet, err := h.service.GetWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": wallet})
}

func (h *Handler) ListTransactions(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	wallet, err := h.service.GetWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	transactions, total, err := h.service.repo.GetTransactionsByWallet(c.Request.Context(), wallet.ID, 20, 0)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": transactions,
		"meta": gin.H{"total": total},
	})
}

// Module represents the payment module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates new module
func NewModule(db *gorm.DB) *Module {
	db.AutoMigrate(&Payment{}, &Wallet{}, &Transaction{})

	repo := NewGormRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	return &Module{
		db:      db,
		repo:    repo,
		service: service,
		handler: handler,
	}
}

// RegisterRoutes registers routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// DeductBalance deducts balance (helper for other modules)
func (m *Module) DeductBalance(ctx context.Context, userID string, amount float64, description, referenceID string) error {
	return m.service.DeductBalance(ctx, userID, amount, description, referenceID)
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
