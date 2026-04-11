# AI 模型批量导入模板

本文档说明如何批量导入 AI 模型到 GAAS 平台。

## 导入方式

支持两种导入格式：
1. **CSV 格式** - 适合 Excel 编辑
2. **JSON 格式** - 适合程序化生成

## 字段说明

| 字段名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| name | string | 是 | 模型唯一标识 | gpt-4o |
| provider | string | 是 | 提供商 | openai, anthropic, google 等 |
| display_name | string | 否 | 显示名称 | GPT-4o |
| description | string | 否 | 模型描述 | OpenAI最强大的多模态模型 |
| category | string | 否 | 分类 | llm, embedding, image-gen 等 |
| capabilities | string/array | 否 | 能力标签 | text-generation, vision |
| context_window | int | 否 | 上下文窗口 | 128000 |
| price_input | float | 否 | 输入价格 ($/M tokens) | 2.5 |
| price_output | float | 否 | 输出价格 ($/M tokens) | 10.0 |
| icon | string | 否 | 图标 emoji | 🤖 |
| color | string | 否 | 渐变色 | from-emerald-500 to-teal-500 |
| official_price | string | 否 | 官方价格显示 | $2.5/M |
| platform_price | string | 否 | 平台价格显示 | $2.0/M |

## 提供商类型

### 官方渠道（高并发）
- `openai` - OpenAI 官方
- `anthropic` - Anthropic 官方
- `google` - Google 官方
- `azure` - Azure OpenAI
- `bedrock` - AWS Bedrock

### 社区渠道（可能有并发限制）
- `huggingface` - HuggingFace 社区模型
- `ollama` - Ollama 本地模型
- `groq` - Groq 推理
- `together` - Together AI

## CSV 模板

```csv
name,provider,display_name,description,category,capabilities,context_window,price_input,price_output,icon,color,official_price,platform_price
gpt-4o,openai,GPT-4o,OpenAI最强大的多模态模型,llm,"text-generation,vision,function-calling",128000,2.5,10.0,🤖,from-emerald-500 to-teal-500,$2.5/M,$2.0/M
claude-3-5-sonnet,anthropic,Claude 3.5 Sonnet,Anthropic智能模型,llm,"text-generation,vision",200000,3.0,15.0,🧠,from-orange-500 to-amber-500,$3.0/M,$2.5/M
gemini-1.5-pro,google,Gemini 1.5 Pro,Google专业级模型,llm,"text-generation,vision",1000000,3.5,10.5,✨,from-blue-500 to-cyan-500,$3.5/M,$3.0/M
```

## JSON 模板

```json
[
  {
    "name": "gpt-4o",
    "provider": "openai",
    "display_name": "GPT-4o",
    "description": "OpenAI最强大的多模态模型",
    "category": "llm",
    "capabilities": ["text-generation", "vision", "function-calling"],
    "context_window": 128000,
    "price_input": 2.5,
    "price_output": 10.0,
    "icon": "🤖",
    "color": "from-emerald-500 to-teal-500",
    "official_price": "$2.5/M",
    "platform_price": "$2.0/M"
  },
  {
    "name": "claude-3-5-sonnet",
    "provider": "anthropic",
    "display_name": "Claude 3.5 Sonnet",
    "description": "Anthropic智能模型",
    "category": "llm",
    "capabilities": ["text-generation", "vision"],
    "context_window": 200000,
    "price_input": 3.0,
    "price_output": 15.0,
    "icon": "🧠",
    "color": "from-orange-500 to-amber-500",
    "official_price": "$3.0/M",
    "platform_price": "$2.5/M"
  }
]
```

## 分类说明

| 分类 | 说明 |
|------|------|
| llm | 大语言模型 |
| embedding | 文本嵌入模型 |
| image-gen | 图像生成模型 |
| image-understanding | 图像理解模型 |
| speech | 语音合成 |
| audio | 语音识别 |
| video | 视频生成 |

## 能力标签

| 能力 | 说明 |
|------|------|
| text-generation | 文本生成 |
| vision | 视觉理解 |
| function-calling | 函数调用 |
| code | 代码生成 |
| embeddings | 文本嵌入 |
| image-generation | 图像生成 |
| speech-to-text | 语音转文字 |
| long-context | 长上下文 |
| realtime | 实时响应 |

## 图标和颜色参考

### 图标 (icon)
- OpenAI: 🤖
- Anthropic: 🧠
- Google: ✨
- Meta: 🦙
- Mistral: 💨
- DeepSeek: 🔍
- Alibaba: 🐋
- Moonshot: 🌙
- Groq: ⚡
- Cohere: ⌨️
- X.AI: 🤯

### 颜色 (color)
- OpenAI: from-emerald-500 to-teal-500
- Anthropic: from-orange-500 to-amber-500
- Google: from-blue-500 to-cyan-500
- Meta: from-purple-500 to-pink-500
- Mistral: from-pink-500 to-rose-500
- DeepSeek: from-indigo-500 to-purple-500
- Alibaba: from-cyan-500 to-blue-500

## API 端点

### 批量导入 CSV
```bash
POST /api/v1/admin/models/import/csv
Content-Type: multipart/form-data

file: [CSV文件]
```

### 批量导入 JSON
```bash
POST /api/v1/admin/models/import/json
Content-Type: multipart/form-data

file: [JSON文件]
```

### 单条创建
```bash
POST /api/v1/admin/models
Content-Type: application/json

{
  "name": "gpt-4o",
  "provider": "openai",
  ...
}
```

### 批量创建
```bash
POST /api/v1/admin/models/batch
Content-Type: application/json

[
  { ... },
  { ... }
]
```

## 矿工模型提交

矿工可以通过以下接口提交模型：

```bash
POST /api/v1/miner/models/submit
Content-Type: application/json

{
  "miner_id": "miner-001",
  "miner_name": "AI算力矿工-Alpha",
  "model_name": "gpt-4o-custom",
  "provider": "community",
  "display_name": "GPT-4o (社区版)",
  "description": "社区矿工提供的GPT-4o服务",
  "category": "llm",
  "capabilities": ["text-generation"],
  "context_window": 128000,
  "price_per_token": 0.002,
  "api_endpoint": "https://miner-alpha.gaas.network/v1",
  "latency": 45,
  "throughput": 100,
  "max_concurrency": 50
}
```

管理员审核接口：
- `GET /api/v1/admin/miner-submissions` - 查看提交列表
- `POST /api/v1/admin/miner-submissions/:id/approve` - 批准
- `POST /api/v1/admin/miner-submissions/:id/reject` - 拒绝

## 注意事项

1. **name 字段必须唯一**，建议使用模型官方标识
2. **provider 区分大小写**，请使用小写
3. **capabilities 在 CSV 中用逗号分隔**
4. **价格单位为 USD per 1M tokens**
5. **官方渠道模型有更高并发限制**
6. **社区渠道模型可能有并发限制**
