/**
 * 控制台统一路由配置
 * 整合所有控制台子模块路由
 */

import { RouteObject } from 'react-router-dom';
import { lazy, Suspense } from 'react';
import { Loader2 } from 'lucide-react';

// 加载中组件
const PageLoader = () => (
  <div className="flex items-center justify-center h-screen">
    <Loader2 className="w-8 h-8 animate-spin text-primary" />
  </div>
);

// 懒加载页面组件
const ConsoleLayout = lazy(() => import('./ConsoleLayout'));
const DashboardPage = lazy(() => import('./dashboard/DashboardPage'));

// 工作台模块
const FinancialWorkbenchPage = lazy(() => import('./financial/pages/FinancialWorkbenchPage'));
const VideoWorkbenchPage = lazy(() => import('./video/VideoWorkbenchPage'));
const EcommerceWorkbenchPage = lazy(() => import('./ecommerce/EcommerceWorkbenchPage'));
const DevWorkbenchPage = lazy(() => import('./dev-workbench/DevWorkbenchPage'));
const MarketingWorkbenchPage = lazy(() => import('./marketing/MarketingWorkbenchPage'));

// 市场模块
const AIModelMarketPage = lazy(() => import('./ai-models/pages/AIModelMarketPage'));
const APIMarketPage = lazy(() => import('./api-market/APIMarketPage'));
const SkillMarketPage = lazy(() => import('./skill-market/SkillMarketPage'));
const TalentMarketPage = lazy(() => import('./talent-market/TalentMarketPage'));
const MCPMarketPage = lazy(() => import('./mcp-market/MCPMarketPage'));
const AgentMarketPage = lazy(() => import('./agent-market/AgentMarketPage'));

// 区块链模块
const WalletPage = lazy(() => import('./wallet/WalletPage'));
const BridgePage = lazy(() => import('./bridge/BridgePage'));
const TokenEconomyPage = lazy(() => import('./token-economy/TokenEconomyPage'));
const InvestmentPage = lazy(() => import('./investment/InvestmentPage'));
const MinerPage = lazy(() => import('./miner/MinerConsolePage'));
// 矿工中心子页面
const MinerAccountsPage = lazy(() => import('./miner/pages/MinerAccountsPage'));
const MinerEarningsV2Page = lazy(() => import('./miner/pages/MinerEarningsV2Page'));
const MinerVMsPage = lazy(() => import('./miner/pages/MinerVMsPage'));
const MinerProxiesPage = lazy(() => import('./miner/pages/MinerProxiesPage'));
const MinerSubscriptionPage = lazy(() => import('./miner/pages/MinerSubscriptionPage'));
const MinerGatewayPage = lazy(() => import('./miner/pages/MinerGatewayPage'));
const MinerModelMappingPage = lazy(() => import('./miner/pages/MinerModelMappingPage'));
// POD管理新页面
const MinerOnboardingPage = lazy(() => import('./miner/pages/MinerOnboardingPage'));
const MinerSubscribePage = lazy(() => import('./miner/pages/MinerSubscribePage'));
const MinerCreatePodPage = lazy(() => import('./miner/pages/MinerCreatePodPage'));
const MinerPodsPage = lazy(() => import('./miner/pages/MinerPodsPage'));
const MinerEntryGuard = lazy(() => import('./miner/components/MinerEntryGuard'));
const DEXPage = lazy(() => import('./dex/DEXPage'));
const LaunchpadPage = lazy(() => import('./launchpad/LaunchpadPage'));

// 系统模块
const WorkflowsPage = lazy(() => import('./workflows/WorkflowsPage'));
const KnowledgePage = lazy(() => import('./knowledge/KnowledgePage'));
const BillingPage = lazy(() => import('./billing/BillingPage'));
const MonitoringPage = lazy(() => import('./monitoring/MonitoringPage'));
const SettingsPage = lazy(() => import('./settings/SettingsPage'));
const APIKeysPage = lazy(() => import('./api-keys/APIKeysPage'));

// Agent 进化模块
const AgentEvolutionPage = lazy(() => import('./agent-evolution/pages/AgentEvolutionPage'));

// 虚拟手机投屏模块
const VPhoneStreamingPage = lazy(() => import('./vphone/pages/VPhoneStreamingPage'));

// 协作模块
const CommunityPage = lazy(() => import('./community/CommunityPage'));
const ForumPage = lazy(() => import('./forum/ForumPage'));
const NotificationsPage = lazy(() => import('./notifications/NotificationsPage'));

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
      // 矿工中心子路由必须在 miner/* 之前，否则会被通配符捕获
      { path: 'miner-accounts', element: withSuspense(MinerAccountsPage) },
      { path: 'miner-earnings', element: withSuspense(MinerEarningsV2Page) },
      { path: 'miner-vms', element: withSuspense(MinerVMsPage) },
      { path: 'miner-proxies', element: withSuspense(MinerProxiesPage) },
      { path: 'miner-subscription', element: withSuspense(MinerSubscriptionPage) },
      { path: 'miner-gateway', element: withSuspense(MinerGatewayPage) },
      { path: 'miner-models', element: withSuspense(MinerModelMappingPage) },
      // POD管理流程路由（不受入口守卫保护）
      { path: 'miner/onboarding', element: withSuspense(MinerOnboardingPage) },
      { path: 'miner/subscription-required', element: withSuspense(MinerSubscribePage) },
      { path: 'miner/create-pod', element: withSuspense(MinerCreatePodPage) },
      { path: 'miner/pods', element: withSuspense(MinerPodsPage) },
      // 受MinerEntryGuard保护的矿工中心主页
      {
        path: 'miner',
        element: withSuspense(MinerEntryGuard),
        children: [
          { path: '*', element: withSuspense(MinerPage) },
        ],
      },
      { path: 'dex/*', element: withSuspense(DEXPage) },
      { path: 'launchpad/*', element: withSuspense(LaunchpadPage) },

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
