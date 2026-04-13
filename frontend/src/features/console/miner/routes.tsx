/**
 * 矿工中心 v2 路由配置
 * 包含账号管理、VM管理、代理管理、收益、订阅、网关统计等页面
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

// 懒加载矿工 v2 页面
const MinerAccountsPage = lazy(() => import('./pages/MinerAccountsPage'));
const MinerEarningsV2Page = lazy(() => import('./pages/MinerEarningsV2Page'));
const MinerVMsPage = lazy(() => import('./pages/MinerVMsPage'));
const MinerProxiesPage = lazy(() => import('./pages/MinerProxiesPage'));
const MinerSubscriptionPage = lazy(() => import('./pages/MinerSubscriptionPage'));
const MinerGatewayPage = lazy(() => import('./pages/MinerGatewayPage'));
const MinerModelMappingPage = lazy(() => import('./pages/MinerModelMappingPage'));
// POD管理新页面
const MinerOnboardingPage = lazy(() => import('./pages/MinerOnboardingPage'));
const MinerSubscribePage = lazy(() => import('./pages/MinerSubscribePage'));
const MinerCreatePodPage = lazy(() => import('./pages/MinerCreatePodPage'));
const MinerPodsPage = lazy(() => import('./pages/MinerPodsPage'));
const MinerEntryGuard = lazy(() => import('./components/MinerEntryGuard'));
const MinerConsolePage = lazy(() => import('./MinerConsolePage'));

// 包装 Suspense
const withSuspense = (Component: React.LazyExoticComponent<React.ComponentType<any>>) => (
  <Suspense fallback={<PageLoader />}>
    <Component />
  </Suspense>
);

export const consoleMinerRoutes: RouteObject[] = [
  // 不受入口守卫保护的流程页面
  {
    path: 'miner/onboarding',
    element: withSuspense(MinerOnboardingPage),
  },
  {
    path: 'miner/subscription-required',
    element: withSuspense(MinerSubscribePage),
  },
  // 受MinerEntryGuard保护的所有矿工中心页面
  {
    path: 'miner',
    element: withSuspense(MinerEntryGuard),
    children: [
      // 矿工中心首页
      { path: '', element: withSuspense(MinerConsolePage) },
      // 原有扁平路由 - 重定向到嵌套路由或直接使用
      { path: 'accounts', element: withSuspense(MinerAccountsPage) },
      { path: 'earnings', element: withSuspense(MinerEarningsV2Page) },
      { path: 'vms', element: withSuspense(MinerVMsPage) },
      { path: 'proxies', element: withSuspense(MinerProxiesPage) },
      { path: 'subscription', element: withSuspense(MinerSubscriptionPage) },
      { path: 'gateway', element: withSuspense(MinerGatewayPage) },
      { path: 'models', element: withSuspense(MinerModelMappingPage) },
      // POD管理路由
      { path: 'create-pod', element: withSuspense(MinerCreatePodPage) },
      { path: 'pods', element: withSuspense(MinerPodsPage) },
      // 兼容旧路由: 保留原有扁平路径的通配重定向
      { path: '*', element: withSuspense(MinerConsolePage) },
    ],
  },
  // 兼容旧的外部扁平路由 (逐步迁移到 /miner/*)
  {
    path: 'miner-accounts',
    element: withSuspense(MinerAccountsPage),
  },
  {
    path: 'miner-earnings',
    element: withSuspense(MinerEarningsV2Page),
  },
  {
    path: 'miner-vms',
    element: withSuspense(MinerVMsPage),
  },
  {
    path: 'miner-proxies',
    element: withSuspense(MinerProxiesPage),
  },
  {
    path: 'miner-subscription',
    element: withSuspense(MinerSubscriptionPage),
  },
  {
    path: 'miner-gateway',
    element: withSuspense(MinerGatewayPage),
  },
  {
    path: 'miner-models',
    element: withSuspense(MinerModelMappingPage),
  },
];

export default consoleMinerRoutes;
