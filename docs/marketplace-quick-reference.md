# 统一资源市场 - 快速参考

## 目录结构

```
gaas-platform/
├── references/                      # 参考代码目录 ⭐
│   ├── recipes/                    # Recipe 参考（n8n、Hatchet）
│   ├── mcp/                        # MCP 参考（Anthropic MCP SDK）
│   ├── api/                        # API 参考（Kong、RapidAPI）
│   ├── skills/                     # Skill 参考（VSCode Extensions）
│   ├── cli-tools/                  # CLI 参考（Claude Code、Cursor）
│   └── README.md
│
├── backend/internal/marketplace/    # 市场模块 ⭐
│   ├── handler.go                  # HTTP 处理器
│   ├── service.go                  # 业务逻辑
│   ├── repository.go               # 数据访问
│   ├── models.go                   # 数据模型
│   ├── types/                      # 资源类型
│   │   ├── recipe.go
│   │   ├── mcp.go
│   │   ├── api.go
│   │   ├── skill.go
│   │   └── cli.go
│   ├── payment/                    # 支付集成
│   ├── review/                     # 审核系统
│   ├── search/                     # 搜索引擎
│   ├── recommend/                  # 推荐系统
│   └── CLAUDE.md
│
└── frontend/src/features/console/marketplace/  # 前端 ⭐
    ├── pages/
    │   ├── MarketplaceHome.tsx     # 市场首页
    │   ├── ResourceList.tsx        # 资源列表
    │   ├── ResourceDetail.tsx      # 资源详情
    │   └── DeveloperCenter.tsx     # 开发者中心
    └── components/
        ├── ResourceCard.tsx        # 资源卡片
        ├── SearchBar.tsx           # 搜索栏
        └── ReviewList.tsx          # 评价列表
```

## 五大市场对比

| 市场 | 定义 | 参考项目 | 示例 |
|------|------|----------|------|
| **Recipe** | 工作流模板 | n8n, Zapier, Hatchet | 自动化客户服务、数据同步 |
| **MCP** | Model Context Protocol | Anthropic MCP SDK | GitHub Server, DB Server |
| **API** | 第三方 API 封装 | RapidAPI, Kong | OpenAI API, Stripe API |
| **Skill** | 可复用代码片段 | VSCode Extensions | 代码格式化、测试生成 |
| **CLI** | 命令行工具集成 | Claude Code, Cursor | Claude Code, Windsurf |

## 核心功能

### 1. 资源管理

```go
// 创建资源
POST /api/v1/marketplace/resources
{
  "type": "recipe",
  "name": "自动化客户服务",
  "description": "...",
  "price": 10.0,
  "price_model": "one_time"
}

// 更新资源
PUT /api/v1/marketplace/resources/:id

// 删除资源
DELETE /api/v1/marketplace/resources/:id
```

### 2. AIZC 支付

```go
// 购买资源
POST /api/v1/marketplace/resources/:id/purchase
{
  "payment_method": "aizc"
}

// 收益分配
开发者: 80%
平台: 20%
```

### 3. 评价系统

```go
// 发表评价
POST /api/v1/marketplace/resources/:id/reviews
{
  "rating": 5,
  "comment": "非常好用！"
}

// 开发者回复
POST /api/v1/marketplace/reviews/:id/reply
{
  "reply": "感谢支持！"
}
```

### 4. 搜索推荐

```go
// 搜索资源
GET /api/v1/marketplace/search?q=workflow&type=recipe

// 推荐资源
GET /api/v1/marketplace/recommend

// 热门资源
GET /api/v1/marketplace/trending
```

## 数据模型

### Resource（资源）

```go
type Resource struct {
    ID          string       // 资源 ID
    Type        ResourceType // recipe, mcp, api, skill, cli
    Name        string       // 资源名称
    Description string       // 描述
    Price       float64      // 价格（AIZC）
    PriceModel  PriceModel   // free, one_time, subscription
    Rating      float64      // 评分（1-5）
    Downloads   int          // 下载量
    Status      string       // draft, pending, approved
}
```

### Purchase（购买）

```go
type Purchase struct {
    ID         string   // 购买 ID
    UserID     string   // 用户 ID
    ResourceID string   // 资源 ID
    Price      float64  // 支付金额（AIZC）
    Status     string   // pending, completed, refunded
}
```

### Review（评价）

```go
type Review struct {
    ID         string   // 评价 ID
    UserID     string   // 用户 ID
    ResourceID string   // 资源 ID
    Rating     int      // 评分（1-5）
    Comment    string   // 评论
    Reply      string   // 开发者回复
}
```

## 支付流程

```
用户 → 选择资源 → 确认购买 → 扣除 AIZC
                                  ↓
                        开发者获得 80%
                                  ↓
                        平台获得 20%
                                  ↓
                        用户获得访问权限
```

## 结算流程

```
每日定时任务 → 统计收益 → 计算手续费 → 创建结算记录
                                        ↓
                              开发者确认
                                        ↓
                              转账到开发者账户
                                        ↓
                              支持提现到 Aptos 链
```

## 开发优先级

### 第一阶段（MVP）
1. ✅ Recipe 市场
2. ✅ Skill 市场
3. ✅ AIZC 支付
4. ✅ 基础搜索

### 第二阶段
5. ⏳ MCP 市场
6. ⏳ CLI 工具市场
7. ⏳ 评价系统
8. ⏳ 推荐系统

### 第三阶段
9. ⏳ API 市场
10. ⏳ 高级搜索
11. ⏳ 数据分析
12. ⏳ 安全审核

## 快速命令

### 添加参考代码

```bash
# 克隆 n8n
cd references/recipes
git clone https://github.com/n8n-io/n8n.git

# 克隆 Anthropic MCP SDK
cd references/mcp
git clone https://github.com/anthropics/anthropic-sdk-typescript.git

# 创建笔记
cat > NOTES.md << EOF
# 核心功能笔记
- 功能 1
- 功能 2
EOF
```

### 启动开发

```bash
# 后端
cd backend
go run cmd/server/main.go

# 前端
cd frontend
npm run dev
```

### 测试 API

```bash
# 获取资源列表
curl http://localhost:8080/api/v1/marketplace/resources

# 购买资源
curl -X POST http://localhost:8080/api/v1/marketplace/resources/123/purchase \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"payment_method": "aizc"}'
```

## 常见问题

**Q: 为什么要统一市场？**
A: 统一用户体验、统一支付、降低开发成本、交叉推荐、统一评价系统。

**Q: AIZC 和 AIT 的区别？**
A: AIZC 用于市场支付（Recipe/MCP/API/Skill/CLI），AIT 用于模型调用支付。

**Q: 收益如何分配？**
A: 开发者 80%，平台 20%，自动结算，支持提现。

**Q: 如何使用参考代码？**
A: 查看 `references/` 目录，阅读 `NOTES.md`，参考思路，不直接复制。

**Q: 如何保证安全？**
A: 代码扫描、人工审核、沙箱执行、权限控制、审计日志。

## 相关文档

- [references/README.md](../references/README.md) - 参考代码详细说明
- [backend/internal/marketplace/CLAUDE.md](../backend/internal/marketplace/CLAUDE.md) - 市场模块文档
- [docs/marketplace-summary.md](./marketplace-summary.md) - 设计总结
- [CLAUDE.md](../CLAUDE.md) - 主文档

## 联系方式

- 技术问题: tech@gaas.ai
- 商务合作: business@gaas.ai
- Bug 报告: https://github.com/your-org/gaas-platform/issues
