# VPhone AI 模块

## 模块概述

虚拟电话 AI 服务，提供智能语音识别、自然语言理解、语音合成等功能。支持多语言和实时对话。

**核心特性**:
- 语音识别 (ASR)
- 自然语言理解 (NLU)
- 语音合成 (TTS)
- 对话管理
- 多语言支持

## 核心功能

### 1. 语音识别引擎
将语音转换为文本。

**技术实现**:
```go
type ASREngine struct {
    model *whisper.Model
}

func (asr *ASREngine) Transcribe(ctx context.Context, audio []byte) (string, error) {
    return asr.model.Transcribe(audio)
}
```

### 2. 对话管理器
管理多轮对话上下文和状态。

### 3. 语音合成
将文本转换为自然语音。

## 技术架构

### 依赖模块
- Whisper: 语音识别
- LLM: 对话理解
- TTS 引擎: 语音合成

### 被依赖模块
- backend/internal/vphone/service: 电话服务

### 数据流
```
语音输入 → ASR → NLU → 对话管理 → TTS → 语音输出
```

## API 接口

### HTTP 接口
```
POST /api/v1/vphone/ai/transcribe
POST /api/v1/vphone/ai/understand
POST /api/v1/vphone/ai/synthesize
```

## 配置说明

```yaml
ai:
  asr:
    model: whisper-large-v3
  tts:
    voice: en-US-Neural2-A
  languages:
    - en
    - zh
    - ja
```

## 部署要求

- 端口: 8110
- 副本数: 2
- 资源限制: CPU 4 核, 内存 8GB

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
