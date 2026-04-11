# Search - 搜索组件

> 版本: v1.0 | 更新: 2026-03-29 | 参考: Mattermost

## 模块概述

Search 模块提供消息和内容搜索功能，支持关键词搜索、过滤和结果高亮。

**功能特性**:
- 🔍 **关键词搜索** - 搜索消息内容
- 🏷️ **频道过滤** - 只搜索特定频道
- 👤 **用户过滤** - 只搜索特定用户
- 📅 **时间范围** - 搜索特定时间段
- 📎 **文件过滤** - 搜索附件

---

## 组件结构

```
search/
├── CLAUDE.md          # 本文档
├── SearchModal.tsx     # 搜索弹窗
└── SearchResults.tsx  # 搜索结果列表
```

---

## SearchModal - 搜索弹窗

### Props

```typescript
interface SearchModalProps {
  open: boolean;                        // 弹窗是否打开
  onOpenChange: (open: boolean) => void; // 弹窗状态变化
  initialQuery?: string;                 // 初始搜索词
}
```

### 内部状态

```typescript
interface SearchState {
  query: string;           // 搜索词
  activeTab: 'messages' | 'files';  // 搜索类型
  filters: SearchFilters;  // 搜索过滤
  showFilters: boolean;    // 是否显示过滤面板
}
```

### 搜索过滤

```typescript
interface SearchFilters {
  teamId?: string;       // 团队过滤
  channelId?: string;   // 频道过滤
  from?: string;        // 用户过滤
  before?: string;      // 时间范围
  after?: string;       // 时间范围
  hasFiles?: boolean;   // 是否有附件
}
```

### 快捷键

| 快捷键 | 功能 |
|--------|------|
| `Cmd/Ctrl + K` | 打开搜索 |
| `Esc` | 关闭搜索 |
| `Enter` | 执行搜索 |
| `↑↓` | 导航结果 |

---

## SearchResults - 搜索结果

### Props

```typescript
interface SearchResultsProps {
  results: SearchResult;  // 搜索结果
  isLoading: boolean;     // 加载状态
  query: string;         // 搜索词（用于高亮）
  onSelectResult: (result: SearchResultItem) => void;
}
```

### 搜索结果类型

```typescript
interface SearchResult {
  posts: Post[];         // 消息结果
  files?: FileInfo[];     // 文件结果
  channels?: Channel[];   // 频道结果
  users?: User[];         // 用户结果
}

interface SearchResultItem {
  type: 'post' | 'file' | 'channel' | 'user';
  id: string;
  data: Post | FileInfo | Channel | User;
  highlights?: string[];  // 高亮片段
}
```

### 消息高亮

```typescript
// 关键词高亮
function highlightMatches(text: string, query: string): ReactNode {
  const parts = text.split(new RegExp(`(${query})`, 'gi'));
  return parts.map((part, i) =>
    part.toLowerCase() === query.toLowerCase()
      ? <mark key={i} className="bg-yellow-500/30">{part}</mark>
      : part
  );
}
```

---

## 搜索 API

### API 调用

```typescript
// 搜索消息
communityApi.search.searchPosts(query: string, filters?: SearchFilters): Promise<SearchResult>

// 搜索文件
communityApi.search.searchFiles(query: string, filters?: SearchFilters): Promise<FileInfo[]>
```

### 搜索参数

```typescript
interface SearchParams {
  terms: string;           // 搜索词
  teamId?: string;         // 团队 ID
  channelId?: string;      // 频道 ID
  from?: string;           // 用户 ID
  isOrSearch?: boolean;    // OR 搜索
  includeDeleted?: boolean; // 包含已删除
  page?: number;
  pageSize?: number;
}
```

---

## 实现细节

### 搜索输入

```typescript
function SearchInput({ value, onChange, onSubmit }: {
  value: string;
  onChange: (v: string) => void;
  onSubmit: () => void;
}) {
  return (
    <div className="relative">
      <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
      <Input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => e.key === 'Enter' && onSubmit()}
        placeholder="搜索消息..."
        className="pl-10"
      />
      {value && (
        <button
          onClick={() => onChange('')}
          className="absolute right-3 top-1/2 -translate-y-1/2"
        >
          <X className="w-4 h-4" />
        </button>
      )}
    </div>
  );
}
```

### 过滤面板

```typescript
function FilterPanel({ filters, onChange }: {
  filters: SearchFilters;
  onChange: (filters: SearchFilters) => void;
}) {
  const channels = useCommunityStore((s) => s.channels);

  return (
    <div className="space-y-4 p-4 border-t">
      <div>
        <label>频道</label>
        <Select
          value={filters.channelId}
          onValueChange={(v) => onChange({ ...filters, channelId: v })}
        >
          <SelectTrigger>
            <SelectValue placeholder="所有频道" />
          </SelectTrigger>
          <SelectContent>
            {channels.map((ch) => (
              <SelectItem key={ch.id} value={ch.id}>
                {ch.display_name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </div>
  );
}
```

---

## 性能优化

### 防抖搜索

```typescript
const [searchQuery, setSearchQuery] = useState('');

const debouncedSearch = useMemo(
  () => debounce((q: string) => {
    if (q.length >= 2) {
      refetch();
    }
  }, 300),
  [refetch]
);

useEffect(() => {
  debouncedSearch(searchQuery);
}, [searchQuery, debouncedSearch]);
```

### 结果虚拟化

```typescript
import { useVirtualizer } from '@tanstack/react-virtual';

function VirtualizedResults({ results }: { results: SearchResultItem[] }) {
  const parentRef = useRef<HTMLDivElement>(null);
  
  const virtualizer = useVirtualizer({
    count: results.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 80,
  });

  return (
    <div ref={parentRef} className="overflow-y-auto h-[400px]">
      <div style={{ height: virtualizer.getTotalSize() }}>
        {virtualizer.getVirtualItems().map((item) => (
          <SearchResultItem
            key={item.key}
            result={results[item.index]}
            style={{ transform: `translateY(${item.start}px)` }}
          />
        ))}
      </div>
    </div>
  );
}
```

---

## 相关文件

| 文件 | 说明 |
|------|------|
| `SearchModal.tsx` | 搜索弹窗 |
| `SearchResults.tsx` | 结果列表 |
| `index.ts` | 导出入口 |
| `../services/communityApi.ts` | API |
| `../store/communityStore.ts` | 状态 |

---

## 下一步工作

- [ ] 搜索历史记录
- [ ] 保存搜索过滤器
- [ ] 搜索建议自动补全
- [ ] 搜索结果导出

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0
