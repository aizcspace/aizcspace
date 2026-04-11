package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gaas-platform/backend/internal/ecommerce-workbench/unified"
)

// LLMClient LLM接口
type LLMClient interface {
	ChatCompletion(ctx context.Context, prompt string) (string, error)
}

// ProductAgent 商品运营Agent
type ProductAgent struct {
	llm LLMClient
}

// NewProductAgent 创建商品运营Agent
func NewProductAgent(llm LLMClient) *ProductAgent {
	return &ProductAgent{llm: llm}
}

// GenerateDescription AI生成商品描述
func (a *ProductAgent) GenerateDescription(ctx context.Context, product *unified.UnifiedProduct) (string, error) {
	prompt := fmt.Sprintf(`
请为以下商品生成简洁有力的描述：

商品名: %s
类目: %s
特点: %s

要求:
1. 突出核心卖点
2. 50-100字
3. 包含行动号召
4. 使用中文
`, product.Name, product.CategoryL1, strings.Join(product.Tags, ", "))

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp), nil
}

// ExtractKeywords AI提取关键词
func (a *ProductAgent) ExtractKeywords(ctx context.Context, product *unified.UnifiedProduct) ([]string, error) {
	prompt := fmt.Sprintf(`
从以下商品信息提取5-10个搜索关键词:

商品名: %s
描述: %s
类目: %s

输出JSON数组格式，中文关键词。
`, product.Name, product.Description, product.CategoryL1)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	// 尝试解析JSON
	var keywords []string
	if err := json.Unmarshal([]byte(resp), &keywords); err != nil {
		// 如果不是JSON，尝试简单解析
		lines := strings.Split(resp, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			line = strings.Trim(line, "-、* ")
			if line != "" {
				keywords = append(keywords, line)
			}
		}
	}

	return keywords, nil
}

// SuggestPricing AI智能定价
func (a *ProductAgent) SuggestPricing(ctx context.Context, product *unified.UnifiedProduct, cost int64, competitors []CompetitorPrice) (int64, error) {
	var compStr strings.Builder
	for _, c := range competitors {
		compStr.WriteString(fmt.Sprintf("- %s: %d元\n", c.Name, c.Price/100))
	}

	prompt := fmt.Sprintf(`
分析以下商品并给出定价建议:

商品: %s
成本: %d元
竞品:
%s

考虑因素:
1. 竞品价格区间
2. 商品差异化价值
3. 市场定位

输出一个价格(整数，单位元)。
`, product.Name, cost/100, compStr.String())

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return 0, err
	}

	// 解析价格
	price := parsePriceFromResponse(resp)
	return price * 100, nil // 转换回分
}

// OptimizeInventory AI优化库存
func (a *ProductAgent) OptimizeInventory(ctx context.Context, product *unified.UnifiedProduct, salesHistory []SalesRecord) (int, error) {
	historyStr := formatSalesHistory(salesHistory)

	prompt := fmt.Sprintf(`
分析以下商品的历史销售数据，给出库存建议:

商品: %s
当前库存: %d
历史销售:
%s

考虑因素:
1. 销售趋势
2. 季节性
3. 补货周期

输出一个建议库存数量(整数)。
`, product.Name, getTotalInventory(product), historyStr)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return 0, err
	}

	// 解析建议
	var suggested int
	fmt.Sscanf(resp, "%d", &suggested)
	return suggested, nil
}

// 生成营销文案
func (a *ProductAgent) GenerateMarketingCopy(ctx context.Context, product *unified.UnifiedProduct) (string, error) {
	prompt := fmt.Sprintf(`
为以下商品生成营销文案:

商品名: %s
类目: %s
目标用户: %s

要求:
1. 吸引眼球的标题
2. 突出卖点的正文
3. 催单的行动号召
4. 适合社交媒体传播
5. 50-150字
6. 使用中文
`, product.Name, product.CategoryL1, strings.Join(product.TargetUsers, ", "))

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp), nil
}

// 辅助类型
type CompetitorPrice struct {
	Name  string
	Price int64 // 分
}

type SalesRecord struct {
	Date     string
	Quantity int
}

func parsePriceFromResponse(resp string) int64 {
	// 尝试提取数字
	resp = strings.TrimSpace(resp)
	for _, c := range resp {
		if c >= '0' && c <= '9' {
			var price int64
			fmt.Sscanf(string(c), "%d", &price)
			return price
		}
	}
	return 0
}

func getTotalInventory(product *unified.UnifiedProduct) int {
	total := 0
	for _, inv := range product.Variants {
		for _, q := range inv.Inventory {
			total += q
		}
	}
	return total
}

func formatSalesHistory(records []SalesRecord) string {
	var sb strings.Builder
	for _, r := range records {
		sb.WriteString(fmt.Sprintf("- %s: 销量%d\n", r.Date, r.Quantity))
	}
	return sb.String()
}
