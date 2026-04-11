import { useState } from 'react';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { X, Wallet, AlertCircle, CheckCircle } from 'lucide-react';

interface WalletBindingModalProps {
  isOpen: boolean;
  onClose: () => void;
  onBind: (walletData: { address: string; provider: string; chainId: number }) => Promise<void>;
  userId: string;
  userEmail: string;
  loading?: boolean;
}

export function WalletBindingModal({
  isOpen,
  onClose,
  onBind,
  userEmail,
  loading = false
}: WalletBindingModalProps) {
  const [walletAddress, setWalletAddress] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  const handleBind = async () => {
    if (!walletAddress) {
      setError('请输入钱包地址');
      return;
    }

    if (!walletAddress.startsWith('0x') || walletAddress.length !== 42) {
      setError('请输入有效的以太坊钱包地址');
      return;
    }

    try {
      setError(null);
      setSuccess(null);
      
      await onBind({
        address: walletAddress,
        provider: 'metamask', // 默认MetaMask
        chainId: 1 // 默认以太坊主网
      });
      
      setSuccess('钱包绑定成功！');
      setTimeout(() => {
        onClose();
      }, 2000);
    } catch (error: any) {
      setError(error.message || '钱包绑定失败');
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-semibold">绑定钱包</CardTitle>
            <Button
              variant="ghost"
              size="sm"
              onClick={onClose}
              className="h-8 w-8 p-0"
            >
              <X className="h-4 w-4" />
            </Button>
          </div>
          <p className="text-sm text-gray-600 mt-2">
            为您的账户绑定钱包地址
          </p>
        </CardHeader>
        
        <CardContent>
          {/* 用户信息显示 */}
          <div className="mb-6 p-3 bg-blue-50 rounded-lg">
            <div className="text-sm text-blue-700">
              <strong>用户:</strong> {userEmail}
            </div>
            <div className="text-xs text-blue-600 mt-1">
              绑定后可以使用钱包快速登录
            </div>
          </div>

          {/* 钱包地址输入 */}
          <div className="space-y-4">
            <div>
              <Label htmlFor="walletAddress" className="text-sm font-medium">
                <Wallet className="h-4 w-4 inline mr-1" />
                钱包地址 *
              </Label>
              <Input
                id="walletAddress"
                type="text"
                value={walletAddress}
                onChange={(e) => setWalletAddress(e.target.value)}
                placeholder="0x1234...5678"
                className="font-mono"
              />
              <p className="text-xs text-gray-500 mt-1">
                请输入您的以太坊钱包地址
              </p>
            </div>

            {/* 错误信息 */}
            {error && (
              <div className="flex items-center space-x-2 text-red-600 bg-red-50 p-2 rounded-lg">
                <AlertCircle className="h-4 w-4" />
                <span className="text-sm">{error}</span>
              </div>
            )}

            {/* 成功信息 */}
            {success && (
              <div className="flex items-center space-x-2 text-green-600 bg-green-50 p-2 rounded-lg">
                <CheckCircle className="h-4 w-4" />
                <span className="text-sm">{success}</span>
              </div>
            )}

            {/* 绑定按钮 */}
            <div className="pt-4">
              <Button
                onClick={handleBind}
                className="w-full"
                disabled={loading || !walletAddress}
              >
                {loading ? (
                  <>
                    <div className="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
                    正在绑定...
                  </>
                ) : (
                  '绑定钱包'
                )}
              </Button>
            </div>
          </div>

          <div className="mt-4 text-xs text-gray-500 text-center">
            绑定后，您可以使用该钱包地址快速登录
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
