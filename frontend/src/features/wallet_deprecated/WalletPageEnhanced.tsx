import React, { useState, useEffect } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Wallet,
  Send,
  ArrowDownToLine,
  RefreshCw,
  History,
  Coins,
  Eye,
  EyeOff,
  Copy,
  Check
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { AITContract, AIZCContract, ContractUtils, aptosClient } from '@/lib/aptos-contracts';
import { useToast } from '@/hooks/use-toast';
import { PageSkeleton } from '@/components/ui/skeleton-extended';

interface TokenBalance {
  symbol: string;
  balance: number;
  usdValue: number;
  change24h: number;
}

const WalletPageEnhanced: React.FC = () => {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  
  // 状态管理
  const [isConnected, setIsConnected] = useState(false);
  const [address, setAddress] = useState<string>('');
  const [isLoading, setIsLoading] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [balanceHidden, setBalanceHidden] = useState(false);
  const [copied, setCopied] = useState(false);
  
  // 代币余额
  const [aitBalance, setAitBalance] = useState(0);
  const [aizcBalance, setAizcBalance] = useState(0);
  const [aitPrice, setAitPrice] = useState(0);
  
  // 检查钱包连接状态
  useEffect(() => {
    checkWalletConnection();
  }, []);
  
  const checkWalletConnection = async () => {
    try {
      // 检查是否有 Aptos 钱包插件
      if (typeof window !== 'undefined' && (window as any).aptos) {
        const account = await (window as any).aptos.account();
        if (account) {
          setAddress(account.address);
          setIsConnected(true);
          await loadBalances(account.address);
        }
      }
    } catch (error) {
      console.error('检查钱包连接失败:', error);
    }
  };
  
  const connectWallet = async () => {
    setIsLoading(true);
    try {
      if (typeof window === 'undefined' || !(window as any).aptos) {
        toast({
          title: isZh ? '未检测到钱包' : 'Wallet Not Detected',
          description: isZh ? '请安装 Petra 或其他 Aptos 钱包' : 'Please install Petra or another Aptos wallet',
          variant: 'destructive'
        });
        return;
      }
      
      const response = await (window as any).aptos.connect();
      setAddress(response.address);
      setIsConnected(true);
      
      await loadBalances(response.address);
      
      toast({
        title: isZh ? '连接成功' : 'Connected Successfully',
        description: isZh ? '钱包已连接' : 'Wallet connected'
      });
    } catch (error: any) {
      console.error('连接钱包失败:', error);
      toast({
        title: isZh ? '连接失败' : 'Connection Failed',
        description: error.message || (isZh ? '无法连接钱包' : 'Failed to connect wallet'),
        variant: 'destructive'
      });
    } finally {
      setIsLoading(false);
    }
  };
  
  const disconnectWallet = async () => {
    try {
      if ((window as any).aptos) {
        await (window as any).aptos.disconnect();
      }
      setIsConnected(false);
      setAddress('');
      setAitBalance(0);
      setAizcBalance(0);
      
      toast({
        title: isZh ? '已断开连接' : 'Disconnected',
        description: isZh ? '钱包已断开' : 'Wallet disconnected'
      });
    } catch (error) {
      console.error('断开钱包失败:', error);
    }
  };
  
  const loadBalances = async (walletAddress: string) => {
    try {
      // 加载 AIT 余额
      const ait = await AITContract.getBalance(walletAddress);
      setAitBalance(ait);
      
      // 加载 AIZC 余额
      const aizc = await AIZCContract.getBalance(walletAddress);
      setAizcBalance(aizc);
      
      // 加载 AIT 价格
      const price = await AITContract.getBasePrice();
      setAitPrice(price);
    } catch (error) {
      console.error('加载余额失败:', error);
    }
  };
  
  const handleRefresh = async () => {
    if (!address) return;
    
    setIsRefreshing(true);
    try {
      await loadBalances(address);
      toast({
        title: isZh ? '刷新成功' : 'Refreshed',
        description: isZh ? '余额已更新' : 'Balance updated'
      });
    } catch (error) {
      toast({
        title: isZh ? '刷新失败' : 'Refresh Failed',
        description: isZh ? '无法更新余额' : 'Failed to update balance',
        variant: 'destructive'
      });
    } finally {
      setIsRefreshing(false);
    }
  };
  
  const copyAddress = () => {
    navigator.clipboard.writeText(address);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
    
    toast({
      title: isZh ? '已复制' : 'Copied',
      description: isZh ? '地址已复制到剪贴板' : 'Address copied to clipboard'
    });
  };
  
  const totalUsdValue = aitBalance * aitPrice + aizcBalance * 0.1; // 假设 AIZC 价格为 0.1 USD
  
  // 未连接钱包时的界面
  if (!isConnected) {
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
              ? '连接您的 Aptos 钱包以开始管理 AIT 和 AIZC 代币' 
              : 'Connect your Aptos wallet to start managing AIT and AIZC tokens'
            }
          </p>

          <Button 
            onClick={connectWallet}
            size="lg"
            className="w-full"
            disabled={isLoading}
          >
            <Wallet className="h-5 w-5 mr-2" />
            {isLoading ? (isZh ? '连接中...' : 'Connecting...') : (isZh ? '连接钱包' : 'Connect Wallet')}
          </Button>
          
          <p className="text-sm text-gray-500 mt-4">
            {isZh ? '推荐使用 Petra 钱包' : 'Petra Wallet Recommended'}
          </p>
        </div>
      </div>
    );
  }
  
  // 已连接钱包时的界面
  return (
    <div className="container mx-auto px-4 py-8">
      {/* 钱包头部 */}
      <Card className="mb-6">
        <CardContent className="pt-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center space-x-3">
              <div className="w-12 h-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
                <Wallet className="h-6 w-6 text-white" />
              </div>
              <div>
                <p className="text-sm text-gray-500">{isZh ? '我的钱包' : 'My Wallet'}</p>
                <div className="flex items-center space-x-2">
                  <p className="font-mono text-sm">{ContractUtils.formatAddress(address)}</p>
                  <button onClick={copyAddress} className="text-gray-400 hover:text-gray-600">
                    {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                  </button>
                </div>
              </div>
            </div>
            
            <div className="flex items-center space-x-2">
              <Button
                variant="outline"
                size="sm"
                onClick={handleRefresh}
                disabled={isRefreshing}
              >
                <RefreshCw className={`h-4 w-4 ${isRefreshing ? 'animate-spin' : ''}`} />
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={disconnectWallet}
              >
                {isZh ? '断开' : 'Disconnect'}
              </Button>
            </div>
          </div>
          
          {/* 总资产 */}
          <div className="text-center py-6">
            <div className="flex items-center justify-center space-x-2 mb-2">
              <p className="text-sm text-gray-500">{isZh ? '总资产价值' : 'Total Assets'}</p>
              <button onClick={() => setBalanceHidden(!balanceHidden)}>
                {balanceHidden ? <EyeOff className="h-4 w-4 text-gray-400" /> : <Eye className="h-4 w-4 text-gray-400" />}
              </button>
            </div>
            <p className="text-4xl font-bold">
              {balanceHidden ? '****' : `$${ContractUtils.formatAmount(totalUsdValue, 2)}`}
            </p>
          </div>
          
          {/* 操作按钮 */}
          <div className="grid grid-cols-2 gap-3">
            <Button className="w-full">
              <Send className="h-4 w-4 mr-2" />
              {isZh ? '发送' : 'Send'}
            </Button>
            <Button variant="outline" className="w-full">
              <ArrowDownToLine className="h-4 w-4 mr-2" />
              {isZh ? '接收' : 'Receive'}
            </Button>
          </div>
        </CardContent>
      </Card>
      
      {/* 代币列表 */}
      <Tabs defaultValue="tokens" className="w-full">
        <TabsList className="grid w-full grid-cols-2">
          <TabsTrigger value="tokens">
            <Coins className="h-4 w-4 mr-2" />
            {isZh ? '代币' : 'Tokens'}
          </TabsTrigger>
          <TabsTrigger value="history">
            <History className="h-4 w-4 mr-2" />
            {isZh ? '历史' : 'History'}
          </TabsTrigger>
        </TabsList>
        
        <TabsContent value="tokens" className="space-y-3">
          {/* AIT 代币 */}
          <Card>
            <CardContent className="pt-6">
              <div className="flex items-center justify-between">
                <div className="flex items-center space-x-3">
                  <div className="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center">
                    <span className="text-blue-600 font-bold">AIT</span>
                  </div>
                  <div>
                    <p className="font-semibold">AI Token</p>
                    <p className="text-sm text-gray-500">
                      {balanceHidden ? '****' : ContractUtils.formatAmount(aitBalance, 4)} AIT
                    </p>
                  </div>
                </div>
                <div className="text-right">
                  <p className="font-semibold">
                    {balanceHidden ? '****' : `$${ContractUtils.formatAmount(aitBalance * aitPrice, 2)}`}
                  </p>
                  <p className="text-sm text-gray-500">${ContractUtils.formatAmount(aitPrice, 6)}</p>
                </div>
              </div>
            </CardContent>
          </Card>
          
          {/* AIZC 代币 */}
          <Card>
            <CardContent className="pt-6">
              <div className="flex items-center justify-between">
                <div className="flex items-center space-x-3">
                  <div className="w-10 h-10 bg-purple-100 rounded-full flex items-center justify-center">
                    <span className="text-purple-600 font-bold">AIZC</span>
                  </div>
                  <div>
                    <p className="font-semibold">AI Zone Coin</p>
                    <p className="text-sm text-gray-500">
                      {balanceHidden ? '****' : ContractUtils.formatAmount(aizcBalance, 4)} AIZC
                    </p>
                  </div>
                </div>
                <div className="text-right">
                  <p className="font-semibold">
                    {balanceHidden ? '****' : `$${ContractUtils.formatAmount(aizcBalance * 0.1, 2)}`}
                  </p>
                  <p className="text-sm text-gray-500">$0.10</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
        
        <TabsContent value="history">
          <Card>
            <CardContent className="pt-6">
              <p className="text-center text-gray-500">
                {isZh ? '暂无交易记录' : 'No transaction history'}
              </p>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default WalletPageEnhanced;
