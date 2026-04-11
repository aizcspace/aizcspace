# Console Config - 控制台配置

## 模块概述

GAAS Platform 控制台配置模块，提供控制台界面配置、主题设置、布局管理等功能。

**核心特性**:
- 控制台布局配置
- 主题设置
- 个性化配置
- 快捷键管理

## 目录结构

```
config/
├── index.ts           # 模块入口
├── types.ts           # 类型定义
├── constants.ts       # 常量配置
└── hooks/             # 配置相关hooks
    └── useConfig.ts   # 配置管理hook
```

## 核心功能

### 1. 布局配置
- 侧边栏显示/隐藏
- 面板布局调整
- 拖拽排序

### 2. 主题设置
- 明暗主题切换
- 自定义主题色
- 字体大小调整

### 3. 个性化配置
- 语言设置
- 时区设置
- 通知偏好

## 相关文档

- [Console控制台](../CLAUDE.md)
- [Settings设置](../settings/CLAUDE.md)

---

**最后更新**: 2026-03-30
**维护者**: GAAS Platform Team
**版本**: v1.0.0
