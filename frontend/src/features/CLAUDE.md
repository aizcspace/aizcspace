# Features Module - 功能模块目录

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅

## 模块概述

Features 目录包含所有业务功能模块：
- 🎯 控制台功能 (console/)
- 🛒 电商功能 (ecommerce/)
- 💬 社区功能 (community/)
- 🌐 聊天功能 (chat/)
- 💰 钱包功能 (wallet/)

## 目录结构

```
features/
├── console/      # 主控制台
├── community/    # 社区模块
├── chat/         # 聊天模块
├── wallet/       # 钱包模块
├── marketplace/  # 市场模块
├── billing/      # 计费模块
├── admin/        # 管理模块
├── dex/          # DEX 模块
├── launchpad/    # 发射台模块
├── governance/   # 治理模块
├── workflow/     # 工作流模块
├── rag/          # RAG 模块
├── video/        # 视频模块
├── mcp/          # MCP 模块
├── ai-models/    # AI 模型
├── ai-agents/    # AI Agent
├── auth/         # 认证
├── settings/     # 设置
├── notifications/ # 通知
├── (50+ 垂直行业模块)
```

## 模块命名规范

- 目录名使用 kebab-case
- 每个子目录包含 CLAUDE.md
- Props 接口使用 camelCase
- 类型使用 snake_case（与后端一致）

## 开发规范

1. 每个功能模块独立
2. 使用 Zustand 管理状态
3. API 服务统一在 services/
4. 组件使用 shadcn/ui

**最后更新**: 2026-03-29
