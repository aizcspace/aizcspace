/**
 * Skill 市场主页面
 */

import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Store, Package, ShoppingBag, Activity, Plus } from 'lucide-react';
import { MarketHome } from './views/MarketHome';
import { MySkills } from './views/MySkills';
import { MyOrders } from './views/MyOrders';
import { Executions } from './views/Executions';
import { useLanguage } from '../../../context/LanguageContext';

type TabKey = 'home' | 'my-skills' | 'orders' | 'executions';

export function SkillMarketPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['skillmarkets'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/skillmarkets');
      return response.data;
    }
  });

  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [tab, setTab] = useState<TabKey>('home');

  const tabConfig = [
    { key: 'home' as TabKey, label: isZh ? '市场' : 'Market', icon: Store },
    { key: 'my-skills' as TabKey, label: isZh ? '我的 Skills' : 'My Skills', icon: Package },
    { key: 'orders' as TabKey, label: isZh ? '订单' : 'Orders', icon: ShoppingBag },
    { key: 'executions' as TabKey, label: isZh ? '执行历史' : 'Execution History', icon: Activity },
  ];


  if (isLoading)  {
    return (
      <div className="space-y-4 p-6 bg-slate-950 min-h-screen">
        <Skeleton className="h-8 w-[250px] bg-white/10" />
        <Skeleton className="h-4 w-full bg-white/10" />
        <Skeleton className="h-4 w-full bg-white/10" />
        <Skeleton className="h-4 w-3/4 bg-white/10" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-slate-950">
        <div className="text-center">
          <p className="text-red-400 text-lg mb-4">加载失败</p>
          <p className="text-gray-400">{error.message}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-950">
      <div className="w-full space-y-6 p-6">
        {/* 页面标题 */}
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-3xl font-bold text-white">{isZh ? 'Skill 市场' : 'Skill Market'}</h1>
            <p className="text-gray-400 mt-2">{isZh ? '发现和使用强大的 AI Skills' : 'Discover and use powerful AI Skills'}</p>
          </div>
          <button
            className="bg-gradient-to-r from-purple-500 to-pink-500 hover:from-purple-600 hover:to-pink-600 text-white shadow-lg hover:shadow-xl transition-all duration-300 h-12 px-6 rounded-lg flex items-center gap-2"
            onClick={() => navigation.push('/console/skill-market/publish')}
          >
            <Plus className="w-5 h-5" />
            {isZh ? '发布 Skill' : 'Publish Skill'}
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
                      ? 'bg-gradient-to-r from-purple-500 to-pink-500 text-white shadow-md'
                      : 'text-gray-400 hover:bg-white/5 hover:text-white'
                  }`}
                  onClick={() => setTab(x.key)}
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
          {tab === 'home' && <MarketHome />}
          {tab === 'my-skills' && <MySkills />}
          {tab === 'orders' && <MyOrders />}
          {tab === 'executions' && <Executions />}
        </div>
      </div>
    </div>
  );
}
