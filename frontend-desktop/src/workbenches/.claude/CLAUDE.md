# 桌面端工作台

## 模块概述

PC 端桌面应用的所有工作台集成，基于 Tauri 框架。

**六大工作台**:
- 开发工作台
- 金融量化工作台
- 视频工作台
- 游戏工作台
- 营销工作台
- 电商工作台

## 技术架构

### 前端
- React 19 + TypeScript
- Tauri 2.0
- 复用 Web 端组件

## 工作台列表

### 1. 开发工作台
- CLI 路由器（Claude、Gemini、Kimi、OpenAI）
- 代码生成
- RAG 知识库

### 2. 金融量化工作台
- DEX 交易
- 量化策略
- AI 交易

### 3. 视频工作台
- 视频生成
- 视频剪辑

### 4. 游戏工作台
- 资产生成
- NPC AI

### 5. 营销工作台
- 内容创作
- 社交媒体管理

### 6. 电商工作台
- 商品管理
- 订单处理
- 数据分析

## 实现方式

复用 Web 端组件：
```typescript
import { DevelopmentWorkbench } from '@/features/console/development';
import { QuantWorkbench } from '@/features/console/quant';
import { EcommerceWorkbench } from '@/features/console/ecommerce-workbench';
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
