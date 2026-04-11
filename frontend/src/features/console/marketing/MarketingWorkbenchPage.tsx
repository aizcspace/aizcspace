import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import {
  Megaphone,
  LayoutDashboard,
  FileText,
  Share2,
  BarChart3,
  Users,
  Settings,
  Sparkles,
  Brain,
  Factory,
  Smartphone,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { ContentGenerator } from './components/ContentGenerator';
import { MarketingDashboard } from './components/MarketingDashboard';
import { CRMManager } from './components/CRMManager';
import { SupplyDemandMatchingPanel } from './components/SupplyDemandMatching';
import { AdMatchingPanel } from './components/AdMatchingPanel';
import { VPhoneControlCard } from '../vphone/components/VPhoneControlCard';

export function MarketingWorkbenchPage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState<'dashboard' | 'matching' | 'content' | 'social' | 'ads' | 'analytics' | 'crm' | 'vphone'>('dashboard');

  const tabs = [
    { id: 'dashboard', label: isZh ? '仪表板' : 'Dashboard', icon: LayoutDashboard },
    { id: 'matching', label: isZh ? '供需撮合' : 'Supply-Demand', icon: Factory },
    { id: 'content', label: isZh ? '内容创作' : 'Content', icon: FileText },
    { id: 'social', label: isZh ? '社交媒体' : 'Social', icon: Share2 },
    { id: 'ads', label: isZh ? '广告投放' : 'Ads', icon: Megaphone },
    { id: 'analytics', label: isZh ? '数据分析' : 'Analytics', icon: BarChart3 },
    { id: 'crm', label: isZh ? '客户管理' : 'CRM', icon: Users },
    { id: 'vphone', label: isZh ? '虚拟手机' : 'VPhone', icon: Smartphone },
  ];

  return (
    <div className="h-full flex flex-col bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 overflow-hidden">
      {/* Header */}
      <div className="h-16 border-b border-white/10 flex items-center justify-between px-6 bg-slate-900/30 backdrop-blur-sm shrink-0">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/20">
            <Megaphone className="w-5 h-5 text-white" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-white">
              {isZh ? '营销工作台' : 'Marketing Workbench'}
            </h1>
            <p className="text-xs text-gray-400 flex items-center gap-1">
              <Sparkles className="w-3 h-3 text-purple-400" />
              {isZh ? 'AI驱动的营销自动化平台' : 'AI-powered marketing automation platform'}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            return (
              <Button
                key={tab.id}
                variant={activeTab === tab.id ? 'default' : 'ghost'}
                size="sm"
                onClick={() => setActiveTab(tab.id as any)}
                className={
                  activeTab === tab.id
                    ? 'bg-gradient-to-r from-purple-500 to-pink-500 text-white'
                    : 'text-gray-400 hover:text-white hover:bg-white/10'
                }
              >
                <Icon className="w-4 h-4 mr-2" />
                {tab.label}
              </Button>
            );
          })}
        </div>
      </div>


      {/* Main Content */}
      <div className="flex-1 overflow-auto p-6">
        <motion.div
          key={activeTab}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3 }}
        >
          {activeTab === 'dashboard' && <MarketingDashboard />}
          {activeTab === 'matching' && <SupplyDemandMatchingPanel />}
          {activeTab === 'content' && <ContentGenerator />}
          {activeTab === 'social' && (
            <div className="text-center py-20 text-gray-500">
              <Share2 className="w-16 h-16 mx-auto mb-4 opacity-50" />
              <h3 className="text-xl font-medium text-white mb-2">
                {isZh ? '社交媒体管理' : 'Social Media Management'}
              </h3>
              <p>{isZh ? '功能开发中...' : 'Coming soon...'}</p>
            </div>
          )}
          {activeTab === 'ads' && <AdMatchingPanel />}
          {activeTab === 'analytics' && <MarketingDashboard />}
          {activeTab === 'crm' && <CRMManager />}
          {activeTab === 'vphone' && (
            <div className="max-w-4xl mx-auto">
              <VPhoneControlCard
                workbenchType="dev"
                projectId="marketing-default"
                isZh={isZh}
              />
            </div>
          )}
        </motion.div>
      </div>
    </div>
  );
}

export default MarketingWorkbenchPage;
