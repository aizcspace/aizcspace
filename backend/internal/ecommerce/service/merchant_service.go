// Package service provides business logic for ecommerce module
package service

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ecommerce/models"
	"gaas-platform/backend/internal/ecommerce/repository"
)

// MerchantService defines the interface for merchant business logic
type MerchantService interface {
	// Merchant management
	ApplyMerchant(ctx context.Context, req ApplyMerchantRequest) (*models.Merchant, error)
	GetMerchant(ctx context.Context, id string) (*models.Merchant, error)
	GetMerchantByUserID(ctx context.Context, userID string) (*models.Merchant, error)
	GetMerchantBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	UpdateMerchant(ctx context.Context, id string, req UpdateMerchantRequest) (*models.Merchant, error)
	ListMerchants(ctx context.Context, status models.MerchantStatus, page, pageSize int) ([]models.Merchant, int64, error)

	// Merchant status
	ApproveMerchant(ctx context.Context, id string, note string) error
	RejectMerchant(ctx context.Context, id string, reason string) error
	SuspendMerchant(ctx context.Context, id string, reason string) error

	// Settlement
	CreateSettlement(ctx context.Context, req CreateSettlementRequest) (*models.Settlement, error)
	GetSettlement(ctx context.Context, id string) (*models.Settlement, error)
	ListSettlements(ctx context.Context, merchantID string, page, pageSize int) ([]models.Settlement, int64, error)
	ProcessSettlement(ctx context.Context, settlementID string, txHash string) error
}

// ApplyMerchantRequest represents apply merchant request
type ApplyMerchantRequest struct {
	UserID          string `json:"user_id" binding:"required"`
	Name            string `json:"name" binding:"required"`
	Slug            string `json:"slug"`
	Description     string `json:"description"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	BusinessType    string `json:"business_type"`
	BusinessLicense string `json:"business_license"`
	TaxID           string `json:"tax_id"`
	Country         string `json:"country"`
	Province        string `json:"province"`
	City            string `json:"city"`
	Address         string `json:"address"`
}

// UpdateMerchantRequest represents update merchant request
type UpdateMerchantRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	Logo            string `json:"logo"`
	Banner          string `json:"banner"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	BusinessType    string `json:"business_type"`
	BusinessLicense string `json:"business_license"`
	TaxID           string `json:"tax_id"`
	Country         string `json:"country"`
	Province        string `json:"province"`
	City            string `json:"city"`
	Address         string `json:"address"`
	SettlementAccount string `json:"settlement_account"`
	SettlementMethod  string `json:"settlement_method"`
}

// CreateSettlementRequest represents create settlement request
type CreateSettlementRequest struct {
	MerchantID     string `json:"merchant_id" binding:"required"`
	TotalAmount    int64  `json:"total_amount" binding:"required,min=1"`
	MerchantAmount int64  `json:"merchant_amount" binding:"required,min=1"`
	PlatformFee    int64  `json:"platform_fee" binding:"required,min=0"`
}

// merchantService implements MerchantService
type merchantService struct {
	repo repository.MerchantRepository
}

// NewMerchantService creates a new merchant service
func NewMerchantService(repo repository.MerchantRepository) MerchantService {
	return &merchantService{repo: repo}
}

// ApplyMerchant applies to become a merchant
func (s *merchantService) ApplyMerchant(ctx context.Context, req ApplyMerchantRequest) (*models.Merchant, error) {
	// Check if user already has a merchant account
	existing, err := s.repo.GetByUserID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("user already has a merchant account")
	}

	merchant, err := models.NewMerchant(req.UserID, req.Name, req.Slug)
	if err != nil {
		return nil, err
	}

	merchant.Description = req.Description
	merchant.Email = req.Email
	merchant.Phone = req.Phone
	merchant.BusinessType = req.BusinessType
	merchant.BusinessLicense = req.BusinessLicense
	merchant.TaxID = req.TaxID
	merchant.Country = req.Country
	merchant.Province = req.Province
	merchant.City = req.City
	merchant.Address = req.Address

	if err := s.repo.Create(ctx, merchant); err != nil {
		return nil, err
	}

	return merchant, nil
}

// GetMerchant gets merchant by ID
func (s *merchantService) GetMerchant(ctx context.Context, id string) (*models.Merchant, error) {
	return s.repo.GetByID(ctx, id)
}

// GetMerchantByUserID gets merchant by user ID
func (s *merchantService) GetMerchantByUserID(ctx context.Context, userID string) (*models.Merchant, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// GetMerchantBySlug gets merchant by slug
func (s *merchantService) GetMerchantBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	return s.repo.GetBySlug(ctx, slug)
}

// UpdateMerchant updates merchant info
func (s *merchantService) UpdateMerchant(ctx context.Context, id string, req UpdateMerchantRequest) (*models.Merchant, error) {
	merchant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if merchant == nil {
		return nil, errors.New("merchant not found")
	}

	if req.Name != "" {
		merchant.Name = req.Name
	}
	if req.Description != "" {
		merchant.Description = req.Description
	}
	if req.Logo != "" {
		merchant.Logo = req.Logo
	}
	if req.Banner != "" {
		merchant.Banner = req.Banner
	}
	if req.Email != "" {
		merchant.Email = req.Email
	}
	if req.Phone != "" {
		merchant.Phone = req.Phone
	}
	if req.BusinessType != "" {
		merchant.BusinessType = req.BusinessType
	}
	if req.BusinessLicense != "" {
		merchant.BusinessLicense = req.BusinessLicense
	}
	if req.TaxID != "" {
		merchant.TaxID = req.TaxID
	}
	if req.Country != "" {
		merchant.Country = req.Country
	}
	if req.Province != "" {
		merchant.Province = req.Province
	}
	if req.City != "" {
		merchant.City = req.City
	}
	if req.Address != "" {
		merchant.Address = req.Address
	}
	if req.SettlementAccount != "" {
		merchant.SettlementAccount = req.SettlementAccount
	}
	if req.SettlementMethod != "" {
		merchant.SettlementMethod = req.SettlementMethod
	}

	if err := s.repo.Update(ctx, merchant); err != nil {
		return nil, err
	}

	return merchant, nil
}

// ListMerchants lists merchants
func (s *merchantService) ListMerchants(ctx context.Context, status models.MerchantStatus, page, pageSize int) ([]models.Merchant, int64, error) {
	return s.repo.List(ctx, status, page, pageSize)
}

// ApproveMerchant approves a merchant
func (s *merchantService) ApproveMerchant(ctx context.Context, id string, note string) error {
	merchant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if merchant == nil {
		return errors.New("merchant not found")
	}

	merchant.Approve(note)
	return s.repo.Update(ctx, merchant)
}

// RejectMerchant rejects a merchant
func (s *merchantService) RejectMerchant(ctx context.Context, id string, reason string) error {
	merchant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if merchant == nil {
		return errors.New("merchant not found")
	}

	merchant.Reject(reason)
	return s.repo.Update(ctx, merchant)
}

// SuspendMerchant suspends a merchant
func (s *merchantService) SuspendMerchant(ctx context.Context, id string, reason string) error {
	merchant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if merchant == nil {
		return errors.New("merchant not found")
	}

	merchant.Suspend(reason)
	return s.repo.Update(ctx, merchant)
}

// CreateSettlement creates a settlement
func (s *merchantService) CreateSettlement(ctx context.Context, req CreateSettlementRequest) (*models.Settlement, error) {
	settlement, err := models.NewSettlement(req.MerchantID, req.TotalAmount, req.MerchantAmount, req.PlatformFee)
	if err != nil {
		return nil, err
	}

	if err := s.repo.CreateSettlement(ctx, settlement); err != nil {
		return nil, err
	}

	return settlement, nil
}

// GetSettlement gets settlement by ID
func (s *merchantService) GetSettlement(ctx context.Context, id string) (*models.Settlement, error) {
	return s.repo.GetSettlementByID(ctx, id)
}

// ListSettlements lists settlements
func (s *merchantService) ListSettlements(ctx context.Context, merchantID string, page, pageSize int) ([]models.Settlement, int64, error) {
	return s.repo.ListSettlements(ctx, merchantID, page, pageSize)
}

// ProcessSettlement processes a settlement
func (s *merchantService) ProcessSettlement(ctx context.Context, settlementID string, txHash string) error {
	settlement, err := s.repo.GetSettlementByID(ctx, settlementID)
	if err != nil {
		return err
	}
	if settlement == nil {
		return errors.New("settlement not found")
	}

	if settlement.Status != models.SettlementStatusPending {
		return errors.New("settlement is not pending")
	}

	settlement.MarkAsProcessing()
	if err := s.repo.UpdateSettlementStatus(ctx, settlementID, settlement.Status); err != nil {
		return err
	}

	// In real implementation, this would trigger blockchain transfer
	// For now, just mark as completed
	settlement.MarkAsCompleted(txHash)
	return s.repo.UpdateSettlementStatus(ctx, settlementID, settlement.Status)
}
