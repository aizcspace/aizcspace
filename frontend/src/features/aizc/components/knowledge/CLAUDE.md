# Knowledge 组件设计文档

## 目录职责

存放知识库管理相关的 UI 组件，包括文档列表、集合管理、搜索界面等。

## 文件结构

```
knowledge/
├── DocumentList.tsx        # 文档列表
├── DocumentCard.tsx        # 文档卡片
├── CollectionList.tsx      # 集合列表
├── CollectionCard.tsx      # 集合卡片
├── SearchPanel.tsx         # 搜索面板
├── SearchResult.tsx        # 搜索结果
├── IngestDialog.tsx        # 摄取对话框
├── DocumentPreview.tsx     # 文档预览
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. DocumentList - 文档列表

**功能描述**: 展示知识库文档列表。

**设计草案**:

```typescript
// DocumentList.tsx 设计草案

import { DataTable } from '../common/DataTable';

interface DocumentListProps {
  documents: Document[];
  loading?: boolean;
  onView?: (doc: Document) => void;
  onDelete?: (doc: Document) => void;
}

/**
 * 文档列表组件
 */
export function DocumentList({
  documents,
  loading,
  onView,
  onDelete,
}: DocumentListProps) {
  const columns: Column<Document>[] = [
    {
      key: 'title',
      title: '标题',
      render: (doc) => (
        <div>
          <p className="font-medium">{doc.title}</p>
          <p className="text-xs text-gray-500">{doc.id}</p>
        </div>
      ),
    },
    {
      key: 'collection',
      title: '集合',
      render: (doc) => (
        <Badge variant="outline">{doc.collection || 'default'}</Badge>
      ),
    },
    {
      key: 'metadata',
      title: '信息',
      render: (doc) => (
        <div className="text-sm text-gray-500">
          <span>{doc.metadata.word_count} 字</span>
          <span className="mx-2">·</span>
          <span>{doc.metadata.language}</span>
        </div>
      ),
    },
    {
      key: 'updated_at',
      title: '更新时间',
      render: (doc) => formatRelativeTime(doc.updated_at),
    },
    {
      key: 'actions',
      title: '操作',
      render: (doc) => (
        <div className="flex gap-2">
          <Button variant="ghost" size="sm" onClick={() => onView?.(doc)}>
            <Eye className="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" onClick={() => onDelete?.(doc)}>
            <Trash className="h-4 w-4 text-red-500" />
          </Button>
        </div>
      ),
    },
  ];

  return (
    <DataTable
      data={documents}
      columns={columns}
      keyExtractor={(doc) => doc.id}
      loading={loading}
      emptyText="暂无文档"
    />
  );
}
```

---

### 2. SearchPanel - 搜索面板

**功能描述**: 知识库搜索界面。

**设计草案**:

```typescript
// SearchPanel.tsx 设计草案

import { SearchInput } from '../common/SearchInput';

interface SearchPanelProps {
  onSearch: (query: string, options: SearchOptions) => void;
  collections: Collection[];
}

interface SearchOptions {
  collection?: string;
  limit: number;
  filters: Record<string, any>;
}

/**
 * 搜索面板组件
 *
 * 布局:
 * ┌─────────────────────────────────────────┐
 * │ [搜索输入框...                    ] [🔍]│
 * ├─────────────────────────────────────────┤
 * │ 集合: [全部 ▼]  数量: [10 ▼]            │
 * ├─────────────────────────────────────────┤
 * │ 搜索结果列表...                         │
 * └─────────────────────────────────────────┘
 */
export function SearchPanel({ onSearch, collections }: SearchPanelProps) {
  const [query, setQuery] = useState('');
  const [options, setOptions] = useState<SearchOptions>({
    limit: 10,
    filters: {},
  });

  const handleSearch = () => {
    onSearch(query, options);
  };

  return (
    <div className="space-y-4">
      {/* 搜索输入 */}
      <div className="flex gap-2">
        <SearchInput
          placeholder="搜索知识库..."
          value={query}
          onChange={setQuery}
          className="flex-1"
        />
        <Button onClick={handleSearch}>
          <Search className="h-4 w-4 mr-2" />
          搜索
        </Button>
      </div>

      {/* 筛选选项 */}
      <div className="flex gap-4">
        <div className="flex items-center gap-2">
          <label className="text-sm text-gray-500">集合:</label>
          <Select
            value={options.collection}
            onValueChange={(value) =>
              setOptions((prev) => ({ ...prev, collection: value }))
            }
          >
            <SelectTrigger className="w-[150px]">
              <SelectValue placeholder="全部" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="">全部</SelectItem>
              {collections.map((col) => (
                <SelectItem key={col.name} value={col.name}>
                  {col.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="flex items-center gap-2">
          <label className="text-sm text-gray-500">数量:</label>
          <Select
            value={String(options.limit)}
            onValueChange={(value) =>
              setOptions((prev) => ({ ...prev, limit: Number(value) }))
            }
          >
            <SelectTrigger className="w-[100px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="5">5</SelectItem>
              <SelectItem value="10">10</SelectItem>
              <SelectItem value="20">20</SelectItem>
              <SelectItem value="50">50</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>
  );
}
```

---

### 3. SearchResult - 搜索结果

**功能描述**: 展示搜索结果。

**设计草案**:

```typescript
// SearchResult.tsx 设计草案

interface SearchResultProps {
  results: SearchResultItem[];
  queryTime?: number;
}

/**
 * 搜索结果组件
 */
export function SearchResult({ results, queryTime }: SearchResultProps) {
  if (results.length === 0) {
    return (
      <EmptyState
        icon={Search}
        title="未找到结果"
        description="尝试使用其他关键词搜索"
      />
    );
  }

  return (
    <div className="space-y-4">
      {/* 结果统计 */}
      <div className="text-sm text-gray-500">
        找到 {results.length} 个结果
        {queryTime && ` (${queryTime.toFixed(2)}s)`}
      </div>

      {/* 结果列表 */}
      <div className="space-y-3">
        {results.map((result, index) => (
          <SearchResultCard key={index} result={result} />
        ))}
      </div>
    </div>
  );
}

// 单个搜索结果卡片
function SearchResultCard({ result }: { result: SearchResultItem }) {
  return (
    <Card className="hover:shadow-md transition-shadow cursor-pointer">
      <CardContent className="p-4">
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <h4 className="font-medium text-blue-600 hover:underline">
              {result.document.title}
            </h4>
            <p className="text-sm text-gray-600 mt-1 line-clamp-2">
              {result.document.content}
            </p>
            {result.highlights && (
              <div className="mt-2 space-y-1">
                {result.highlights.map((highlight, i) => (
                  <p
                    key={i}
                    className="text-sm bg-yellow-50 px-2 py-1 rounded"
                    dangerouslySetInnerHTML={{ __html: highlight }}
                  />
                ))}
              </div>
            )}
          </div>
          <div className="ml-4 text-right">
            <Badge variant="secondary">
              相关度: {(result.score * 100).toFixed(1)}%
            </Badge>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
```

---

### 4. IngestDialog - 摄取对话框

**功能描述**: 文档摄取对话框。

**设计草案**:

```typescript
// IngestDialog.tsx 设计草案

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

interface IngestDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: IngestRequest) => void;
  collections: Collection[];
}

/**
 * 文档摄取对话框
 */
export function IngestDialog({
  open,
  onClose,
  onSubmit,
  collections,
}: IngestDialogProps) {
  const [path, setPath] = useState('');
  const [collection, setCollection] = useState('');
  const [isUploading, setIsUploading] = useState(false);

  const handleSubmit = async () => {
    setIsUploading(true);
    try {
      await onSubmit({
        path,
        collection: collection || undefined,
      });
      onClose();
    } finally {
      setIsUploading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>摄取文档</DialogTitle>
        </DialogHeader>

        <div className="space-y-4 py-4">
          {/* 文件路径 */}
          <div className="space-y-2">
            <Label>文件路径或 URL</Label>
            <Input
              placeholder="/path/to/document.pdf 或 https://..."
              value={path}
              onChange={(e) => setPath(e.target.value)}
            />
          </div>

          {/* 集合选择 */}
          <div className="space-y-2">
            <Label>目标集合</Label>
            <Select value={collection} onValueChange={setCollection}>
              <SelectTrigger>
                <SelectValue placeholder="选择集合（可选）" />
              </SelectTrigger>
              <SelectContent>
                {collections.map((col) => (
                  <SelectItem key={col.name} value={col.name}>
                    {col.name} ({col.document_count} 文档)
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* 文件上传区域 */}
          <div className="border-2 border-dashed border-gray-200 rounded-lg p-8 text-center">
            <Upload className="h-8 w-8 mx-auto text-gray-400 mb-2" />
            <p className="text-sm text-gray-500">
              拖拽文件到此处，或点击上传
            </p>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={!path || isUploading}>
            {isUploading ? (
              <>
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                处理中...
              </>
            ) : (
              '开始摄取'
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

---

### 5. CollectionCard - 集合卡片

**功能描述**: 展示知识库集合。

**设计草案**:

```typescript
// CollectionCard.tsx 设计草案

interface CollectionCardProps {
  collection: Collection;
  onClick?: () => void;
}

/**
 * 集合卡片组件
 */
export function CollectionCard({ collection, onClick }: CollectionCardProps) {
  return (
    <Card
      className="cursor-pointer hover:shadow-md transition-shadow"
      onClick={onClick}
    >
      <CardContent className="p-4">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <div className="h-10 w-10 rounded-lg bg-purple-100 flex items-center justify-center">
              <Folder className="h-5 w-5 text-purple-600" />
            </div>
            <div>
              <h3 className="font-medium">{collection.name}</h3>
              {collection.description && (
                <p className="text-sm text-gray-500 line-clamp-1">
                  {collection.description}
                </p>
              )}
            </div>
          </div>
          <Badge variant="secondary">{collection.document_count}</Badge>
        </div>
        <div className="mt-3 text-xs text-gray-400">
          创建于 {formatDate(collection.created_at)}
        </div>
      </CardContent>
    </Card>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { DocumentList } from './DocumentList';
export { DocumentCard } from './DocumentCard';
export { CollectionList } from './CollectionList';
export { CollectionCard } from './CollectionCard';
export { SearchPanel } from './SearchPanel';
export { SearchResult } from './SearchResult';
export { IngestDialog } from './IngestDialog';
export { DocumentPreview } from './DocumentPreview';
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
