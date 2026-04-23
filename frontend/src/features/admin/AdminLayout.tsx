import { useState } from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import {
  LayoutDashboard,
  Workflow,
  Activity,
  FileText,
  Shield,
  Settings,
  Menu,
  X,
  Bell,
  Search,
  User,
  LogOut,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Globe,
  HelpCircle,
  Database,
  Brain,
  Monitor,
  CreditCard,
  ShieldCheck,
  UserCog,
  Building,
  Users,
  ShoppingCart,
  Megaphone,
} from 'lucide-react';

import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { useLanguage } from '../../context/LanguageContext';
import { useAuth } from '../../hooks/useAuth';

// 新版管理员导航菜单（与老前端保持一致）
const adminNavigation = [
  { id: 'overview', name: '概览', nameEn: 'Overview', href: '/admin/dashboard', icon: LayoutDashboard },
  { id: 'tenants', name: '组织与租户', nameEn: 'Tenants & Orgs', href: '/admin/tenants', icon: Building },
  { id: 'users-rbac', name: '成员与权限', nameEn: 'Users & RBAC', href: '/admin/users', icon: UserCog },
  { id: 'models-litellm', name: '模型与网关', nameEn: 'Models & LiteLLM', href: '/admin/models', icon: Brain },
  { id: 'api-market-govern', name: 'API 市场治理', nameEn: 'API Marketplace', href: '/admin/api-market', icon: Database },
  { id: 'mcp-market-govern', name: 'MCP 市场治理', nameEn: 'MCP Marketplace', href: '/admin/mcp-market', icon: Globe },
  // 新增：AI 代理与自动化、网关与外部集成（占位）
  { id: 'ai-agents', name: 'AI 代理与自动化', nameEn: 'AI Agents & Automation', href: '/admin/ai-agents', icon: Brain },
  { id: 'gateway-integrations', name: '网关与外部集成', nameEn: 'Gateway & Integrations', href: '/admin/gateway', icon: Shield },
  { id: 'r2r-governance', name: 'R2R/知识治理', nameEn: 'R2R & Knowledge', href: '/admin/r2r', icon: Database },
  { id: 'openhands-ops', name: 'AI工作空间', nameEn: 'AI Workspace', href: '/admin/workflows', icon: Workflow },
  { id: 'c2m', name: 'C2M撮合管理', nameEn: 'C2M Management', href: '/admin/c2m', icon: ShoppingCart },
  { id: 'ad-engine', name: '广告引擎', nameEn: 'Ad Engine', href: '/admin/ad-engine', icon: Megaphone },
  { id: 'launchpad-governance', name: '发行治理', nameEn: 'Launchpad Governance', href: '/admin/launchpad', icon: ShieldCheck },
  { id: 'talent-governance', name: '人才市场治理', nameEn: 'Talent Governance', href: '/admin/talent', icon: Users },
  { id: 'community-moderation', name: '社区治理', nameEn: 'Community Moderation', href: '/admin/community', icon: FileText },
  { id: 'risk-compliance', name: '风控与合规', nameEn: 'Risk & Compliance', href: '/admin/security', icon: Shield },
  { id: 'billing', name: '计费与发票', nameEn: 'Billing & Invoicing', href: '/admin/billing', icon: CreditCard },
  { id: 'observability', name: '监控与日志', nameEn: 'Observability', href: '/admin/monitoring', icon: Monitor },
  { id: 'audit-policies', name: '审计与策略', nameEn: 'Audit & Policies', href: '/admin/audit', icon: FileText },
  { id: 'settings', name: '平台设置', nameEn: 'Platform Settings', href: '/admin/settings', icon: Settings },
];

export function AdminLayout() {
  const { isZh, setLanguage } = useLanguage();
  const { user, logout } = useAuth();
  const location = useLocation();
  const navigation = useNavigationAdapter();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);

  console.log('🔍 AdminLayout render:', {
    isZh,
    user: user ? { id: user.id, email: user.email, role: user.role, is_superuser: user.is_superuser } : null,
    pathname: location.pathname,
    timestamp: new Date().toISOString()
  });

  const handleLogout = () => {
    logout();
    navigation.replace('/auth/login');
  };
  // 栏目标题与简介映射
  const sectionMeta: Array<{ match: (p: string) => boolean; titleZh: string; titleEn: string; descZh: string; descEn: string }> = [
    { match: (p) => p.startsWith('/admin/dashboard'), titleZh: '概览', titleEn: 'Overview', descZh: '平台级 KPI 与趋势', descEn: 'Platform KPIs and trends' },
    { match: (p) => p.startsWith('/admin/tenants'), titleZh: '组织与租户', titleEn: 'Tenants & Orgs', descZh: '租户、域名与配额', descEn: 'Tenants, domains and quotas' },
    { match: (p) => p.startsWith('/admin/users'), titleZh: '成员与权限', titleEn: 'Users & RBAC', descZh: '用户、角色与策略', descEn: 'Users, roles and policies' },
    { match: (p) => p.startsWith('/admin/models'), titleZh: '模型与网关', titleEn: 'Models & LiteLLM', descZh: '模型路由与预算', descEn: 'Model routing and budgets' },
    { match: (p) => p.startsWith('/admin/api-market'), titleZh: 'API 市场治理', titleEn: 'API Marketplace', descZh: '插件上架/审核/发布/回滚/下架', descEn: 'Plugin review and releases' },
    { match: (p) => p.startsWith('/admin/mcp-market'), titleZh: 'MCP 市场治理', titleEn: 'MCP Marketplace', descZh: 'MCP 服务器/工具目录与接入策略', descEn: 'MCP servers and tools' },
    { match: (p) => p.startsWith('/admin/gateway'), titleZh: '网关与 K8S 部署', titleEn: 'Gateway & K8S Provisioning', descZh: '用户申请→审核·自动化(Harvester/K8S)·域名/证书·路由/运维', descEn: 'Requests→Approval · Automated (Harvester/K8S) · Domains/Certs · Routing/Ops' },
    { match: (p) => p.startsWith('/admin/r2r'), titleZh: 'R2R/知识治理', titleEn: 'R2R & Knowledge', descZh: '配额、任务与策略', descEn: 'Quotas, tasks and policies' },
    { match: (p) => p.startsWith('/admin/workflows'), titleZh: 'OpenHands 运行', titleEn: 'OpenHands Ops', descZh: '会话与资源状态', descEn: 'Sessions and resources' },
    { match: (p) => p.startsWith('/admin/launchpad'), titleZh: '发行治理', titleEn: 'Launchpad Governance', descZh: '链/合约/索引器配置', descEn: 'Chains, contracts and indexers' },
    { match: (p) => p.startsWith('/admin/talent'), titleZh: '人才市场治理', titleEn: 'Talent Governance', descZh: '任务审核、撮合与结算', descEn: 'Job review, matching and settlement' },
    { match: (p) => p.startsWith('/admin/community'), titleZh: '社区治理', titleEn: 'Community Moderation', descZh: '审核/加精/置顶与规则', descEn: 'Moderation and curation rules' },
    { match: (p) => p.startsWith('/admin/security'), titleZh: '风控与合规', titleEn: 'Risk & Compliance', descZh: '黑白名单与供应商', descEn: 'Lists and providers' },
    { match: (p) => p.startsWith('/admin/billing'), titleZh: '计费与发票', titleEn: 'Billing & Invoicing', descZh: '预算与用量拆解', descEn: 'Budgets and usage' },
    { match: (p) => p.startsWith('/admin/monitoring'), titleZh: '监控与日志', titleEn: 'Observability', descZh: '指标、日志与追踪', descEn: 'Metrics, logs and traces' },
    { match: (p) => p.startsWith('/admin/audit'), titleZh: '审计与策略', titleEn: 'Audit & Policies', descZh: '时间线与留存策略', descEn: 'Timeline and retention' },
    { match: (p) => p.startsWith('/admin/settings'), titleZh: '平台设置', titleEn: 'Platform Settings', descZh: '身份、网络与集成', descEn: 'Identity, network and integrations' },
  ];
  const activeMeta = sectionMeta.find((m) => m.match(location.pathname));

  const MenuItem = ({ item, isActive }: { item: any; isActive: boolean }) => {
    const Icon = item.icon;
    return (
      <Button
        variant={isActive ? 'secondary' : 'ghost'}
        onClick={() => {
          navigation.push(item.href);
          setSidebarOpen(false);
        }}
        className={`w-full h-10 transition-all duration-200 ${
          sidebarCollapsed ? 'justify-center px-2' : 'justify-start px-3'
        } ${
          sidebarCollapsed 
            ? (isActive 
                ? 'bg-blue-600 text-white shadow-md hover:bg-blue-700 hover:shadow-lg' 
                : 'hover:bg-gray-100 hover:shadow-sm')
            : (isActive 
                ? 'bg-blue-50 text-blue-700 border-l-2 border-blue-500 shadow-sm' 
                : 'hover:bg-gray-100 hover:shadow-sm')
        }`}
        title={sidebarCollapsed ? (isZh ? item.name : item.nameEn) : undefined}
      >
        <div className={`flex items-center justify-center transition-all duration-200 ${
          sidebarCollapsed 
            ? `w-10 h-10 rounded-xl ${isActive ? 'bg-blue-500/20' : 'hover:bg-gray-200/50'}`
            : ''
        }`}>
          <Icon className={`${sidebarCollapsed ? 'w-5 h-5' : 'w-5 h-5 mr-3'} flex-shrink-0 transition-transform duration-200 hover:scale-105`} />
        </div>
        {!sidebarCollapsed && (
          <div className="flex flex-col items-start leading-none flex-1">
            <span className="text-sm font-medium">
              {isZh ? item.name : item.nameEn}
            </span>
          </div>
        )}
      </Button>
    );
  };

  return (
    <div className="min-h-screen bg-gray-50 flex">
      {/* Mobile sidebar overlay */}
      {sidebarOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <div className="fixed inset-0 bg-gray-600 bg-opacity-75" onClick={() => setSidebarOpen(false)} />
        </div>
      )}

      {/* Sidebar */}
      <div
        className={`fixed left-0 top-0 h-full bg-white border-r border-gray-200 z-50 transition-all duration-300 flex flex-col overflow-hidden ${
          sidebarCollapsed ? 'w-16' : 'w-64'
        } ${sidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'}`}
      >
        {/* Header */}
        <div className="h-16 flex items-center justify-between px-4 border-b border-gray-200 flex-shrink-0">
          {!sidebarCollapsed && (
            <div className="flex items-center space-x-3">
              <div className="w-8 h-8 bg-gradient-to-br from-blue-600 to-purple-600 rounded-lg flex items-center justify-center">
                <Shield className="w-4 h-4 text-white" />
              </div>
              <div>
                <div className="text-sm font-semibold">
                  {isZh ? '管理后台' : 'Admin Panel'}
                </div>
              </div>
            </div>
          )}

          <div className="flex items-center space-x-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
              className="p-2 hidden lg:block"
            >
              {sidebarCollapsed ? (
                <ChevronRight className="w-4 h-4" />
              ) : (
                <ChevronLeft className="w-4 h-4" />
              )}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setSidebarOpen(false)}
              className="p-2 lg:hidden"
            >
              <X className="w-4 h-4" />
            </Button>
          </div>
        </div>

        {/* Menu Items */}
        <div className="flex-1 overflow-y-auto py-4 px-2 space-y-1 scrollbar-invisible">
          {!sidebarCollapsed && (
            <div className="px-2 py-2">
              <div className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
                {isZh ? '管理导航' : 'Admin Navigation'}
              </div>
            </div>
          )}

          {adminNavigation.map((item) => {
            const isActive = location.pathname === item.href || location.pathname.startsWith(item.href + '/');
            return (
              <MenuItem
                key={item.id}
                item={item}
                isActive={isActive}
              />
            );
          })}
        </div>

        {/* Footer 已移除状态与版本展示 */}
      </div>

      {/* Main content */}
      <div className={`flex-1 flex flex-col transition-all duration-300 ${
        sidebarCollapsed ? 'ml-16' : 'ml-64'
      }`}>
        {/* Top bar - sticky */}
        <header className="sticky top-0 z-40 h-16 bg-white/80 supports-[backdrop-filter]:bg-white/60 backdrop-blur border-b border-gray-200 flex items-center px-6">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setSidebarOpen(true)}
            className="lg:hidden mr-2"
          >
            <Menu className="w-5 h-5" />
          </Button>

          <div className="flex-1 grid grid-cols-3 items-center gap-4">
            {/* 左：栏目标题与简介 */}
            <div className="min-w-0 hidden md:flex flex-col">
              <div className="text-sm font-semibold truncate">
                {activeMeta ? (isZh ? activeMeta.titleZh : activeMeta.titleEn) : (isZh ? '管理后台' : 'Admin')}
              </div>
              <div className="text-xs text-muted-foreground truncate">
                {activeMeta ? (isZh ? activeMeta.descZh : activeMeta.descEn) : (isZh ? '平台治理与运维' : 'Platform operations')}
              </div>
            </div>

            {/* 中：居中搜索 */}
            <div className="hidden md:flex items-center justify-center">
              <div className="relative text-gray-400 focus-within:text-gray-600 w-full max-w-xl">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4" />
                <Input
                  placeholder={isZh ? '搜索项目、用户、数据...' : 'Search projects, users, data...'}
                  className="pl-9 h-10 rounded-full bg-gray-50 border-gray-200 shadow-sm hover:bg-white focus:bg-white focus:ring-2 focus:ring-blue-500/40 focus:border-blue-500/50 transition"
                />
              </div>
            </div>

            {/* 右：状态与用户 */}
            <div className="flex justify-end items-center space-x-4">
              {/* 系统状态 */}
              <div className="hidden md:flex items-center space-x-2">
                <Badge variant="secondary" className="bg-green-100 text-green-700">
                  <Activity className="w-3 h-3 mr-1" />
                  {isZh ? '系统正常' : 'Healthy'}
                </Badge>
                <Badge variant="outline" className="text-xs">
                  {isZh ? '在线: 1,247' : 'Online: 1,247'}
                </Badge>
              </div>

              {/* 通知 */}
              <Button variant="ghost" size="sm" className="relative">
                <Bell className="w-5 h-5" />
                <Badge className="absolute -top-1 -right-1 w-5 h-5 flex items-center justify-center p-0 text-xs bg-red-500">
                  3
                </Badge>
              </Button>

              {/* 设置 */}
              <Button variant="ghost" size="sm">
                <Settings className="w-5 h-5" />
              </Button>

              {/* 帮助 */}
              <Button variant="ghost" size="sm">
                <HelpCircle className="w-5 h-5" />
              </Button>

              {/* 语言选择器 */}
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="flex items-center space-x-1"
                  >
                    <Globe className="w-4 h-4" />
                    <span className="text-sm font-medium">{isZh ? '中' : 'EN'}</span>
                    <ChevronDown className="w-3 h-3" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent
                  align="end"
                  className="w-32 bg-white border border-gray-200 shadow-lg"
                >
                  <DropdownMenuItem
                    onClick={() => setLanguage('zh')}
                    className={`${isZh ? 'bg-gray-100 font-medium' : ''} hover:bg-gray-50`}
                  >
                    <span className="flex items-center space-x-2">
                      <span>🇨🇳</span>
                      <span>中文</span>
                    </span>
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onClick={() => setLanguage('en')}
                    className={`${!isZh ? 'bg-gray-100 font-medium' : ''} hover:bg-gray-50`}
                  >
                    <span className="flex items-center space-x-2">
                      <span>🇺🇸</span>
                      <span>English</span>
                    </span>
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>

              {/* 用户菜单 */}
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" className="relative h-10 w-10 rounded-full">
                    <User className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent
                  className="w-56 bg-white border border-gray-200 shadow-lg"
                  align="end"
                  forceMount
                >
                  <div className="flex items-center justify-start gap-2 p-2">
                    <div className="flex flex-col space-y-1 leading-none">
                      <p className="font-medium">
                        {user?.name || (isZh ? '管理员' : 'Admin')}
                      </p>
                      <p className="w-[200px] truncate text-xs text-muted-foreground">
                        {user?.email || 'admin@aizckj.com'}
                      </p>
                    </div>
                  </div>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem onClick={() => navigation.push('/admin/profile')}>
                    <User className="mr-2 h-4 w-4" />
                    <span>{isZh ? '个人资料' : 'Personal Profile'}</span>
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => navigation.push('/admin/settings')}>
                    <Settings className="mr-2 h-4 w-4" />
                    <span>{isZh ? '系统设置' : 'System Settings'}</span>
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => navigation.push('/admin/security')}>
                    <Shield className="mr-2 h-4 w-4" />
                    <span>{isZh ? '安全设置' : 'Security Settings'}</span>
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    className="text-red-600 hover:bg-red-50"
                    onClick={handleLogout}
                  >
                    <LogOut className="mr-2 h-4 w-4" />
                    <span>{isZh ? '退出登录' : 'Sign out'}</span>
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        </header>

        {/* Page content */}
        <main className="flex-1 p-6 overflow-auto scrollbar-invisible">
          <Outlet />
        </main>
      </div>
    </div>
  );
}