package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gaas-platform/backend/internal/ecommerce-workbench/unified"
)

// OrderAgent 订单Agent
type OrderAgent struct {
	llm LLMClient
}

// NewOrderAgent 创建订单Agent
func NewOrderAgent(llm LLMClient) *OrderAgent {
	return &OrderAgent{llm: llm}
}

// RefundApplication 退款申请
type RefundApplication struct {
	OrderID      string `json:"order_id"`
	Reason       string `json:"reason"`
	Amount       int64  `json:"amount"`
	CustomerNote string `json:"customer_note"`
}

// RefundDecision 退款决策
type RefundDecision struct {
	Approved      bool   `json:"approved"`
	Amount        int64  `json:"amount"`         // 批准金额
	Reason        string `json:"reason"`
	AutoApprove   bool   `json:"auto_approve"`   // 是否自动批准
	RequiresReview bool  `json:"requires_review"` // 需要人工审核
}

// AnalyzeRefund 退款预审
func (a *OrderAgent) AnalyzeRefund(ctx context.Context, refund *RefundApplication, order *unified.UnifiedOrder) (*RefundDecision, error) {
	prompt := fmt.Sprintf(`
分析以下退款申请，判断是否批准:

订单ID: %s
退款原因: %s
申请金额: %d元
客户备注: %s

订单信息:
- 订单金额: %d元
- 订单状态: %s
- 下单时间: %s
- 已发货: %v

请根据以下规则判断:
1. 金额是否合理（不超过订单金额）
2. 原因是否正当
3. 是否超过退款期限（下单超过30天需要审核）
4. 是否自动批准（金额<100元且原因正当）

输出JSON:
{
    "approved": true/false,
    "amount": 批准金额(分),
    "reason": 判断理由,
    "auto_approve": true/false,
    "requires_review": true/false
}
`, refund.OrderID, refund.Reason, refund.Amount/100, refund.CustomerNote,
		order.Total/100, order.Status, order.CreatedAt.Format("2006-01-02"),
		order.FulfillmentStatus == "shipped")

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var decision RefundDecision
	if err := json.Unmarshal([]byte(resp), &decision); err != nil {
		return nil, fmt.Errorf("failed to parse decision: %w", err)
	}

	return &decision, nil
}

// OrderRouter 订单路由
type OrderRouter struct {
	OrderID     string `json:"order_id"`
	RouteType   string `json:"route_type"`  // normal/priority/exception
	Warehouse   string `json:"warehouse"`
	ShippingWay string `json:"shipping_way"`
	Reason      string `json:"reason"`
}

// RouteOrder 订单自动分单
func (a *OrderAgent) RouteOrder(ctx context.Context, order *unified.UnifiedOrder) (*OrderRouter, error) {
	itemsStr := ""
	for _, item := range order.Items {
		itemsStr += fmt.Sprintf("- %s x%d\n", item.Name, item.Quantity)
	}

	prompt := fmt.Sprintf(`
分析以下订单，决定分单策略:

订单ID: %s
订单金额: %d元
配送地址: %s,%s,%s
商品:
%s
客户: %s

请判断:
1. 是否优先处理（金额>500元或会员）
2. 选择哪个仓库发货（就近原则）
3. 选择什么配送方式
4. 是否有异常需要人工处理

输出JSON:
{
    "route_type": "normal/priority/exception",
    "warehouse": "仓库代码",
    "shipping_way": "快递方式",
    "reason": "分单理由"
}
`, order.ID, order.Total/100,
		order.ShippingAddress.City, order.ShippingAddress.Province, order.ShippingAddress.Country,
		itemsStr,
		order.Customer.FirstName+" "+order.Customer.LastName)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var route OrderRouter
	if err := json.Unmarshal([]byte(resp), &route); err != nil {
		return &OrderRouter{
			OrderID:   order.ID,
			RouteType: "normal",
		}, nil
	}

	return &route, nil
}

// DetectFraud 检测订单异常/欺诈
func (a *OrderAgent) DetectFraud(ctx context.Context, order *unified.UnifiedOrder) (bool, string, error) {
	prompt := fmt.Sprintf(`
分析以下订单是否有异常:

订单ID: %s
客户: %s (%s)
邮箱: %s
电话: %s
配送地址: %s,%s,%s %s
订单金额: %d元
下单时间: %s

商品:
%s

请检查以下风险点:
1. 地址是否完整
2. 是否为高风险地区
3. 订单金额是否异常
4. 是否为新客户大额订单
5. 联系方式是否可疑

回答格式:
- 是否有风险: 是/否
- 风险等级: 高/中/低
- 具体原因: ...
`, order.ID,
		order.Customer.FirstName+" "+order.Customer.LastName,
		order.Customer.ID,
		order.Customer.Email,
		order.Customer.Phone,
		order.ShippingAddress.City,
		order.ShippingAddress.Province,
		order.ShippingAddress.Country,
		order.ShippingAddress.PostalCode,
		order.Total/100,
		order.CreatedAt.Format("2006-01-02 15:04"),
		formatOrderItems(order.Items))

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return false, "", err
	}

	isFraud := false
	if len(resp) > 0 && (strings.Contains(resp, "是") || strings.Contains(resp, "高")) {
		isFraud = true
	}

	return isFraud, resp, nil
}

// GenerateFulfillmentInstructions 生成发货说明
func (a *OrderAgent) GenerateFulfillmentInstructions(ctx context.Context, order *unified.UnifiedOrder, route *OrderRouter) (string, error) {
	prompt := fmt.Sprintf(`
为以下订单生成发货说明:

订单信息:
- 订单号: %s
- 仓库: %s
- 配送方式: %s
- 收货人: %s %s
- 地址: %s %s %s %s
- 电话: %s

商品:
%s

要求:
1. 清晰明确
2. 包含打包注意事项
3. 50-100字
`, order.ID,
		route.Warehouse,
		route.ShippingWay,
		order.ShippingAddress.FirstName,
		order.ShippingAddress.LastName,
		order.ShippingAddress.Province,
		order.ShippingAddress.City,
		order.ShippingAddress.Address1,
		order.ShippingAddress.PostalCode,
		order.ShippingAddress.Phone,
		formatOrderItems(order.Items))

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func formatOrderItems(items []unified.OrderItem) string {
	result := ""
	for _, item := range items {
		result += fmt.Sprintf("- %s (SKU: %s) x%d\n", item.Name, item.SKU, item.Quantity)
	}
	return result
}

// 订单状态
const (
	OrderStatusPending    = "pending"
	OrderStatusPaid       = "paid"
	OrderStatusShipped    = "shipped"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
	OrderStatusRefunded   = "refunded"
)

// 生成时间戳
func now() time.Time {
	return time.Now()
}
