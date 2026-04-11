import { Wallet, Users, UserPlus } from 'lucide-react';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface ProjectInvestorsCardProps {
  data?: any;
}

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-emerald-500/5 via-green-500/5 to-teal-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function ProjectInvestorsCard({ data }: ProjectInvestorsCardProps) {
  const { isZh } = useLanguage();

  const investors = data?.investors || [];

  return (
    <GlassCard className="h-[28rem] flex flex-col">
      {/* Header */}
      <div className="p-5 border-b border-white/10 bg-gradient-to-r from-emerald-500/10 via-green-500/10 to-teal-500/10">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2.5 bg-gradient-to-br from-emerald-500 to-green-600 rounded-xl shadow-lg">
              <Wallet className="w-5 h-5 text-white" />
            </div>
            <div>
              <h3 className="font-semibold text-white">{isZh ? '投资人名单' : 'Investors'}</h3>
              <p className="text-xs text-gray-500">{isZh ? '项目投资人和支持者' : 'Project investors and supporters'}</p>
            </div>
          </div>
          <Badge variant="outline" className="text-sm px-3 py-1 bg-emerald-500/10 text-emerald-400 border-emerald-500/30">
            {investors.length}
          </Badge>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 p-4 overflow-hidden">
        {investors.length > 0 ? (
          <div className="space-y-2 max-h-full overflow-y-auto scrollbar-thin scrollbar-thumb-emerald-500/30 scrollbar-track-transparent pr-1">
            {investors.map((investor: any, index: number) => (
              <motion.div
                key={index}
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: index * 0.05 }}
                className="group flex items-center gap-3 p-3 rounded-xl bg-slate-800/50 border border-white/5 hover:border-emerald-500/30 hover:bg-slate-800/80 transition-all cursor-pointer"
              >
                <div className="relative">
                  <div className="w-10 h-10 bg-gradient-to-br from-emerald-500 via-green-500 to-teal-500 rounded-xl flex items-center justify-center text-white font-bold text-sm shadow-lg">
                    {investor.name?.charAt(0) || 'I'}
                  </div>
                  <div className="absolute -bottom-0.5 -right-0.5 w-3 h-3 bg-amber-400 rounded-full border-2 border-slate-900 flex items-center justify-center">
                    <span className="text-[8px] text-slate-900 font-bold">$</span>
                  </div>
                </div>
                <div className="flex-1 min-w-0">
                  <div className="font-medium text-white text-sm truncate">
                    {investor.name || `Investor ${index + 1}`}
                  </div>
                  <Badge variant="outline" className="text-xs px-2 py-0.5 bg-emerald-500/10 text-emerald-400 border-emerald-500/30">
                    {investor.type || (isZh ? '个人投资者' : 'Individual')}
                  </Badge>
                </div>
                <div className="opacity-0 group-hover:opacity-100 transition-opacity">
                  <div className="w-2 h-2 bg-emerald-400 rounded-full animate-pulse" />
                </div>
              </motion.div>
            ))}
          </div>
        ) : (
          <div className="h-full flex flex-col items-center justify-center text-center">
            <div className="w-20 h-20 mb-4 bg-gradient-to-br from-emerald-500/20 to-green-500/20 rounded-2xl flex items-center justify-center border border-emerald-500/20">
              <Wallet className="w-10 h-10 text-emerald-400" />
            </div>
            <p className="text-base font-medium text-gray-300 mb-1">{isZh ? '暂无投资人' : 'No investors yet'}</p>
            <p className="text-sm text-gray-500 mb-4">{isZh ? '等待投资人加入项目投资' : 'Waiting for investors to join'}</p>
            <Button size="sm" variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
              <UserPlus className="w-4 h-4 mr-2" />
              {isZh ? '邀请投资人' : 'Invite Investors'}
            </Button>
          </div>
        )}
      </div>
    </GlassCard>
  );
}

export default ProjectInvestorsCard;
