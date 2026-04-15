import { useEffect, useMemo, useState } from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { motion } from 'framer-motion';
import { LogOut, Menu, X, Bell, Search, User, ChevronLeft, ChevronRight, ChevronDown, Wifi, WifiOff, Sparkles, CreditCard, Wallet, Settings } from 'lucide-react';

import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Avatar, AvatarFallback, AvatarImage } from '../../components/ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { useLanguage } from '../../context/LanguageContext';
import { useAuth } from '../../hooks/useAuth';
import { useNavigationAdapter } from '@packages/core/platform';
import { useCommunityTotalUnreadCount } from './community/hooks/useCommunityUnreadCount';
import { consoleNavigation, getNavItemByPath, navCategories, type NavItem, type NavCategory } from './config/navigation';

const TEXT = {
  console: { zh: '控制台', en: 'Console' },
  welcomeBack: { zh: '欢迎回来', en: 'Welcome back' },
};

// 侧边栏菜单项组件
const SidebarItem = ({ item, isActive, isCollapsed, onClick, unreadCount = 0 }: {
  item: NavItem;
  isActive: boolean;
  isCollapsed: boolean;
  onClick: () => void;
  unreadCount?: number;
}) => {
  const { isZh } = useLanguage();
  const Icon = item.icon;
  const isMessages = item.href === '/console/community';
  const showBadge = isMessages && unreadCount > 0;

  return (
    <motion.button
      onClick={onClick}
      whileHover={{ x: 2 }}
      whileTap={{ scale: 0.98 }}
      className={`w-full flex items-center gap-3 px-3 py-2 rounded-xl transition-all duration-300 group relative overflow-hidden ${
        isCollapsed ? 'justify-center' : 'justify-start'
      } ${
        isActive
          ? 'bg-gradient-to-r ' + item.color + ' text-white shadow-lg shadow-blue-500/20'
          : 'text-gray-400 hover:text-white hover:bg-white/5'
      }`}
    >
      {!isActive && (
        <div className="absolute inset-0 bg-gradient-to-r from-white/0 via-white/5 to-white/0 translate-x-[-100%] group-hover:translate-x-[100%] transition-transform duration-700" />
      )}

      <div className={`relative z-10 ${isActive ? '' : 'group-hover:scale-110'} transition-transform`}>
        <Icon className="w-5 h-5" />
        {isCollapsed && showBadge && (
          <span className="absolute -top-1 -right-1 w-2.5 h-2.5 bg-red-500 rounded-full" />
        )}
      </div>

      {!isCollapsed && (
        <span className="relative z-10 text-sm font-medium truncate">{isZh ? item.name : item.nameEn}</span>
      )}

      {!isCollapsed && showBadge && (
        <span className="relative z-10 ml-auto px-1.5 py-0.5 min-w-[18px] text-xs font-bold bg-red-500 text-white rounded-full text-center">
          {unreadCount > 99 ? '99+' : unreadCount}
        </span>
      )}

      {isActive && !isCollapsed && !showBadge && (
        <motion.div
          layoutId="activeIndicator"
          className="absolute right-2 w-1.5 h-1.5 rounded-full bg-white/80"
        />
      )}
    </motion.button>
  );
};

// 获取当前页面标题
const getPageTitle = (currentPath: string, isZh: boolean): string => {
  const navItem = getNavItemByPath(currentPath);
  if (navItem) {
    return isZh ? navItem.name : navItem.nameEn;
  }
  return isZh ? '控制台' : 'Console';
};

// 获取当前页面描述
const getPageDescription = (currentPath: string, isZh: boolean): string => {
  const descriptions: Record<string, { zh: string; en: string }> = {
    '/console/dashboard': { zh: '关键指标与趋势总览', en: 'Key metrics overview' },
    '/console/ai-model-market': { zh: 'AI模型价格对比与市场趋势', en: 'AI model comparison' },
    '/console/token-economy': { zh: '专业代币交易与资产管理平台', en: 'Professional token trading platform' },
    '/console/organization': { zh: '管理团队和AI代理', en: 'Manage teams and AI agents' },
    '/console/community': { zh: '团队协作和消息中心', en: 'Team collaboration and messaging' },
  };

  for (const [path, desc] of Object.entries(descriptions)) {
    if (currentPath.startsWith(path)) {
      return isZh ? desc.zh : desc.en;
    }
  }

  // 矿工中心子页面
  if (currentPath.startsWith('/console/miner')) {
    return isZh ? '矿工控制台 - 管理您的算力资源' : 'Miner Console - Manage your compute resources';
  }

  return isZh ? '管理工作空间' : 'Manage your workspace';
};

// 获取当前页面图标
const getPageIcon = (currentPath: string) => {
  const navItem = getNavItemByPath(currentPath);
  return navItem?.icon || Sparkles;
};

export function ConsoleLayout() {
  const { isZh, setLanguage } = useLanguage();
  const { user, logout } = useAuth();
  const location = useLocation();
  const navigation = useNavigationAdapter();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(() => {
    try {
      return localStorage.getItem('console_sidebar_collapsed') === '1';
    } catch (_) {
      return false;
    }
  });
  const [isConnected, setIsConnected] = useState(true);

  // 获取社区消息未读数 - TanStack Query 独占服务端状态
  const { totalUnreadCount } = useCommunityTotalUnreadCount();

  useEffect(() => {
    try {
      localStorage.setItem('console_sidebar_collapsed', sidebarCollapsed ? '1' : '0');
    } catch (_) {}
  }, [sidebarCollapsed]);

  useEffect(() => {
    const checkConnection = () => setIsConnected(navigator.onLine);
    window.addEventListener('online', checkConnection);
    window.addEventListener('offline', checkConnection);
    return () => {
      window.removeEventListener('online', checkConnection);
      window.removeEventListener('offline', checkConnection);
    };
  }, []);

  const handleLogout = () => {
    logout();
    navigation.push('/auth/login');
  };

  // 按分类分组导航
  const groupedNav = useMemo(() => {
    const groups: Record<string, NavItem[]> = {};
    consoleNavigation.forEach((item) => {
      if (!groups[item.category]) groups[item.category] = [];
      groups[item.category].push(item);
    });
    return groups;
  }, []);

  // 分组展开状态（默认全部展开）
  const [expandedGroups, setExpandedGroups] = useState<Record<string, boolean>>(() => {
    const initial: Record<string, boolean> = {};
    Object.keys(navCategories).forEach((key) => {
      initial[key] = true;
    });
    return initial;
  });

  const toggleGroup = (categoryId: string) => {
    setExpandedGroups((prev) => ({ ...prev, [categoryId]: !prev[categoryId] }));
  };

  const currentPath = location.pathname;
  const searchParams = new URLSearchParams(location.search);
  const hideChrome = searchParams.get('fs') === '1' || searchParams.get('fullscreen') === '1' || searchParams.get('immersive') === '1';

  if (hideChrome) {
    return (
      <div className="min-h-screen bg-slate-950">
        <main className="flex-1">
          <Outlet />
        </main>
      </div>
    );
  }

  // 判断页面布局类型
  const isFixedWorkbench = ['/console/workspace', '/console/financial', '/console/video', '/console/ecommerce']
    .some(path => currentPath.startsWith(path));

  const isFullWidthScrollable = ['/console/ad', '/console/token-economy', '/console/miner', '/console/deploy',
    '/console/community', '/console/organization', '/console/integration-market', '/console/knowledge',
    '/console/workflows', '/console/ai-model-market'].some(path => currentPath.startsWith(path));

  const isSmallPadding = currentPath.startsWith('/console/deploy');

  const pageTitle = getPageTitle(currentPath, isZh);
  const pageDescription = getPageDescription(currentPath, isZh);
  const PageIcon = getPageIcon(currentPath);

  return (
    <div className="h-screen bg-slate-950 flex overflow-hidden">
      {/* Mobile sidebar */}
      <div className={`fixed inset-0 z-50 lg:hidden ${sidebarOpen ? 'block' : 'hidden'}`}>
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm" onClick={() => setSidebarOpen(false)} />
        <motion.div
          initial={{ x: -280 }}
          animate={{ x: sidebarOpen ? 0 : -280 }}
          className="fixed inset-y-0 left-0 flex w-72 flex-col bg-slate-900/95 backdrop-blur-xl border-r border-white/10 overflow-y-auto"
        >
          {/* Mobile Logo */}
          <div className="flex h-16 items-center justify-between px-4 border-b border-white/10">
            <div className="flex items-center space-x-3">
              <div className="w-9 h-9 bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 rounded-xl flex items-center justify-center shadow-lg shadow-purple-500/25">
                <Sparkles className="w-5 h-5 text-white" />
              </div>
              <span className="text-lg font-bold text-white">
                {isZh ? 'AI智创空间' : 'AI Hub'}
              </span>
            </div>
            <Button variant="ghost" size="sm" onClick={() => setSidebarOpen(false)} className="text-gray-400">
              <X className="h-6 w-6" />
            </Button>
          </div>

          {/* Mobile Navigation */}
          <nav className="flex-1 px-3 py-4 space-y-3">
            {Object.entries(groupedNav).map(([categoryId, items]) => {
              const category = navCategories[categoryId];
              const isExpanded = expandedGroups[categoryId] ?? true;
              return (
                <div key={categoryId} className="space-y-0.5">
                  <button
                    onClick={() => toggleGroup(categoryId)}
                    className="w-full flex items-center justify-between px-3 py-1 text-[11px] font-semibold text-gray-500 uppercase tracking-wider"
                  >
                    <span>{isZh ? category.name : category.nameEn}</span>
                    <ChevronDown className={`w-3 h-3 transition-transform ${isExpanded ? '' : '-rotate-90'}`} />
                  </button>
                  {isExpanded && items.map((item, index) => {
                    const isActive = currentPath === item.href || currentPath.startsWith(item.href + '/');
                    return (
                      <motion.div
                        key={item.id}
                        initial={{ opacity: 0, x: -20 }}
                        animate={{ opacity: 1, x: 0 }}
                        transition={{ delay: index * 0.03 }}
                      >
                        <SidebarItem
                          item={item}
                          isActive={isActive}
                          isCollapsed={false}
                          unreadCount={item.href === '/console/community' ? totalUnreadCount : 0}
                          onClick={() => {
                            navigation.push(item.href);
                            setSidebarOpen(false);
                          }}
                        />
                      </motion.div>
                    );
                  })}
                </div>
              );
            })}
          </nav>
        </motion.div>
      </div>

      {/* Desktop sidebar */}
      <motion.div
        initial={false}
        animate={{ width: sidebarCollapsed ? 80 : 280 }}
        transition={{ type: "spring", stiffness: 300, damping: 30 }}
        className="hidden lg:flex lg:flex-col bg-slate-900/95 backdrop-blur-xl border-r border-white/10 z-20 flex-shrink-0 overflow-hidden"
      >
        {/* Logo + Collapse */}
        <div className="flex items-center justify-between px-4 h-16 border-b border-white/10">
          <div className={`flex items-center ${sidebarCollapsed ? 'justify-center w-full' : 'space-x-3'}`}>
            <motion.div
              whileHover={{ scale: 1.05, rotate: 5 }}
              className="w-9 h-9 bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 rounded-xl flex items-center justify-center shadow-lg shadow-purple-500/25 flex-shrink-0"
            >
              <Sparkles className="w-5 h-5 text-white" />
            </motion.div>
            {!sidebarCollapsed && (
              <span className="text-lg font-bold bg-gradient-to-r from-white to-gray-300 bg-clip-text text-transparent truncate">
                {isZh ? 'AI智创空间' : 'AI Hub'}
              </span>
            )}
          </div>
          {!sidebarCollapsed && (
            <button
              className="inline-flex items-center justify-center w-8 h-8 rounded-lg bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white transition-colors"
              onClick={() => setSidebarCollapsed(true)}
              title={isZh ? '折叠侧栏' : 'Collapse'}
            >
              <ChevronLeft className="w-4 h-4" />
            </button>
          )}
        </div>

        {/* Collapsed expand button */}
        {sidebarCollapsed && (
          <button
            className="absolute top-5 -right-3 w-6 h-6 rounded-full bg-blue-500 text-white flex items-center justify-center shadow-lg shadow-blue-500/30 hover:bg-blue-600 transition-colors z-30"
            onClick={() => setSidebarCollapsed(false)}
            title={isZh ? '展开侧栏' : 'Expand'}
          >
            <ChevronRight className="w-3 h-3" />
          </button>
        )}

        {/* Navigation */}
        <nav className="flex-1 px-3 py-2 overflow-y-auto scrollbar-invisible">
          <div className="space-y-3">
            {Object.entries(groupedNav).map(([categoryId, items]) => {
              const category = navCategories[categoryId];
              const isExpanded = expandedGroups[categoryId] ?? true;
              const hasActive = items.some((item) => currentPath === item.href || currentPath.startsWith(item.href + '/'));

              return (
                <div key={categoryId} className="space-y-0.5">
                  {!sidebarCollapsed && (
                    <button
                      onClick={() => toggleGroup(categoryId)}
                      className="w-full flex items-center justify-between px-3 py-1 text-[11px] font-semibold text-gray-500 hover:text-gray-300 uppercase tracking-wider transition-colors"
                    >
                      <span>{isZh ? category.name : category.nameEn}</span>
                      <ChevronDown className={`w-3 h-3 transition-transform ${isExpanded ? '' : '-rotate-90'}`} />
                    </button>
                  )}
                  {sidebarCollapsed && hasActive && (
                    <div className="px-3 py-1">
                      <div className="h-px bg-gradient-to-r from-transparent via-white/10 to-transparent" />
                    </div>
                  )}
                  {(isExpanded || sidebarCollapsed) &&
                    items.map((item) => {
                      const isActive = currentPath === item.href || currentPath.startsWith(item.href + '/');
                      return (
                        <SidebarItem
                          key={item.id}
                          item={item}
                          isActive={isActive}
                          isCollapsed={sidebarCollapsed}
                          unreadCount={item.href === '/console/community' ? totalUnreadCount : 0}
                          onClick={() => navigation.push(item.href)}
                        />
                      );
                    })}
                </div>
              );
            })}
          </div>
        </nav>

        {/* User Profile Section at Bottom of Sidebar */}
        <div className="px-3 py-3 border-t border-white/10 mt-auto">
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <button className={`w-full flex items-center gap-3 rounded-xl p-2 hover:bg-white/5 transition-colors group ${sidebarCollapsed ? 'justify-center' : ''}`}>
                <Avatar className="h-9 w-9 ring-2 ring-white/10 flex-shrink-0">
                  <AvatarImage src={user?.avatar} alt={user?.name || user?.email} />
                  <AvatarFallback className="bg-gradient-to-br from-blue-500 to-purple-500 text-white text-sm">
                    {user?.name?.charAt(0) || user?.email?.charAt(0) || 'U'}
                  </AvatarFallback>
                </Avatar>
                {!sidebarCollapsed && (
                  <div className="flex-1 text-left overflow-hidden">
                    <p className="text-sm font-medium text-white truncate">{user?.name || 'User'}</p>
                    <p className="text-xs text-gray-500 truncate">{user?.email}</p>
                  </div>
                )}
                {!sidebarCollapsed && <ChevronRight className="w-4 h-4 text-gray-500 group-hover:text-gray-300" />}
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent className="w-56 bg-slate-900 border-white/10" align="end" side={sidebarCollapsed ? "right" : "top"}>
              <DropdownMenuLabel className="font-normal text-gray-300">
                <div className="flex flex-col space-y-1">
                  <p className="text-sm font-medium">{user?.name || 'User'}</p>
                  <p className="text-xs text-gray-500">{user?.email}</p>
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator className="bg-white/10" />
              <DropdownMenuItem onClick={() => navigation.push('/console/personal-settings')} className="text-gray-300 focus:bg-white/10 focus:text-white">
                <User className="mr-2 h-4 w-4" />
                <span>{isZh ? '个人设置' : 'Personal Settings'}</span>
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => navigation.push('/console/billing')} className="text-gray-300 focus:bg-white/10 focus:text-white">
                <CreditCard className="mr-2 h-4 w-4" />
                <span>{isZh ? '费用/账单' : 'Billing'}</span>
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => navigation.push('/console/wallet')} className="text-gray-300 focus:bg-white/10 focus:text-white">
                <Wallet className="mr-2 h-4 w-4" />
                <span>{isZh ? '钱包' : 'Wallet'}</span>
              </DropdownMenuItem>
              <DropdownMenuSeparator className="bg-white/10" />
              <DropdownMenuItem onClick={handleLogout} className="text-red-400 focus:bg-red-500/10 focus:text-red-400">
                <LogOut className="mr-2 h-4 w-4" />
                <span>{isZh ? '退出登录' : 'Sign out'}</span>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

      </motion.div>

      {/* Main content */}
      <div className="flex flex-col flex-1 min-w-0 overflow-hidden">
        {/* Top navigation */}
        <div className="sticky top-0 z-10 flex-shrink-0 h-16 bg-slate-900/80 backdrop-blur-xl border-b border-white/10 w-full">
          <div className="h-full px-4 flex items-center justify-between gap-4">
            {/* Left: Menu button + Title */}
            <div className="flex items-center gap-4">
              <Button
                variant="ghost"
                size="sm"
                className="lg:hidden text-gray-400 hover:text-white"
                onClick={() => setSidebarOpen(true)}
              >
                <Menu className="h-6 w-6" />
              </Button>

              <div className="hidden md:flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                  <PageIcon className="w-5 h-5 text-blue-400" />
                </div>
                <div>
                  <h1 className="text-white font-semibold">{pageTitle}</h1>
                  <p className="text-xs text-gray-500">{pageDescription}</p>
                </div>
              </div>
            </div>

            {/* Center: Search */}
            <div className="hidden md:flex flex-1 max-w-xl">
              <div className="relative w-full text-gray-400 focus-within:text-gray-300">
                <div className="absolute inset-y-0 left-4 flex items-center pointer-events-none">
                  <Search className="h-4 w-4" />
                </div>
                <Input
                  className="w-full h-10 pl-11 pr-4 rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:bg-white/10 focus:border-blue-500/50 focus:ring-blue-500/20 transition-all"
                  placeholder={isZh ? '搜索功能、项目或文档...' : 'Search features, projects...'}
                  type="search"
                />
              </div>
            </div>

            {/* Right: Actions */}
            <div className="flex items-center gap-2">
              {/* Language switch */}
              <button
                onClick={() => setLanguage(isZh ? 'en' : 'zh')}
                className="px-3 py-1.5 rounded-lg bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white text-xs font-medium transition-colors border border-white/10"
              >
                {isZh ? '中文' : 'EN'}
              </button>

              {/* Connection status */}
              <div className={`hidden md:flex items-center gap-1.5 px-3 py-1.5 rounded-lg border text-xs ${
                isConnected
                  ? 'bg-green-500/10 border-green-500/20 text-green-400'
                  : 'bg-red-500/10 border-red-500/20 text-red-400'
              }`}>
                {isConnected ? <Wifi className="w-3 h-3" /> : <WifiOff className="w-3 h-3" />}
                <span>{isConnected ? (isZh ? '在线' : 'Online') : (isZh ? '离线' : 'Offline')}</span>
              </div>

              {/* Notifications */}
              <Button
                variant="ghost"
                size="sm"
                onClick={() => navigation.push('/console/community')}
                className="relative text-gray-400 hover:text-white hover:bg-white/5"
              >
                <Bell className="h-5 w-5" />
                {totalUnreadCount > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 w-4 h-4 rounded-full bg-gradient-to-r from-red-500 to-pink-500 text-[10px] text-white flex items-center justify-center font-medium">
                    {totalUnreadCount > 99 ? '99' : totalUnreadCount}
                  </span>
                )}
              </Button>

              {/* Settings */}
              <Button
                variant="ghost"
                size="sm"
                onClick={() => navigation.push('/console/settings')}
                className="text-gray-400 hover:text-white hover:bg-white/5"
              >
                <Settings className="h-5 w-5" />
              </Button>
            </div>
          </div>
        </div>

        {/* Page content */}
        <main className={`flex-1 bg-slate-950 w-full min-w-0 scrollbar-invisible ${
          isFixedWorkbench
            ? 'overflow-hidden h-[calc(100vh-4rem)]'
            : 'overflow-auto'
        }`}>
          <div className={`w-full h-full ${isFixedWorkbench || isFullWidthScrollable ? '' : 'p-6'} ${isSmallPadding ? 'p-2' : ''} ${isFullWidthScrollable ? 'border border-white/10' : ''}`}>
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
