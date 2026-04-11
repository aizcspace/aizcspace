import { useEffect, useState, useRef } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { motion, AnimatePresence, useScroll, useMotionValueEvent } from 'framer-motion';
import {
  Zap,
  Target,
  UserCheck,
  Menu,
  X,
  User as UserIcon,
  Settings,
  LogOut,
  Globe,
  BarChart3,
  Megaphone,
  Shield,
  Copy,
  ExternalLink,
  Brain,
  ChevronDown,
  Sparkles,
  Factory,
} from 'lucide-react';
import { Button } from './ui/button';
import { Avatar, AvatarFallback, AvatarImage } from './ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from './ui/dropdown-menu';
import { useLanguage } from '../context/LanguageContext';
import { useAuth } from '../hooks/useAuth';
import { config } from '../lib/wagmi';
import { switchChain, getBalance, getEnsName, getChainId, readContract } from '@wagmi/core';
import { arbitrum, arbitrumSepolia } from 'wagmi/chains';
import { defaultChainId } from '../lib/wagmi';
import { formatEther } from 'viem';
import { useWalletAuth } from '../hooks/useWalletAuth';

interface NavigationProps {
  activeSection?: string;
  onSectionChange?: (section: string) => void;
}

export function Navigation({
  activeSection = 'home',
  onSectionChange
}: NavigationProps) {
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [isScrolled, setIsScrolled] = useState(false);
  const { isZh, setLanguage } = useLanguage();
  const { isAuthenticated, user, logout } = useAuth();
  const location = useLocation();
  const { connectAndLogin, connecting } = useWalletAuth();
  const [isLangOpen, setIsLangOpen] = useState(false);
  const langRef = useRef<HTMLDivElement>(null);

  // 钱包信息
  const [ens, setEns] = useState<string | null>(null);
  const [ethBalance, setEthBalance] = useState<string | null>(null);
  const [chainMismatch, setChainMismatch] = useState<boolean>(false);

  // 监听滚动
  const { scrollY } = useScroll();
  useMotionValueEvent(scrollY, "change", (latest) => {
    setIsScrolled(latest > 20);
  });

  // 点击外部关闭语言菜单
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (langRef.current && !langRef.current.contains(event.target as Node)) {
        setIsLangOpen(false);
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  useEffect(() => {
    const run = async () => {
      try {
        if (!user?.address) return;
        let cid: number | undefined = undefined;
        try { cid = await getChainId(config); } catch { cid = undefined; }
        const expectedChainId = defaultChainId || arbitrum.id;
        if (cid && cid !== expectedChainId) setChainMismatch(true); else setChainMismatch(false);
        try {
          const name = await getEnsName(config, { address: user.address as `0x${string}` });
          if (name) setEns(name);
        } catch {}
        try {
          const bal = await getBalance(config, { address: user.address as `0x${string}` });
          setEthBalance(bal?.value ? Number(formatEther(bal.value)).toFixed(4) : null);
        } catch {}
      } catch (error) {
        console.log('钱包功能执行出错:', error);
      }
    };
    run();
  }, [user?.address]);

  const navItems = [
    { id: 'home', label: '首页', labelEn: 'Home', icon: Zap, href: '/' },
    { id: 'aifactory', label: 'AI智创工厂', labelEn: 'AI Factory', icon: Factory, href: '/aifactory' },
    { id: 'dashboard', label: '项目仪表板', labelEn: 'Projects', icon: Target, href: '/preview/dashboard' },
    { id: 'talent-market', label: '人才市场', labelEn: 'Talent', icon: UserCheck, href: '/preview/talent' },
    { id: 'ai-model-market', label: 'AI模型市场', labelEn: 'AI Market', icon: Brain, href: '/preview/ai-model-market' },
    // 代币经济已隐藏
    { id: 'promotion', label: '项目推广', labelEn: 'Promotion', icon: Megaphone, href: '/preview/promotion' },
  ];

  const handleLanguageChange = async (lng: 'zh' | 'en') => {
    try {
      await setLanguage(lng);
      setIsLangOpen(false);
    } catch (_) {}
  };

  return (
    <motion.nav
      initial={{ y: -100 }}
      animate={{ y: 0 }}
      transition={{ duration: 0.5, ease: [0.25, 0.4, 0.25, 1] }}
      className={`fixed top-0 left-0 right-0 z-50 transition-all duration-300 ${
        isScrolled
          ? 'bg-white/80 backdrop-blur-xl shadow-lg shadow-slate-200/50 border-b border-slate-200/50'
          : 'bg-white/60 backdrop-blur-md border-b border-transparent'
      }`}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16 gap-4">
          {/* Logo */}
          <Link to="/" className="flex items-center space-x-3 group">
            <motion.div
              whileHover={{ scale: 1.05, rotate: 5 }}
              whileTap={{ scale: 0.95 }}
              className="w-10 h-10 bg-gradient-to-br from-blue-600 via-purple-600 to-pink-600 rounded-xl flex items-center justify-center shadow-lg shadow-blue-500/30"
            >
              <Sparkles className="w-5 h-5 text-white" />
            </motion.div>
            <div className="flex flex-col leading-tight">
              {isZh ? (
                <>
                  <span className="text-lg font-bold bg-gradient-to-r from-slate-900 to-slate-700 bg-clip-text text-transparent">
                    AI智创空间
                  </span>
                  <span className="text-[10px] text-slate-500 font-medium tracking-wider">
                    AI INNOVATION HUB
                  </span>
                </>
              ) : (
                <>
                  <span className="text-lg font-bold bg-gradient-to-r from-slate-900 to-slate-700 bg-clip-text text-transparent">
                    AI Innovation
                  </span>
                  <span className="text-[10px] text-slate-500 font-medium tracking-wider">HUB</span>
                </>
              )}
            </div>
          </Link>

          {/* Desktop Navigation */}
          <div className="hidden lg:flex flex-1 items-center justify-center">
            <div className="flex items-center gap-1 bg-slate-100/80 backdrop-blur-sm rounded-full p-1">
              {navItems.map((item) => {
                const Icon = item.icon;
                const isActive = activeSection === item.id || location.pathname === item.href;
                return (
                  <Link key={item.id} to={item.href}>
                    <motion.button
                      whileHover={{ scale: 1.02 }}
                      whileTap={{ scale: 0.98 }}
                      className={`relative flex items-center gap-2 px-4 py-2 rounded-full text-sm font-medium transition-all duration-200 ${
                        isActive
                          ? 'bg-white text-slate-900 shadow-md'
                          : 'text-slate-600 hover:text-slate-900 hover:bg-white/50'
                      }`}
                    >
                      <Icon className="w-4 h-4" />
                      <span>{isZh ? item.label : item.labelEn}</span>
                      {isActive && (
                        <motion.div
                          layoutId="activeNav"
                          className="absolute inset-0 bg-white rounded-full shadow-md -z-10"
                          transition={{ type: "spring", stiffness: 380, damping: 30 }}
                        />
                      )}
                    </motion.button>
                  </Link>
                );
              })}
            </div>
          </div>

          {/* Right side */}
          <div className="flex items-center gap-3">
            {/* Language Switcher */}
            <div className="relative" ref={langRef}>
              <motion.button
                whileHover={{ scale: 1.05 }}
                whileTap={{ scale: 0.95 }}
                onClick={() => setIsLangOpen(!isLangOpen)}
                {...{ className: "flex items-center gap-2 px-3 py-2 rounded-full bg-slate-100 text-slate-700 hover:bg-slate-200 transition-colors text-sm font-medium" } as any}
              >
                <Globe className="w-4 h-4" />
                <span>{isZh ? '中' : 'EN'}</span>
                <ChevronDown className={`w-3 h-3 transition-transform ${isLangOpen ? 'rotate-180' : ''}`} />
              </motion.button>

              <AnimatePresence>
                {isLangOpen && (
                  <motion.div
                    initial={{ opacity: 0, y: 10, scale: 0.95 }}
                    animate={{ opacity: 1, y: 0, scale: 1 }}
                    exit={{ opacity: 0, y: 10, scale: 0.95 }}
                    transition={{ duration: 0.2 }}
                    className="absolute right-0 mt-2 w-40 bg-white rounded-xl shadow-xl shadow-slate-200/50 border border-slate-100 overflow-hidden z-50"
                  >
                    <button
                      onClick={() => handleLanguageChange('zh')}
                      className={`w-full flex items-center gap-3 px-4 py-3 text-sm hover:bg-slate-50 transition-colors ${
                        isZh ? 'bg-blue-50 text-blue-600 font-medium' : 'text-slate-700'
                      }`}
                    >
                      <span className="text-lg">🇨🇳</span>
                      <span>中文</span>
                      {isZh && <motion.div layoutId="langCheck" className="ml-auto w-1.5 h-1.5 rounded-full bg-blue-500" />}
                    </button>
                    <button
                      onClick={() => handleLanguageChange('en')}
                      className={`w-full flex items-center gap-3 px-4 py-3 text-sm hover:bg-slate-50 transition-colors ${
                        !isZh ? 'bg-blue-50 text-blue-600 font-medium' : 'text-slate-700'
                      }`}
                    >
                      <span className="text-lg">🇺🇸</span>
                      <span>English</span>
                      {!isZh && <motion.div layoutId="langCheck" className="ml-auto w-1.5 h-1.5 rounded-full bg-blue-500" />}
                    </button>
                  </motion.div>
                )}
              </AnimatePresence>
            </div>

            {/* User Menu */}
            {isAuthenticated && user ? (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <motion.button
                    whileHover={{ scale: 1.05 }}
                    whileTap={{ scale: 0.95 }}
                    className="relative p-0.5 rounded-full bg-gradient-to-br from-blue-500 to-purple-600"
                  >
                    <div className="relative">
                      <Avatar className="w-9 h-9 rounded-full bg-white border-2 border-white">
                        <AvatarImage src={user.avatar} alt={user.email} />
                        <AvatarFallback className="bg-gradient-to-br from-blue-100 to-purple-100 text-blue-600 font-semibold">
                          {user.firstName?.charAt(0) || user.email?.charAt(0) || 'U'}
                        </AvatarFallback>
                      </Avatar>
                      <span className="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full bg-green-500 border-2 border-white" />
                    </div>
                  </motion.button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-80 bg-white/95 backdrop-blur-xl rounded-2xl shadow-xl shadow-slate-200/50 border border-slate-100 p-0 overflow-hidden">
                  {/* User Header */}
                  <div className="relative px-5 py-5 bg-gradient-to-br from-slate-50 to-white border-b border-slate-100">
                    <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-to-br from-blue-100/50 to-purple-100/50 rounded-full blur-3xl" />
                    <div className="relative flex items-center space-x-3">
                      <div className="relative">
                        <div className="p-[2px] rounded-full bg-gradient-to-br from-blue-500 to-purple-600">
                          <Avatar className="w-12 h-12 rounded-full bg-white shadow-sm">
                            <AvatarImage src={user.avatar} alt={user.email} />
                            <AvatarFallback className="bg-gradient-to-br from-blue-100 to-purple-100 text-blue-600 font-semibold">
                              {user.firstName?.charAt(0) || user.email?.charAt(0) || 'U'}
                            </AvatarFallback>
                          </Avatar>
                        </div>
                        <span className="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 rounded-full bg-green-500 border-2 border-white" />
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-base font-bold text-slate-900 truncate">
                          {user.firstName && user.lastName
                            ? `${user.firstName} ${user.lastName}`
                            : user.email?.split('@')[0] || '用户'}
                        </p>
                        <p className="text-sm text-slate-500 truncate">
                          {ens || user.email || (user.address ? `${user.address.slice(0,6)}…${user.address.slice(-4)}` : '')}
                        </p>
                      </div>
                    </div>

                    {user.address && (
                      <div className="mt-4 p-3 bg-white rounded-xl border border-slate-100">
                        <div className="flex items-center gap-2 mb-2">
                          <span className="px-2 py-1 rounded-lg bg-slate-100 text-xs font-mono text-slate-600">
                            {user.address.slice(0,6)}…{user.address.slice(-4)}
                          </span>
                          <button
                            onClick={() => navigator.clipboard.writeText(user.address)}
                            className="p-1.5 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-blue-600 transition-colors"
                          >
                            <Copy className="h-3.5 w-3.5" />
                          </button>
                          <a
                            href={`https://arbiscan.io/address/${user.address}`}
                            target="_blank"
                            rel="noreferrer"
                            className="p-1.5 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-blue-600 transition-colors"
                          >
                            <ExternalLink className="h-3.5 w-3.5" />
                          </a>
                        </div>
                        {ethBalance && (
                          <div className="text-sm font-medium text-slate-700">
                            Ξ {ethBalance}
                          </div>
                        )}
                      </div>
                    )}

                    <div className="flex items-center gap-2 mt-3">
                      {(user.is_superuser || user.role === 'admin') && (
                        <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-gradient-to-r from-red-500 to-pink-500 text-white">
                          <Shield className="h-3 w-3 mr-1" /> ADMIN
                        </span>
                      )}
                      <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-700">
                        <UserIcon className="h-3 w-3 mr-1" />
                        {user.role || '专业用户'}
                      </span>
                    </div>
                  </div>

                  {/* Menu Items */}
                  <div className="py-2">
                    <DropdownMenuItem
                      onClick={() => window.location.href = '/console/dashboard'}
                      className="flex items-center px-5 py-3 hover:bg-slate-50 cursor-pointer transition-colors"
                    >
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-100 to-blue-50 flex items-center justify-center mr-3">
                        <BarChart3 className="h-5 w-5 text-blue-600" />
                      </div>
                      <div>
                        <p className="text-sm font-semibold text-slate-900">{isZh ? '我的仪表板' : 'My Dashboard'}</p>
                        <p className="text-xs text-slate-500">{isZh ? '查看个人数据' : 'View personal data'}</p>
                      </div>
                    </DropdownMenuItem>

                    {(user.is_superuser || user.role === 'admin') && (
                      <DropdownMenuItem
                        onClick={() => window.location.href = '/admin/dashboard'}
                        className="flex items-center px-5 py-3 hover:bg-slate-50 cursor-pointer transition-colors"
                      >
                        <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-100 to-purple-50 flex items-center justify-center mr-3">
                          <Shield className="h-5 w-5 text-purple-600" />
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-slate-900">{isZh ? '管理后台' : 'Admin Panel'}</p>
                          <p className="text-xs text-slate-500">{isZh ? '平台治理与运维' : 'Platform operations'}</p>
                        </div>
                      </DropdownMenuItem>
                    )}

                    <DropdownMenuItem
                      onClick={() => window.location.href = '/console/personal-settings'}
                      className="flex items-center px-5 py-3 hover:bg-slate-50 cursor-pointer transition-colors"
                    >
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-slate-100 to-slate-50 flex items-center justify-center mr-3">
                        <Settings className="h-5 w-5 text-slate-600" />
                      </div>
                      <div>
                        <p className="text-sm font-semibold text-slate-900">{isZh ? '个人设置' : 'Settings'}</p>
                        <p className="text-xs text-slate-500">{isZh ? '管理账户设置' : 'Manage account'}</p>
                      </div>
                    </DropdownMenuItem>

                    <div className="border-t border-slate-100 my-2"></div>

                    <DropdownMenuItem
                      onClick={logout}
                      className="flex items-center px-5 py-3 hover:bg-red-50 cursor-pointer transition-colors"
                    >
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-red-100 to-red-50 flex items-center justify-center mr-3">
                        <LogOut className="h-5 w-5 text-red-600" />
                      </div>
                      <div>
                        <p className="text-sm font-semibold text-red-600">{isZh ? '退出登录' : 'Logout'}</p>
                        <p className="text-xs text-red-400">{isZh ? '安全退出当前账户' : 'Safely logout'}</p>
                      </div>
                    </DropdownMenuItem>
                  </div>
                </DropdownMenuContent>
              </DropdownMenu>
            ) : (
              <motion.div whileHover={{ scale: 1.05 }} whileTap={{ scale: 0.95 }}>
                <Button
                  onClick={() => window.location.href = '/auth/login'}
                  className="bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 text-white rounded-full px-6 shadow-lg shadow-blue-500/25"
                >
                  <UserIcon className="w-4 h-4 mr-2" />
                  {isZh ? '登录' : 'Login'}
                </Button>
              </motion.div>
            )}

            {/* Mobile Menu Button */}
            <motion.button
              whileHover={{ scale: 1.05 }}
              whileTap={{ scale: 0.95 }}
              onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
              {...{ className: "lg:hidden p-2 rounded-xl bg-slate-100 text-slate-700 hover:bg-slate-200 transition-colors" } as any}
            >
              {isMobileMenuOpen ? <X className="w-5 h-5" /> : <Menu className="w-5 h-5" />}
            </motion.button>
          </div>
        </div>
      </div>

      {/* Mobile Navigation */}
      <AnimatePresence>
        {isMobileMenuOpen && (
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={{ opacity: 0, height: 0 }}
            transition={{ duration: 0.3, ease: [0.25, 0.4, 0.25, 1] }}
            className="lg:hidden bg-white/95 backdrop-blur-xl border-t border-slate-100 overflow-hidden"
          >
            <div className="px-4 py-4 space-y-2">
              {navItems.map((item, index) => {
                const Icon = item.icon;
                const isActive = activeSection === item.id || location.pathname === item.href;
                return (
                  <motion.div
                    key={item.id}
                    initial={{ opacity: 0, x: -20 }}
                    animate={{ opacity: 1, x: 0 }}
                    transition={{ delay: index * 0.05 }}
                  >
                    <Link
                      to={item.href}
                      onClick={() => setIsMobileMenuOpen(false)}
                      className={`flex items-center gap-3 px-4 py-3 rounded-xl text-base font-medium transition-all ${
                        isActive
                          ? 'bg-gradient-to-r from-blue-50 to-purple-50 text-blue-600'
                          : 'text-slate-700 hover:bg-slate-50'
                      }`}
                    >
                      <div className={`w-10 h-10 rounded-xl flex items-center justify-center ${
                        isActive ? 'bg-white shadow-md' : 'bg-slate-100'
                      }`}>
                        <Icon className="w-5 h-5" />
                      </div>
                      {isZh ? item.label : item.labelEn}
                    </Link>
                  </motion.div>
                );
              })}

              {isAuthenticated && user && (
                <motion.div
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  transition={{ delay: 0.3 }}
                  className="pt-4 border-t border-slate-100 mt-4"
                >
                  <button
                    onClick={() => { logout(); setIsMobileMenuOpen(false); }}
                    className="w-full flex items-center gap-3 px-4 py-3 rounded-xl text-red-600 hover:bg-red-50 transition-colors"
                  >
                    <div className="w-10 h-10 rounded-xl bg-red-100 flex items-center justify-center">
                      <LogOut className="w-5 h-5" />
                    </div>
                    {isZh ? '退出登录' : 'Logout'}
                  </button>
                </motion.div>
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.nav>
  );
}
