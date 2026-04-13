import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React from 'react';
import { useLanguage } from '../../../context/LanguageContext';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useApiMarketI18n } from './i18n';
import MarketHome from './views/MarketHome';
import MyOrders from './views/MyOrders';
import MyKeys from './views/MyKeys';
import MyApis from './views/MyApis';
import BillingUsage from './views/BillingUsage';
import { Home, ShoppingCart, Key, Code, CreditCard, Plus } from 'lucide-react';

type TabKey = 'home'|'orders'|'keys'|'my-apis'|'billing';
// 移除未使用的 ProjectDropdown

const ApiMarketPage: React.FC = () => {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { t } = useApiMarketI18n();
  const [projectId] = React.useState<string>('proj-a');
  const [tab, setTab] = React.useState<TabKey>('home');

  const tabConfig = [
    { key: 'home', label: t('tabs.home'), icon: Home },
    { key: 'orders', label: t('tabs.orders'), icon: ShoppingCart },
    { key: 'keys', label: t('tabs.keys'), icon: Key },
    { key: 'my-apis', label: isZh ? '我的API' : 'My APIs', icon: Code },
    { key: 'billing', label: t('tabs.billing'), icon: CreditCard },
  ] as { key: TabKey; label: string; icon: any }[];

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full space-y-6 p-6">
        {/* 页面标题 */}
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-white">{isZh ? 'API 市场' : 'API Market'}</h1>
            <p className="text-gray-400 mt-2">{isZh ? '发现和集成各种 API 服务，构建强大的应用' : 'Discover and integrate various API services to build powerful applications'}</p>
          </div>
          <button
            className="bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white shadow-lg hover:shadow-xl transition-all duration-300 h-12 px-6 rounded-lg flex items-center gap-2"
            onClick={()=>navigation.push('/console/api-market/publish')}
          >
            <Plus className="w-5 h-5" />
            {isZh ? '发布' : 'Publish'}
          </button>
        </div>

        {/* 标签页导航 - 玻璃态效果 */}
        <div className="bg-slate-900/50 border border-white/10 rounded-xl p-3 shadow-sm backdrop-blur-xl">
          <div className="flex items-center gap-2">
            {tabConfig.map(x => {
              const Icon = x.icon;
              return (
                <button
                  key={x.key}
                  className={`flex items-center gap-2 h-12 px-4 rounded-xl transition-all duration-300 hover:scale-105 ${
                    tab === x.key
                      ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white shadow-md'
                      : 'text-gray-400 hover:bg-white/5 hover:text-white'
                  }`}
                  onClick={()=>setTab(x.key)}
                >
                  <Icon className="w-5 h-5" />
                  <span className="font-medium">{x.label}</span>
                </button>
              );
            })}
          </div>
        </div>

        {/* 内容区域 - 玻璃态效果 */}
        <div className="bg-slate-900/50 rounded-xl shadow-sm border border-white/10 overflow-hidden backdrop-blur-xl">
          {tab==='home' && <MarketHome projectId={projectId} />}
          {tab==='orders' && <MyOrders projectId={projectId} />}
          {tab==='keys' && <MyKeys projectId={projectId} />}
          {tab==='my-apis' && <MyApis projectId={projectId} />}
          {tab==='billing' && <BillingUsage projectId={projectId} />}
        </div>
      </div>
    </div>
  );
};

export default ApiMarketPage;
