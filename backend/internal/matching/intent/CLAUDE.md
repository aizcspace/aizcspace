# Matching Engine - 意图理解模块

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

意图理解模块负责解析用户的搜索查询，理解其真实需求。

## 核心能力

```
用户查询 → 意图分类 → 实体提取 → 结构化需求
```

## 意图分类

```go
// intent/classifier.go
type IntentClassifier struct {
    llm LLMClient
}

type Intent string

const (
    IntentSearch         Intent = "search"          // 搜索特定商品
    IntentRecommend      Intent = "recommend"      // 需要推荐
    IntentCompare       Intent = "compare"         // 想对比商品
    IntentFindSimilar   Intent = "find_similar"    // 找相似商品
    IntentFindBundle    Intent = "find_bundle"    // 找搭配商品
    IntentQ&A           Intent = "q&a"            // 咨询问题
)

func (c *IntentClassifier) Classify(ctx context.Context, query string) (Intent, error) {
    prompt := fmt.Sprintf(`
用户查询: "%s"

判断用户意图，只返回一个词:
- search: 想找特定商品或服务
- recommend: 需要个性化推荐
- compare: 想对比商品
- find_similar: 找相似商品
- find_bundle: 找搭配商品
- q&a: 有问题需要解答

只输出一个词。
`, query)
    
    resp, err := c.llm.ChatCompletion(ctx, prompt)
    return Intent(strings.TrimSpace(resp)), err
}
```

## 实体提取

```go
// intent/extractor.go
type EntityExtractor struct {
    llm LLMClient
}

type ExtractedEntities struct {
    Categories   []string    `json:"categories"`
    Brands       []string    `json:"brands"`
    PriceRange   *PriceRange `json:"price_range,omitempty"`
    Attributes   Attributes  `json:"attributes"`
    Features     []string    `json:"features"`
    UseCases     []string    `json:"use_cases"`
    TargetUsers  []string    `json:"target_users"`
}

type PriceRange struct {
    Min int64 `json:"min"`
    Max int64 `json:"max"`
}

func (e *EntityExtractor) Extract(ctx context.Context, query string) (*ExtractedEntities, error) {
    prompt := fmt.Sprintf(`
从用户查询中提取商品属性:

查询: "%s"

输出JSON格式:
{
    "categories": ["AI客服", "客服机器人"],
    "brands": ["Intercom", "Zendesk"],
    "price_range": {"min": 10000, "max": 50000},
    "attributes": {"功能": ["多语言", "自动回复"], "部署方式": ["SaaS"]},
    "features": ["24小时", "支持多渠道"],
    "use_cases": ["跨境电商", "外贸"],
    "target_users": ["中小企业", "跨境卖家"]
}
`, query)
    
    resp, err := c.llm.ChatCompletion(ctx, prompt)
    return parseJSON[*ExtractedEntities](resp), err
}
```

## 查询解析

```go
// intent/parser.go
type QueryParser struct {
    classifier *IntentClassifier
    extractor *EntityExtractor
}

type ParsedQuery struct {
    Original    string
    Intent      Intent
    Entities    *ExtractedEntities
    QueryText   string  // 纯搜索文本
    Filters     *SearchFilters
}

type SearchFilters struct {
    Category   string
    Brands     []string
    PriceRange *PriceRange
    Attributes map[string][]string
}

func (p *QueryParser) Parse(ctx context.Context, query string) (*ParsedQuery, error) {
    // 1. 意图分类
    intent, err := p.classifier.Classify(ctx, query)
    if err != nil {
        return nil, err
    }
    
    // 2. 实体提取
    entities, err := p.extractor.Extract(ctx, query)
    if err != nil {
        return nil, err
    }
    
    // 3. 构建过滤条件
    filters := &SearchFilters{
        Category:   entities.Categories[0],
        Brands:     entities.Brands,
        PriceRange: entities.PriceRange,
        Attributes: entities.Attributes,
    }
    
    // 4. 构建搜索文本
    queryText := buildSearchText(entities)
    
    return &ParsedQuery{
        Original:  query,
        Intent:    intent,
        Entities:  entities,
        QueryText: queryText,
        Filters:   filters,
    }, nil
}
```

## 使用示例

```go
parser := NewQueryParser(llmClient)

query, _ := parser.Parse(ctx, "找一款适合跨境电商的AI客服工具，预算1万以内")

fmt.Println(query.Intent)    // recommend
fmt.Println(query.Entities.Categories)  // [AI客服 客服机器人]
fmt.Println(query.Entities.UseCases)    // [跨境电商]
fmt.Println(query.Filters.PriceRange)   // &{Min:0 Max:10000}
fmt.Println(query.QueryText)  // AI客服 客服机器人 跨境电商
```
