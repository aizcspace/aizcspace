// Package contract provides blockchain contract integration for launchpad
package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrDeploymentFailed     = errors.New("contract deployment failed")
	ErrContractNotFound     = errors.New("contract not found")
	ErrInvalidConfig        = errors.New("invalid contract configuration")
	ErrDeploymentInProgress = errors.New("deployment already in progress")
	ErrVerificationFailed   = errors.New("contract verification failed")
	ErrNetworkError         = errors.New("blockchain network error")
)

// ContractType 合约类型
type ContractType string

const (
	ContractTypeTokenSale ContractType = "token_sale"
	ContractTypeVesting   ContractType = "vesting"
	ContractTypeKYC       ContractType = "kyc"
	ContractTypeWhitelist ContractType = "whitelist"
)

// DeploymentStatus 部署状态
type DeploymentStatus string

const (
	DeploymentStatusPending     DeploymentStatus = "pending"
	DeploymentStatusDeploying   DeploymentStatus = "deploying"
	DeploymentStatusDeployed    DeploymentStatus = "deployed"
	DeploymentStatusVerifying   DeploymentStatus = "verifying"
	DeploymentStatusVerified    DeploymentStatus = "verified"
	DeploymentStatusFailed      DeploymentStatus = "failed"
	DeploymentStatusCancelled   DeploymentStatus = "cancelled"
)

// NetworkType 网络类型
type NetworkType string

const (
	NetworkTypeMainnet NetworkType = "mainnet"
	NetworkTypeTestnet NetworkType = "testnet"
	NetworkTypeDevnet  NetworkType = "devnet"
)

// DeploymentRecord 部署记录
type DeploymentRecord struct {
	ID              string           `gorm:"primaryKey;size:64" json:"id"`
	ProjectID       string           `gorm:"size:64;not null;index" json:"project_id"`
	ContractType    ContractType     `gorm:"size:32;not null" json:"contract_type"`
	Network         NetworkType      `gorm:"size:16;not null" json:"network"`
	Status          DeploymentStatus `gorm:"size:16;default:'pending'" json:"status"`
	ContractAddress string           `gorm:"size:128" json:"contract_address,omitempty"`
	TxHash          string           `gorm:"size:128" json:"tx_hash,omitempty"`
	DeployerAddress string           `gorm:"size:128" json:"deployer_address,omitempty"`
	GasUsed         uint64           `json:"gas_used,omitempty"`
	GasPrice        uint64           `json:"gas_price,omitempty"`
	ConfigJSON      string           `gorm:"type:text" json:"-"`
	Config          map[string]interface{} `gorm:"-" json:"config"`
	ErrorMessage    string           `gorm:"type:text" json:"error_message,omitempty"`
	VerifiedAt      *time.Time       `json:"verified_at,omitempty"`
	DeployedAt      *time.Time       `json:"deployed_at,omitempty"`
	CreatedAt       time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 表名
func (DeploymentRecord) TableName() string {
	return "launchpad_contract_deployments"
}

// BeforeSave 保存前处理
func (d *DeploymentRecord) BeforeSave(tx *gorm.DB) error {
	if d.Config != nil {
		data, err := json.Marshal(d.Config)
		if err != nil {
			return err
		}
		d.ConfigJSON = string(data)
	}
	return nil
}

// AfterFind 查询后处理
func (d *DeploymentRecord) AfterFind(tx *gorm.DB) error {
	if d.ConfigJSON != "" {
		return json.Unmarshal([]byte(d.ConfigJSON), &d.Config)
	}
	return nil
}

// TokenSaleConfig TokenSale合约配置
type TokenSaleConfig struct {
	ProjectName      string `json:"project_name"`
	TokenAddress     string `json:"token_address"`
	TokenSymbol      string `json:"token_symbol"`
	Price            uint64 `json:"price"`            // 每个代币的AIZC价格(8位小数)
	TokensForSale    uint64 `json:"tokens_for_sale"`
	MinPurchase      uint64 `json:"min_purchase"`
	MaxPurchase      uint64 `json:"max_purchase"`
	SoftCap          uint64 `json:"soft_cap"`
	HardCap          uint64 `json:"hard_cap"`
	StartTime        int64  `json:"start_time"`       // Unix时间戳
	EndTime          int64  `json:"end_time"`
	ClaimTime        int64  `json:"claim_time"`
	WhitelistEnabled bool   `json:"whitelist_enabled"`
	KYCRequired      bool   `json:"kyc_required"`
}

// VestingConfig Vesting合约配置
type VestingConfig struct {
	Beneficiary     string `json:"beneficiary"`
	TokenAddress    string `json:"token_address"`
	TotalAmount     uint64 `json:"total_amount"`
	StartTime       int64  `json:"start_time"`
	CliffDuration   uint64 `json:"cliff_duration"`   // 秒
	VestingDuration uint64 `json:"vesting_duration"` // 秒
	VestingType     uint8  `json:"vesting_type"`     // 1=线性, 2=阶梯, 3=指数
	StepCount       uint8  `json:"step_count"`
	Revocable       bool   `json:"revocable"`
}

// KYCConfig KYC合约配置
type KYCConfig struct {
	BasicValidity      uint64 `json:"basic_validity"`      // 秒
	AdvancedValidity   uint64 `json:"advanced_validity"`   // 秒
	EnterpriseValidity uint64 `json:"enterprise_validity"` // 秒
}

// WhitelistConfig 白名单合约配置
type WhitelistConfig struct {
	SaleID      uint64   `json:"sale_id"`
	Addresses   []string `json:"addresses"`
	MaxPurchase uint64   `json:"max_purchase,omitempty"`
}

// BlockchainClient 区块链客户端接口
type BlockchainClient interface {
	DeployTokenSale(ctx context.Context, config *TokenSaleConfig) (address string, txHash string, err error)
	DeployVesting(ctx context.Context, config *VestingConfig) (address string, txHash string, err error)
	DeployKYC(ctx context.Context, config *KYCConfig) (address string, txHash string, err error)
	DeployWhitelist(ctx context.Context, config *WhitelistConfig) (address string, txHash string, err error)
	VerifyContract(ctx context.Context, address string, sourceCode string) error
	GetTransactionReceipt(ctx context.Context, txHash string) (bool, uint64, error) // (success, gasUsed, error)
	EstimateGas(ctx context.Context, contractType ContractType, config interface{}) (uint64, error)
}

// Deployer 合约部署器
type Deployer struct {
	db      *gorm.DB
	logger  *slog.Logger
	client  BlockchainClient
	network NetworkType
}

// NewDeployer 创建合约部署器
func NewDeployer(db *gorm.DB, logger *slog.Logger, client BlockchainClient, network NetworkType) *Deployer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Deployer{
		db:      db,
		logger:  logger,
		client:  client,
		network: network,
	}
}

// DeployTokenSale 部署TokenSale合约
func (d *Deployer) DeployTokenSale(ctx context.Context, projectID string, config *TokenSaleConfig) (*DeploymentRecord, error) {
	// 验证配置
	if err := d.validateTokenSaleConfig(config); err != nil {
		return nil, err
	}

	// 创建部署记录
	record := &DeploymentRecord{
		ID:           uuid.New().String(),
		ProjectID:    projectID,
		ContractType: ContractTypeTokenSale,
		Network:      d.network,
		Status:       DeploymentStatusPending,
		Config: map[string]interface{}{
			"project_name":       config.ProjectName,
			"token_address":      config.TokenAddress,
			"token_symbol":       config.TokenSymbol,
			"price":              config.Price,
			"tokens_for_sale":    config.TokensForSale,
			"min_purchase":       config.MinPurchase,
			"max_purchase":       config.MaxPurchase,
			"soft_cap":           config.SoftCap,
			"hard_cap":           config.HardCap,
			"start_time":         config.StartTime,
			"end_time":           config.EndTime,
			"claim_time":         config.ClaimTime,
			"whitelist_enabled":  config.WhitelistEnabled,
			"kyc_required":       config.KYCRequired,
		},
	}

	if err := d.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to create deployment record: %w", err)
	}

	// 异步部署
	go d.executeDeployment(record.ID, func() (string, string, error) {
		return d.client.DeployTokenSale(ctx, config)
	})

	d.logger.Info("token sale deployment initiated",
		"deployment_id", record.ID,
		"project_id", projectID,
	)

	return record, nil
}

// DeployVesting 部署Vesting合约
func (d *Deployer) DeployVesting(ctx context.Context, projectID string, config *VestingConfig) (*DeploymentRecord, error) {
	// 验证配置
	if err := d.validateVestingConfig(config); err != nil {
		return nil, err
	}

	// 创建部署记录
	record := &DeploymentRecord{
		ID:           uuid.New().String(),
		ProjectID:    projectID,
		ContractType: ContractTypeVesting,
		Network:      d.network,
		Status:       DeploymentStatusPending,
		Config: map[string]interface{}{
			"beneficiary":      config.Beneficiary,
			"token_address":    config.TokenAddress,
			"total_amount":     config.TotalAmount,
			"start_time":       config.StartTime,
			"cliff_duration":   config.CliffDuration,
			"vesting_duration": config.VestingDuration,
			"vesting_type":     config.VestingType,
			"step_count":       config.StepCount,
			"revocable":        config.Revocable,
		},
	}

	if err := d.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to create deployment record: %w", err)
	}

	// 异步部署
	go d.executeDeployment(record.ID, func() (string, string, error) {
		return d.client.DeployVesting(ctx, config)
	})

	d.logger.Info("vesting deployment initiated",
		"deployment_id", record.ID,
		"project_id", projectID,
	)

	return record, nil
}

// DeployKYC 部署KYC合约
func (d *Deployer) DeployKYC(ctx context.Context, projectID string, config *KYCConfig) (*DeploymentRecord, error) {
	// 创建部署记录
	record := &DeploymentRecord{
		ID:           uuid.New().String(),
		ProjectID:    projectID,
		ContractType: ContractTypeKYC,
		Network:      d.network,
		Status:       DeploymentStatusPending,
		Config: map[string]interface{}{
			"basic_validity":       config.BasicValidity,
			"advanced_validity":    config.AdvancedValidity,
			"enterprise_validity":  config.EnterpriseValidity,
		},
	}

	if err := d.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to create deployment record: %w", err)
	}

	// 异步部署
	go d.executeDeployment(record.ID, func() (string, string, error) {
		return d.client.DeployKYC(ctx, config)
	})

	d.logger.Info("kyc deployment initiated",
		"deployment_id", record.ID,
		"project_id", projectID,
	)

	return record, nil
}

// DeployWhitelist 部署白名单合约
func (d *Deployer) DeployWhitelist(ctx context.Context, projectID string, config *WhitelistConfig) (*DeploymentRecord, error) {
	record := &DeploymentRecord{
		ID:           uuid.New().String(),
		ProjectID:    projectID,
		ContractType: ContractTypeWhitelist,
		Network:      d.network,
		Status:       DeploymentStatusPending,
		Config: map[string]interface{}{
			"sale_id":       config.SaleID,
			"addresses":     config.Addresses,
			"max_purchase":  config.MaxPurchase,
		},
	}

	if err := d.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to create deployment record: %w", err)
	}

	// 异步部署
	go d.executeDeployment(record.ID, func() (string, string, error) {
		return d.client.DeployWhitelist(ctx, config)
	})

	return record, nil
}

// executeDeployment 执行部署
func (d *Deployer) executeDeployment(deploymentID string, deployFunc func() (string, string, error)) {
	// 更新状态为部署中
	d.db.Model(&DeploymentRecord{}).
		Where("id = ?", deploymentID).
		Update("status", DeploymentStatusDeploying)

	// 执行部署
	address, txHash, err := deployFunc()

	if err != nil {
		d.logger.Error("deployment failed",
			"deployment_id", deploymentID,
			"error", err,
		)
		d.db.Model(&DeploymentRecord{}).
			Where("id = ?", deploymentID).
			Updates(map[string]interface{}{
				"status":        DeploymentStatusFailed,
				"error_message": err.Error(),
			})
		return
	}

	now := time.Now()
	d.db.Model(&DeploymentRecord{}).
		Where("id = ?", deploymentID).
		Updates(map[string]interface{}{
			"status":           DeploymentStatusDeployed,
			"contract_address": address,
			"tx_hash":          txHash,
			"deployed_at":      now,
		})

	d.logger.Info("deployment completed",
		"deployment_id", deploymentID,
		"address", address,
		"tx_hash", txHash,
	)

	// 等待交易确认并获取gas消耗
	go d.waitForConfirmation(deploymentID, txHash)
}

// waitForConfirmation 等待交易确认
func (d *Deployer) waitForConfirmation(deploymentID string, txHash string) {
	// 轮询等待交易确认
	for i := 0; i < 30; i++ {
		time.Sleep(2 * time.Second)

		success, gasUsed, err := d.client.GetTransactionReceipt(context.Background(), txHash)
		if err != nil {
			continue
		}

		if success {
			d.db.Model(&DeploymentRecord{}).
				Where("id = ?", deploymentID).
				Update("gas_used", gasUsed)
			break
		}
	}
}

// GetDeployment 获取部署记录
func (d *Deployer) GetDeployment(ctx context.Context, deploymentID string) (*DeploymentRecord, error) {
	var record DeploymentRecord
	if err := d.db.WithContext(ctx).First(&record, "id = ?", deploymentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrContractNotFound
		}
		return nil, err
	}
	return &record, nil
}

// GetProjectDeployments 获取项目的所有部署记录
func (d *Deployer) GetProjectDeployments(ctx context.Context, projectID string) ([]*DeploymentRecord, error) {
	var records []*DeploymentRecord
	if err := d.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// GetDeploymentsByStatus 获取指定状态的部署记录
func (d *Deployer) GetDeploymentsByStatus(ctx context.Context, status DeploymentStatus) ([]*DeploymentRecord, error) {
	var records []*DeploymentRecord
	if err := d.db.WithContext(ctx).
		Where("status = ?", status).
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// VerifyContract 验证合约
func (d *Deployer) VerifyContract(ctx context.Context, deploymentID string, sourceCode string) error {
	record, err := d.GetDeployment(ctx, deploymentID)
	if err != nil {
		return err
	}

	if record.Status != DeploymentStatusDeployed {
		return ErrDeploymentInProgress
	}

	// 更新状态为验证中
	d.db.Model(&DeploymentRecord{}).
		Where("id = ?", deploymentID).
		Update("status", DeploymentStatusVerifying)

	// 执行验证
	if err := d.client.VerifyContract(ctx, record.ContractAddress, sourceCode); err != nil {
		d.db.Model(&DeploymentRecord{}).
			Where("id = ?", deploymentID).
			Updates(map[string]interface{}{
				"status":        DeploymentStatusFailed,
				"error_message": err.Error(),
			})
		return ErrVerificationFailed
	}

	now := time.Now()
	d.db.Model(&DeploymentRecord{}).
		Where("id = ?", deploymentID).
		Updates(map[string]interface{}{
			"status":      DeploymentStatusVerified,
			"verified_at": now,
		})

	d.logger.Info("contract verified",
		"deployment_id", deploymentID,
		"address", record.ContractAddress,
	)

	return nil
}

// EstimateDeploymentCost 预估部署成本
func (d *Deployer) EstimateDeploymentCost(ctx context.Context, contractType ContractType, config interface{}) (uint64, error) {
	if d.client == nil {
		return 0, nil
	}
	return d.client.EstimateGas(ctx, contractType, config)
}

// CancelDeployment 取消部署
func (d *Deployer) CancelDeployment(ctx context.Context, deploymentID string) error {
	record, err := d.GetDeployment(ctx, deploymentID)
	if err != nil {
		return err
	}

	if record.Status != DeploymentStatusPending && record.Status != DeploymentStatusDeploying {
		return errors.New("cannot cancel deployment in current status")
	}

	return d.db.WithContext(ctx).Model(&DeploymentRecord{}).
		Where("id = ?", deploymentID).
		Update("status", DeploymentStatusCancelled).Error
}

// RetryDeployment 重试部署
func (d *Deployer) RetryDeployment(ctx context.Context, deploymentID string) (*DeploymentRecord, error) {
	record, err := d.GetDeployment(ctx, deploymentID)
	if err != nil {
		return nil, err
	}

	if record.Status != DeploymentStatusFailed && record.Status != DeploymentStatusCancelled {
		return nil, errors.New("can only retry failed or cancelled deployments")
	}

	// 重置状态
	record.Status = DeploymentStatusPending
	record.ErrorMessage = ""
	record.ContractAddress = ""
	record.TxHash = ""

	if err := d.db.WithContext(ctx).Save(record).Error; err != nil {
		return nil, err
	}

	// 根据合约类型重新部署
	switch record.ContractType {
	case ContractTypeTokenSale:
		config := &TokenSaleConfig{}
		if data, ok := record.Config["price"].(float64); ok {
			config.Price = uint64(data)
		}
		go d.executeDeployment(record.ID, func() (string, string, error) {
			return d.client.DeployTokenSale(ctx, config)
		})

	case ContractTypeVesting:
		config := &VestingConfig{}
		go d.executeDeployment(record.ID, func() (string, string, error) {
			return d.client.DeployVesting(ctx, config)
		})

	case ContractTypeKYC:
		config := &KYCConfig{}
		go d.executeDeployment(record.ID, func() (string, string, error) {
			return d.client.DeployKYC(ctx, config)
		})
	}

	return record, nil
}

// validateTokenSaleConfig 验证TokenSale配置
func (d *Deployer) validateTokenSaleConfig(config *TokenSaleConfig) error {
	if config.ProjectName == "" {
		return fmt.Errorf("%w: project name is required", ErrInvalidConfig)
	}
	if config.TokenAddress == "" {
		return fmt.Errorf("%w: token address is required", ErrInvalidConfig)
	}
	if config.Price == 0 {
		return fmt.Errorf("%w: price must be greater than 0", ErrInvalidConfig)
	}
	if config.TokensForSale == 0 {
		return fmt.Errorf("%w: tokens for sale must be greater than 0", ErrInvalidConfig)
	}
	if config.MinPurchase == 0 || config.MinPurchase > config.MaxPurchase {
		return fmt.Errorf("%w: invalid purchase range", ErrInvalidConfig)
	}
	if config.SoftCap == 0 || config.SoftCap > config.HardCap {
		return fmt.Errorf("%w: invalid cap range", ErrInvalidConfig)
	}
	if config.StartTime >= config.EndTime {
		return fmt.Errorf("%w: invalid time range", ErrInvalidConfig)
	}
	if config.ClaimTime < config.EndTime {
		return fmt.Errorf("%w: claim time must be after end time", ErrInvalidConfig)
	}
	return nil
}

// validateVestingConfig 验证Vesting配置
func (d *Deployer) validateVestingConfig(config *VestingConfig) error {
	if config.Beneficiary == "" {
		return fmt.Errorf("%w: beneficiary is required", ErrInvalidConfig)
	}
	if config.TokenAddress == "" {
		return fmt.Errorf("%w: token address is required", ErrInvalidConfig)
	}
	if config.TotalAmount == 0 {
		return fmt.Errorf("%w: total amount must be greater than 0", ErrInvalidConfig)
	}
	if config.VestingDuration == 0 {
		return fmt.Errorf("%w: vesting duration must be greater than 0", ErrInvalidConfig)
	}
	if config.CliffDuration > config.VestingDuration {
		return fmt.Errorf("%w: cliff duration cannot exceed vesting duration", ErrInvalidConfig)
	}
	if config.VestingType < 1 || config.VestingType > 3 {
		return fmt.Errorf("%w: invalid vesting type", ErrInvalidConfig)
	}
	if config.VestingType == 2 && config.StepCount == 0 {
		return fmt.Errorf("%w: step count required for step vesting", ErrInvalidConfig)
	}
	return nil
}

// GetDeploymentStats 获取部署统计
func (d *Deployer) GetDeploymentStats(ctx context.Context) (map[string]interface{}, error) {
	var stats struct {
		Total       int64
		Successful  int64
		Failed      int64
		Pending     int64
	}

	if err := d.db.WithContext(ctx).Model(&DeploymentRecord{}).Count(&stats.Total).Error; err != nil {
		return nil, err
	}

	d.db.WithContext(ctx).Model(&DeploymentRecord{}).
		Where("status = ?", DeploymentStatusVerified).Count(&stats.Successful)

	d.db.WithContext(ctx).Model(&DeploymentRecord{}).
		Where("status = ?", DeploymentStatusFailed).Count(&stats.Failed)

	d.db.WithContext(ctx).Model(&DeploymentRecord{}).
		Where("status IN ?", []DeploymentStatus{DeploymentStatusPending, DeploymentStatusDeploying}).
		Count(&stats.Pending)

	return map[string]interface{}{
		"total":       stats.Total,
		"successful":  stats.Successful,
		"failed":      stats.Failed,
		"pending":     stats.Pending,
		"success_rate": float64(stats.Successful) / float64(stats.Total) * 100,
	}, nil
}
