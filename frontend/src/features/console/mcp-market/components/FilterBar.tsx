import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Search, Filter, X, Star, Clock, DollarSign, Tag } from 'lucide-react';

type Props = {
  search: string;
  onSearch: (v: string) => void;
  categories: string[];
  onChangeCategories: (v: string[]) => void;
  sort: 'rating'|'updated';
  onChangeSort: (v: 'rating'|'updated') => void;
  onClearAll: () => void;
  pricing: 'all'|'free'|'paid';
  onChangePricing: (v: 'all'|'free'|'paid') => void;
};

const FilterBar: React.FC<Props> = ({ search, onSearch, categories, onChangeCategories, sort, onChangeSort, onClearAll, pricing, onChangePricing }) => {
  const { isZh } = useLanguage();
  const cat = [
    { value: 'notes', zh: '笔记', en: 'Notes' },
    { value: 'dev', zh: '开发', en: 'Dev' },
  ];
  const sorts = [
    { value: 'rating', zh: '评分', en: 'Rating' },
    { value: 'updated', zh: '更新时间', en: 'Updated' },
  ] as const;

  return (
    <div className="space-y-4">
      {/* 搜索框 */}
      <div className="flex items-center gap-3">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-400" />
          <input 
            className="h-10 pl-10 pr-4 rounded-lg border border-gray-300 w-full focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500" 
            placeholder={isZh ? '搜索服务器或标签...' : 'Search servers or tags...'} 
            value={search} 
            onChange={(e)=>onSearch(e.target.value)} 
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
              { key:'all', labelZh:'全部', labelEn:'All' },
              { key:'free', labelZh:'免费', labelEn:'Free' },
              { key:'paid', labelZh:'收费', labelEn:'Paid' },
            ] as {key:'all'|'free'|'paid';labelZh:string;labelEn:string}[]).map(x => (
              <button 
                key={x.key} 
                className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 ${
                  pricing===x.key
                    ? 'bg-blue-600 text-white shadow-md' 
                    : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                }`} 
                onClick={()=>onChangePricing(x.key)}
              >
                {isZh ? x.labelZh : x.labelEn}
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
            {cat.map(c => {
              const checked = categories.includes(c.value);
              return (
                <button 
                  key={c.value} 
                  className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 ${
                    checked
                      ? 'bg-green-600 text-white shadow-md' 
                      : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                  }`} 
                  onClick={()=>{
                    const next = checked ? categories.filter(x=>x!==c.value) : [...categories, c.value];
                    onChangeCategories(next);
                  }}
                >
                  {isZh ? c.zh : c.en}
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
            {sorts.map(s => (
              <button 
                key={s.value} 
                className={`h-8 px-3 rounded-full text-sm font-medium transition-all duration-200 flex items-center gap-2 ${
                  sort===s.value
                    ? 'bg-purple-600 text-white shadow-md' 
                    : 'bg-white text-gray-600 border border-gray-300 hover:bg-gray-50'
                }`} 
                onClick={()=>onChangeSort(s.value)}
              >
                {s.value === 'rating' ? <Star className="w-4 h-4" /> : <Clock className="w-4 h-4" />}
                {isZh ? s.zh : s.en}
              </button>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
};

export default FilterBar;


