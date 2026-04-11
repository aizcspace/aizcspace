import {
  RefreshCcw, GitBranch, Link2, Folder, Sparkles, WorkflowIcon, Cpu, MemoryStick, HardDrive,
  ExternalLink, ChevronRight, Code2, Bot, Workflow
} from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface ProjectResourceListProps {
  listType: 'git' | 'agents' | 'flows';
  setListType: (type: 'git' | 'agents' | 'flows') => void;
  selectedRepoId: string;
  setSelectedRepoId: (id: string) => void;
  selectedBranch: string;
  setSelectedBranch: (branch: string) => void;
  reposDemo: any[];
  currentRepo: any;
  gitDemo: any[];
  agentsDemo: any[];
  flowsDemo: any[];
  data?: any;
  navigate: (path: string) => void;
  id: string;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

const statusColors: Record<string, { bg: string; text: string; border: string; dot: string }> = {
  up_to_date: { bg: 'bg-emerald-500/10', text: 'text-emerald-400', border: 'border-emerald-500/30', dot: 'bg-emerald-400' },
  behind: { bg: 'bg-red-500/10', text: 'text-red-400', border: 'border-red-500/30', dot: 'bg-red-400' },
  ahead: { bg: 'bg-amber-500/10', text: 'text-amber-400', border: 'border-amber-500/30', dot: 'bg-amber-400' },
  running: { bg: 'bg-emerald-500/10', text: 'text-emerald-400', border: 'border-emerald-500/30', dot: 'bg-emerald-400' },
  stopped: { bg: 'bg-slate-500/10', text: 'text-slate-400', border: 'border-slate-500/30', dot: 'bg-slate-400' },
};

export function ProjectResourceList({
  listType,
  setListType,
  selectedRepoId,
  setSelectedRepoId,
  selectedBranch,
  setSelectedBranch,
  reposDemo,
  currentRepo,
  gitDemo,
  agentsDemo,
  flowsDemo,
  data,
  navigate,
  id
}: ProjectResourceListProps) {
  const { isZh } = useLanguage();

  const tabs = [
    { key: 'git', label: isZh ? 'GIT仓库' : 'Git Repository', icon: Code2 },
    { key: 'agents', label: isZh ? 'AI代理' : 'Agents', icon: Bot },
    { key: 'flows', label: isZh ? '工作流' : 'Workflows', icon: Workflow },
  ];

  return (
    <GlassCard className="p-0" hover={false}>
      {/* Header */}
      <div className="p-4 border-b border-white/10 bg-gradient-to-r from-blue-500/5 via-purple-500/5 to-pink-500/5">
        <div className="flex flex-col lg:flex-row items-start lg:items-center justify-between gap-4">
          {/* Tabs */}
          <div className="flex items-center gap-1 bg-slate-800/50 rounded-xl p-1">
            {tabs.map((tab) => {
              const Icon = tab.icon;
              return (
                <button
                  key={tab.key}
                  onClick={() => setListType(tab.key as any)}
                  className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition-all ${
                    listType === tab.key
                      ? 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white shadow-lg'
                      : 'text-gray-400 hover:text-white hover:bg-white/5'
                  }`}
                >
                  <Icon className="w-4 h-4" />
                  {tab.label}
                </button>
              );
            })}
          </div>

          {/* Actions */}
          <div className="flex items-center gap-2 flex-wrap">
            {listType === 'git' && (
              <>
                <select
                  value={selectedRepoId}
                  onChange={(e) => setSelectedRepoId(e.target.value)}
                  className="h-9 text-sm border border-white/10 rounded-lg px-3 bg-slate-800/50 text-white"
                >
                  {reposDemo.map(r => (
                    <option key={r.id} value={r.id}>{r.name}</option>
                  ))}
                </select>
                <select
                  value={selectedBranch}
                  onChange={(e) => setSelectedBranch(e.target.value)}
                  className="h-9 text-sm border border-white/10 rounded-lg px-3 bg-slate-800/50 text-white"
                >
                  {currentRepo?.branches?.map((b: any) => (
                    <option key={b.key} value={b.key}>{b.label}</option>
                  ))}
                </select>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!selectedBranch}
                  className="rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
                >
                  <RefreshCcw className="w-3.5 h-3.5 mr-2" />
                  {isZh ? '同步' : 'Sync'}
                </Button>
              </>
            )}
            <Button
              variant="outline"
              onClick={() => navigate(`/console/projects/${id}/${listType === 'git' ? 'repo' : listType === 'agents' ? 'agents' : 'workflow'}`)}
              className="rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
            >
              {listType === 'git' && <><Code2 className="w-4 h-4 mr-2" />{isZh ? '配置仓库' : 'Configure Repo'}</>}
              {listType === 'agents' && <><Bot className="w-4 h-4 mr-2" />{isZh ? '新建AI代理' : 'New Agent'}</>}
              {listType === 'flows' && <><Workflow className="w-4 h-4 mr-2" />{isZh ? '新建工作流' : 'New Flow'}</>}
            </Button>
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="p-4 space-y-2">
        {listType === 'git' ? (
          gitDemo.map((g, idx) => (
            <motion.div
              key={idx}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: idx * 0.05 }}
              className="group rounded-xl border border-white/5 bg-slate-800/30 hover:border-blue-500/30 hover:bg-slate-800/50 transition-all p-4"
            >
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 items-center">
                {/* Branch Info */}
                <div className="flex items-start gap-3">
                  <div className="p-2 bg-blue-500/10 rounded-lg">
                    <GitBranch className="w-4 h-4 text-blue-400" />
                  </div>
                  <div className="min-w-0">
                    <div className="font-medium text-white truncate text-sm">
                      {(data?.name || (isZh ? '项目' : 'Project'))} · <span className="text-blue-400">{g.branch}</span>
                    </div>
                    <div className="flex items-center gap-2 mt-1">
                      <span className="text-xs text-gray-500">{g.time}</span>
                      <Badge variant="outline" className={`text-xs ${statusColors[g.status]?.bg} ${statusColors[g.status]?.text} ${statusColors[g.status]?.border}`}>
                        <span className={`w-1.5 h-1.5 rounded-full mr-1.5 ${statusColors[g.status]?.dot}`} />
                        {g.status === 'up_to_date' ? (isZh ? '已同步' : 'Synced') : g.status === 'behind' ? (isZh ? '落后' : 'Behind') : (isZh ? '超前' : 'Ahead')}
                      </Badge>
                    </div>
                  </div>
                </div>

                {/* Commit */}
                <div className="min-w-0">
                  <div className="text-xs text-gray-500 mb-1">{isZh ? '最新提交' : 'Last Commit'}</div>
                  <div className="text-sm text-gray-300 truncate">{g.lastCommit}</div>
                </div>

                {/* Author */}
                <div className="flex items-center gap-2">
                  <div className="w-6 h-6 rounded-full bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center text-white text-xs font-bold">
                    {g.author?.charAt(0) || '?'}
                  </div>
                  <span className="text-sm text-gray-400">{g.author}</span>
                </div>

                {/* Link */}
                <div className="flex items-center justify-end">
                  <Button size="sm" variant="ghost" asChild className="rounded-lg text-gray-400 hover:text-white hover:bg-white/10">
                    <a href={g.url} target="_blank" rel="noopener noreferrer">
                      <Link2 className="w-4 h-4" />
                    </a>
                  </Button>
                </div>
              </div>
            </motion.div>
          ))
        ) : listType === 'agents' ? (
          agentsDemo.map((a, idx) => (
            <motion.div
              key={idx}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: idx * 0.05 }}
              className="group rounded-xl border border-white/5 bg-slate-800/30 hover:border-purple-500/30 hover:bg-slate-800/50 transition-all p-4"
            >
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 items-center">
                {/* Name */}
                <div className="flex items-center gap-3">
                  <div className="p-2 bg-purple-500/10 rounded-lg">
                    <Folder className="w-4 h-4 text-purple-400" />
                  </div>
                  <div>
                    <div className="font-medium text-white text-sm">{a.name}</div>
                    <div className="text-xs text-gray-500">{isZh ? 'AI代理' : 'AI Agent'}</div>
                  </div>
                </div>

                {/* Prompt */}
                <div className="flex items-center gap-2 min-w-0">
                  <Sparkles className="w-4 h-4 text-purple-400 flex-shrink-0" />
                  <div className="text-sm text-gray-400 truncate">{a.prompt}</div>
                </div>

                {/* URL */}
                <div className="flex items-center gap-2 min-w-0">
                  <Link2 className="w-4 h-4 text-emerald-400 flex-shrink-0" />
                  <div className="text-sm text-gray-500 font-mono truncate">{a.url}</div>
                </div>

                {/* Resources & Status */}
                <div className="flex items-center gap-2 justify-end">
                  <div className="flex items-center gap-1">
                    <span className="inline-flex items-center gap-1 text-xs px-2 py-1 rounded-lg bg-slate-700/50 text-gray-400">
                      <Cpu className="w-3 h-3" />
                      {a.cpu}
                    </span>
                    <span className="inline-flex items-center gap-1 text-xs px-2 py-1 rounded-lg bg-slate-700/50 text-gray-400">
                      <MemoryStick className="w-3 h-3" />
                      {a.mem}
                    </span>
                  </div>
                  <Badge variant="outline" className={`text-xs ${statusColors[a.status]?.bg} ${statusColors[a.status]?.text} ${statusColors[a.status]?.border}`}>
                    <span className={`w-1.5 h-1.5 rounded-full mr-1.5 animate-pulse ${statusColors[a.status]?.dot}`} />
                    {a.status === 'running' ? (isZh ? '运行中' : 'Running') : (isZh ? '已停止' : 'Stopped')}
                  </Badge>
                </div>
              </div>
            </motion.div>
          ))
        ) : (
          flowsDemo.map((f, idx) => (
            <motion.div
              key={idx}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: idx * 0.05 }}
              className="group rounded-xl border border-white/5 bg-slate-800/30 hover:border-blue-500/30 hover:bg-slate-800/50 transition-all p-4"
            >
              <div className="space-y-3">
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 items-center">
                  {/* Name */}
                  <div className="flex items-center gap-3">
                    <div className="p-2 bg-blue-500/10 rounded-lg">
                      <WorkflowIcon className="w-4 h-4 text-blue-400" />
                    </div>
                    <div>
                      <div className="font-medium text-white text-sm">{f.name}</div>
                      <div className="text-xs text-gray-500">{f.type}</div>
                    </div>
                  </div>

                  {/* Type/Trigger */}
                  <div className="text-sm text-gray-400">
                    <span className="text-gray-500">{isZh ? '触发' : 'Trigger'}:</span> {f.trigger}
                    {f.schedule && <span className="ml-2 text-amber-400">({f.schedule})</span>}
                  </div>

                  {/* URL */}
                  <div className="flex items-center gap-2 min-w-0">
                    <Link2 className="w-4 h-4 text-emerald-400 flex-shrink-0" />
                    <div className="text-sm text-gray-500 font-mono truncate">{f.url}</div>
                  </div>

                  {/* Resources & Status */}
                  <div className="flex items-center gap-2 justify-end">
                    <div className="flex items-center gap-1">
                      <span className="inline-flex items-center gap-1 text-xs px-2 py-1 rounded-lg bg-slate-700/50 text-gray-400">
                        <Cpu className="w-3 h-3" />
                        {f.cpu}
                      </span>
                      <span className="inline-flex items-center gap-1 text-xs px-2 py-1 rounded-lg bg-slate-700/50 text-gray-400">
                        <MemoryStick className="w-3 h-3" />
                        {f.mem}
                      </span>
                    </div>
                    <Badge variant="outline" className={`text-xs ${statusColors[f.status]?.bg} ${statusColors[f.status]?.text} ${statusColors[f.status]?.border}`}>
                      <span className={`w-1.5 h-1.5 rounded-full mr-1.5 animate-pulse ${statusColors[f.status]?.dot}`} />
                      {f.status === 'running' ? (isZh ? '运行中' : 'Running') : (isZh ? '已停止' : 'Stopped')}
                    </Badge>
                  </div>
                </div>

                {/* Secondary Info */}
                <div className="text-xs text-gray-500 flex flex-wrap items-center gap-x-4 gap-y-1 pt-2 border-t border-white/5">
                  <span><span className="text-gray-600">{isZh ? '最近运行' : 'Last run'}:</span> {f.lastRun}</span>
                  <span><span className="text-gray-600">{isZh ? '耗时' : 'Duration'}:</span> {f.duration}</span>
                  <span><span className="text-gray-600">{isZh ? '成功率' : 'Success'}:</span> <span className="text-emerald-400">{Math.round(f.successRate * 100)}%</span></span>
                  <span><span className="text-gray-600">{isZh ? '今日运行' : 'Runs today'}:</span> {f.runsToday}</span>
                </div>
              </div>
            </motion.div>
          ))
        )}
      </div>
    </GlassCard>
  );
}

export default ProjectResourceList;
