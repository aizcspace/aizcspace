import { BookText, RefreshCcw, GitBranch, Server, CheckCircle2, Clock, Circle } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface ProjectIntroCardProps {
  data?: any;
  runtime?: any;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function ProjectIntroCard({ data, runtime }: ProjectIntroCardProps) {
  const { isZh } = useLanguage();

  const progress = Math.min(100, Number(data?.progress || 0));

  const stages = [
    { key: 'requirements', label: isZh ? '需求分析' : 'Requirements', status: 'completed' },
    { key: 'development', label: isZh ? '开发实现' : 'Development', status: progress > 30 ? 'in_progress' : 'pending' },
    { key: 'testing', label: isZh ? '测试部署' : 'Testing', status: progress > 80 ? 'in_progress' : 'pending' },
  ];

  return (
    <GlassCard className="h-full" hover={false}>
      {/* Header */}
      <div className="p-5 border-b border-white/10 bg-gradient-to-r from-blue-500/10 via-indigo-500/10 to-purple-500/10">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2.5 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-xl shadow-lg">
              <BookText className="w-6 h-6 text-white" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">{isZh ? '项目介绍' : 'Introduction'}</h2>
              <p className="text-xs text-gray-500">{isZh ? '项目概述与开发进度' : 'Project overview and development progress'}</p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              className="rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
            >
              <RefreshCcw className="w-3.5 h-3.5 mr-2" />
              {isZh ? '重建' : 'Rebuild'}
            </Button>
            <Badge variant="outline" className="text-xs px-3 py-1.5 bg-emerald-500/10 text-emerald-400 border-emerald-500/30">
              <span className="w-1.5 h-1.5 bg-emerald-400 rounded-full mr-2 animate-pulse" />
              {data?.state || 'draft'}
            </Badge>
          </div>
        </div>
      </div>

      <div className="p-5 space-y-6">
        {/* Description */}
        <div className="bg-slate-950/50 rounded-xl p-4 border border-white/5">
          <p className="text-sm text-gray-300 leading-relaxed whitespace-pre-wrap">
            {data?.description || (isZh ? '暂无介绍' : 'No description')}
          </p>
        </div>

        {/* Progress Section */}
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <div className="w-2 h-2 bg-gradient-to-r from-orange-400 to-amber-400 rounded-full" />
              <span className="text-sm font-medium text-white">{isZh ? '项目开发进度' : 'Project Progress'}</span>
            </div>
            <span className="text-sm font-bold text-white">{progress}%</span>
          </div>

          {/* Progress Bar */}
          <div className="relative">
            <div className="h-2 rounded-full bg-white/5 overflow-hidden">
              <motion.div
                initial={{ width: 0 }}
                animate={{ width: `${progress}%` }}
                transition={{ duration: 1, ease: "easeOut" }}
                className="h-full bg-gradient-to-r from-orange-400 via-amber-400 to-yellow-400 rounded-full"
              />
            </div>
            <div className="flex justify-between text-xs text-gray-500 mt-2">
              <span className="flex items-center gap-1">
                <Circle className="w-1.5 h-1.5" />
                {isZh ? '开始' : 'Start'}
              </span>
              <span className="flex items-center gap-1">
                <Clock className="w-1.5 h-1.5" />
                {isZh ? '进行中' : 'In Progress'}
              </span>
              <span className="flex items-center gap-1">
                <CheckCircle2 className="w-1.5 h-1.5" />
                {isZh ? '完成' : 'Complete'}
              </span>
            </div>
          </div>

          {/* Stage Indicators */}
          <div className="grid grid-cols-3 gap-3">
            {stages.map((stage, idx) => (
              <div
                key={stage.key}
                className={`p-3 rounded-xl border transition-all ${
                  stage.status === 'completed'
                    ? 'bg-emerald-500/10 border-emerald-500/30'
                    : stage.status === 'in_progress'
                    ? 'bg-amber-500/10 border-amber-500/30'
                    : 'bg-slate-800/50 border-white/5'
                }`}
              >
                <div className="flex items-center gap-2 mb-1">
                  <div className={`w-2 h-2 rounded-full ${
                    stage.status === 'completed' ? 'bg-emerald-400' : stage.status === 'in_progress' ? 'bg-amber-400' : 'bg-gray-500'
                  }`} />
                  <span className={`text-xs font-medium ${
                    stage.status === 'completed' ? 'text-emerald-400' : stage.status === 'in_progress' ? 'text-amber-400' : 'text-gray-500'
                  }`}>
                    {stage.label}
                  </span>
                </div>
                <div className="text-xs text-gray-500">
                  {stage.status === 'completed' ? (isZh ? '已完成' : 'Completed') : stage.status === 'in_progress' ? (isZh ? '进行中' : 'In Progress') : (isZh ? '待开始' : 'Pending')}
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Services */}
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 bg-blue-400 rounded-full" />
            <span className="text-sm font-medium text-white">{isZh ? '项目服务' : 'Project Services'}</span>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {/* Git Repository */}
            <div className="flex items-center gap-3 p-3 bg-slate-800/50 rounded-xl border border-white/5">
              <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-blue-600 rounded-lg flex items-center justify-center flex-shrink-0">
                <GitBranch className="w-5 h-5 text-white" />
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-medium text-white">{isZh ? 'GIT 仓库' : 'Git Repository'}</span>
                  <div className="w-1.5 h-1.5 bg-emerald-400 rounded-full animate-pulse" />
                </div>
                <div className="text-xs text-gray-500 font-mono truncate">{data?.repo_url || '-'}</div>
              </div>
            </div>

            {/* PODS Service */}
            <div className="flex items-center gap-3 p-3 bg-slate-800/50 rounded-xl border border-white/5">
              <div className="w-10 h-10 bg-gradient-to-br from-emerald-500 to-emerald-600 rounded-lg flex items-center justify-center flex-shrink-0">
                <Server className="w-5 h-5 text-white" />
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-medium text-white">{isZh ? 'PODS 服务' : 'PODS Service'}</span>
                  <div className="w-1.5 h-1.5 bg-emerald-400 rounded-full animate-pulse" />
                </div>
                <div className="text-xs text-gray-500 font-mono truncate">{runtime?.oph_base_url || '-'}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </GlassCard>
  );
}

export default ProjectIntroCard;
