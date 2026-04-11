import React, { useState } from 'react';
import { useConnect, useDisconnect } from 'wagmi';
import { injected, walletConnect, coinbaseWallet } from 'wagmi/connectors';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { 
  Wallet, 
  Shield, 
  Plus,
  CheckCircle,
  AlertCircle
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';

interface WalletConnectModalProps {
  open: boolean;
  onClose: () => void;
}

const WalletConnectModal: React.FC<WalletConnectModalProps> = ({ open, onClose }) => {
  const { isZh } = useLanguage();
  const { connect, isPending, error } = useConnect();
  const { disconnect } = useDisconnect();
  const [connecting, setConnecting] = useState(false);
  const [selectedConnector, setSelectedConnector] = useState<string | null>(null);

  if (!open) return null;

  const walletOptions = [
    {
      id: 'metamask',
      name: 'MetaMask',
      description: isZh ? '最受欢迎的以太坊钱包' : 'The most popular Ethereum wallet',
      icon: <Wallet className="h-8 w-8" />,
      connector: injected(),
      color: 'bg-orange-500',
      isInstalled: typeof window !== 'undefined' && !!(window as any).ethereum,
    },
    {
      id: 'walletconnect',
      name: 'WalletConnect',
      description: isZh ? '连接移动钱包' : 'Connect mobile wallets',
      icon: <Shield className="h-8 w-8" />,
      connector: walletConnect({
        projectId: import.meta.env.VITE_WC_PROJECT_ID || 'demo-project-id',
        showQrModal: true,
        metadata: {
          name: 'AI Innovation Hub',
          description: 'Login via WalletConnect',
          url: typeof window !== 'undefined' ? window.location.origin : 'http://localhost:3003',
          icons: ['https://walletconnect.com/walletconnect-logo.png'],
        },
      }),
      color: 'bg-blue-500',
      isInstalled: true,
    },
    {
      id: 'coinbase',
      name: 'Coinbase Wallet',
      description: isZh ? 'Coinbase官方钱包' : 'Official Coinbase wallet',
      icon: <Plus className="h-8 w-8" />,
      connector: coinbaseWallet({
        appName: 'AI Innovation Hub',
        preference: 'eoaOnly',
      }),
      color: 'bg-purple-500',
      isInstalled: typeof window !== 'undefined' && !!(window as any).coinbaseWalletExtension,
    },
  ];

  const handleConnect = async (walletId: string) => {
    setConnecting(true);
    setSelectedConnector(walletId);
    
    try {
      const wallet = walletOptions.find(w => w.id === walletId);
      if (wallet) {
        await connect({ connector: wallet.connector });
        onClose();
      }
    } catch (err) {
      console.error('Connection failed:', err);
    } finally {
      setConnecting(false);
      setSelectedConnector(null);
    }
  };

  const handleDisconnect = () => {
    disconnect();
    onClose();
  };

  return (
    <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center space-x-2">
              <Wallet className="h-5 w-5" />
              <span>{isZh ? '连接钱包' : 'Connect Wallet'}</span>
            </CardTitle>
            <Button variant="ghost" size="sm" onClick={onClose}>
              ×
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-sm text-gray-600 text-center">
            {isZh 
              ? '选择您偏好的钱包连接方式' 
              : 'Choose your preferred wallet connection method'
            }
          </p>

          <div className="space-y-3">
            {walletOptions.map((wallet) => (
              <Button
                key={wallet.id}
                variant="outline"
                className="w-full h-auto p-4 flex items-center space-x-4 justify-start"
                onClick={() => handleConnect(wallet.id)}
                disabled={connecting || isPending}
              >
                <div className={`w-12 h-12 ${wallet.color} rounded-full flex items-center justify-center text-white`}>
                  {wallet.icon}
                </div>
                <div className="flex-1 text-left">
                  <div className="font-medium">{wallet.name}</div>
                  <div className="text-sm text-gray-500">{wallet.description}</div>
                  {!wallet.isInstalled && wallet.id === 'metamask' && (
                    <div className="text-xs text-orange-600 mt-1">
                      {isZh ? '需要安装MetaMask' : 'MetaMask required'}
                    </div>
                  )}
                </div>
                {selectedConnector === wallet.id && connecting && (
                  <div className="animate-spin">
                    <div className="w-4 h-4 border-2 border-gray-300 border-t-blue-600 rounded-full" />
                  </div>
                )}
                {selectedConnector === wallet.id && !connecting && (
                  <CheckCircle className="h-5 w-5 text-green-500" />
                )}
              </Button>
            ))}
          </div>

          {error && (
            <div className="p-3 bg-red-50 border border-red-200 rounded-lg">
              <div className="flex items-center space-x-2">
                <AlertCircle className="h-4 w-4 text-red-500" />
                <span className="text-sm text-red-700">
                  {error.message}
                </span>
              </div>
            </div>
          )}

          <div className="text-center">
            <Button
              variant="ghost"
              size="sm"
              onClick={handleDisconnect}
              className="text-gray-500"
            >
              {isZh ? '断开连接' : 'Disconnect'}
            </Button>
          </div>

          <div className="text-xs text-gray-500 text-center space-y-1">
            <p>
              {isZh 
                ? '连接钱包即表示您同意我们的' 
                : 'By connecting your wallet, you agree to our'
              }
            </p>
            <div className="flex items-center justify-center space-x-2">
              <Button variant="link" size="sm" className="p-0 h-auto text-xs">
                {isZh ? '服务条款' : 'Terms of Service'}
              </Button>
              <span>•</span>
              <Button variant="link" size="sm" className="p-0 h-auto text-xs">
                {isZh ? '隐私政策' : 'Privacy Policy'}
              </Button>
            </div>
          </div>

          <div className="text-xs text-gray-400 text-center">
            <p>
              {isZh 
                ? '支持Arbitrum One和Arbitrum Sepolia网络' 
                : 'Supports Arbitrum One and Arbitrum Sepolia networks'
              }
            </p>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default WalletConnectModal;
