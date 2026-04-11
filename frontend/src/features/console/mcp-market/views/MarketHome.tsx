import React from 'react';
import { useApiMarketI18n } from '../../api-market/i18n';
import { useLanguage } from '../../../../context/LanguageContext';
import { listServers, type McpServer } from '../adapters/mcpApi';
import { Badge } from '@/components/ui/badge';
import FilterBar from '../components/FilterBar';
import ServerCard from '../components/ServerCard';
import ServerDetail from './ServerDetail';
import { Search, Star, Clock, CheckCircle, Server, RefreshCw } from 'lucide-react';

type Props = { projectId: string };

const MarketHome: React.FC<Props> = ({ projectId }) => {
  const { t } = useApiMarketI18n();
  const { isZh } = useLanguage();
  const [loading, setLoading] = React.useState(false);
  const [items, setItems] = React.useState<McpServer[]>([]);
  const [search, setSearch] = React.useState('');
  const [categories, setCategories] = React.useState<string[]>([]);
  const [sort, setSort] = React.useState<'rating'|'updated'>('rating');
  const [pricing, setPricing] = React.useState<'all'|'free'|'paid'>('all');
  const [active, setActive] = React.useState<string | null>(null);

  React.useEffect(()=>{
    if (!projectId) { setItems([]); return; }
    setLoading(true);
    listServers(projectId, { search, categories, sort }).then(setItems).finally(()=>setLoading(false));
  }, [projectId, search, categories, sort]);

  const filteredItems = items.filter(s => pricing==='all' ? true : (pricing==='free' ? (s.pricingSummary?.toLowerCase().startsWith('free') ?? false) : !(s.pricingSummary?.toLowerCase().startsWith('free') ?? true)));

  return (
    <div className="h-full flex flex-col">
      {!projectId && (
        <div className="flex-1 flex items-center justify-center p-8">
          <div className="text-center text-gray-500">
            <div className="w-20 h-20 mx-auto mb-6 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center">
              <Server className="w-10 h-10 text-gray-400" />
            </div>
            <h3 className="text-xl font-semibold text-gray-900 mb-2">{isZh ? '请选择项目' : 'Select Project'}</h3>
            <p className="text-sm">{t('home.selectProject')}</p>
          </div>
        </div>
      )}
      
      {projectId && !active && (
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
              sort={sort}
              onChangeSort={setSort}
              pricing={pricing}
              onChangePricing={setPricing}
              onClearAll={()=>{ setSearch(''); setCategories([]); setSort('rating'); setPricing('all'); }}
            />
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
                    <Badge variant="secondary" className="bg-blue-100 text-blue-600 border-blue-200">
                      {filteredItems.length}
                    </Badge>
                    <span className="text-gray-600">
                      {isZh ? '个MCP服务器' : 'MCP servers'}
                    </span>
                  </div>
                </div>
                <div className="flex items-center gap-2 text-sm text-gray-500">
                  {sort === 'rating' ? (
                    <Star className="w-4 h-4" />
                  ) : (
                    <Clock className="w-4 h-4" />
                  )}
                  <span>
                    {isZh ? (sort==='rating' ? '按评分排序' : '按更新时间排序') : (sort==='rating' ? 'Sort by rating' : 'Sort by updated')}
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
                          {isZh ? '没有找到匹配的服务器' : 'No servers found'}
                        </h3>
                        <p className="text-gray-600 mb-8 leading-relaxed">
                          {isZh ? '试试调整筛选条件或搜索关键词' : 'Try adjusting your filters or search terms'}
                        </p>
                        <button 
                          className="px-6 py-3 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 transition-all duration-200 hover:scale-105 shadow-lg"
                          onClick={() => { setSearch(''); setCategories([]); setSort('rating'); setPricing('all'); }}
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
                    {filteredItems.map(s => <ServerCard key={s.id} item={s} onClick={setActive} />)}
                  </div>
                );
              })()
            )}
          </div>
        </>
      )}
      
      {projectId && active && (
        <ServerDetail projectId={projectId} serverId={active} onBack={()=>setActive(null)} />
      )}
    </div>
  );
};

export default MarketHome;


