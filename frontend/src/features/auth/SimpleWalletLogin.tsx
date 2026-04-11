import { useState } from 'react';
import { Button } from '../../components/ui/button';
import { Wallet } from 'lucide-react';
import { useWalletAuth } from '../../hooks/useWalletAuth';

interface SimpleWalletLoginProps {
  onSuccess?: (result: any) => void;
  onError?: (error: string) => void;
}

export function SimpleWalletLogin({ onSuccess, onError }: SimpleWalletLoginProps) {
  const { connecting, error, connectAndLogin } = useWalletAuth();
  const [isConnecting, setIsConnecting] = useState(false);

  const handleConnectWallet = async () => {
    setIsConnecting(true);
    try {
      console.log('🔗 开始连接钱包...');
      
      // 尝试连接MetaMask（最常用的钱包）
      const result = await connectAndLogin('metamask');
      
      console.log('✅ 钱包连接成功:', result);
      onSuccess?.(result);
    } catch (error: any) {
      console.error('❌ 钱包连接失败:', error);
      onError?.(error.message || '钱包连接失败');
    } finally {
      setIsConnecting(false);
    }
  };

  return (
    <div className="space-y-4">
      <div className="text-center">
        <Wallet className="w-8 h-8 mx-auto mb-2 text-gray-600" />
        <h3 className="text-lg font-semibold text-gray-900 mb-1">
          连接区块链钱包
        </h3>
        <p className="text-sm text-gray-600 mb-4">
          使用您的数字钱包快速登录
        </p>
      </div>

      <Button
        onClick={handleConnectWallet}
        disabled={connecting || isConnecting}
        className="w-full h-12 bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 text-white font-medium rounded-lg shadow-lg hover:shadow-xl transition-all duration-200 flex items-center justify-center space-x-2"
      >
        {(connecting || isConnecting) ? (
          <>
            <div className="animate-spin rounded-full h-5 w-5 border-2 border-white border-t-transparent"></div>
            <span>连接中...</span>
          </>
        ) : (
          <>
            <Wallet className="h-5 w-5" />
            <span>连接钱包</span>
          </>
        )}
      </Button>

      {error && (
        <div className="text-center">
          <p className="text-sm text-red-600 bg-red-50 p-2 rounded-lg">
            {error}
          </p>
        </div>
      )}

      <div className="text-center">
        <p className="text-xs text-gray-500">
          支持 MetaMask、Coinbase、Trust、Phantom 等主流钱包
        </p>
      </div>
    </div>
  );
}
