package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

)

// InsightsAgent 数据洞察Agent
type InsightsAgent struct {
	llm LLMClient
}

// NewInsightsAgent 创建数据洞察Agent
func NewInsightsAgent(llm LLMClient) *InsightsAgent {
	return &InsightsAgent{llm: llm}
}

// SalesData 销售数据
type SalesData struct {
	Date        string `json:"date"`
	Revenue     int64  `json:"revenue"`      // 分
	Orders      int    `json:"orders"`
	Customers   int    `json:"customers"`
	AverageAge  int64  `json:"average_age"`  // 秒
}

// Report 报告
type Report struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	Summary     string `json:"summary"`
	Metrics     map[string]interface{} `json:"metrics"`
	GeneratedAt time.Time `json:"generated_at"`
}

// DemandForecast 需求预测
type DemandForecast struct {
	Next7Days   []int     `json:"next_7_days"`
	Trend       string    `json:"trend"`      // 上升/平稳/下降
	Confidence  float64   `json:"confidence"` // 0.0-1.0
	Reason      string    `json:"reason"`
}

// CompetitorInsight 竞品洞察
type CompetitorInsight struct {
	Name        string `json:"name"`
	Strengths   []string `json:"strengths"`
	Weaknesses  []string `json:"weaknesses"`
	Pricing     string `json:"pricing"`
	MarketShare string `json:"market_share"`
}

// GenerateSalesReport 生成销售报告
func (a *InsightsAgent) GenerateSalesReport(ctx context.Context, shopID string, period string, salesData []SalesData) (*Report, error) {
	dataStr := formatSalesData(salesData)

	prompt := fmt.Sprintf(`
分析以下销售数据，生成详细报告:

时间周期: %s
数据:
%s

生成包含:
1. 销售概览（总营收、订单数、客单价）
2. 销售趋势分析
3. 热销商品Top5
4. 问题分析
5. 改进建议

输出JSON格式:
{
    "title": "报告标题",
    "content": "详细分析内容",
    "summary": "执行摘要",
    "metrics": {"total_revenue": xxx, "total_orders": xxx, ...}
}
`, period, dataStr)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var report Report
	if err := json.Unmarshal([]byte(resp), &report); err != nil {
		// 如果解析失败，构建基本报告
		report = Report{
			Title:       fmt.Sprintf("%s销售报告", period),
			Content:    resp,
			GeneratedAt: time.Now(),
		}
	}

	return &report, nil
}

// PredictDemand 需求预测
func (a *InsightsAgent) PredictDemand(ctx context.Context, productID string, productName string, salesHistory []SalesData) (*DemandForecast, error) {
	historyStr := formatSalesData(salesHistory)

	prompt := fmt.Sprintf(`
基于历史数据预测未来需求:

商品ID: %s
商品名: %s
历史销量:
%s

输出JSON格式:
{
    "next_7_days": [预估每日销量数组],
    "trend": "上升/平稳/下降",
    "confidence": 0.0-1.0,
    "reason": "预测理由"
}
`, productID, productName, historyStr)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var forecast DemandForecast
	if err := json.Unmarshal([]byte(resp), &forecast); err != nil {
		return nil, fmt.Errorf("failed to parse forecast: %w", err)
	}

	return &forecast, nil
}

// AnalyzeCompetitors 竞品分析
func (a *InsightsAgent) AnalyzeCompetitors(ctx context.Context, category string, competitorData []CompetitorInsight) (*Report, error) {
	var compStr strings.Builder
	for i, c := range competitorData {
		compStr.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, c.Name))
		compStr.WriteString(fmt.Sprintf("   优势: %s\n", strings.Join(c.Strengths, ", ")))
		compStr.WriteString(fmt.Sprintf("   劣势: %s\n", strings.Join(c.Weaknesses, ", ")))
		compStr.WriteString(fmt.Sprintf("   价格: %s\n", c.Pricing))
	}

	prompt := fmt.Sprintf(`
分析以下类目的竞品情况:

类目: %s
竞品信息:
%s

生成竞品分析报告，包含:
1. 市场竞争格局
2. 主要竞品优劣势
3. 定价策略分析
4. 市场机会
5. 建议

`, category, compStr.String())

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	return &Report{
		Title:       fmt.Sprintf("%s竞品分析报告", category),
		Content:     resp,
		GeneratedAt: time.Now(),
	}, nil
}

// AnalyzeCustomerBehavior 分析客户行为
func (a *InsightsAgent) AnalyzeCustomerBehavior(ctx context.Context, shopID string, behaviorData map[string]interface{}) (*Report, error) {
	dataStr := ""
	if behaviorData != nil {
		data, _ := json.Marshal(behaviorData)
		dataStr = string(data)
	}

	prompt := fmt.Sprintf(`
分析以下客户行为数据:

店铺ID: %s
行为数据:
%s

生成分析报告，包含:
1. 客户画像
2. 购买行为模式
3. 复购率分析
4. 客户流失风险
5. 提升建议

`, shopID, dataStr)

	resp, err := a.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, err
	}

	return &Report{
		Title:       "客户行为分析报告",
		Content:     resp,
		GeneratedAt: time.Now(),
	}, nil
}

// 辅助函数
func formatSalesData(data []SalesData) string {
	var sb strings.Builder
	for _, d := range data {
		sb.WriteString(fmt.Sprintf("- 日期: %s | 营收: %d元 | 订单: %d | 客户: %d\n",
			d.Date, d.Revenue/100, d.Orders, d.Customers))
	}
	return sb.String()
}

// CalculateMetrics 计算基础指标
func CalculateMetrics(salesData []SalesData) map[string]interface{} {
	var totalRevenue int64
	var totalOrders int
	_ = make(map[string]int)

	for _, d := range salesData {
		totalRevenue += d.Revenue
		totalOrders += d.Orders
	}

	avgOrderValue := int64(0)
	if totalOrders > 0 {
		avgOrderValue = totalRevenue / int64(totalOrders)
	}

	return map[string]interface{}{
		"total_revenue":     totalRevenue,
		"total_orders":      totalOrders,
		"average_order_value": avgOrderValue,
		"period_days":       len(salesData),
	}
}
