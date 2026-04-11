// Package repository provides data access for ecommerce module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gorm.io/gorm"
)

// PaymentRepository defines the interface for payment data access
type PaymentRepository interface {
	// Payment CRUD
	Create(ctx context.Context, payment *models.Payment) error
	GetByID(ctx context.Context, id string) (*models.Payment, error)
	GetByOrderID(ctx context.Context, orderID string) (*models.Payment, error)
	Update(ctx context.Context, payment *models.Payment) error

	// Payment listing
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]models.Payment, int64, error)
	ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Payment, int64, error)

	// Payment records
	CreatePaymentRecord(ctx context.Context, record *models.PaymentRecord) error
	ListPaymentRecords(ctx context.Context, paymentID string) ([]models.PaymentRecord, error)

	// Callbacks
	CreateCallback(ctx context.Context, callback *models.PaymentCallback) error
	UpdateCallback(ctx context.Context, callback *models.PaymentCallback) error
}

// paymentRepository implements PaymentRepository
type paymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

// Create creates a new payment
func (r *paymentRepository) Create(ctx context.Context, payment *models.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

// GetByID gets payment by ID
func (r *paymentRepository) GetByID(ctx context.Context, id string) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.WithContext(ctx).First(&payment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &payment, nil
}

// GetByOrderID gets payment by order ID
func (r *paymentRepository) GetByOrderID(ctx context.Context, orderID string) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.WithContext(ctx).First(&payment, "order_id = ?", orderID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &payment, nil
}

// Update updates a payment
func (r *paymentRepository) Update(ctx context.Context, payment *models.Payment) error {
	return r.db.WithContext(ctx).Save(payment).Error
}

// ListByUser lists payments by user
func (r *paymentRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]models.Payment, int64, error) {
	var payments []models.Payment
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Payment{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&payments).Error
	if err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

// ListByMerchant lists payments by merchant
func (r *paymentRepository) ListByMerchant(ctx context.Context, merchantID string, page, pageSize int) ([]models.Payment, int64, error) {
	var payments []models.Payment
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Payment{}).Where("merchant_id = ?", merchantID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Order("created_at DESC").
		Limit(pageSize).Offset(offset).Find(&payments).Error
	if err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

// CreatePaymentRecord creates a payment record
func (r *paymentRepository) CreatePaymentRecord(ctx context.Context, record *models.PaymentRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// ListPaymentRecords lists payment records
func (r *paymentRepository) ListPaymentRecords(ctx context.Context, paymentID string) ([]models.PaymentRecord, error) {
	var records []models.PaymentRecord
	err := r.db.WithContext(ctx).
		Where("payment_id = ?", paymentID).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}

// CreateCallback creates a callback record
func (r *paymentRepository) CreateCallback(ctx context.Context, callback *models.PaymentCallback) error {
	return r.db.WithContext(ctx).Create(callback).Error
}

// UpdateCallback updates a callback record
func (r *paymentRepository) UpdateCallback(ctx context.Context, callback *models.PaymentCallback) error {
	return r.db.WithContext(ctx).Save(callback).Error
}
