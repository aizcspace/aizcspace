import React from 'react';
import { Search, Filter, X } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { useLanguage } from '../../../../context/LanguageContext';

type Props = {
  search: string;
  onSearchChange: (v: string) => void;
  category: string;
  onCategoryChange: (v: string) => void;
  sortBy: 'default' | 'discount' | 'latency';
  onSortChange: (v: 'default' | 'discount' | 'latency') => void;
  onClearAll: () => void;
};

const categories = [
  { value: 'all', labelZh: '全部', labelEn: 'All' },
  { value: 'llm', labelZh: '大语言模型', labelEn: 'LLM' },
  { value: 'embedding', labelZh: '嵌入模型', labelEn: 'Embedding' },
  { value: 'image-gen', labelZh: '图像生成', labelEn: 'Image Generation' },
  { value: 'image-understanding', labelZh: '图像理解', labelEn: 'Image Understanding' },
  { value: 'speech', labelZh: '语音', labelEn: 'Speech' },
  { value: 'audio', labelZh: '音频', labelEn: 'Audio' },
  { value: 'video', labelZh: '视频', labelEn: 'Video' },
];

export function ModelFilterBar({
  search,
  onSearchChange,
  category,
  onCategoryChange,
  sortBy,
  onSortChange,
  onClearAll,
}: Props) {
  const { isZh } = useLanguage();

  return (
    <div className="bg-white/80 backdrop-blur-sm border border-slate-200 rounded-xl p-6 shadow-lg mb-6">
      {/* 搜索框 */}
      <div className="flex items-center gap-3 mb-4">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-slate-400" />
          <input
            className="h-10 pl-10 pr-4 rounded-lg border border-slate-300 w-full focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder={isZh ? '搜索模型名称或提供商...' : 'Search models...'}
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
          />
        </div>
        <Button variant="outline" onClick={onClearAll}>
          <X className="w-4 h-4 mr-2" />
          {isZh ? '清除筛选' : 'Clear'}
        </Button>
      </div>

      {/* 分类筛选 */}
      <div className="mb-4">
        <div className="flex items-center gap-2 text-sm text-slate-600 mb-2">
          <span className="font-medium">{isZh ? '模型分类' : 'Category'}</span>
        </div>
        <div className="flex flex-wrap gap-2">
          {categories.map(cat => (
            <button
              key={cat.value}
              onClick={() => onCategoryChange(cat.value)}
              className={`
                px-3 py-1.5 rounded-full text-sm font-medium transition-colors
                ${category === cat.value
                  ? 'bg-indigo-500 text-white'
                  : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                }
              `}
            >
              {isZh ? cat.labelZh : cat.labelEn}
            </button>
          ))}
        </div>
      </div>

      {/* 排序 */}
      <div>
        <div className="flex items-center gap-2 text-sm text-slate-600 mb-2">
          <span className="font-medium">{isZh ? '排序方式' : 'Sort By'}</span>
        </div>
        <div className="flex gap-2">
          {[
            { key: 'default', labelZh: '默认排序', labelEn: 'Default' },
            { key: 'discount', labelZh: '优惠最大', labelEn: 'Best Discount' },
            { key: 'latency', labelZh: '速度最快', labelEn: 'Fastest' },
          ].map(sort => (
            <button
              key={sort.key}
              onClick={() => onSortChange(sort.key as any)}
              className={`
                px-3 py-1.5 rounded-lg text-sm font-medium transition-colors
                ${sortBy === sort.key
                  ? 'bg-green-500 text-white'
                  : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                }
              `}
            >
              {isZh ? sort.labelZh : sort.labelEn}
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
