import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import KnowledgeTabs from './components/KnowledgeTabs';
import { useLanguage } from '@/context/LanguageContext';
import KnowledgeList from './views/KnowledgeList';
import AIKnowledgeAcquisition from './components/AIKnowledgeAcquisition';
import WorkbenchMemories from './components/WorkbenchMemories';
import { BookOpen, Sparkles, Plus, Brain, Database, Layers, FileText } from 'lucide-react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';

// TODO: 后端完成后移除模拟数据导入
import { MOCK_KNOWLEDGE_BASES, mockKnowledgeApi } from '@/services/mockData';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component with glassmorphism
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    {/* Glow effect */}
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

type KnowledgeView = 'knowledge' | 'ai-acquire' | 'workbench-memories';

export default function KnowledgePage() {
  // 使用模拟数据作为 fallback
  const { data: knowledgesData, isLoading, isFetching, error } = useQuery({
    queryKey: ['knowledges'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/knowledges');
        return response.data;
      } catch (error: any) {
        console.warn('[KnowledgePage] API failed, using mock data:', error);
        // API 失败时使用模拟数据
        return mockKnowledgeApi.getKnowledgeBases();
      }
    },
    retry: 1,
    retryDelay: 1000,
  });

  const [active, setActive] = useState<KnowledgeView>('knowledge');
  const [search, setSearch] = useState('');
  const [projectId, setProjectId] = useState<string>('');
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();

  const getViewTitle = () => {
    switch (active) {
      case 'knowledge': return isZh ? '知识库' : 'Knowledge';
      case 'ai-acquire': return isZh ? 'AI知识获取' : 'AI Knowledge Acquisition';
      default: return '';
    }
  };

  const getViewIcon = () => {
    switch (active) {
      case 'knowledge': return BookOpen;
      case 'ai-acquire': return Sparkles;
      default: return BookOpen;
    }
  };

  const getViewGradient = () => {
    switch (active) {
      case 'knowledge': return 'from-blue-500 via-purple-500 to-pink-500';
      case 'ai-acquire': return 'from-amber-500 via-orange-500 to-rose-500';
      default: return 'from-blue-500 via-purple-500 to-pink-500';
    }
  };

  const ViewIcon = getViewIcon();

  // Stats for Knowledge Management - 使用真实数据或模拟数据
  const knowledgeItems = knowledgesData?.items || MOCK_KNOWLEDGE_BASES;
  const totalDocuments = knowledgeItems.reduce((sum: number, kb: any) => sum + (kb.documentCount || 0), 0);
  const totalSize = knowledgeItems.reduce((sum: number, kb: any) => sum + (kb.size || 0), 0);

  const stats = [
    {
      icon: <Database className="h-5 w-5 text-white" />,
      value: String(knowledgeItems.length || 0),
      label: isZh ? '知识库数量' : 'Knowledge Bases',
      accent: 'from-blue-500 to-cyan-500',
    },
    {
      icon: <FileText className="h-5 w-5 text-white" />,
      value: String(totalDocuments || 0),
      label: isZh ? '文档总数' : 'Total Documents',
      accent: 'from-purple-500 to-fuchsia-500',
    },
    {
      icon: <Layers className="h-5 w-5 text-white" />,
      value: `${(totalSize || 0).toFixed(1)} MB`,
      label: isZh ? '存储空间' : 'Storage Used',
      accent: 'from-emerald-500 to-teal-500',
    },
  ];

  if (isLoading) {
    return (
      <div className="min-h-screen bg-slate-950 p-6">
        <div className="space-y-4">
          <Skeleton className="h-8 w-[250px] bg-slate-800" />
          <Skeleton className="h-4 w-full bg-slate-800" />
          <Skeleton className="h-4 w-full bg-slate-800" />
          <Skeleton className="h-4 w-3/4 bg-slate-800" />
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center p-6">
        <GlassCard className="p-8 text-center">
          <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-red-500 to-rose-500 flex items-center justify-center">
            <BookOpen className="w-8 h-8 text-white" />
          </div>
          <h3 className="text-xl font-bold text-white mb-2">{isZh ? '加载失败' : 'Load Failed'}</h3>
          <p className="text-gray-400 mb-6">{error.message}</p>
          <Button
            onClick={() => window.location.reload()}
            className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white"
          >
            {isZh ? '重试' : 'Retry'}
          </Button>
        </GlassCard>
      </div>
    );
  }

  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6 p-0">
      <div className="w-full space-y-6 p-6">
        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <div className="flex items-center gap-3">
                <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <Brain className="w-6 h-6 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {isZh ? '知识库管理' : 'Knowledge Management'}
                  </h1>
                  <p className="text-sm text-gray-500 mt-1">
                    {isZh ? '管理和组织您的知识库，构建智能知识体系' : 'Manage and organize your knowledge bases to build intelligent knowledge systems'}
                  </p>
                </div>
              </div>
            </div>
            <div className="flex items-center gap-3">
              {active === 'knowledge' && (
                <Input
                  className="w-[280px] rounded-xl border-white/10 bg-white/5 text-white placeholder:text-gray-500 focus:border-blue-500/50"
                  placeholder={isZh ? '搜索 namespace...' : 'Search namespace...'}
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                />
              )}
              {active === 'knowledge' && (
                <Button
                  onClick={() => navigation.push('/console/projects/new')}
                  className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25 h-12 px-6 flex items-center gap-2"
                >
                  <Plus className="w-5 h-5" />
                  {isZh ? '新建知识库' : 'New KB'}
                </Button>
              )}
            </div>
          </div>
        </FadeIn>

        {/* Stats Cards */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-5">
          {stats.map((stat, idx) => (
            <motion.div
              key={idx}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: idx * 0.1 }}
            >
              <GlassCard className="p-5">
                <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${stat.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
                <div className="flex items-center gap-4">
                  <div className={`w-12 h-12 rounded-xl bg-gradient-to-br ${stat.accent} flex items-center justify-center shadow-lg`}>
                    {stat.icon}
                  </div>
                  <div>
                    <p className="text-gray-400 text-sm">{stat.label}</p>
                    <p className="text-2xl font-bold text-white">{stat.value}</p>
                  </div>
                </div>
              </GlassCard>
            </motion.div>
          ))}
        </div>

        {/* Tab Navigation */}
        <FadeIn delay={0.3}>
          <GlassCard className="p-3">
            <KnowledgeTabs active={active} onChange={setActive} />
          </GlassCard>
        </FadeIn>

        {/* Content Area */}
        <FadeIn delay={0.4}>
          <GlassCard className="overflow-hidden">
            {/* Content Header */}
            <div className="px-6 py-4 border-b border-white/10">
              <div className="flex items-center gap-3">
                <div className={`h-10 w-10 rounded-xl bg-gradient-to-br ${getViewGradient()} text-white flex items-center justify-center shadow-lg`}>
                  <ViewIcon className="w-5 h-5" />
                </div>
                <div>
                  <h2 className="text-lg font-semibold text-white">{getViewTitle()}</h2>
                  <p className="text-sm text-gray-500">
                    {active === 'knowledge' && (isZh ? '管理您的知识库集合（R2R Collections）' : 'Manage your knowledge base collections (R2R Collections)')}
                    {active === 'ai-acquire' && (isZh ? '通过AI智能搜索和整理知识，自动生成MD文档' : 'Intelligently search and organize knowledge with AI, auto-generate MD documents')}
                  </p>
                </div>
              </div>
            </div>

            {/* Content */}
            <div className="p-6">
              {active === 'knowledge' ? (
                <KnowledgeList search={search} projectId={projectId} />
              ) : active === 'ai-acquire' ? (
                <AIKnowledgeAcquisition projectId={projectId} onProjectChange={setProjectId} />
              ) : active === 'workbench-memories' ? (
                <WorkbenchMemories />
              ) : null}
            </div>
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}
