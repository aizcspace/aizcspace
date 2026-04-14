// Package crowd provides crowdfunding functionality
package crowd

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// SaleStatus 销售状态
type SaleStatus string

const (
	SaleStatusPending   SaleStatus = "pending"
	SaleStatusActive    SaleStatus = "active"
	SaleStatusEnded     SaleStatus = "ended"
	SaleStatusCancelled SaleStatus = "cancelled"
)

// Sale 销售
type Sale struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	StartTime time.Time  `json:"start_time"`
	EndTime   time.Time  `json:"end_time"`
	MinRaise  int64      `json:"min_raise"`
	MaxRaise  int64      `json:"max_raise"`
	Status    SaleStatus `json:"status"`
}

// SaleService 销售服务
type SaleService struct{}

// NewSaleService 创建销售服务
func NewSaleService() *SaleService {
	return &SaleService{}
}

// CreateSale 创建众筹销售
func (s *SaleService) CreateSale(ctx context.Context, projectID string, startTime, endTime time.Time, minRaise, maxRaise int64) (*Sale, error) {
	sale := &Sale{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		StartTime: startTime,
		EndTime:   endTime,
		MinRaise:  minRaise,
		MaxRaise:  maxRaise,
		Status:    SaleStatusPending,
	}
	return sale, nil
}

// GetSale 获取销售信息
func (s *SaleService) GetSale(ctx context.Context, saleID string) (*Sale, error) {
	// 预留查询逻辑: 实际生产环境应从数据库或缓存查询
	return nil, fmt.Errorf("sale not found: %s", saleID)
}

// CalculateSalePrice 计算销售价格
func (s *SaleService) CalculateSalePrice(sale *Sale, amount int64) (cost int64, err error) {
	// 按比例计算众筹成本
	if sale.MaxRaise <= 0 {
		return 0, nil
	}
	ratio := float64(amount) / float64(sale.MaxRaise)
	cost = int64(float64(sale.MinRaise) * ratio)
	return cost, nil
}
