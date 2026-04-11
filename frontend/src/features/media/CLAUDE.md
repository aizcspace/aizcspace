# Media Module - 媒体模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Media 模块负责媒体资源管理：
- 🖼️ 图片管理
- 🎵 音视频管理
- ☁️ 云存储

## 目录结构

```
media/
├── MediaLibrary.tsx
├── UploadDialog.tsx
├── components/
│   ├── MediaGrid.tsx
│   └── MediaPreview.tsx
└── hooks/
    └── useMedia.ts
```

## 类型

```typescript
interface MediaItem {
  id: string;
  url: string;
  type: 'image' | 'video' | 'audio';
  size: number;
  createdAt: number;
}
```

**最后更新**: 2026-03-29
