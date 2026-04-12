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
// POD管理新页面
const MinerOnboardingPage = lazy(() => import('./pages/MinerOnboardingPage'));
const MinerSubscribePage = lazy(() => import('./pages/MinerSubscribePage'));
const MinerCreatePodPage = lazy(() => import('./pages/MinerCreatePodPage'));
const MinerPodsPage = lazy(() => import('./pages/MinerPodsPage'));

// 包装 Suspense
const withSuspense = (Component: React.LazyExoticComponent<React.ComponentType<any>>) => (
  <Suspense fallback={<PageLoader />}>
    <Component />
  </Suspense>
);

export const consoleMinerRoutes: RouteObject[] = [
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
  // POD管理新路由
  {
    path: 'miner/onboarding',
    element: withSuspense(MinerOnboardingPage),
  },
  {
    path: 'miner/subscription-required',
    element: withSuspense(MinerSubscribePage),
  },
  {
    path: 'miner/create-pod',
    element: withSuspense(MinerCreatePodPage),
  },
  {
    path: 'miner/pods',
    element: withSuspense(MinerPodsPage),
  },
];

export default consoleMinerRoutes;
