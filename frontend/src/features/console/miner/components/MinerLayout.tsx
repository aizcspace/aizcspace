import { ReactNode } from 'react';
import { NavLink, useLocation } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  LayoutDashboard,
  Settings,
  Key,
  Server,
  Activity,
  DollarSign,
  TrendingUp,
  Award,
  ArrowLeft,
  User,
  BarChart3,
  FileText,
  FileCode,
  Trophy,
  Zap,
  Clock,
  Cpu,
  Pickaxe,
  Globe,
  CreditCard,
  Brain,
} from 'lucide-react';
import { useAuthStore } from '../../../../stores/authStore';
import { useLanguage } from '../../../../context/LanguageContext';

interface MinerLayoutProps {
  children: ReactNode;
}

interface NavItem {
  path: string;
  label: string;
  labelEn: string;
  icon: ReactNode;
  color: string;
}

// 玻璃态卡片组件
const GlassCard = ({ children, className = '' }: { children: ReactNode; className?: string }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function MinerLayout({ children }: MinerLayoutProps) {
  const navigation = useNavigationAdapter();
  const location = useLocation();
  const { user } = useAuthStore();
  const { isZh } = useLanguage();

  // 动态生成导航项
  const navItems: NavItem[] = [
    {
      path: '/console/miner',
      label: '仪表板',
      labelEn: 'Dashboard',
      icon: <LayoutDashboard className="w-5 h-5" />,
      color: 'from-blue-500 to-cyan-500'
    },
    {
      path: '/console/miner-accounts',
      label: '账号管理',
      labelEn: 'Accounts',
      icon: <Key className="w-5 h-5" />,
      color: 'from-emerald-500 to-teal-500'
    },
    {
      path: '/console/miner-models',
      label: '模型支持',
      labelEn: 'Models',
      icon: <Brain className="w-5 h-5" />,
      color: 'from-violet-500 to-purple-500'
    },
    {
      path: '/console/miner-vms',
      label: 'VM 管理',
      labelEn: 'VMs',
      icon: <Server className="w-5 h-5" />,
      color: 'from-purple-500 to-pink-500'
    },
    {
      path: '/console/miner-proxies',
      label: '代理管理',
      labelEn: 'Proxies',
      icon: <Globe className="w-5 h-5" />,
      color: 'from-indigo-500 to-purple-500'
    },
    {
      path: '/console/miner-earnings',
      label: 'AIT 收益',
      labelEn: 'Earnings',
      icon: <DollarSign className="w-5 h-5" />,
      color: 'from-green-500 to-emerald-500'
    },
    {
      path: '/console/miner-gateway',
      label: '网关统计',
      labelEn: 'Gateway',
      icon: <Activity className="w-5 h-5" />,
      color: 'from-cyan-500 to-blue-500'
    },
    {
      path: '/console/miner-subscription',
      label: '订阅管理',
      labelEn: 'Subscription',
      icon: <CreditCard className="w-5 h-5" />,
      color: 'from-amber-500 to-orange-500'
    },
    {
      path: '/console/miner-logs',
      label: '日志查看',
      labelEn: 'Logs',
      icon: <FileText className="w-5 h-5" />,
      color: 'from-slate-500 to-gray-500'
    },
    {
      path: `/console/miner-reputation/${user?.id || 'default'}`,
      label: '信誉分',
      labelEn: 'Reputation',
      icon: <Award className="w-5 h-5" />,
      color: 'from-yellow-500 to-amber-500'
    },
    {
      path: '/console/miner-leaderboard',
      label: '排行榜',
      labelEn: 'Leaderboard',
      icon: <Trophy className="w-5 h-5" />,
      color: 'from-rose-500 to-pink-500'
    },
    {
      path: '/console/miner-settings',
      label: '设置',
      labelEn: 'Settings',
      icon: <Settings className="w-5 h-5" />,
      color: 'from-blue-500 to-indigo-500'
    }
  ];

  return (
    <div className="min-h-screen bg-slate-950">
      {/* 顶部导航栏 - 玻璃态风格 */}
      <div className="sticky top-0 z-50 border-b border-white/10 bg-slate-900/80 backdrop-blur-xl">
        <div className="px-6 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <motion.button
              onClick={() => navigation.push('/console/ai-model-market')}
              className="flex items-center gap-2 px-4 py-2 rounded-xl text-gray-300 hover:text-white hover:bg-white/10 transition-all"
              whileHover={{ scale: 1.02 }}
              whileTap={{ scale: 0.98 }}
            >
              <ArrowLeft className="w-4 h-4" />
              <span className="text-sm">{isZh ? '返回AI模型市场' : 'Back to AI Market'}</span>
            </motion.button>
            <div className="h-6 w-px bg-white/20" />
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                <Pickaxe className="w-5 h-5 text-white" />
              </div>
              <h1 className="text-xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                {isZh ? '矿工控制台' : 'Miner Console'}
              </h1>
            </div>
          </div>
        </div>
      </div>

      <div className="flex">
        {/* 侧边栏 - 玻璃态暗色风格 */}
        <aside className="w-64 border-r border-white/10 bg-slate-900/30 backdrop-blur-xl min-h-[calc(100vh-73px)] sticky top-[73px]">
          <nav className="p-4 space-y-1">
            {navItems.map((item) => {
              const isReputationPage = item.path.includes('/miner-reputation/');
              const isActive = isReputationPage
                ? location.pathname.startsWith('/console/miner-reputation/')
                : location.pathname === item.path;

              return (
                <NavLink
                  key={item.path}
                  to={item.path}
                  end={item.path === '/console/miner'}
                  className={() =>
                    `flex items-center gap-3 px-4 py-3 rounded-xl text-sm font-medium transition-all duration-300 ${
                      isActive
                        ? `bg-gradient-to-r ${item.color} text-white shadow-lg shadow-purple-500/20`
                        : 'text-gray-400 hover:text-white hover:bg-white/5'
                    }`
                  }
                >
                  <span className={isActive ? 'text-white' : ''}>{item.icon}</span>
                  <span>{isZh ? item.label : item.labelEn}</span>
                  {isActive && (
                    <motion.div
                      layoutId="activeNav"
                      className="absolute right-2 w-1.5 h-1.5 rounded-full bg-white"
                      transition={{ type: 'spring', bounce: 0.2, duration: 0.6 }}
                    />
                  )}
                </NavLink>
              );
            })}
          </nav>

          {/* 矿工状态指示器 */}
          <div className="p-4 mt-4">
            <GlassCard className="p-4">
              <div className="flex items-center gap-3 mb-3">
                <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                  <Cpu className="w-4 h-4 text-white" />
                </div>
                <div>
                  <p className="text-sm font-medium text-white">{isZh ? '矿工状态' : 'Miner Status'}</p>
                  <p className="text-xs text-emerald-400 flex items-center gap-1">
                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
                    {isZh ? '在线运行中' : 'Online'}
                  </p>
                </div>
              </div>
              <div className="text-xs text-gray-500">
                {isZh ? '最后心跳: 刚刚' : 'Last heartbeat: just now'}
              </div>
            </GlassCard>
          </div>
        </aside>

        {/* 主内容区域 - 深色背景 */}
        <main className="flex-1 bg-slate-950">
          {children}
        </main>
      </div>
    </div>
  );
}
