# 社区功能模块

## 概述

社区功能模块是AI智创空间的核心社交功能，提供完整的社区讨论、问答、活动管理和知识分享平台。

## 功能特性

### 🗣️ 讨论区 (Discussions)
- **帖子管理**: 创建、编辑、删除帖子
- **分类系统**: 技术讨论、代币经济、AI技术、项目展示等
- **标签系统**: 灵活的标签分类和搜索
- **互动功能**: 点赞、收藏、分享、回复
- **状态管理**: 置顶、锁定、精选帖子
- **搜索过滤**: 按分类、标签、作者搜索

### ❓ 技术问答 (Q&A)
- **问题分类**: 技术问题、AI相关、区块链、部署运维等
- **优先级系统**: 紧急、高、中、低优先级
- **专家系统**: 专家认证和声望系统
- **状态跟踪**: 待回答、已回答、已解决、已关闭
- **最佳答案**: 问题解决标记和最佳答案选择

### 📅 社区活动 (Events)
- **活动类型**: 网络研讨会、工作坊、聚会、会议、黑客松、演示
- **地点支持**: 在线、线下、混合模式
- **报名系统**: 容量管理、等待列表
- **活动状态**: 即将开始、进行中、已结束、已取消
- **互动功能**: 报名、收藏、分享

### 📚 知识库 (Knowledge Base)
- **内容类型**: 文档、视频、教程、API、代码、数据集
- **分类管理**: R2R集成、OpenHands、API集成、性能优化等
- **难度等级**: 初级、中级、高级、专家
- **版本控制**: 文档版本管理和更新历史
- **下载统计**: 下载量、浏览量、评分系统

### 🏢 项目论坛 (Project Forums)
- **项目专属**: 为每个AI项目创建独立讨论空间
- **论坛管理**: 论坛创建、配置、权限管理
- **项目集成**: 与项目管理功能深度集成
- **统计展示**: 话题数、回复数、浏览量统计

### 👤 用户个人资料 (User Profile)
- **个人信息**: 头像、简介、联系方式
- **社交链接**: GitHub、Twitter、LinkedIn等
- **声望系统**: 积分、徽章、等级
- **活动统计**: 帖子数、回复数、获赞数等
- **隐私设置**: 公开/私密资料、通知偏好

## 技术架构

### 组件结构
```
community/
├── CommunityPage.tsx              # 主社区页面
├── api/
│   └── communityApi.ts           # API接口定义
├── hooks/
│   └── useCommunity.ts           # 社区数据管理Hook
├── components/
│   ├── CreatePostModal.tsx       # 创建帖子模态框
│   └── PostDetailModal.tsx       # 帖子详情模态框
└── pages/
    ├── QAPage.tsx                # 问答页面
    ├── EventsPage.tsx            # 活动页面
    ├── KnowledgePage.tsx         # 知识库页面
    ├── ProjectForumPage.tsx      # 项目论坛页面
    └── UserProfilePage.tsx       # 用户个人资料页面
```

### 数据流
```
用户操作 → Hook处理 → API调用 → 状态更新 → UI渲染
```

### 状态管理
- **本地状态**: 使用React useState管理组件内部状态
- **全局状态**: 通过useCommunity Hook管理社区数据
- **持久化**: 用户偏好设置通过localStorage持久化

## API接口

### 帖子管理
```typescript
// 获取帖子列表
GET /v1/community/posts?category=technical&sortBy=latest&search=query

// 创建帖子
POST /v1/community/posts
{
  "title": "帖子标题",
  "content": "帖子内容",
  "category": "technical",
  "tags": ["R2R", "AI"]
}

// 获取帖子详情
GET /v1/community/posts/{id}

// 点赞帖子
POST /v1/community/posts/{id}/like

// 收藏帖子
POST /v1/community/posts/{id}/bookmark
```

### 问答系统
```typescript
// 获取问题列表
GET /v1/community/questions?status=open&priority=high

// 创建问题
POST /v1/community/questions
{
  "title": "问题标题",
  "content": "问题描述",
  "category": "technical",
  "priority": "high",
  "tags": ["R2R", "性能优化"]
}

// 回答问题
POST /v1/community/questions/{id}/answers
{
  "content": "回答内容"
}

// 标记最佳答案
POST /v1/community/answers/{id}/accept
```

### 活动管理
```typescript
// 获取活动列表
GET /v1/community/events?type=webinar&status=upcoming

// 创建活动
POST /v1/community/events
{
  "title": "活动标题",
  "description": "活动描述",
  "type": "webinar",
  "location": {
    "type": "online",
    "platform": "Zoom",
    "link": "https://zoom.us/j/123456789"
  },
  "dateTime": {
    "start": "2024-07-25T14:00:00Z",
    "end": "2024-07-25T16:00:00Z"
  },
  "capacity": {
    "max": 500
  }
}

// 报名活动
POST /v1/community/events/{id}/register
```

### 知识库
```typescript
// 获取知识库内容
GET /v1/community/knowledge?category=r2r&type=document&difficulty=intermediate

// 上传文档
POST /v1/community/knowledge/upload
{
  "title": "文档标题",
  "description": "文档描述",
  "category": "r2r",
  "type": "document",
  "difficulty": "intermediate",
  "tags": ["R2R", "集成指南"]
}

// 下载文档
GET /v1/community/knowledge/{id}/download
```

## 使用指南

### 创建帖子
1. 点击"发布话题"按钮
2. 填写标题、内容、选择分类
3. 添加相关标签
4. 发布帖子

### 参与问答
1. 进入问答页面
2. 浏览问题列表或搜索特定问题
3. 点击问题查看详情
4. 提供回答或对现有回答进行评价

### 参加活动
1. 浏览活动列表
2. 筛选感兴趣的活动类型
3. 查看活动详情
4. 点击报名参加

### 分享知识
1. 进入知识库页面
2. 点击"上传文档"
3. 选择文档类型和分类
4. 填写文档信息并上传

### 管理个人资料
1. 进入个人资料页面
2. 编辑个人信息和简介
3. 设置社交链接
4. 配置隐私和通知偏好

## 开发规范

### 组件命名
- 页面组件: `XxxPage.tsx`
- 模态框组件: `XxxModal.tsx`
- 卡片组件: `XxxCard.tsx`

### 状态管理
- 使用自定义Hook管理复杂状态
- 保持组件状态最小化
- 使用TypeScript确保类型安全

### 样式规范
- 使用Tailwind CSS进行样式设计
- 保持响应式设计
- 遵循设计系统规范

### 错误处理
- 统一的错误提示机制
- 网络请求失败处理
- 用户友好的错误信息

## 未来规划

### 短期目标
- [ ] 实时通知系统
- [ ] 富文本编辑器
- [ ] 文件上传功能
- [ ] 移动端适配

### 中期目标
- [ ] 智能推荐系统
- [ ] 社区积分系统
- [ ] 专家认证流程
- [ ] 多语言支持

### 长期目标
- [ ] AI助手集成
- [ ] 视频会议集成
- [ ] 区块链积分系统
- [ ] 社区治理机制

## 贡献指南

1. Fork项目仓库
2. 创建功能分支
3. 编写代码和测试
4. 提交Pull Request
5. 代码审查和合并

## 联系方式

如有问题或建议，请联系开发团队或提交Issue。



