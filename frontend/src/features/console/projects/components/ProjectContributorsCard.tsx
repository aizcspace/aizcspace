import { Users, UserPlus } from 'lucide-react';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface ProjectContributorsCardProps {
  data?: any;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-indigo-500/5 to-purple-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function ProjectContributorsCard({ data }: ProjectContributorsCardProps) {
  const { isZh } = useLanguage();

  const contributors = data?.contributors || [];

  return (
    <GlassCard className="h-[28rem] flex flex-col">
      {/* Header */}
      <div className="p-5 border-b border-white/10 bg-gradient-to-r from-blue-500/10 via-indigo-500/10 to-purple-500/10">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2.5 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-xl shadow-lg">
              <Users className="w-5 h-5 text-white" />
            </div>
            <div>
              <h3 className="font-semibold text-white">{isZh ? '项目参与者' : 'Contributors'}</h3>
              <p className="text-xs text-gray-500">{isZh ? '开发团队和协作者' : 'Development team and collaborators'}</p>
            </div>
          </div>
          <Badge variant="outline" className="text-sm px-3 py-1 bg-blue-500/10 text-blue-400 border-blue-500/30">
            {contributors.length}
          </Badge>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 p-4 overflow-hidden">
        {contributors.length > 0 ? (
          <div className="space-y-2 max-h-full overflow-y-auto scrollbar-thin scrollbar-thumb-blue-500/30 scrollbar-track-transparent pr-1">
            {contributors.map((contributor: any, index: number) => (
              <motion.div
                key={index}
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: index * 0.05 }}
                className="group flex items-center gap-3 p-3 rounded-xl bg-slate-800/50 border border-white/5 hover:border-blue-500/30 hover:bg-slate-800/80 transition-all cursor-pointer"
              >
                <div className="relative">
                  <div className="w-10 h-10 bg-gradient-to-br from-blue-500 via-indigo-500 to-purple-500 rounded-xl flex items-center justify-center text-white font-bold text-sm shadow-lg">
                    {contributor.name?.charAt(0) || contributor.username?.charAt(0) || 'U'}
                  </div>
                  <div className="absolute -bottom-0.5 -right-0.5 w-3 h-3 bg-emerald-400 rounded-full border-2 border-slate-900" />
                </div>
                <div className="flex-1 min-w-0">
                  <div className="font-medium text-white text-sm truncate">
                    {contributor.name || contributor.username || `Contributor ${index + 1}`}
                  </div>
                  <Badge variant="outline" className="text-xs px-2 py-0.5 bg-blue-500/10 text-blue-400 border-blue-500/30">
                    {contributor.role || (isZh ? '开发者' : 'Developer')}
                  </Badge>
                </div>
                <div className="opacity-0 group-hover:opacity-100 transition-opacity">
                  <div className="w-2 h-2 bg-blue-400 rounded-full animate-pulse" />
                </div>
              </motion.div>
            ))}
          </div>
        ) : (
          <div className="h-full flex flex-col items-center justify-center text-center">
            <div className="w-20 h-20 mb-4 bg-gradient-to-br from-blue-500/20 to-indigo-500/20 rounded-2xl flex items-center justify-center border border-blue-500/20">
              <Users className="w-10 h-10 text-blue-400" />
            </div>
            <p className="text-base font-medium text-gray-300 mb-1">{isZh ? '暂无参与者' : 'No contributors yet'}</p>
            <p className="text-sm text-gray-500 mb-4">{isZh ? '等待项目参与者加入开发团队' : 'Waiting for contributors to join'}</p>
            <Button size="sm" variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
              <UserPlus className="w-4 h-4 mr-2" />
              {isZh ? '邀请参与者' : 'Invite Contributors'}
            </Button>
          </div>
        )}
      </div>
    </GlassCard>
  );
}

export default ProjectContributorsCard;
