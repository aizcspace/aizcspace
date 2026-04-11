import { MessageSquare, Users, Clock, ArrowRight, Plus, Settings, Sparkles } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface ProjectForumCardProps {
  projectId: string;
  projectName: string;
  hasForum: boolean;
  forumStats?: {
    topics: number;
    replies: number;
    views: number;
    lastActivity: string;
  };
  onCreateForum?: (projectId: string) => void;
  onEnterForum: (projectId: string) => void;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-purple-500/5 via-violet-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function ProjectForumCard({
  projectId,
  projectName,
  hasForum,
  forumStats,
  onCreateForum,
  onEnterForum
}: ProjectForumCardProps) {
  const { isZh } = useLanguage();

  if (!hasForum) {
    return (
      <div className="w-full max-w-sm text-center p-6">
        <motion.div
          initial={{ scale: 0.8, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          transition={{ duration: 0.3 }}
          className="w-20 h-20 mx-auto mb-6 bg-gradient-to-br from-purple-500/20 to-violet-500/20 rounded-2xl flex items-center justify-center border border-purple-500/20"
        >
          <MessageSquare className="w-10 h-10 text-purple-400" />
        </motion.div>
        <h3 className="text-lg font-semibold text-white mb-2">
          {isZh ? '项目论坛' : 'Project Forum'}
        </h3>
        <p className="text-sm text-gray-500 mb-6">
          {isZh ? `为"${projectName}"创建专属讨论空间` : `Create a dedicated discussion space for "${projectName}"`}
        </p>
        <Button
          onClick={() => onCreateForum?.(projectId)}
          className="rounded-xl bg-gradient-to-r from-purple-500 via-violet-500 to-pink-500 hover:from-purple-600 hover:via-violet-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
        >
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '创建论坛' : 'Create Forum'}
        </Button>
      </div>
    );
  }

  return (
    <GlassCard className="w-full p-5">
      <div className="flex items-center justify-between mb-6">
        <div className="flex items-center gap-3">
          <div className="p-2 bg-gradient-to-br from-purple-500 to-violet-600 rounded-lg">
            <MessageSquare className="w-5 h-5 text-white" />
          </div>
          <div>
            <h3 className="font-semibold text-white">{isZh ? '项目论坛' : 'Project Forum'}</h3>
            <p className="text-xs text-gray-500">{projectName}</p>
          </div>
        </div>
        <Button variant="ghost" size="sm" className="rounded-lg text-gray-400 hover:text-white hover:bg-white/10">
          <Settings className="w-4 h-4" />
        </Button>
      </div>

      <div className="space-y-4">
        {/* Stats */}
        <div className="grid grid-cols-3 gap-3">
          <div className="text-center p-3 rounded-xl bg-purple-500/10 border border-purple-500/20">
            <div className="text-2xl font-bold text-white">{forumStats?.topics || 0}</div>
            <div className="text-xs text-gray-500">{isZh ? '话题' : 'Topics'}</div>
          </div>
          <div className="text-center p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/20">
            <div className="text-2xl font-bold text-white">{forumStats?.replies || 0}</div>
            <div className="text-xs text-gray-500">{isZh ? '回复' : 'Replies'}</div>
          </div>
          <div className="text-center p-3 rounded-xl bg-blue-500/10 border border-blue-500/20">
            <div className="text-2xl font-bold text-white">{forumStats?.views || 0}</div>
            <div className="text-xs text-gray-500">{isZh ? '浏览' : 'Views'}</div>
          </div>
        </div>

        {/* Last Activity */}
        <div className="flex items-center text-sm text-gray-400 p-3 rounded-xl bg-slate-800/50 border border-white/5">
          <Clock className="w-4 h-4 mr-2 text-purple-400" />
          <span>{isZh ? '最后活跃' : 'Last activity'}: {forumStats?.lastActivity || '刚刚'}</span>
        </div>

        {/* Actions */}
        <div className="flex gap-2">
          <Button
            className="flex-1 rounded-xl bg-gradient-to-r from-purple-500 via-violet-500 to-pink-500 hover:from-purple-600 hover:via-violet-600 hover:to-pink-600 text-white"
            onClick={() => onEnterForum(projectId)}
          >
            <ArrowRight className="w-4 h-4 mr-2" />
            {isZh ? '进入论坛' : 'Enter Forum'}
          </Button>
          <Button variant="outline" size="sm" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <Users className="w-4 h-4" />
          </Button>
        </div>
      </div>
    </GlassCard>
  );
}

export default ProjectForumCard;
