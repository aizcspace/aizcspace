// Package service provides business logic for ecommerce module
package service

import (
	"context"
	"errors"
	"fmt"

	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
)

// TokenServiceInterface defines the interface for token service
type TokenServiceInterface interface {
	GetBalance(ctx context.Context, userID string, tokenType string) (float64, error)
	Transfer(ctx context.Context, fromUserID, toUserID string, tokenType string, amount float64) error
}

// PaymentService defines the interface for payment business logic
type PaymentService interface {
	// Payment operations
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*models.Payment, error)
	GetPayment(ctx context.Context, paymentID string) (*models.Payment, error)
	GetPaymentByOrder(ctx context.Context, orderID string) (*models.Payment, error)
	ProcessPayment(ctx context.Context, paymentID string, txHash string) error
	ConfirmPayment(ctx context.Context, paymentID string, confirmations int) error
	FailPayment(ctx context.Context, paymentID string, code, message string) error
	RefundPayment(ctx context.Context, paymentID string) error

	// Payment listing
	ListUserPayments(ctx context.Context, userID string, page, pageSize int) ([]models.Payment, int64, error)
	ListMerchantPayments(ctx context.Context, merchantID string, page, pageSize int) ([]models.Payment, int64, error)

	// Callback
	HandleCallback(ctx context.Context, paymentID string, callbackData CallbackData) error
}

// CreatePaymentRequest represents create payment request
type CreatePaymentRequest struct {
	OrderID    string            `json:"order_id" binding:"required"`
	UserID     string            `json:"user_id" binding:"required"`
	MerchantID string            `json:"merchant_id" binding:"required"`
	Amount     int64             `json:"amount" binding:"required,min=1"`
	Method     models.PaymentMethod `json:"method" binding:"required"`
	CallbackURL   string         `json:"callback_url"`
}

// CallbackData represents payment callback data
type CallbackData struct {
	Status        string `json:"status"`
	TxHash        string `json:"tx_hash"`
	BlockHeight   int64  `json:"block_height"`
	Confirmations int    `json:"confirmations"`
}

// paymentService implements PaymentService
type paymentService struct {
	repo         repository.PaymentRepository
	tokenService TokenServiceInterface
}

// NewPaymentService creates a new payment service
func NewPaymentService(repo repository.PaymentRepository, tokenService TokenServiceInterface) PaymentService {
	return &paymentService{
		repo:         repo,
		tokenService: tokenService,
	}
}

// CreatePayment creates a new payment
func (s *paymentService) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*models.Payment, error) {
	// Check if payment already exists for order
	existing, err := s.repo.GetByOrderID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("payment already exists for this order")
	}

	// Check user balance
	var tokenType string
	switch req.Method {
	case models.PaymentMethodAIZC:
		tokenType = "AIZC"
	case models.PaymentMethodAIT:
		tokenType = "AIT"
	default:
		return nil, errors.New("invalid payment method")
	}

	balance, err := s.tokenService.GetBalance(ctx, req.UserID, tokenType)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	if balance < float64(req.Amount) {
		return nil, errors.New("insufficient balance")
	}

	payment, err := models.NewPayment(req.OrderID, req.UserID, req.MerchantID, req.Amount, req.Method)
	if err != nil {
		return nil, err
	}
	payment.TokenType = tokenType
	payment.CallbackURL = req.CallbackURL

	if err := s.repo.Create(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}

// GetPayment gets payment by ID
func (s *paymentService) GetPayment(ctx context.Context, paymentID string) (*models.Payment, error) {
	return s.repo.GetByID(ctx, paymentID)
}

// GetPaymentByOrder gets payment by order ID
func (s *paymentService) GetPaymentByOrder(ctx context.Context, orderID string) (*models.Payment, error) {
	return s.repo.GetByOrderID(ctx, orderID)
}

// ProcessPayment processes payment (when transaction is submitted)
func (s *paymentService) ProcessPayment(ctx context.Context, paymentID string, txHash string) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		return errors.New("payment not found")
	}

	return payment.MarkAsProcessing(txHash)
}

// ConfirmPayment confirms payment (when transaction is confirmed)
func (s *paymentService) ConfirmPayment(ctx context.Context, paymentID string, confirmations int) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		return errors.New("payment not found")
	}

	if err := payment.MarkAsCompleted(confirmations); err != nil {
		return err
	}

	// Update payment in DB
	if err := s.repo.Update(ctx, payment); err != nil {
		return err
	}

	// Create payment record
	record := models.NewPaymentRecord(payment.ID, payment.TxHash, payment.Method, payment.Amount, "completed")
	if err := s.repo.CreatePaymentRecord(ctx, record); err != nil {
		return err
	}

	// Transfer tokens
	// 80% to merchant, 20% to platform (already calculated in payment.MerchantFee and payment.PlatformFee)
	if s.tokenService != nil {
		// Transfer to platform
		err = s.tokenService.Transfer(ctx, payment.UserID, "platform", payment.TokenType, float64(payment.PlatformFee))
		if err != nil {
			return fmt.Errorf("failed to transfer platform fee: %w", err)
		}

		// Transfer to merchant
		err = s.tokenService.Transfer(ctx, payment.UserID, payment.MerchantID, payment.TokenType, float64(payment.MerchantFee))
		if err != nil {
			return fmt.Errorf("failed to transfer merchant fee: %w", err)
		}
	}

	return nil
}

// FailPayment marks payment as failed
func (s *paymentService) FailPayment(ctx context.Context, paymentID string, code, message string) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		return errors.New("payment not found")
	}

	if err := payment.MarkAsFailed(code, message); err != nil {
		return err
	}

	return s.repo.Update(ctx, payment)
}

// RefundPayment refunds a payment
func (s *paymentService) RefundPayment(ctx context.Context, paymentID string) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		return errors.New("payment not found")
	}

	if !payment.IsCompleted() {
		return errors.New("payment must be completed before refund")
	}

	if err := payment.MarkAsRefunded(); err != nil {
		return err
	}

	// Update payment in DB
	if err := s.repo.Update(ctx, payment); err != nil {
		return err
	}

	// Create refund record
	record := models.NewPaymentRecord(payment.ID, "", payment.Method, payment.Amount, "refunded")
	if err := s.repo.CreatePaymentRecord(ctx, record); err != nil {
		return err
	}

	// Refund tokens to user
	if s.tokenService != nil {
		err = s.tokenService.Transfer(ctx, "platform", payment.UserID, payment.TokenType, float64(payment.Amount))
		if err != nil {
			return fmt.Errorf("failed to refund: %w", err)
		}
	}

	return nil
}

// ListUserPayments lists user payments
func (s *paymentService) ListUserPayments(ctx context.Context, userID string, page, pageSize int) ([]models.Payment, int64, error) {
	return s.repo.ListByUser(ctx, userID, page, pageSize)
}

// ListMerchantPayments lists merchant payments
func (s *paymentService) ListMerchantPayments(ctx context.Context, merchantID string, page, pageSize int) ([]models.Payment, int64, error) {
	return s.repo.ListByMerchant(ctx, merchantID, page, pageSize)
}

// HandleCallback handles payment callback
func (s *paymentService) HandleCallback(ctx context.Context, paymentID string, callbackData CallbackData) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		return errors.New("payment not found")
	}

	switch callbackData.Status {
	case "completed", "success":
		return s.ConfirmPayment(ctx, paymentID, callbackData.Confirmations)
	case "failed", "error":
		return s.FailPayment(ctx, paymentID, "CALLBACK_FAILED", "Payment failed according to callback")
	default:
		return errors.New("unknown callback status")
	}
}
