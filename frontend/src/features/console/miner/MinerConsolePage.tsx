import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '../../../context/LanguageContext';
import { useAuthStore } from '../../../stores/authStore';
import { MinerLayout } from './components/MinerLayout';
import { MinerDashboard } from './components/MinerDashboard';
import { motion } from 'framer-motion';
import { Pickaxe, ArrowRight } from 'lucide-react';

// 玻璃态卡片组件
const GlassCard = ({ children, className = '' }: { children: React.ReactNode; className?: string }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
    <div className="relative z-10">{children}</div>
  </div>
);

export default function MinerConsolePage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { user } = useAuthStore();

  if (!user) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center p-4">
        <motion.div
          initial={{ opacity: 0, scale: 0.9 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ duration: 0.5 }}
        >
          <GlassCard className="p-12 text-center max-w-md">
            <div className="w-20 h-20 mx-auto mb-6 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25">
              <Pickaxe className="w-10 h-10 text-white" />
            </div>
            <h2 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent mb-3">
              {isZh ? '访问受限' : 'Access Restricted'}
            </h2>
            <p className="text-gray-400 mb-8">
              {isZh ? '请先登录以访问矿工控制台' : 'Please login to access the miner console'}
            </p>
            <motion.button
              onClick={() => navigation.replace('/login')}
              className="inline-flex items-center gap-2 px-8 py-3 rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white font-semibold shadow-lg shadow-purple-500/25 hover:shadow-xl transition-all"
              whileHover={{ scale: 1.02 }}
              whileTap={{ scale: 0.98 }}
            >
              {isZh ? '去登录' : 'Login'}
              <ArrowRight className="w-4 h-4" />
            </motion.button>
          </GlassCard>
        </motion.div>
      </div>
    );
  }

  return (
    <MinerLayout>
      <MinerDashboard />
    </MinerLayout>
  );
}
