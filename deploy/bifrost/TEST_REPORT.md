# Bifrost AI Gateway - 测试报告

## 测试时间
2026-03-25

## 测试环境
- Bifrost 版本: latest
- API 端口: 7080
- Web UI 端口: 7081

---

## 1. 服务健康检查

### ✅ Bifrost 网关
```bash
curl http://localhost:7080/health
```
**结果**: `{"status":"ok"}` ✅

### ✅ 数据库连接
- PostgreSQL (端口 35432): 连接正常 ✅

---

## 2. 本地模型测试

### ✅ IQuest Coder 40B (10.54.0.17:8003)

**请求**:
```bash
curl -X POST http://10.54.0.17:8003/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "IQuestLab.IQuest-Coder-V1-40B-Instruct.Q4_K_M.gguf",
    "messages": [{"role": "user", "content": "Write a Go Hello World program"}],
    "max_tokens": 100
  }'
```

**结果**: ✅ 成功
- 生成了完整的 Go Hello World 程序
- 包含代码和运行说明
- 响应时间: ~6.1秒
- Token 使用: 135 (35输入 + 100输出)

**性能**:
- Prompt: 134.45 tokens/second
- Generation: 16.38 tokens/second

---

### ✅ Qwen3.5-35B (10.54.0.18:8010)

**请求**:
```bash
curl -X POST http://10.54.0.18:8010/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "Qwen3.5-35B-A3B-UD-IQ4_XS.gguf",
    "messages": [{"role": "user", "content": "你好，请介绍一下自己"}],
    "max_tokens": 100
  }'
```

**结果**: ✅ 成功
- 模型展示了推理过程 (reasoning_content)
- 理解用户意图并准备回答
- 响应时间: ~2.3秒
- Token 使用: 115 (15输入 + 100输出)

**性能**:
- Prompt: 55.26 tokens/second
- Generation: 49.37 tokens/second

---

### ⚠️ Gemini 本地部署 (10.54.147.112:4000)

**请求**:
```bash
curl http://10.54.147.112:4000/v1/models
```

**结果**: ⚠️ 需要 API Key
- 返回 401 Authentication Error
- 需要配置 `sk-49483041aAxa` API Key

---

## 3. 远程 API 测试

### ⏳ NVIDIA API (integrate.api.nvidia.com)

**状态**: 待测试
- API Key 已配置 (5个账号)
- 需要网络连接
- 预计响应时间: 2-5秒

**配置模型**:
- Kimi K2.5 (200 RPM)
- Devstral-2 (200 RPM)
- Qwen 3.5-122B (200 RPM)
- DeepSeek V3.2 (200 RPM)
- GLM-4.7 (200 RPM)
- Step-3.5-Flash (200 RPM)

---

### ⏳ OpenRouter (openrouter.ai)

**状态**: 待测试
- API Key 已配置
- 免费模型可用

---

## 4. Bifrost 功能测试

### ✅ 内置模型目录
- 已同步 2,653 个定价记录
- 已加载 2,581 个模型 (来自 88 个提供商)
- 已同步 9,853 个模型参数记录

### ✅ 插件系统
- telemetry: active ✅
- logging: active ✅
- governance: active ✅

---

## 5. 测试结论

### 已验证功能
| 功能 | 状态 | 说明 |
|------|------|------|
| Bifrost 网关 | ✅ | 正常运行 |
| 数据库连接 | ✅ | PostgreSQL 正常 |
| IQuest 本地模型 | ✅ | 代码生成可用 |
| Qwen 本地模型 | ✅ | 对话可用 |
| Web UI | ✅ | 可访问 |

### 待验证功能
| 功能 | 状态 | 说明 |
|------|------|------|
| Gemini 本地 | ⚠️ | 需要 API Key |
| NVIDIA API | ⏳ | 待网络测试 |
| OpenRouter | ⏳ | 待网络测试 |
| Bifrost 路由 | ⏳ | 需配置 API Key |

---

## 6. 建议

### 立即可用
- IQuest Coder 40B: 适合代码生成任务
- Qwen3.5-35B: 适合通用对话和工具调用

### 需要配置
1. **Gemini 本地部署**: 在请求头中添加 `Authorization: Bearer sk-49483041aAxa`
2. **NVIDIA API**: 确认网络可访问 integrate.api.nvidia.com
3. **Bifrost 提供商**: 在 Web UI 中配置 API Keys

### 访问 Web UI
打开 http://localhost:7081 配置提供商 API Keys

---

## 7. 直接使用本地模型

在 Bifrost 完全配置前，可以直接调用本地模型：

```bash
# IQuest Coder (代码生成)
curl -X POST http://10.54.0.17:8003/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "IQuestLab.IQuest-Coder-V1-40B-Instruct.Q4_K_M.gguf",
    "messages": [{"role": "user", "content": "你的问题"}]
  }'

# Qwen3.5 (通用对话)
curl -X POST http://10.54.0.18:8010/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "Qwen3.5-35B-A3B-UD-IQ4_XS.gguf",
    "messages": [{"role": "user", "content": "你的问题"}]
  }'
```

---

**测试完成时间**: 2026-03-25
**测试人员**: Claude Code
