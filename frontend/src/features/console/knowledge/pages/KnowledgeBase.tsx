import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Search,
  Plus,
  Folder,
  FileText,
  MoreVertical,
  Trash2,
  Edit,
  Share2,
  Database,
  Brain,
  Layers,
  Clock,
  ChevronRight,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Progress } from '@/components/ui/progress';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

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

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface KnowledgeBase {
  id: string;
  name: string;
  description: string;
  documentCount: number;
  size: number;
  lastUpdated: string;
  type: 'personal' | 'shared' | 'ai';
  status: 'active' | 'processing' | 'error';
}

interface KnowledgeBaseProps {
  bases?: KnowledgeBase[];
}

export function KnowledgeBase({
  bases = [
    { id: '1', name: '个人知识库', description: '我的个人文档和学习资料', documentCount: 45, size: 250, lastUpdated: '2026-03-30', type: 'personal', status: 'active' },
    { id: '2', name: '项目文档', description: '团队项目相关文档', documentCount: 128, size: 850, lastUpdated: '2026-03-29', type: 'shared', status: 'active' },
    { id: '3', name: 'AI训练数据', description: '用于模型训练的标注数据', documentCount: 5000, size: 2500, lastUpdated: '2026-03-28', type: 'ai', status: 'processing' },
    { id: '4', name: '技术文档', description: '技术规范和API文档', documentCount: 32, size: 120, lastUpdated: '2026-03-27', type: 'shared', status: 'active' },
    { id: '5', name: '市场研究', description: '市场调研和竞品分析', documentCount: 18, size: 180, lastUpdated: '2026-03-25', type: 'personal', status: 'error' },
  ],
}: KnowledgeBaseProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);

  const filteredBases = bases.filter((base) =>
    base.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    base.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const totalDocuments = bases.reduce((sum, b) => sum + b.documentCount, 0);
  const totalSize = bases.reduce((sum, b) => sum + b.size, 0);

  const getTypeIcon = (type: KnowledgeBase['type']) => {
    switch (type) {
      case 'personal':
        return FileText;
      case 'shared':
        return Share2;
      case 'ai':
        return Brain;
      default:
        return Database;
    }
  };

  const getTypeColor = (type: KnowledgeBase['type']) => {
    switch (type) {
      case 'personal':
        return 'from-blue-500 to-cyan-500';
      case 'shared':
        return 'from-purple-500 to-pink-500';
      case 'ai':
        return 'from-emerald-500 to-teal-500';
      default:
        return 'from-slate-500 to-slate-600';
    }
  };

  const getStatusColor = (status: KnowledgeBase['status']) => {
    switch (status) {
      case 'active':
        return 'bg-emerald-500/10 text-emerald-400';
      case 'processing':
        return 'bg-amber-500/10 text-amber-400';
      case 'error':
        return 'bg-red-500/10 text-red-400';
      default:
        return 'bg-slate-500/10 text-slate-400';
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '知识库管理' : 'Knowledge Base'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '管理您的知识库和文档' : 'Manage your knowledge bases and documents'}
            </p>
          </div>
          <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
            <DialogTrigger asChild>
              <Button className="bg-gradient-to-r from-blue-500 to-purple-500">
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '创建知识库' : 'Create Knowledge Base'}
              </Button>
            </DialogTrigger>
            <DialogContent className="bg-slate-900 border-slate-700">
              <DialogHeader>
                <DialogTitle className="text-white">
                  {isZh ? '创建新知识库' : 'Create New Knowledge Base'}
                </DialogTitle>
              </DialogHeader>
              <div className="space-y-4 mt-4">
                <div className="space-y-2">
                  <label className="text-slate-300 text-sm">{isZh ? '名称' : 'Name'}</label>
                  <Input
                    placeholder={isZh ? '输入知识库名称' : 'Enter knowledge base name'}
                    className="bg-slate-800/50 border-slate-700 text-white"
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-slate-300 text-sm">{isZh ? '描述' : 'Description'}</label>
                  <Input
                    placeholder={isZh ? '输入描述' : 'Enter description'}
                    className="bg-slate-800/50 border-slate-700 text-white"
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-slate-300 text-sm">{isZh ? '类型' : 'Type'}</label>
                  <div className="grid grid-cols-3 gap-2">
                    {[
                      { type: 'personal', icon: FileText, label: isZh ? '个人' : 'Personal' },
                      { type: 'shared', icon: Share2, label: isZh ? '共享' : 'Shared' },
                      { type: 'ai', icon: Brain, label: isZh ? 'AI' : 'AI' },
                    ].map((item) => (
                      <Button
                        key={item.type}
                        variant="outline"
                        className="flex flex-col items-center gap-2 h-auto py-4 border-slate-700 hover:bg-slate-800"
                      >
                        <item.icon className="w-5 h-5" />
                        <span className="text-xs">{item.label}</span>
                      </Button>
                    ))}
                  </div>
                </div>
                <Button
                  className="w-full bg-gradient-to-r from-blue-500 to-purple-500"
                  onClick={() => setIsCreateDialogOpen(false)}
                >
                  {isZh ? '创建' : 'Create'}
                </Button>
              </div>
            </DialogContent>
          </Dialog>
        </div>
      </FadeIn>

      {/* Stats */}
      <FadeIn delay={0.1}>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          {[
            {
              label: isZh ? '知识库数量' : 'Knowledge Bases',
              value: String(bases.length),
              icon: Database,
              color: 'from-blue-500 to-cyan-500',
            },
            {
              label: isZh ? '文档总数' : 'Total Documents',
              value: String(totalDocuments),
              icon: FileText,
              color: 'from-purple-500 to-pink-500',
            },
            {
              label: isZh ? '存储空间' : 'Storage Used',
              value: `${totalSize} MB`,
              icon: Layers,
              color: 'from-emerald-500 to-teal-500',
            },
          ].map((stat) => (
            <GlassCard key={stat.label} className="p-4">
              <div className="flex items-center gap-3">
                <div className={cn(
                  'w-10 h-10 rounded-lg bg-gradient-to-br flex items-center justify-center',
                  stat.color
                )}>
                  <stat.icon className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-slate-400 text-sm">{stat.label}</p>
                  <p className="text-white font-semibold text-lg">{stat.value}</p>
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>

      {/* Search */}
      <FadeIn delay={0.2}>
        <div className="relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
          <Input
            placeholder={isZh ? '搜索知识库...' : 'Search knowledge bases...'}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10 bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500"
          />
        </div>
      </FadeIn>

      {/* Knowledge Base List */}
      <FadeIn delay={0.3}>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {filteredBases.map((base, index) => {
            const Icon = getTypeIcon(base.type);
            return (
              <GlassCard key={base.id} className="p-5 cursor-pointer">
                <div className="flex items-start justify-between mb-4">
                  <div className={cn(
                    'w-12 h-12 rounded-xl bg-gradient-to-br flex items-center justify-center',
                    getTypeColor(base.type)
                  )}>
                    <Icon className="w-6 h-6 text-white" />
                  </div>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="sm" className="text-slate-400">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent className="bg-slate-800 border-slate-700">
                      <DropdownMenuItem className="text-slate-300 hover:text-white">
                        <Edit className="w-4 h-4 mr-2" />
                        {isZh ? '编辑' : 'Edit'}
                      </DropdownMenuItem>
                      <DropdownMenuItem className="text-slate-300 hover:text-white">
                        <Share2 className="w-4 h-4 mr-2" />
                        {isZh ? '分享' : 'Share'}
                      </DropdownMenuItem>
                      <DropdownMenuItem className="text-red-400 hover:text-red-300">
                        <Trash2 className="w-4 h-4 mr-2" />
                        {isZh ? '删除' : 'Delete'}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>

                <h3 className="text-white font-semibold text-lg">{base.name}</h3>
                <p className="text-slate-400 text-sm mt-1">{base.description}</p>

                <div className="flex items-center gap-4 mt-4">
                  <div className="flex items-center gap-1 text-slate-400 text-sm">
                    <FileText className="w-4 h-4" />
                    <span>{base.documentCount}</span>
                  </div>
                  <div className="flex items-center gap-1 text-slate-400 text-sm">
                    <Database className="w-4 h-4" />
                    <span>{base.size} MB</span>
                  </div>
                </div>

                <div className="flex items-center justify-between mt-4 pt-4 border-t border-slate-700/50">
                  <div className="flex items-center gap-1 text-slate-400 text-xs">
                    <Clock className="w-3 h-3" />
                    <span>{base.lastUpdated}</span>
                  </div>
                  <Badge variant="secondary" className={getStatusColor(base.status)}>
                    {base.status === 'active'
                      ? (isZh ? '活跃' : 'Active')
                      : base.status === 'processing'
                      ? (isZh ? '处理中' : 'Processing')
                      : (isZh ? '错误' : 'Error')}
                  </Badge>
                </div>
              </GlassCard>
            );
          })}
        </div>
      </FadeIn>
    </div>
  );
}

export default KnowledgeBase;
