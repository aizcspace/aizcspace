package crowd

// AllocationService 配额服务
type AllocationService struct{}

// NewAllocationService 创建配额服务
func NewAllocationService() *AllocationService {
	return &AllocationService{}
}

// CalculateAllocation 计算用户配额
func (s *AllocationService) CalculateAllocation(userLevel string, totalAmount int64) int64 {
	// 根据用户等级计算配额
	// 预留配额计算逻辑
	switch userLevel {
	case "vip":
		return totalAmount / 10 // VIP用户10%配额
	case "premium":
		return totalAmount / 20 // Premium用户5%配额
	default:
		return totalAmount / 100 // 普通用户1%配额
	}
}
