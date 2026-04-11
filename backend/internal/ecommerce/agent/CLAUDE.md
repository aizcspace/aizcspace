# E-commerce Workbench - AI Agent

> 版本: v1.0 | 更新: 2026-03-28

## Agent类型

| Agent | 职责 | 触发 |
|-------|------|------|
| **ProductAgent** | 商品运营 | 上架/编辑/定价 |
| **OrderAgent** | 订单处理 | 新订单/退款 |
| **CustomerAgent** | 客服 | 评价/咨询 |
| **InsightsAgent** | 数据洞察 | 定时/查询 |

## ProductAgent

```go
type ProductAgent struct {
    llm LLMClient
}

// AI生成商品描述
func (a *ProductAgent) GenerateDescription(ctx context.Context, p *Product) (string, error) {
    prompt := fmt.Sprintf(`
请为以下商品生成简洁有力的描述：

商品名: %s
类目: %s
特点: %s

要求:
1. 突出核心卖点
2. 50-100字
3. 包含行动号召
`, p.Name, p.Category, strings.Join(p.Tags, ", "))
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return strings.TrimSpace(resp), err
}

// AI提取关键词
func (a *ProductAgent) ExtractKeywords(ctx context.Context, p *Product) ([]string, error) {
    prompt := fmt.Sprintf(`
从以下商品信息提取5-10个搜索关键词:

商品名: %s
描述: %s
类目: %s

输出JSON数组格式。
`, p.Name, p.Description, p.Category)
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return parseJSON[[]string](resp)
}

// AI智能定价
func (a *ProductAgent) SuggestPricing(ctx context.Context, p *Product, competitors []Competitor) (int64, error) {
    prompt := fmt.Sprintf(`
分析以下商品并给出定价建议:

商品: %s
成本: %d
竞品:
%s

考虑因素:
1. 竞品价格区间
2. 商品差异化价值
3. 市场定位

输出一个价格(整数，单位分)。
`, p.Name, p.Cost, formatCompetitors(competitors))
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return parsePrice(resp)
}
```

## CustomerAgent

```go
type CustomerAgent struct {
    llm LLMClient
}

// AI自动回复评价
func (a *CustomerAgent) AutoReplyReview(ctx context.Context, review *Review) (string, error) {
    prompt := fmt.Sprintf(`
根据以下评价生成回复:

评价: %s
评分: %d
商品: %s

要求:
1. 感谢购买
2. 正面评价: 表达感谢，鼓励复购
3. 负面评价: 道歉，提出解决方案
4. 30-50字
`, review.Content, review.Rating, review.ProductName)
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return strings.TrimSpace(resp), err
}

// 检测负面评价
func (a *CustomerAgent) DetectNegativeReview(ctx context.Context, review *Review) (bool, error) {
    prompt := fmt.Sprintf(`
判断以下评价是否为负面评价:

评价: %s
评分: %d

回答: "是" 或 "否"
`, review.Content, review.Rating)
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return strings.Contains(resp, "是"), err
}

// 生成FAQ
func (a *CustomerAgent) GenerateFAQ(ctx context.Context, p *Product) ([]FAQ, error) {
    prompt := fmt.Sprintf(`
为以下商品生成常见问题:

商品名: %s
描述: %s

生成5个常见问题及其答案，JSON格式。
`, p.Name, p.Description)
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return parseJSON[[]FAQ](resp)
}
```

## InsightsAgent

```go
type InsightsAgent struct {
    llm LLMClient
    analyticsRepo AnalyticsRepository
}

// 生成销售报告
func (a *InsightsAgent) GenerateSalesReport(ctx context.Context, shopID string, period string) (*Report, error) {
    data, err := a.analyticsRepo.GetSalesData(ctx, shopID, period)
    if err != nil {
        return nil, err
    }
    
    prompt := fmt.Sprintf(`
分析以下销售数据，生成报告:

时间周期: %s
数据: %s

生成包含:
1. 销售概览
2. 热销商品Top5
3. 问题分析
4. 改进建议
`, period, formatSalesData(data))
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return &Report{Content: resp, Data: data}, err
}

// 需求预测
func (a *InsightsAgent) PredictDemand(ctx context.Context, productID string) (*DemandForecast, error) {
    historical, err := a.analyticsRepo.GetSalesHistory(ctx, productID, 30)
    if err != nil {
        return nil, err
    }
    
    prompt := fmt.Sprintf(`
基于历史数据预测未来需求:

商品ID: %s
历史销量: %v

输出JSON:
{
    "next_7_days": [预估每日销量],
    "trend": "上升/平稳/下降",
    "confidence": 0.0-1.0,
    "reason": "预测理由"
}
`, productID, historical)
    
    resp, err := a.llm.ChatCompletion(ctx, prompt)
    return parseJSON[*DemandForecast](resp)
}
```

## AIT消耗

| 操作 | AIT消耗 |
|------|---------|
| 生成描述 | 0.002 AIT |
| 提取关键词 | 0.001 AIT |
| 智能定价 | 0.003 AIT |
| 自动回复 | 0.001 AIT |
| 生成报告 | 0.01 AIT |
| 需求预测 | 0.005 AIT |
