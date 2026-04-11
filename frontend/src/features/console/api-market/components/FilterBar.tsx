import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { Search, Filter, X, Star, Clock, DollarSign, Tag, ShoppingCart } from 'lucide-react';

type Props = {
  search: string;
  onSearch: (v: string) => void;
  categories: string[];
  onChangeCategories: (v: string[]) => void;
  tags: string[];
  onChangeTags: (v: string[]) => void;
  sort: 'rating'|'sold'|'updated';
  onChangeSort: (v: 'rating'|'sold'|'updated') => void;
  onClearAll: () => void;
  pricing?: 'all'|'free'|'paid';
  onChangePricing?: (v: 'all'|'free'|'paid') => void;
};

const FilterBar: React.FC<Props> = ({ search, onSearch, categories, onChangeCategories, /* tags, onChangeTags, */ sort, onChangeSort, onClearAll, pricing='all', onChangePricing }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  // 可选：未来可由后端返回可选项，这里先内置示例
  const allCategories = [
    { value: 'llm', labelZh: '大语言模型', labelEn: 'LLM' },
    { value: 'embedding', labelZh: '嵌入模型', labelEn: 'Embedding' },
    { value: 'image-gen', labelZh: '图像生成', labelEn: 'Image Generation' },
    { value: 'image-understanding', labelZh: '图像理解', labelEn: 'Image Understanding' },
    { value: 'vector', labelZh: '向量搜索', labelEn: 'Vector Search' },
    { value: 'ocr', labelZh: 'OCR识别', labelEn: 'OCR' },
    { value: 'speech', labelZh: '语音处理', labelEn: 'Speech' },
    { value: 'audio', labelZh: '音频处理', labelEn: 'Audio' },
    { value: 'video', labelZh: '视频处理', labelEn: 'Video' },
  ];
  const allSort = [
    { value: 'rating', labelZh: '评分', labelEn: 'Rating' },
    { value: 'sold', labelZh: '销量', labelEn: 'Sales' },
    { value: 'updated', labelZh: '更新时间', labelEn: 'Updated' },
  ] as const;

  return (
    <div className="space-y-4">
      {/* 搜索框 */}
      <div className="flex items-center gap-3">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-400" />
          <input 
            className="h-10 pl-10 pr-4 rounded-lg border border-gray-300 w-full focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500" 
            placeholder={t('filter.searchPlaceholder')} 
            value={search} 
            onChange={(e) => onSearch(e.target.value)} 
          />
        </div>
        <button 
          className="h-10 px-4 rounded-lg border border-gray-300 text-gray-700 hover:bg-gray-50 transition-colors flex items-center gap-2" 
          onClick={onClearAll}
        >
          <X className="w-4 h-4" />
          {isZh ? '清空' : 'Clear'}
        </button>
      </div>
      
      {/* 筛选条件 */}
      <div className="flex items-center gap-6 flex-wrap">
        {/* 价格筛选 */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2">
            <DollarSign className="w-4 h-4 text-gray-500" />
            <span className="text-sm font-medium text-gray-700">{isZh ? '价格' : 'Pricing'}</span>
          </div>
          <div className="flex items-center gap-2">
            {([
              { key:'all', zh:'全部', en:'All' },
              { key:'free', zh:'免费', en:'Free' },
              { key:'paid', zh:'收费', en:'Paid' },
            ] as {key:'all'|'free'|'paid'; zh:string; en:string}[]).map(x => (
              <button 
                key={x.key} 
                className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 ${
                  pricing===x.key
                    ? 'bg-blue-600 text-white shadow-md' 
                    : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                }`} 
                onClick={()=>onChangePricing?.(x.key)}
              >
                {isZh ? x.zh : x.en}
              </button>
            ))}
          </div>
        </div>
        
        {/* 分类筛选 */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2">
            <Tag className="w-4 h-4 text-gray-500" />
            <span className="text-sm font-medium text-gray-700">{isZh ? '分类' : 'Category'}</span>
          </div>
          <div className="flex items-center gap-2">
            {allCategories.map(c => {
              const checked = categories.includes(c.value);
              return (
                <button 
                  key={c.value} 
                  className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 ${
                    checked
                      ? 'bg-green-600 text-white shadow-md' 
                      : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                  }`} 
                  onClick={() => {
                    const next = checked ? categories.filter(x=>x!==c.value) : [...categories, c.value];
                    onChangeCategories(next);
                  }}
                >
                  {isZh ? c.labelZh : c.labelEn}
                </button>
              );
            })}
          </div>
        </div>
        
        {/* 排序 */}
        <div className="flex items-center gap-3 ml-auto">
          <div className="flex items-center gap-2">
            <Filter className="w-4 h-4 text-gray-500" />
            <span className="text-sm font-medium text-gray-700">{isZh ? '排序' : 'Sort'}</span>
          </div>
          <div className="flex items-center gap-2">
            {allSort.map(s => {
              const active = sort === s.value;
              return (
                <button 
                  key={s.value} 
                  className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 flex items-center gap-2 ${
                    active
                      ? 'bg-purple-600 text-white shadow-md' 
                      : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                  }`} 
                  onClick={() => onChangeSort(s.value)}
                >
                  {s.value === 'rating' ? <Star className="w-4 h-4" /> : 
                   s.value === 'sold' ? <ShoppingCart className="w-4 h-4" /> : 
                   <Clock className="w-4 h-4" />}
                  {isZh ? s.labelZh : s.labelEn}
                </button>
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
};

export default FilterBar;


