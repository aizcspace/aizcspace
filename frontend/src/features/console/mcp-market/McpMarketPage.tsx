import React from 'react';
import { useApiMarketI18n } from '../api-market/i18n';
import MarketHome from './views/MarketHome';
import MyOrders from './views/MyOrders';
import MyCredentials from './views/MyCredentials';
import MyMcps from './views/MyMcps';
import BillingUsage from './views/BillingUsage';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '../../../context/LanguageContext';
import {
  Home,
  ShoppingCart,
  Key,
  Server,
  CreditCard,
  Plus
} from 'lucide-react';

type TabKey = 'home'|'orders'|'credentials'|'my-mcps'|'billing';

const McpMarketPage: React.FC = () => {
  const { t } = useApiMarketI18n();
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [projectId] = React.useState<string>('proj-a');
  const [tab, setTab] = React.useState<TabKey>('home');
  const tabConfig = [
    { key: 'home', label: t('tabs.home'), icon: Home },
    { key: 'orders', label: t('tabs.orders'), icon: ShoppingCart },
    { key: 'credentials', label: isZh ? '凭证' : 'Credentials', icon: Key },
    { key: 'my-mcps', label: isZh ? '我的MCP' : 'My MCPs', icon: Server },
    { key: 'billing', label: t('tabs.billing'), icon: CreditCard },
  ] as { key: TabKey; label: string; icon: any }[];

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full space-y-6 p-6">
        {/* 页面标题 */}
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-white">{isZh ? 'MCP 市场' : 'MCP Market'}</h1>
            <p className="text-gray-400 mt-2">{isZh ? '发现和集成 MCP 服务器，扩展您的 AI 能力' : 'Discover and integrate MCP servers to extend your AI capabilities'}</p>
          </div>
          <button
            className="bg-gradient-to-r from-blue-500 to-cyan-500 hover:from-blue-600 hover:to-cyan-600 text-white shadow-lg hover:shadow-xl transition-all duration-300 h-12 px-6 rounded-lg flex items-center gap-2"
            onClick={()=>navigation.push('/console/mcp-market/publish')}
          >
            <Plus className="w-5 h-5" />
            {t('common.publish') === 'common.publish' ? (isZh ? '发布' : 'Publish') : t('common.publish')}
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
          {tab==='credentials' && <MyCredentials projectId={projectId} />}
          {tab==='my-mcps' && <MyMcps projectId={projectId} />}
          {tab==='billing' && <BillingUsage projectId={projectId} />}
        </div>
      </div>
    </div>
  );
};

export default McpMarketPage;
