/**
 * 控制台统一路由配置
 * 整合所有控制台子模块路由
 */

import { RouteObject } from 'react-router-dom';
import { lazy, Suspense } from 'react';
import { Loader2 } from 'lucide-react';
import { consoleMinerRoutes } from './miner/routes';

// 加载中组件
const PageLoader = () => (
  <div className="flex items-center justify-center h-screen">
    <Loader2 className="w-8 h-8 animate-spin text-primary" />
  </div>
);

// 占位页面（用于尚未完成的功能模块）
const PlaceholderPage: React.FC<{ title: string }> = ({ title }) => (
  <div className="flex items-center justify-center h-[calc(100vh-4rem)]">
    <div className="text-center">
      <h1 className="text-2xl font-bold mb-2">{title}</h1>
      <p className="text-gray-500">功能开发中，敬请期待</p>
    </div>
  </div>
);

// 懒加载页面组件
const ConsoleLayout = lazy(() => import('./ConsoleLayout').then(m => ({ default: m.ConsoleLayout })));
const DashboardPage = lazy(() => import('./dashboard/DashboardPage').then(m => ({ default: m.DashboardPage })));

// 工作台模块
const FinancialWorkbenchPage = lazy(() => import('./financial/pages/FinancialWorkbenchPage'));
const VideoWorkbenchPage = lazy(() => import('./video/VideoWorkbenchPage').then(m => ({ default: m.VideoWorkbenchPage })));
const EcommerceWorkbenchPage = lazy(() => import('./ecommerce/EcommerceWorkbenchPage'));
const DevWorkbenchPage = lazy(() => import('./dev-workbench/DevWorkbenchPage'));
const MarketingWorkbenchPage = lazy(() => import('./marketing/MarketingWorkbenchPage').then(m => ({ default: m.MarketingWorkbenchPage })));

// 市场模块
const AIModelMarketPage = lazy(() => import('./ai-models/pages/AIModelMarketPage'));
const APIMarketPage = lazy(() => import('./api-market/ApiMarketPage'));
const SkillMarketPage = lazy(() => import('./skill-market/SkillMarketPage').then(m => ({ default: m.SkillMarketPage })));
const TalentMarketPage = lazy(() => import('./talent-market/TalentMarketPage').then(m => ({ default: m.TalentMarketPage })));
const MCPMarketPage = lazy(() => import('./mcp-market/McpMarketPage'));
const AgentMarketPage = lazy(() => import('./agent-market/AgentMarketPage'));

// 区块链模块
const WalletPage = lazy(() => import('./wallet/WalletPage'));
const BridgePage = lazy(() => import('./bridge/BridgePage').then(m => ({ default: m.BridgePage })));
const TokenEconomyPage = lazy(() => import('./token-economy/TokenEconomyPage'));
const InvestmentPage = lazy(() => import('./investment/InvestmentPage').then(m => ({ default: m.InvestmentPage })));
const DEXPage = lazy(() => Promise.resolve({ default: () => <PlaceholderPage title="DEX 交易" /> }));
const LaunchpadPage = lazy(() => import('../launchpad/pages/LaunchpadWizardPage').then(m => ({ default: m.LaunchpadWizardPage })));

// 系统模块
const WorkflowsPage = lazy(() => import('./workflows/WorkflowsHomePage'));
const KnowledgePage = lazy(() => import('./knowledge/KnowledgePage'));
const BillingPage = lazy(() => import('./billing/BillingPage'));
const MonitoringPage = lazy(() => import('./monitoring/MonitoringPage').then(m => ({ default: m.MonitoringPage })));
const SettingsPage = lazy(() => import('./settings/pages/SettingsPage').then(m => ({ default: m.SettingsPage })));
const APIKeysPage = lazy(() => import('./api-keys/ApiKeysPage').then(m => ({ default: m.ApiKeysPage })));

// Agent 进化模块
const AgentEvolutionPage = lazy(() => import('./agent-evolution/pages/AgentEvolutionPage'));

// Skills 编辑器模块 (Multica)
const SkillsEditorPage = lazy(() => import('./skills').then(m => ({ default: m.SkillsEditorPage })));

// 虚拟手机投屏模块
const VPhoneStreamingPage = lazy(() => Promise.resolve({ default: () => <PlaceholderPage title="虚拟手机" /> }));

// Multica ConsoleShell 布局（专注布局）
const ConsoleShellLayout = lazy(() => import('./layouts/ConsoleShellLayout').then(m => ({ default: m.ConsoleShellLayout })));

// 协作模块
const CommunityPage = lazy(() => import('./community/CommunityPage').then(m => ({ default: m.CommunityPage })));
const ForumPage = lazy(() => import('./forum/ForumPage').then(m => ({ default: m.ForumPage })));
const NotificationsPage = lazy(() => import('./notifications/NotificationsPage').then(m => ({ default: m.NotificationsPage })));

// 包装 Suspense
const withSuspense = (Component: React.LazyExoticComponent<React.ComponentType<any>>) => (
  <Suspense fallback={<PageLoader />}>
    <Component />
  </Suspense>
);

// 控制台路由配置
export const consoleRoutes: RouteObject[] = [
  {
    path: '/console',
    element: withSuspense(ConsoleLayout),
    children: [
      // 首页
      { path: '', element: withSuspense(DashboardPage) },
      { path: 'dashboard', element: withSuspense(DashboardPage) },

      // 工作台
      { path: 'financial/*', element: withSuspense(FinancialWorkbenchPage) },
      { path: 'video/*', element: withSuspense(VideoWorkbenchPage) },
      { path: 'ecommerce/*', element: withSuspense(EcommerceWorkbenchPage) },
      { path: 'dev/*', element: withSuspense(DevWorkbenchPage) },
      { path: 'marketing/*', element: withSuspense(MarketingWorkbenchPage) },

      // 市场
      { path: 'ai-model-market/*', element: withSuspense(AIModelMarketPage) },
      { path: 'ai-models/*', element: withSuspense(AIModelMarketPage) },
      { path: 'api-market/*', element: withSuspense(APIMarketPage) },
      { path: 'skill-market/*', element: withSuspense(SkillMarketPage) },
      { path: 'talent-market/*', element: withSuspense(TalentMarketPage) },
      { path: 'mcp-market/*', element: withSuspense(MCPMarketPage) },
      { path: 'agent-market/*', element: withSuspense(AgentMarketPage) },
      { path: 'agent-evolution/:agentId?', element: withSuspense(AgentEvolutionPage) },

      // 区块链
      { path: 'wallet/*', element: withSuspense(WalletPage) },
      { path: 'bridge', element: withSuspense(BridgePage) },
      { path: 'token-economy/*', element: withSuspense(TokenEconomyPage) },
      { path: 'investment/*', element: withSuspense(InvestmentPage) },
      { path: 'dex/*', element: withSuspense(DEXPage) },
      { path: 'launchpad/*', element: withSuspense(LaunchpadPage) },

      // 矿工中心 (从 miner/routes 导入)
      ...consoleMinerRoutes,

      // 系统
      { path: 'workflows/*', element: withSuspense(WorkflowsPage) },
      { path: 'knowledge/*', element: withSuspense(KnowledgePage) },
      { path: 'billing/*', element: withSuspense(BillingPage) },
      { path: 'monitoring', element: withSuspense(MonitoringPage) },
      { path: 'settings/*', element: withSuspense(SettingsPage) },
      { path: 'api-keys', element: withSuspense(APIKeysPage) },

      // 协作
      { path: 'community/*', element: withSuspense(CommunityPage) },
      { path: 'forum/*', element: withSuspense(ForumPage) },
      { path: 'notifications', element: withSuspense(NotificationsPage) },

      // 虚拟手机投屏
      { path: 'vphone', element: withSuspense(VPhoneStreamingPage) },
    ],
  },
  // Multica ConsoleShell 专注布局路由
  {
    path: '/console',
    element: withSuspense(ConsoleShellLayout),
    children: [
      { path: 'skills', element: withSuspense(SkillsEditorPage) },
    ],
  },
];

// 控制台导航配置
export interface NavItem {
  id: string;
  label: string;
  path: string;
  icon: string;
  children?: NavItem[];
}

export const consoleNavigation: NavItem[] = [
  {
    id: 'dashboard',
    label: '仪表盘',
    path: '/console/dashboard',
    icon: 'LayoutDashboard',
  },
  {
    id: 'workbenches',
    label: '工作台',
    path: '/console/workbenches',
    icon: 'Briefcase',
    children: [
      { id: 'financial', label: '金融工作台', path: '/console/financial', icon: 'TrendingUp' },
      { id: 'video', label: '视频工作台', path: '/console/video', icon: 'Video' },
      { id: 'ecommerce', label: '电商工作台', path: '/console/ecommerce', icon: 'ShoppingCart' },
      { id: 'marketing', label: '营销工作台', path: '/console/marketing', icon: 'Megaphone' },
      { id: 'dev', label: '开发工作台', path: '/console/dev', icon: 'Code' },
    ],
  },
  {
    id: 'markets',
    label: '市场',
    path: '/console/markets',
    icon: 'Store',
    children: [
      { id: 'ai-model-market', label: 'AI 模型市场', path: '/console/ai-model-market', icon: 'Brain' },
      { id: 'api-market', label: 'API 市场', path: '/console/api-market', icon: 'Plug' },
      { id: 'skill-market', label: '技能市场', path: '/console/skill-market', icon: 'Zap' },
      { id: 'talent-market', label: '人才市场', path: '/console/talent-market', icon: 'Users' },
      { id: 'mcp-market', label: 'MCP 市场', path: '/console/mcp-market', icon: 'Server' },
      { id: 'agent-market', label: 'Agent 市场', path: '/console/agent-market', icon: 'Bot' },
      { id: 'agent-evolution', label: 'Agent 进化', path: '/console/agent-evolution', icon: 'Dna' },
    ],
  },
  {
    id: 'blockchain',
    label: '区块链',
    path: '/console/blockchain',
    icon: 'Link',
    children: [
      { id: 'wallet', label: '钱包', path: '/console/wallet', icon: 'Wallet' },
      { id: 'bridge', label: '跨链桥', path: '/console/bridge', icon: 'ArrowLeftRight' },
      { id: 'token-economy', label: '代币经济', path: '/console/token-economy', icon: 'Coins' },
      { id: 'investment', label: '投资管理', path: '/console/investment', icon: 'PieChart' },
      { id: 'miner', label: '矿工中心', path: '/console/miner', icon: 'Cpu' },
      { id: 'dex', label: 'DEX 交易', path: '/console/dex', icon: 'BarChart3' },
      { id: 'launchpad', label: 'Launchpad', path: '/console/launchpad', icon: 'Rocket' },
    ],
  },
  {
    id: 'workflows',
    label: '工作流',
    path: '/console/workflows',
    icon: 'GitBranch',
  },
  {
    id: 'knowledge',
    label: '知识库',
    path: '/console/knowledge',
    icon: 'BookOpen',
  },
  {
    id: 'community',
    label: '社区',
    path: '/console/community',
    icon: 'MessageCircle',
  },
  {
    id: 'billing',
    label: '计费',
    path: '/console/billing',
    icon: 'CreditCard',
  },
  {
    id: 'settings',
    label: '设置',
    path: '/console/settings',
    icon: 'Settings',
  },
  {
    id: 'vphone',
    label: '虚拟手机',
    path: '/console/vphone',
    icon: 'Smartphone',
  },
];

export default consoleRoutes;
