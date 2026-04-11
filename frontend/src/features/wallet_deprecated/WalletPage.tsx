import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React, { useState, useEffect } from 'react';
import { useAccount, useBalance, useDisconnect } from 'wagmi';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import {
  Wallet,
  Send,
  ArrowDownToLine,
  RefreshCw,
  Gift,
  Lock,
  History,
  Coins,
  Eye
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { useWalletStore } from '@/stores/walletStore';
import WalletConnectModal from './components/WalletConnectModal';
import TransactionHistory from './components/TransactionHistory';
import TokenList from './components/TokenList';
import SendTransaction from './components/SendTransaction';
import ReceiveModal from './components/ReceiveModal';
import NetworkSwitcher from './components/NetworkSwitcher';
import VertexLBAProjects from './components/VertexLBAProjects';
import TokenSwap from './components/TokenSwap';
import AirdropsList from './components/AirdropsList';
import StakingPanel from './components/StakingPanel';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

const WalletPage: React.FC = () => {
  const { isZh } = useLanguage();
  const { address, isConnected } = useAccount();
  const { data: balance } = useBalance({ address });
  const { disconnect } = useDisconnect();
  const { updateBalance } = useWalletStore();

  const [showConnectModal, setShowConnectModal] = useState(false);
  const [showReceiveModal, setShowReceiveModal] = useState(false);
  const [showSendModal, setShowSendModal] = useState(false);
  const [showSwapModal, setShowSwapModal] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);

  // 调试信息
  console.log('WalletPage Debug:', {
    isConnected,
    address,
    balance: balance?.formatted,
    hasAuthToken: typeof window !== 'undefined' ? !!localStorage.getItem('r2r_auth') : false
  });

  // 更新余额到store
  useEffect(() => {
    if (balance) {
      updateBalance(balance.formatted);
    }
  }, [balance, updateBalance]);

  const handleRefresh = async () => {
    setIsRefreshing(true);
    // 模拟刷新延迟
    await new Promise(resolve => setTimeout(resolve, 1000));
    setIsRefreshing(false);
  };


  // 允许已登录但未连接钱包时"预览已连接后的页面"
  const hasAuthToken = (() => {
    try {
      const str = typeof window !== 'undefined' ? localStorage.getItem('r2r_auth') : null;
      if (!str) return false;
      const obj = JSON.parse(str || '{}');
      return Boolean(obj?.accessToken);
    } catch (_) { return false; }
  })();
  const searchParams = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null;
  const bypassWallet = hasAuthToken || (searchParams?.get('bypassWallet') === '1');

  if (!isConnected && !bypassWallet) {
    if (isLoading)  {
      return (
        <div className="space-y-4 p-6">
          <Skeleton className="h-8 w-[250px]" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4" />
        </div>
      );
    }

    return (
      <div className="container mx-auto px-4 py-8">
        <div className="max-w-md mx-auto text-center">
          <div className="w-20 h-20 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center mx-auto mb-6">
            <Wallet className="h-10 w-10 text-white" />
          </div>
          
          <h1 className="text-2xl font-bold text-gray-900 mb-4">
            {isZh ? '连接您的钱包' : 'Connect Your Wallet'}
          </h1>
          
          <p className="text-gray-600 mb-8">
            {isZh 
              ? '连接您的钱包以开始管理数字资产和参与代币发射平台' 
              : 'Connect your wallet to start managing digital assets and participating in token launchpads'
            }
          </p>

          <div className="space-y-3">
            <Button 
              onClick={() => setShowConnectModal(true)}
              size="lg"
              className="w-full"
            >
              <Wallet className="h-5 w-5 mr-2" />
              {isZh ? '连接钱包' : 'Connect Wallet'}
            </Button>
            
            <Button 
              onClick={() => window.location.href = '/console/wallet?bypassWallet=1'}
              variant="outline"
              size="lg"
              className="w-full"
            >
              <Eye className="h-5 w-5 mr-2" />
              {isZh ? '预览模式' : 'Preview Mode'}
            </Button>
          </div>

          <WalletConnectModal 
            open={showConnectModal} 
            onClose={() => setShowConnectModal(false)} 
          />
        </div>
      </div>
    );
  }

  // 添加错误边界
  try {
    return (
      <div className="min-h-screen bg-gray-50">
        {/* 头部区域 */}
        <div className="bg-gradient-to-br from-indigo-900 via-purple-900 to-pink-800 text-white py-16 relative overflow-hidden">
        {/* 背景装饰 */}
        <div className="absolute inset-0">
          <div className="absolute top-0 left-1/4 w-96 h-96 bg-indigo-500/20 rounded-full blur-3xl animate-pulse"></div>
          <div className="absolute top-1/2 right-1/4 w-80 h-80 bg-purple-500/20 rounded-full blur-3xl animate-pulse delay-1000"></div>
          <div className="absolute bottom-0 left-1/2 w-72 h-72 bg-pink-500/20 rounded-full blur-3xl animate-pulse delay-2000"></div>
        </div>
        
        {/* 网格背景 */}
        <div className="absolute inset-0 bg-[url('data:image/svg+xml,%3Csvg%20width%3D%2260%22%20height%3D%2260%22%20viewBox%3D%220%200%2060%2060%22%20xmlns%3D%22http%3A//www.w3.org/2000/svg%22%3E%3Cg%20fill%3D%22none%22%20fill-rule%3D%22evenodd%22%3E%3Cg%20fill%3D%22%23ffffff%22%20fill-opacity%3D%220.03%22%3E%3Ccircle%20cx%3D%2230%22%20cy%3D%2230%22%20r%3D%221.5%22/%3E%3C/g%3E%3C/g%3E%3C/svg%3E')] opacity-40"></div>
        
        <div className="relative z-10">
          <div className="container mx-auto px-6">
            {/* 标题区域 */}
            <div className="text-center mb-12">
              <div className="flex items-center justify-center mb-6">
                <div className="w-20 h-20 bg-gradient-to-br from-indigo-500 to-purple-600 rounded-2xl flex items-center justify-center text-white font-bold text-2xl shadow-2xl">
                  <Wallet className="w-10 h-10" />
                </div>
                <div className="ml-6">
                  <h1 className="text-5xl font-black bg-gradient-to-r from-white via-indigo-100 to-purple-200 bg-clip-text text-transparent leading-tight">
                    {isZh ? '数字钱包' : 'Digital Wallet'}
                  </h1>
                  <p className="text-xl text-indigo-100 leading-relaxed mt-2">
                    {isZh ? '安全便捷的数字资产管理' : 'Secure and Convenient Digital Asset Management'}
                  </p>
                </div>
              </div>
              
              {/* 实时统计 */}
              <div className="flex items-center justify-center gap-8 text-indigo-200">
                <div className="flex items-center gap-2">
                  <div className="w-3 h-3 bg-indigo-400 rounded-full animate-pulse"></div>
                  <span className="font-medium">${balance?.formatted || '0.00'} {isZh ? '总余额' : 'Total Balance'}</span>
                </div>
                <div className="flex items-center gap-2">
                  <div className="w-3 h-3 bg-purple-400 rounded-full animate-pulse"></div>
                  <span className="font-medium">{address ? `${address.slice(0, 6)}...${address.slice(-4)}` : '未连接'} {isZh ? '钱包地址' : 'Wallet Address'}</span>
                </div>
                <div className="flex items-center gap-2">
                  <div className="w-3 h-3 bg-pink-400 rounded-full animate-pulse"></div>
                  <span className="font-medium">{isZh ? '实时同步' : 'Live Sync'}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-6">
        {/* 顶部操作栏 */}
        <div className="sticky top-0 z-20 bg-white/90 backdrop-blur border-0 shadow-xl rounded-2xl py-4 px-6 mb-6 flex items-center justify-between -mt-8 relative">
          <div className="flex items-center gap-3">
            <NetworkSwitcher />
          </div>
          <div className="flex items-center gap-3">
            {/* 发送/接收 图标按钮（弹窗） */}
            <Button
              variant="default"
              size="sm"
              className="rounded-xl px-4 py-2 bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
              onClick={() => setShowSendModal(true)}
              title={isZh ? '发送代币' : 'Send Tokens'}
            >
              <Send className="h-4 w-4 mr-2" />
              {isZh ? '发送' : 'Send'}
            </Button>

            <Button
              variant="outline"
              size="sm"
              className="rounded-xl px-4 py-2 border-2 border-purple-200 hover:border-purple-300 hover:bg-purple-50 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
              onClick={() => setShowReceiveModal(true)}
              title={isZh ? '接收代币' : 'Receive Tokens'}
            >
              <ArrowDownToLine className="h-4 w-4 mr-2" />
              {isZh ? '接收' : 'Receive'}
            </Button>

            <Button
              variant="outline"
              size="sm"
              className="rounded-xl px-4 py-2 border-2 border-orange-200 hover:border-orange-300 hover:bg-orange-50 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
              onClick={() => setShowSwapModal(true)}
              title={isZh ? '跨链转换' : 'Cross-Chain Swap'}
            >
              <Coins className="h-4 w-4 mr-2" />
              {isZh ? '转换' : 'Swap'}
            </Button>
            
            <Button
              variant="outline"
              size="sm"
              className="rounded-xl px-4 py-2 border-2 border-green-200 hover:border-green-300 hover:bg-green-50 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
              onClick={handleRefresh}
              disabled={isRefreshing}
            >
              <RefreshCw className={`h-4 w-4 mr-2 ${isRefreshing ? 'animate-spin' : ''}`} />
              {isZh ? '刷新' : 'Refresh'}
            </Button>

            <Button
              variant="outline"
              size="sm"
              className="rounded-xl px-4 py-2 border-2 border-red-200 hover:border-red-300 hover:bg-red-50 text-red-600 hover:text-red-700 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105"
              onClick={() => disconnect()}
            >
              {isZh ? '断开连接' : 'Disconnect'}
            </Button>
          </div>
        </div>

        {/* 主要内容区域 - 网格布局 */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* 左侧列：我的代币概览 */}
        <div className="space-y-6">
          <TokenList />
        </div>

        {/* 右侧列：切换 Tabs（发射平台/质押/交易历史） */}
        <div className="space-y-6">
          <Tabs defaultValue="launchpad" className="w-full">
            <TabsList className="grid grid-cols-4 w-full rounded-2xl bg-white shadow-lg p-1 border-0">
              <TabsTrigger 
                value="launchpad" 
                className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-indigo-600 data-[state=active]:text-white data-[state=active]:shadow-lg font-semibold"
              >
                <Gift className="w-4 h-4" />
                {isZh ? '发射平台' : 'Launchpad'}
              </TabsTrigger>
              <TabsTrigger 
                value="airdrop" 
                className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-green-500 data-[state=active]:to-emerald-600 data-[state=active]:text-white data-[state=active]:shadow-lg font-semibold"
              >
                <Gift className="w-4 h-4" />
                {isZh ? '空投' : 'Airdrop'}
              </TabsTrigger>
              <TabsTrigger 
                value="staking" 
                className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-orange-500 data-[state=active]:to-red-600 data-[state=active]:text-white data-[state=active]:shadow-lg font-semibold"
              >
                <Lock className="w-4 h-4" />
                {isZh ? '质押' : 'Staking'}
              </TabsTrigger>
              <TabsTrigger 
                value="history" 
                className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-purple-500 data-[state=active]:to-pink-600 data-[state=active]:text-white data-[state=active]:shadow-lg font-semibold"
              >
                <History className="w-4 h-4" />
                {isZh ? '交易历史' : 'History'}
              </TabsTrigger>
            </TabsList>
            <TabsContent value="launchpad" className="mt-4">
              <VertexLBAProjects />
            </TabsContent>
            <TabsContent value="airdrop" className="mt-4">
              <AirdropsList />
            </TabsContent>
            <TabsContent value="staking" className="mt-4">
              <StakingPanel />
            </TabsContent>
            <TabsContent value="history" className="mt-4">
              <TransactionHistory />
            </TabsContent>
          </Tabs>
        </div>
        </div>
      </div>

      {/* 发送/接收 弹窗 */}
      <Dialog open={showSendModal} onOpenChange={setShowSendModal}>
        <DialogContent className="max-w-2xl p-0">
          <DialogHeader className="sr-only">
            <DialogTitle>{isZh ? '发送代币' : 'Send Tokens'}</DialogTitle>
          </DialogHeader>
          <div className="p-6">
            <SendTransaction onClose={() => setShowSendModal(false)} />
          </div>
        </DialogContent>
      </Dialog>
      <ReceiveModal
        open={showReceiveModal}
        onClose={() => setShowReceiveModal(false)}
        address={address || ''}
      />
      <Dialog open={showSwapModal} onOpenChange={setShowSwapModal}>
        <DialogContent className="max-w-2xl p-0">
          <DialogHeader className="sr-only">
            <DialogTitle>{isZh ? '跨链转换' : 'Cross-Chain Swap'}</DialogTitle>
          </DialogHeader>
          <div className="p-6">
            <TokenSwap onClose={() => setShowSwapModal(false)} />
          </div>
        </DialogContent>
      </Dialog>
    </div>
    );
  } catch (error) {
    console.error('WalletPage Error:', error);
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-red-600 mb-4">页面加载错误</h1>
          <p className="text-gray-600 mb-4">请检查控制台获取详细错误信息</p>
          <pre className="text-sm text-gray-500 bg-gray-100 p-4 rounded">
            {error instanceof Error ? error.message : String(error)}
          </pre>
        </div>
      </div>
    );
  }
};

export default WalletPage;