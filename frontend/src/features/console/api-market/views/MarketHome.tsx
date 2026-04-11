import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { listProducts, type ApiProduct } from '../adapters/marketApi';
import FilterBar from '../components/FilterBar';
import ProductCard from '../components/ProductCard';
import ProductDetail from './ProductDetail';
import { Search, Star, Clock, CheckCircle, Code, RefreshCw, ShoppingCart } from 'lucide-react';

type Props = { projectId: string };

const MarketHome: React.FC<Props> = ({ projectId }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<ApiProduct[]>([]);
  const [search, setSearch] = React.useState('');
  const [activeProduct, setActiveProduct] = React.useState<string | null>(null);
  const [categories, setCategories] = React.useState<string[]>([]);
  const [tags, setTags] = React.useState<string[]>([]);
  const [sort, setSort] = React.useState<'rating'|'sold'|'updated'>('rating');
  const [pricing, setPricing] = React.useState<'all'|'free'|'paid'>('all');
  const [modelFilter, setModelFilter] = React.useState<'all'|'official'|'community'>('all');

  React.useEffect(() => {
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listProducts(projectId, { search, categories, tags, sort }).then(setItems).finally(()=>setLoading(false));
  }, [projectId, search, categories, tags, sort]);

  const filteredItems = items
    .filter(p => {
      if (modelFilter === 'official') return p.isOfficial === true;
      if (modelFilter === 'community') return p.isOfficial !== true;
      return true;
    })
    .filter(p => !search || (p.name + ' ' + p.brief).toLowerCase().includes(search.toLowerCase()))
    .filter(p => pricing==='all' ? true : (pricing==='free' ? (p.pricingSummary?.toLowerCase().startsWith('free') ?? false) : !(p.pricingSummary?.toLowerCase().startsWith('free') ?? true)));

  return (
    <div className="h-full flex flex-col">
      {!projectId && (
        <div className="flex-1 flex items-center justify-center p-8">
          <div className="text-center text-gray-500">
            <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center">
              <Code className="w-10 h-10 text-gray-400" />
            </div>
            <h3 className="text-xl font-semibold text-gray-900 mb-2">{isZh ? '请选择项目' : 'Select Project'}</h3>
            <p className="text-sm">{t('home.selectProject')}</p>
          </div>
        </div>
      )}
      
      {projectId && !activeProduct && (
        <>
          {/* 搜索和筛选区域 */}
          <div className="p-6 bg-gradient-to-r from-gray-50 to-blue-50 border-b border-gray-200">
            <div className="flex items-center gap-3 mb-4">
              <Search className="w-5 h-5 text-blue-600" />
              <h2 className="text-lg font-semibold text-gray-900">{isZh ? '搜索和筛选' : 'Search & Filter'}</h2>
            </div>
            <FilterBar
              search={search}
              onSearch={setSearch}
              categories={categories}
              onChangeCategories={setCategories}
              tags={tags}
              onChangeTags={setTags}
              sort={sort}
              onChangeSort={setSort}
              pricing={pricing as any}
              onChangePricing={setPricing as any}
              onClearAll={()=>{ setSearch(''); setCategories([]); setTags([]); setSort('rating'); setPricing('all'); }}
            />
          </div>

          {/* 模型类型Tab */}
          <div className="bg-white border-b border-gray-200">
            <div className="px-6">
              <nav className="flex space-x-8 -mb-px">
                {[
                  { key: 'all', labelZh: '全部模型', labelEn: 'All Models', icon: '🌐' },
                  { key: 'official', labelZh: 'LiteLLM官方模型', labelEn: 'Official Models', icon: '✨' },
                  { key: 'community', labelZh: '社区模型', labelEn: 'Community Models', icon: '👥' }
                ].map(tab => (
                  <button
                    key={tab.key}
                    onClick={() => setModelFilter(tab.key as any)}
                    className={`
                      pb-4 px-1 border-b-2 font-medium text-sm transition-colors flex items-center gap-2
                      ${modelFilter === tab.key
                        ? 'border-blue-500 text-blue-600'
                        : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                      }
                    `}
                  >
                    <span>{tab.icon}</span>
                    <span>{isZh ? tab.labelZh : tab.labelEn}</span>
                  </button>
                ))}
              </nav>
            </div>
          </div>

          {/* 结果统计 */}
          {!loading && (
            <div className="px-6 py-4 bg-white border-b border-gray-200">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="flex items-center gap-2">
                    <CheckCircle className="w-5 h-5 text-green-600" />
                    <span className="text-gray-600 font-medium">
                      {isZh ? '共找到' : 'Found'} 
                    </span>
                    <span className="px-2 py-1 bg-blue-100 text-blue-600 rounded-full text-sm font-medium">
                      {filteredItems.length}
                    </span>
                    <span className="text-gray-600">
                      {isZh ? '个API产品' : 'API products'}
                    </span>
                  </div>
                </div>
                <div className="flex items-center gap-2 text-sm text-gray-500">
                  {sort === 'rating' ? (
                    <Star className="w-4 h-4" />
                  ) : sort === 'sold' ? (
                    <ShoppingCart className="w-4 h-4" />
                  ) : (
                    <Clock className="w-4 h-4" />
                  )}
                  <span>
                    {isZh ? 
                      (sort==='rating' ? '按评分排序' : sort==='sold' ? '按销量排序' : '按更新时间排序') : 
                      (sort==='rating' ? 'Sort by rating' : sort==='sold' ? 'Sort by sales' : 'Sort by updated')
                    }
                  </span>
                </div>
              </div>
            </div>
          )}
          
          {/* 内容区域 */}
          <div className="flex-1 overflow-y-auto p-6">
            {loading && (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {Array.from({length: 6}).map((_,i) => (
                  <div key={i} className="border border-gray-200 rounded-xl p-6 animate-pulse bg-white shadow-sm">
                    <div className="flex items-center gap-4 mb-4">
                      <div className="w-12 h-12 bg-gray-200 rounded-xl"></div>
                      <div className="flex-1">
                        <div className="h-5 w-32 bg-gray-200 rounded mb-2"></div>
                        <div className="h-4 w-24 bg-gray-200 rounded"></div>
                      </div>
                    </div>
                    <div className="h-4 w-full bg-gray-200 rounded mb-4"></div>
                    <div className="flex gap-2 mb-4">
                      <div className="h-6 w-16 bg-gray-200 rounded-full"></div>
                      <div className="h-6 w-16 bg-gray-200 rounded-full"></div>
                    </div>
                    <div className="flex gap-2">
                      <div className="h-10 flex-1 bg-gray-200 rounded-lg"></div>
                      <div className="h-10 flex-1 bg-gray-200 rounded-lg"></div>
                    </div>
                  </div>
                ))}
              </div>
            )}
            
            {!loading && (
              (() => {
                if (filteredItems.length === 0) {
                  return (
                    <div className="flex-1 flex items-center justify-center py-16">
                      <div className="text-center text-gray-500">
                        <div className="w-24 h-24 mx-auto mb-6 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center">
                          <Search className="w-12 h-12 text-gray-400" />
                        </div>
                        <h3 className="text-2xl font-bold text-gray-900 mb-3">
                          {isZh ? '没有找到匹配的产品' : 'No products found'}
                        </h3>
                        <p className="text-gray-600 mb-8 leading-relaxed">
                          {isZh ? '试试调整筛选条件或搜索关键词' : 'Try adjusting your filters or search terms'}
                        </p>
                        <button 
                          className="px-6 py-3 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 transition-all duration-200 hover:scale-105 shadow-lg"
                          onClick={() => { setSearch(''); setCategories([]); setTags([]); setSort('rating'); setPricing('all'); }}
                        >
                          <RefreshCw className="w-4 h-4 mr-2 inline" />
                          {isZh ? '重置筛选' : 'Reset Filters'}
                        </button>
                      </div>
                    </div>
                  );
                }
                return (
                  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                    {filteredItems.map(p => (
                      <ProductCard key={p.id} item={p} onClick={setActiveProduct} />
                    ))}
                  </div>
                );
              })()
            )}
          </div>
        </>
      )}
      
      {projectId && activeProduct && (
        <ProductDetail projectId={projectId} productId={activeProduct} onBack={()=>setActiveProduct(null)} />
      )}
    </div>
  );
};

export default MarketHome;


