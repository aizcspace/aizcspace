# Education Module - 教育模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Education 模块负责在线教育：
- 📚 课程管理
- 🎓 学习进度
- 📝 作业批改

## 类型

```typescript
interface Course {
  id: string;
  title: string;
  chapters: Chapter[];
  progress: number;
  status: 'enrolled' | 'completed';
}
```
