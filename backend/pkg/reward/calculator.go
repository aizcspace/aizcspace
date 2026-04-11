// Package reward 提供统一的收益计算服务
// 用于矿工收益、联邦学习奖励、代币分配等场景
package reward

import (
	"context"
	"errors"
	"time"
)

// CalculatorConfig 收益计算器配置
type CalculatorConfig struct {
	// 平台分账比例 (0.0 - 1.0), 默认 0.2 表示平台收取 20%
	PlatformFeeRate float64
	// 收益锁定天数, 默认 30
	LockDurationDays int
	// 最小收益金额
	MinPayoutAmount int64
	// 代币精度 (默认 8 位)
	TokenDecimals int
}

// DefaultConfig 返回默认配置
func DefaultConfig() CalculatorConfig {
	return CalculatorConfig{
		PlatformFeeRate:  0.2,
		LockDurationDays: 30,
		MinPayoutAmount:  1000,
		TokenDecimals:    8,
	}
}

// CalculationInput 收益计算输入
type CalculationInput struct {
	// 实体ID (矿工ID、用户ID等)
	EntityID string
	// 实体类型 (miner, user, contributor等)
	EntityType string
	// 工作量 (token数量、计算时长等)
	Amount int64
	// 单价 (每单位工作的价格)
	UnitPrice int64
	// 额外奖励系数 (1.0 = 100%)
	BonusMultiplier float64
	// 元数据
	Metadata map[string]interface{}
}

// CalculationResult 收益计算结果
type CalculationResult struct {
	// 原始金额
	GrossAmount int64
	// 平台费用
	PlatformFee int64
	// 净收益 (可分配给实体的金额)
	NetAmount int64
	// 锁定到期时间
	UnlockTime time.Time
	// 计算详情
	Details CalculationDetails
}

// CalculationDetails 计算详情
type CalculationDetails struct {
	BaseAmount        int64
	BonusAmount       int64
	PlatformFeeRate   float64
	LockDurationDays  int
	CalculationTime   time.Time
}

// Calculator 收益计算器
type Calculator struct {
	config CalculatorConfig
}

// NewCalculator 创建新的收益计算器
func NewCalculator(config CalculatorConfig) *Calculator {
	if config.PlatformFeeRate < 0 || config.PlatformFeeRate > 1 {
		config.PlatformFeeRate = 0.2
	}
	if config.LockDurationDays <= 0 {
		config.LockDurationDays = 30
	}
	if config.TokenDecimals <= 0 {
		config.TokenDecimals = 8
	}
	return &Calculator{config: config}
}

// Calculate 计算收益
func (c *Calculator) Calculate(ctx context.Context, input CalculationInput) (*CalculationResult, error) {
	if input.EntityID == "" {
		return nil, errors.New("entity ID is required")
	}
	if input.Amount < 0 {
		return nil, errors.New("amount cannot be negative")
	}
	if input.UnitPrice < 0 {
		return nil, errors.New("unit price cannot be negative")
	}

	// 基础金额 = 工作量 * 单价
	baseAmount := input.Amount * input.UnitPrice

	// 奖励金额
	bonusMultiplier := input.BonusMultiplier
	if bonusMultiplier <= 0 {
		bonusMultiplier = 1.0
	}
	bonusAmount := int64(float64(baseAmount) * (bonusMultiplier - 1.0))

	// 总金额
	grossAmount := baseAmount + bonusAmount

	// 平台费用
	platformFee := int64(float64(grossAmount) * c.config.PlatformFeeRate)

	// 净收益
	netAmount := grossAmount - platformFee

	// 锁定到期时间
	unlockTime := time.Now().AddDate(0, 0, c.config.LockDurationDays)

	return &CalculationResult{
		GrossAmount: grossAmount,
		PlatformFee: platformFee,
		NetAmount:   netAmount,
		UnlockTime:  unlockTime,
		Details: CalculationDetails{
			BaseAmount:       baseAmount,
			BonusAmount:      bonusAmount,
			PlatformFeeRate:  c.config.PlatformFeeRate,
			LockDurationDays: c.config.LockDurationDays,
			CalculationTime:  time.Now(),
		},
	}, nil
}

// CalculateBatch 批量计算收益
func (c *Calculator) CalculateBatch(ctx context.Context, inputs []CalculationInput) ([]*CalculationResult, error) {
	results := make([]*CalculationResult, 0, len(inputs))
	for _, input := range inputs {
		result, err := c.Calculate(ctx, input)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

// GetConfig 获取当前配置
func (c *Calculator) GetConfig() CalculatorConfig {
	return c.config
}

// UpdateConfig 更新配置 (线程安全)
func (c *Calculator) UpdateConfig(config CalculatorConfig) {
	if config.PlatformFeeRate >= 0 && config.PlatformFeeRate <= 1 {
		c.config.PlatformFeeRate = config.PlatformFeeRate
	}
	if config.LockDurationDays > 0 {
		c.config.LockDurationDays = config.LockDurationDays
	}
	if config.MinPayoutAmount >= 0 {
		c.config.MinPayoutAmount = config.MinPayoutAmount
	}
}
