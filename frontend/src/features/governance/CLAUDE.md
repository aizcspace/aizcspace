# Governance Module - 治理模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Governance 模块负责平台 DAO 治理功能：
- 🗳️ 提案管理
- 📊 投票系统
- 📜 治理历史
- 💬 讨论区

## 目录结构

```
governance/
├── GovernancePage.tsx          # 治理主页
├── ProposalDetail.tsx           # 提案详情
├── CreateProposal.tsx           # 创建提案
├── VotePanel.tsx               # 投票面板
├── components/
│   ├── ProposalCard.tsx         # 提案卡片
│   ├── VoteChart.tsx            # 投票图表
│   └── DelegatePanel.tsx         # 委托面板
└── hooks/
    └── useGovernance.ts
```

## 核心类型

```typescript
interface Proposal {
  id: string;
  title: string;
  description: string;
  proposer: string;
  votes: {
    for: number;
    against: number;
    abstain: number;
  };
  quorum: number;
  status: 'draft' | 'active' | 'passed' | 'rejected' | 'executed';
  startTime: number;
  endTime: number;
  discussions: Discussion[];
}

interface Vote {
  id: string;
  proposalId: string;
  voter: string;
  choice: 'for' | 'against' | 'abstain';
  weight: number;
  timestamp: number;
}
```

## API

```typescript
// /api/governance
GET  /proposals           # 提案列表
GET  /proposals/:id       # 提案详情
POST /proposals            # 创建提案
POST /proposals/:id/vote   # 投票
GET  /proposals/:id/results # 投票结果
```

**最后更新**: 2026-03-29
