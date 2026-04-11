package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gaas-platform/backend/internal/ecommerce-workbench/unified"
)

// CustomerAgent 客服Agent
type CustomerAgent struct {
	llm LLMClient
}

// NewCustomerAgent 创建客服Agent
func NewCustomerAgent(llm LLMClient) *CustomerAgent {
	return &CustomerAgent{llm: llm}
}

// Review 评价结构
type Review struct {
	ID         string
	Content    string
	Rating     int
	ProductID  string
	ProductName string
	CustomerName string
	CreatedAt  string
}

// FAQ 常见问题
type FAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// AutoReplyReview AI自动回复评价
func (a *CustomerAgent) AutoReplyReview(ctx context.Context, review *Review) (string, error) {
	var sentiment string
	if review.Rating >= 4 {
		sentiment = "正面评价"
	} else if review.Rating >= 3 {
		sentiment = "中性评价"
	} else {
		sentiment = "负面评价"
	}

	prompt := fmt.Sprintf(`
根据以下评价生成回复:

评价: %s
评分: %d星(%s)
商品: %s
客户: %s

要求:
1. 感谢购买
2. 正面评价: 表达感谢，鼓励复购
3. 负面评价: 道歉，提出解决方案
4. 30-50字
5. 使用中文
6. 语气亲切专业
`, review.Content, review.Rating, sentiment, review.ProductName, review.CustomerName)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp), nil
}

// DetectNegativeReview 检测负面评价
func (a *CustomerAgent) DetectNegativeReview(ctx context.Context, review *Review) (bool, error) {
	prompt := fmt.Sprintf(`
判断以下评价是否为负面评价（负面评价包括：投诉、质量问题、不满意等）:

评价: %s
评分: %d

回答: "是" 或 "否"
`, review.Content, review.Rating)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return false, err
	}

	return strings.Contains(resp, "是"), nil
}

// GenerateFAQ 为商品生成FAQ
func (a *CustomerAgent) GenerateFAQ(ctx context.Context, product *unified.UnifiedProduct) ([]FAQ, error) {
	prompt := fmt.Sprintf(`
为以下商品生成常见问题及答案:

商品名: %s
描述: %s
类目: %s

生成5个常见问题及其答案，JSON格式:
[{"question": "问题1", "answer": "答案1"}, ...]

要求:
1. 问题要实际常见
2. 答案要具体有用
3. 使用中文
`, product.Name, product.Description, product.CategoryL1)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	// 尝试解析JSON
	var faqs []FAQ
	if err := json.Unmarshal([]byte(resp), &faqs); err != nil {
		return nil, fmt.Errorf("failed to parse FAQ: %w", err)
	}

	return faqs, nil
}

// HandleCustomerMessage 处理客户咨询
func (a *CustomerAgent) HandleCustomerMessage(ctx context.Context, customerID string, message string, contextData map[string]interface{}) (string, error) {
	contextStr := ""
	if contextData != nil {
		data, _ := json.Marshal(contextData)
		contextStr = string(data)
	}

	prompt := fmt.Sprintf(`
你是一个专业的电商客服，请回复客户咨询:

客户ID: %s
客户消息: %s

相关上下文:
%s

要求:
1. 回答专业、友好
2. 积极解决问题
3. 必要时引导购买
4. 30-100字
5. 使用中文
`, customerID, message, contextStr)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp), nil
}

// GenerateRefundReply 生成退款回复
func (a *CustomerAgent) GenerateRefundReply(ctx context.Context, reason string, orderAmount int64) (string, error) {
	prompt := fmt.Sprintf(`
根据以下退款原因生成回复:

退款原因: %s
订单金额: %d元

要求:
1. 表达歉意
2. 说明处理方式
3. 承诺处理时间
4. 30-50字
5. 使用中文
`, reason, orderAmount/100)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp), nil
}
