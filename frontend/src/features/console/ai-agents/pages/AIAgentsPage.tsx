import { useState, useMemo } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Plus,
  Search,
  Filter,
  MoreHorizontal,
  Play,
  Pause,
  Settings,
  Trash2,
  Cpu,
  Activity,
  CheckCircle2,
  XCircle,
  Clock,
  AlertCircle,
  ArrowRight,
  Code2,
  Zap,
  TrendingUp,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { useLanguage } from '@/context/LanguageContext';
import type { AIAgent } from '@/features/console/ai-agents/types';
import { mockAgents } from '@/features/console/ai-agents/mocks/agents';

const TEXT = {
  title: { zh: 'AI 代理管理', en: 'AI Agent Management' },
  subtitle: { zh: '创建、部署和管理您的 AI 代理', en: 'Create, deploy and manage your AI agents' },
  createAgent: { zh: '创建代理', en: 'Create Agent' },
  search: { zh: '搜索代理...', en: 'Search agents...' },
  filter: { zh: '筛选', en: 'Filter' },
  allAgents: { zh: '全部代理', en: 'All Agents' },
  active: { zh: '运行中', en: 'Active' },
  inactive: { zh: '已停止', en: 'Inactive' },
  error: { zh: '异常', en: 'Error' },
  noAgents: { zh: '暂无代理', en: 'No agents found' },
  createFirst: { zh: '创建您的第一个 AI 代理', en: 'Create your first AI agent' },
  details: { zh: '查看详情', en: 'View Details' },
  edit: { zh: '编辑', en: 'Edit' },
  delete: { zh: '删除', en: 'Delete' },
  start: { zh: '启动', en: 'Start' },
  stop: { zh: '停止', en: 'Stop' },
  compile: { zh: '编译', en: 'Compile' },
  deploy: { zh: '部署', en: 'Deploy' },
  confirmDelete: { zh: '确认删除', en: 'Confirm Delete' },
  deleteMessage: { zh: '确定要删除此代理吗？此操作不可撤销。', en: 'Are you sure you want to delete this agent? This action cannot be undone.' },
  cancel: { zh: '取消', en: 'Cancel' },
  confirm: { zh: '确认', en: 'Confirm' },
  runs: { zh: '运行次数', en: 'Runs' },
  successRate: { zh: '成功率', en: 'Success Rate' },
  lastRun: { zh: '最后运行', en: 'Last Run' },
};

const statusConfig = {
  active: { icon: CheckCircle2, color: 'text-emerald-400', bg: 'bg-emerald-500/10', border: 'border-emerald-500/20', label: { zh: '运行中', en: 'Active' } },
  inactive: { icon: Pause, color: 'text-slate-400', bg: 'bg-slate-500/10', border: 'border-slate-500/20', label: { zh: '已停止', en: 'Inactive' } },
  compiling: { icon: Clock, color: 'text-amber-400', bg: 'bg-amber-500/10', border: 'border-amber-500/20', label: { zh: '编译中', en: 'Compiling' } },
  deploying: { icon: Zap, color: 'text-blue-400', bg: 'bg-blue-500/10', border: 'border-blue-500/20', label: { zh: '部署中', en: 'Deploying' } },
  error: { icon: AlertCircle, color: 'text-red-400', bg: 'bg-red-500/10', border: 'border-red-500/20', label: { zh: '异常', en: 'Error' } },
};

const containerVariants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.05 },
  },
};

const itemVariants = {
  hidden: { opacity: 0, y: 20 },
  visible: { opacity: 1, y: 0 },
};

export default function AIAgentsPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [agents, setAgents] = useState<AIAgent[]>(mockAgents);
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [agentToDelete, setAgentToDelete] = useState<AIAgent | null>(null);

  const filteredAgents = useMemo(() => {
    return agents.filter((agent) => {
      const matchesSearch = agent.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        agent.description.toLowerCase().includes(searchQuery.toLowerCase());
      const matchesStatus = statusFilter === 'all' || agent.status === statusFilter;
      return matchesSearch && matchesStatus;
    });
  }, [agents, searchQuery, statusFilter]);

  const stats = useMemo(() => ({
    total: agents.length,
    active: agents.filter((a) => a.status === 'active').length,
    inactive: agents.filter((a) => a.status === 'inactive').length,
    error: agents.filter((a) => a.status === 'error').length,
  }), [agents]);

  const handleDelete = (agent: AIAgent) => {
    setAgentToDelete(agent);
    setDeleteDialogOpen(true);
  };

  const confirmDelete = () => {
    if (agentToDelete) {
      setAgents(agents.filter((a) => a.id !== agentToDelete.id));
      setDeleteDialogOpen(false);
      setAgentToDelete(null);
    }
  };

  const toggleAgentStatus = (agent: AIAgent) => {
    const newStatus = agent.status === 'active' ? 'inactive' : 'active';
    setAgents(agents.map((a) =>
      a.id === agent.id ? { ...a, status: newStatus } : a
    ));
  };

  const getTimeAgo = (date: string | undefined) => {
    if (!date) return isZh ? '从未' : 'Never';
    const now = new Date();
    const past = new Date(date);
    const diff = now.getTime() - past.getTime();
    const hours = Math.floor(diff / (1000 * 60 * 60));
    if (hours < 1) return isZh ? '刚刚' : 'Just now';
    if (hours < 24) return isZh ? `${hours}小时前` : `${hours}h ago`;
    const days = Math.floor(hours / 24);
    return isZh ? `${days}天前` : `${days}d ago`;
  };

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      {/* Header */}
      <div className="mb-8">
        <motion.div
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          className="flex items-center justify-between"
        >
          <div>
            <h1 className="text-3xl font-bold text-white mb-2">
              {isZh ? TEXT.title.zh : TEXT.title.en}
            </h1>
            <p className="text-gray-400">
              {isZh ? TEXT.subtitle.zh : TEXT.subtitle.en}
            </p>
          </div>
          <Button
            onClick={() => navigation.push('/console/ai-agents/create')}
            className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:opacity-90 text-white"
          >
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? TEXT.createAgent.zh : TEXT.createAgent.en}
          </Button>
        </motion.div>

        {/* Stats Cards */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
          className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-6"
        >
          {[
            { label: { zh: '总代理数', en: 'Total Agents' }, value: stats.total, icon: Cpu, color: 'from-blue-500 to-cyan-500' },
            { label: { zh: '运行中', en: 'Active' }, value: stats.active, icon: Play, color: 'from-emerald-500 to-teal-500' },
            { label: { zh: '已停止', en: 'Inactive' }, value: stats.inactive, icon: Pause, color: 'from-slate-500 to-gray-500' },
            { label: { zh: '异常', en: 'Error' }, value: stats.error, icon: AlertCircle, color: 'from-red-500 to-pink-500' },
          ].map((stat, index) => (
            <Card
              key={index}
              className="bg-slate-900/50 backdrop-blur-xl border-white/10"
            >
              <CardContent className="p-4 flex items-center gap-4">
                <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${stat.color} flex items-center justify-center`}>
                  <stat.icon className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-sm text-gray-400">{isZh ? stat.label.zh : stat.label.en}</p>
                  <p className="text-2xl font-bold text-white">{stat.value}</p>
                </div>
              </CardContent>
            </Card>
          ))}
        </motion.div>
      </div>

      {/* Filters */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ delay: 0.2 }}
        className="flex flex-col sm:flex-row gap-4 mb-6"
      >
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          <Input
            placeholder={isZh ? TEXT.search.zh : TEXT.search.en}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10 bg-slate-900/50 backdrop-blur-xl border-white/10 text-white placeholder:text-gray-500"
          />
        </div>
        <div className="flex gap-2">
          {[
            { key: 'all', label: TEXT.allAgents },
            { key: 'active', label: TEXT.active },
            { key: 'inactive', label: TEXT.inactive },
            { key: 'error', label: TEXT.error },
          ].map((filter) => (
            <Button
              key={filter.key}
              variant={statusFilter === filter.key ? 'default' : 'outline'}
              size="sm"
              onClick={() => setStatusFilter(filter.key)}
              className={statusFilter === filter.key
                ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0'
                : 'bg-slate-900/50 border-white/10 text-gray-400 hover:text-white hover:bg-white/5'
              }
            >
              {isZh ? filter.label.zh : filter.label.en}
            </Button>
          ))}
        </div>
      </motion.div>

      {/* Agents Grid */}
      <AnimatePresence mode="wait">
        {filteredAgents.length === 0 ? (
          <motion.div
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            className="flex flex-col items-center justify-center py-20"
          >
            <div className="w-20 h-20 rounded-full bg-slate-800 flex items-center justify-center mb-4">
              <Cpu className="w-10 h-10 text-gray-500" />
            </div>
            <h3 className="text-xl font-semibold text-white mb-2">
              {isZh ? TEXT.noAgents.zh : TEXT.noAgents.en}
            </h3>
            <p className="text-gray-400 mb-6">
              {isZh ? TEXT.createFirst.zh : TEXT.createFirst.en}
            </p>
            <Button
              onClick={() => navigation.push('/console/ai-agents/create')}
              className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? TEXT.createAgent.zh : TEXT.createAgent.en}
            </Button>
          </motion.div>
        ) : (
          <motion.div
            variants={containerVariants}
            initial="hidden"
            animate="visible"
            className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4"
          >
            {filteredAgents.map((agent) => {
              const status = statusConfig[agent.status];
              return (
                <motion.div
                  key={agent.id}
                  variants={itemVariants}
                  layout
                >
                  <Card className="group bg-slate-900/50 backdrop-blur-xl border-white/10 hover:border-white/20 transition-all duration-300 cursor-pointer"
                    onClick={() => navigation.push(`/console/ai-agents/${agent.id}`)}
                  >
                    <CardContent className="p-5">
                      {/* Header */}
                      <div className="flex items-start justify-between mb-4">
                        <div className="flex items-center gap-3">
                          <div className={`w-10 h-10 rounded-xl ${status.bg} border ${status.border} flex items-center justify-center`}>
                            <status.icon className={`w-5 h-5 ${status.color}`} />
                          </div>
                          <div>
                            <h3 className="font-semibold text-white group-hover:text-blue-400 transition-colors">
                              {agent.name}
                            </h3>
                            <p className="text-xs text-gray-500">v{agent.version}</p>
                          </div>
                        </div>
                        <div className="flex items-center gap-1">
                          <Badge variant="outline" className={`${status.color} ${status.bg} ${status.border} text-xs`}>
                            {isZh ? status.label.zh : status.label.en}
                          </Badge>
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
                              <Button variant="ghost" size="icon" className="h-8 w-8 text-gray-400 hover:text-white">
                                <MoreHorizontal className="w-4 h-4" />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent className="bg-slate-900 border-white/10">
                              <DropdownMenuItem
                                className="text-gray-300 focus:bg-white/10 focus:text-white"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  navigation.push(`/console/ai-agents/${agent.id}`);
                                }}
                              >
                                <ArrowRight className="w-4 h-4 mr-2" />
                                {isZh ? TEXT.details.zh : TEXT.details.en}
                              </DropdownMenuItem>
                              <DropdownMenuItem
                                className="text-gray-300 focus:bg-white/10 focus:text-white"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  navigation.push(`/console/ai-agents/${agent.id}/edit`);
                                }}
                              >
                                <Settings className="w-4 h-4 mr-2" />
                                {isZh ? TEXT.edit.zh : TEXT.edit.en}
                              </DropdownMenuItem>
                              <DropdownMenuItem
                                className="text-gray-300 focus:bg-white/10 focus:text-white"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  toggleAgentStatus(agent);
                                }}
                              >
                                {agent.status === 'active' ? (
                                  <>
                                    <Pause className="w-4 h-4 mr-2" />
                                    {isZh ? TEXT.stop.zh : TEXT.stop.en}
                                  </>
                                ) : (
                                  <>
                                    <Play className="w-4 h-4 mr-2" />
                                    {isZh ? TEXT.start.zh : TEXT.start.en}
                                  </>
                                )}
                              </DropdownMenuItem>
                              <DropdownMenuSeparator className="bg-white/10" />
                              <DropdownMenuItem
                                className="text-red-400 focus:bg-red-500/10 focus:text-red-400"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  handleDelete(agent);
                                }}
                              >
                                <Trash2 className="w-4 h-4 mr-2" />
                                {isZh ? TEXT.delete.zh : TEXT.delete.en}
                              </DropdownMenuItem>
                            </DropdownMenuContent>
                          </DropdownMenu>
                        </div>
                      </div>

                      {/* Description */}
                      <p className="text-sm text-gray-400 mb-4 line-clamp-2">
                        {agent.description}
                      </p>

                      {/* Capabilities */}
                      <div className="flex flex-wrap gap-1 mb-4">
                        {agent.capabilities.slice(0, 3).map((cap) => (
                          <Badge
                            key={cap}
                            variant="outline"
                            className="bg-blue-500/5 border-blue-500/20 text-blue-400 text-xs"
                          >
                            {cap}
                          </Badge>
                        ))}
                        {agent.capabilities.length > 3 && (
                          <Badge variant="outline" className="bg-slate-700/50 text-gray-400 text-xs">
                            +{agent.capabilities.length - 3}
                          </Badge>
                        )}
                      </div>

                      {/* Stats */}
                      <div className="grid grid-cols-3 gap-2 pt-4 border-t border-white/5">
                        <div className="text-center">
                          <div className="flex items-center justify-center gap-1 text-gray-400 text-xs mb-1">
                            <Activity className="w-3 h-3" />
                            {isZh ? TEXT.runs.zh : TEXT.runs.en}
                          </div>
                          <p className="text-sm font-semibold text-white">{agent.runCount.toLocaleString()}</p>
                        </div>
                        <div className="text-center">
                          <div className="flex items-center justify-center gap-1 text-gray-400 text-xs mb-1">
                            <TrendingUp className="w-3 h-3" />
                            {isZh ? TEXT.successRate.zh : TEXT.successRate.en}
                          </div>
                          <p className="text-sm font-semibold text-emerald-400">{agent.successRate}%</p>
                        </div>
                        <div className="text-center">
                          <div className="flex items-center justify-center gap-1 text-gray-400 text-xs mb-1">
                            <Clock className="w-3 h-3" />
                            {isZh ? TEXT.lastRun.zh : TEXT.lastRun.en}
                          </div>
                          <p className="text-sm font-semibold text-white">{getTimeAgo(agent.lastRunAt)}</p>
                        </div>
                      </div>

                      {/* Quick Actions */}
                      <div className="flex gap-2 mt-4 pt-4 border-t border-white/5">
                        <Button
                          variant="outline"
                          size="sm"
                          className="flex-1 bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5 hover:text-white"
                          onClick={(e) => {
                            e.stopPropagation();
                            navigation.push(`/console/ai-agents/${agent.id}/compile`);
                          }}
                        >
                          <Code2 className="w-4 h-4 mr-2" />
                          {isZh ? TEXT.compile.zh : TEXT.compile.en}
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          className="flex-1 bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5 hover:text-white"
                          onClick={(e) => {
                            e.stopPropagation();
                            // Deploy action
                          }}
                        >
                          <Zap className="w-4 h-4 mr-2" />
                          {isZh ? TEXT.deploy.zh : TEXT.deploy.en}
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                </motion.div>
              );
            })}
          </motion.div>
        )}
      </AnimatePresence>

      {/* Delete Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? TEXT.confirmDelete.zh : TEXT.confirmDelete.en}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? TEXT.deleteMessage.zh : TEXT.deleteMessage.en}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setDeleteDialogOpen(false)}
              className="bg-slate-800 border-white/10 text-gray-300 hover:bg-white/5"
            >
              {isZh ? TEXT.cancel.zh : TEXT.cancel.en}
            </Button>
            <Button
              onClick={confirmDelete}
              className="bg-red-500 hover:bg-red-600 text-white"
            >
              {isZh ? TEXT.confirm.zh : TEXT.confirm.en}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
