# FileUpload - 文件上传组件

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

FileUpload 模块提供文件上传和预览功能，支持拖拽上传、多文件选择、进度显示。

**功能特性**:
- 📤 **拖拽上传** - 拖拽文件到上传区域
- 📁 **多文件选择** - 支持多文件批量上传
- 📊 **进度显示** - 显示上传进度
- 🖼️ **文件预览** - 图片/视频预览
- 📎 **附件管理** - 上传后管理附件

---

## 组件结构

```
file-upload/
├── CLAUDE.md        # 本文档
├── FileUpload.tsx   # 上传组件
├── FilePreview.tsx  # 预览组件
└── index.ts        # 导出
```

---

## FileUpload - 上传组件

### Props

```typescript
interface FileUploadProps {
  onFilesSelected: (files: UploadFile[]) => void;  // 文件选中回调
  onFileRemove: (fileId: string) => void;           // 文件移除回调
  files: UploadFile[];                              // 已上传文件列表
  maxFiles?: number;                                 // 最大文件数
  maxSize?: number;                                 // 单文件最大 MB
  accept?: string;                                 // 接受的文件类型
  disabled?: boolean;                               // 是否禁用
  className?: string;
}
```

### 文件类型

```typescript
export interface UploadFile {
  id: string;              // 临时 ID 或服务端 ID
  file: File;              // 原生 File 对象
  name: string;            // 文件名
  size: number;            // 文件大小 bytes
  type: string;           // MIME 类型
  progress: number;         // 上传进度 0-100
  status: 'pending' | 'uploading' | 'success' | 'error';
  error?: string;          // 错误信息
  url?: string;            // 上传后的 URL
}
```

### 支持的文件类型

```typescript
const fileTypeIcons: Record<string, ComponentType<{ className?: string }>> = {
  image: Image,      // 图片
  video: Film,       // 视频
  audio: Music,      // 音频
  text: FileText,    // 文本
  default: File,
};

const SUPPORTED_TYPES = [
  'image/*',
  'video/*',
  'audio/*',
  'application/pdf',
  'application/zip',
  'text/*',
];
```

### 文件大小格式化

```typescript
function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(1))} ${sizes[i]}`;
}
```

---

## FilePreview - 文件预览

### Props

```typescript
interface FilePreviewProps {
  file: FileInfo;         // 文件信息
  onRemove?: () => void;  // 移除回调
  className?: string;
}
```

### 文件信息类型

```typescript
interface FileInfo {
  id: string;
  name: string;           // 文件名
  mime_type: string;       // MIME 类型
  size: number;           // 大小 bytes
  url: string;            // 访问 URL
  width?: number;         // 图片/视频宽高
  height?: number;
  has_preview_image: boolean;  // 是否有缩略图
}
```

### 预览类型

| 文件类型 | 预览方式 |
|----------|----------|
| 图片 | 弹窗预览 + 下载 |
| 视频 | 弹窗播放 + 下载 |
| 音频 | 弹窗播放 + 下载 |
| 其他 | 直接下载 |

---

## 拖拽上传

### 拖拽状态

```typescript
const [isDragging, setIsDragging] = useState(false);

const handleDragOver = (e: DragEvent) => {
  e.preventDefault();
  setIsDragging(true);
};

const handleDragLeave = (e: DragEvent) => {
  e.preventDefault();
  setIsDragging(false);
};

const handleDrop = (e: DragEvent) => {
  e.preventDefault();
  setIsDragging(false);
  
  const droppedFiles = Array.from(e.dataTransfer.files);
  handleFiles(droppedFiles);
};
```

### 样式

```typescript
// 拖拽激活状态
<div
  className={cn(
    'border-2 border-dashed rounded-lg p-8 text-center transition-colors',
    isDragging
      ? 'border-primary bg-primary/5'
      : 'border-gray-300 hover:border-gray-400'
  )}
>
  {isDragging ? '释放以上传文件' : '拖拽文件到此处'}
</div>
```

---

## 上传进度

### 进度条显示

```typescript
function UploadProgress({ file }: { file: UploadFile }) {
  return (
    <div className="flex items-center gap-3 p-3 bg-slate-800 rounded-lg">
      <Icon className="w-10 h-10 text-gray-400" />
      
      <div className="flex-1 min-w-0">
        <div className="flex justify-between text-sm mb-1">
          <span className="truncate">{file.name}</span>
          <span className="text-gray-500">
            {file.status === 'uploading' && `${file.progress}%`}
            {file.status === 'success' && '完成'}
            {file.status === 'error' && file.error}
          </span>
        </div>
        
        {file.status === 'uploading' && (
          <Progress value={file.progress} className="h-1" />
        )}
      </div>
      
      {file.status === 'success' && (
        <Check className="w-5 h-5 text-green-500" />
      )}
      
      {file.status === 'error' && (
        <AlertCircle className="w-5 h-5 text-red-500" />
      )}
    </div>
  );
}
```

---

## 使用示例

```tsx
import { FileUpload, FilePreview } from './file-upload';
import { communityApi } from '../../services/communityApi';

function MessageInput() {
  const [files, setFiles] = useState<UploadFile[]>([]);

  const handleFilesSelected = async (newFiles: UploadFile[]) => {
    // 上传到服务器
    const uploaded = await Promise.all(
      newFiles.map(async (f) => {
        const formData = new FormData();
        formData.append('file', f.file);
        
        const uploaded = await communityApi.uploadFile(formData);
        return {
          ...f,
          id: uploaded.id,
          url: uploaded.url,
          status: 'success' as const,
        };
      })
    );
    
    setFiles((prev) => [...prev, ...uploaded]);
  };

  const handleFileRemove = (fileId: string) => {
    setFiles((prev) => prev.filter((f) => f.id !== fileId));
  };

  return (
    <div>
      <FileUpload
        files={files}
        onFilesSelected={handleFilesSelected}
        onFileRemove={handleFileRemove}
        maxFiles={10}
        maxSize={100} // 100MB
        accept="image/*,video/*,audio/*,application/pdf"
      />
    </div>
  );
}
```

---

## API 对接

```typescript
// 上传文件
communityApi.uploadFile(formData: FormData): Promise<FileInfo>

// 获取文件
communityApi.getFile(fileId: string): Promise<FileInfo>

// 删除文件
communityApi.deleteFile(fileId: string): Promise<void>
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `FileUpload.tsx` | 上传组件 |
| `FilePreview.tsx` | 预览组件 |
| `index.ts` | 导出入口 |
| `../../services/communityApi.ts` | API |
| `../../types/index.ts` | FileInfo 类型 |

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
