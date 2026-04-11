import { useState, useEffect } from 'react';
import { useAccount } from 'wagmi';
import { ArrowLeftRight, ArrowDown, Clock, CheckCircle, XCircle, ExternalLink } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/hooks/useLanguage';
import { useCrossChainBridge } from '@/hooks/useCrossChainBridge';
import { useAptosAccount } from '@/hooks/useAptosAccount';

export function BridgePage() {
  const { isZh } = useLanguage();
  const { address } = useAccount();
  const { bridgeToAptos, bridging, progress, usdcBalance, usdcAllowance, history, refreshHistory } = useCrossChainBridge();
  const { aptosAccount, balance: aptosBalance } = useAptosAccount();

  const [amount, setAmount] = useState('');

  useEffect(() => {
    const interval = setInterval(() => {
      if (history.some(tx => tx.status === 'pending' || tx.status === 'signed')) {
        refreshHistory();
      }
    }, 5000);

    return () => clearInterval(interval);
  }, [history, refreshHistory]);

  const handleBridge = async () => {
    try {
      await bridgeToAptos(amount);
      setAmount('');
    } catch (error) {
      // 错误已在hook中处理
    }
  };

  const needsApproval = parseFloat(usdcAllowance) < parseFloat(amount || '0');
  const canBridge = address && aptosAccount && amount && parseFloat(amount) > 0 && parseFloat(amount) <= parseFloat(usdcBalance);

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      {/* 桥接卡片 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center">
            <ArrowLeftRight className="w-5 h-5 mr-2" />
            {isZh ? '跨链桥接' : 'Cross-Chain Bridge'}
          </CardTitle>
          <p className="text-sm text-gray-600">
            {isZh ? '将Arbitrum上的USDC转移到本地APTOS链' : 'Transfer USDC from Arbitrum to local APTOS chain'}
          </p>
        </CardHeader>

        <CardContent className="space-y-6">
          {/* 源链 */}
          <div>
            <Label>{isZh ? '从' : 'From'}</Label>
            <div className="border rounded-lg p-4 bg-gray-50 mt-2">
              <div className="flex items-center justify-between mb-2">
                <span className="font-medium">Arbitrum Sepolia</span>
                <Badge>测试网</Badge>
              </div>
              <Input
                type="number"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                placeholder="0.00"
                className="text-2xl font-bold bg-white"
                disabled={bridging}
              />
              <div className="flex justify-between mt-2 text-sm text-gray-600">
                <span>USDC</span>
                <button
                  onClick={() => setAmount(usdcBalance)}
                  className="text-blue-600 hover:underline"
                  disabled={bridging}
                >
                  {isZh ? '余额' : 'Balance'}: {parseFloat(usdcBalance).toFixed(2)} USDC
                </button>
              </div>
              {needsApproval && amount && (
                <div className="mt-2 text-xs text-orange-600">
                  {isZh ? '需要授权USDC' : 'USDC approval required'}
                </div>
              )}
            </div>
          </div>

          {/* 箭头 */}
          <div className="flex justify-center">
            <div className="bg-blue-100 rounded-full p-3">
              <ArrowDown className="w-6 h-6 text-blue-600" />
            </div>
          </div>

          {/* 目标链 */}
          <div>
            <Label>{isZh ? '到' : 'To'}</Label>
            <div className="border rounded-lg p-4 bg-gray-50 mt-2">
              <div className="flex items-center justify-between mb-2">
                <span className="font-medium">APTOS (本地链)</span>
                <Badge variant="secondary">主网</Badge>
              </div>
              <div className="text-2xl font-bold text-gray-900">
                {amount || '0.00'}
              </div>
              <div className="text-sm text-gray-600 mt-2 space-y-1">
                <div>wUSDC</div>
                <div className="truncate">
                  {isZh ? '接收地址' : 'Recipient'}: {aptosAccount?.aptos_address?.substring(0, 20)}...
                </div>
                <div>
                  {isZh ? '当前余额' : 'Current Balance'}: {aptosBalance?.formattedBalance || '0'} wUSDC
                </div>
              </div>
            </div>
          </div>

          {/* 交易信息 */}
          <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4 text-sm">
            <div className="flex justify-between mb-1">
              <span>{isZh ? '预计手续费' : 'Est. Fee'}</span>
              <span>~0.5 USDC</span>
            </div>
            <div className="flex justify-between mb-1">
              <span>{isZh ? '预计时间' : 'Est. Time'}</span>
              <span>~2 {isZh ? '分钟' : 'minutes'}</span>
            </div>
            <div className="flex justify-between">
              <span>{isZh ? '你将收到' : 'You will receive'}</span>
              <span className="font-bold">
                {amount ? (parseFloat(amount) - 0.5).toFixed(2) : '0.00'} wUSDC
              </span>
            </div>
          </div>

          {/* 进度显示 */}
          {bridging && (
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
              <div className="flex items-center">
                <div className="animate-spin rounded-full h-5 w-5 border-2 border-blue-600 border-t-transparent mr-3"></div>
                <span className="text-blue-700">{progress}</span>
              </div>
            </div>
          )}

          {/* 操作按钮 */}
          <Button
            onClick={handleBridge}
            disabled={bridging || !canBridge}
            className="w-full"
            size="lg"
          >
            {bridging ? (
              <>
                <div className="animate-spin rounded-full h-5 w-5 border-2 border-white border-t-transparent mr-2"></div>
                {progress}
              </>
            ) : (
              <>
                <ArrowLeftRight className="w-5 h-5 mr-2" />
                {needsApproval && amount
                  ? (isZh ? '授权并桥接' : 'Approve & Bridge')
                  : (isZh ? '开始桥接' : 'Start Bridge')}
              </>
            )}
          </Button>
        </CardContent>
      </Card>

      {/* 桥接历史 */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg">
            {isZh ? '桥接历史' : 'Bridge History'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {history.length === 0 ? (
            <div className="text-center text-gray-500 py-8">
              {isZh ? '暂无桥接记录' : 'No bridge transactions yet'}
            </div>
          ) : (
            <div className="space-y-3">
              {history.map((tx) => (
                <div
                  key={tx.nonce}
                  className="border rounded-lg p-4 hover:bg-gray-50 transition-colors"
                >
                  <div className="flex items-center justify-between mb-2">
                    <div className="flex items-center space-x-2">
                      {tx.status === 'completed' && <CheckCircle className="w-5 h-5 text-green-600" />}
                      {tx.status === 'failed' && <XCircle className="w-5 h-5 text-red-600" />}
                      {(tx.status === 'pending' || tx.status === 'signed') && (
                        <Clock className="w-5 h-5 text-yellow-600 animate-pulse" />
                      )}
                      <span className="font-medium">
                        {parseFloat(tx.amount) / 1e6} USDC
                      </span>
                    </div>
                    <Badge
                      variant={
                        tx.status === 'completed' ? 'default' :
                        tx.status === 'failed' ? 'destructive' :
                        'secondary'
                      }
                    >
                      {tx.status}
                    </Badge>
                  </div>

                  <div className="text-sm text-gray-600 space-y-1">
                    <div className="flex items-center justify-between">
                      <span>Arbitrum TX:</span>
                      <a
                        href={`https://sepolia.arbiscan.io/tx/${tx.evmTxHash}`}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-blue-600 hover:underline flex items-center"
                      >
                        {tx.evmTxHash.substring(0, 10)}...
                        <ExternalLink className="w-3 h-3 ml-1" />
                      </a>
                    </div>
                    {tx.aptosTxHash && (
                      <div className="flex items-center justify-between">
                        <span>APTOS TX:</span>
                        <span className="font-mono">
                          {tx.aptosTxHash.substring(0, 10)}...
                        </span>
                      </div>
                    )}
                    <div className="text-xs text-gray-500">
                      {new Date(tx.createdAt).toLocaleString()}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
