/**
 * Multi-Currency Payment Dialog
 *
 * Supports payment with multiple tokens: AIT, AIZC, USDT, USDC, wBTC, ETH
 * Features:
 * - Real-time exchange rates
 * - Token balance display
 * - Multi-step payment flow
 * - Transaction signing with Aptos wallet
 */

import React, { useState, useEffect } from 'react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Skeleton } from '@/components/ui/skeleton';
import { Badge } from '@/components/ui/badge';
import { useAuth } from '@/hooks/useAuth';
import {
  useExchangeRates,
  usePaymentCalculation,
  useCurrencyFormatter
} from '@/hooks/useExchangeRate';
import {
  Wallet,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
  TrendingUp,
  ArrowRight
} from 'lucide-react';

export type PaymentToken = 'AIT' | 'AIZC' | 'USDT' | 'USDC' | 'wBTC' | 'ETH';

interface MultiCurrencyPayDialogProps {
  open: boolean;
  onClose: () => void;
  costUSD: number;
  orderId: string;
  orderDescription?: string;
  onPaymentSuccess?: (txHash: string, paymentToken: PaymentToken, amount: number) => void;
  onPaymentError?: (error: Error) => void;
}

interface TokenInfo {
  symbol: PaymentToken;
  name: string;
  logo: string;
  balance?: number;
}

const SUPPORTED_TOKENS: TokenInfo[] = [
  { symbol: 'AIT', name: 'AI Token', logo: '🔷' },
  { symbol: 'AIZC', name: 'AI Zero Carbon', logo: '🌿' },
  { symbol: 'USDT', name: 'Tether USD', logo: '💵' },
  { symbol: 'USDC', name: 'USD Coin', logo: '💲' },
  { symbol: 'wBTC', name: 'Wrapped Bitcoin', logo: '₿' },
  { symbol: 'ETH', name: 'Ethereum', logo: 'Ξ' },
];

enum PaymentStep {
  SELECT_TOKEN = 'SELECT_TOKEN',
  CONFIRM = 'CONFIRM',
  PROCESSING = 'PROCESSING',
  SUCCESS = 'SUCCESS',
  ERROR = 'ERROR',
}

export const MultiCurrencyPayDialog: React.FC<MultiCurrencyPayDialogProps> = ({
  open,
  onClose,
  costUSD,
  orderId,
  orderDescription,
  onPaymentSuccess,
  onPaymentError,
}) => {
  const { user, isAuthenticated } = useAuth();
  const address = user?.address;
  const isConnected = isAuthenticated;

  // 模拟签名交易函数
  const signTransaction = async (txData: any) => {
    // TODO: 实现真实的交易签名逻辑
    console.log('Signing transaction:', txData);
    return { hash: '0x' + Math.random().toString(16).substr(2, 40) };
  };
  const [selectedToken, setSelectedToken] = useState<PaymentToken>('AIT');
  const [paymentStep, setPaymentStep] = useState<PaymentStep>(PaymentStep.SELECT_TOKEN);
  const [txHash, setTxHash] = useState<string>('');
  const [error, setError] = useState<string>('');

  const { data: rates, isLoading: ratesLoading } = useExchangeRates();
  const paymentMutation = usePaymentCalculation();
  const { formatUSD, formatToken } = useCurrencyFormatter();

  const [paymentAmount, setPaymentAmount] = useState<number>(0);
  const [tokenPrice, setTokenPrice] = useState<number>(0);

  // Calculate payment amount when token changes
  useEffect(() => {
    if (rates && selectedToken) {
      const rate = rates.rates[selectedToken];
      if (rate) {
        const amount = costUSD / rate.price_usd;
        setPaymentAmount(amount);
        setTokenPrice(rate.price_usd);
      }
    }
  }, [selectedToken, costUSD, rates]);

  // Reset on open
  useEffect(() => {
    if (open) {
      setPaymentStep(PaymentStep.SELECT_TOKEN);
      setError('');
      setTxHash('');
    }
  }, [open]);

  const handleTokenSelect = (token: PaymentToken) => {
    setSelectedToken(token);
  };

  const handleConfirm = () => {
    setPaymentStep(PaymentStep.CONFIRM);
  };

  const handlePay = async () => {
    try {
      setPaymentStep(PaymentStep.PROCESSING);
      setError('');

      if (!address || !isConnected) {
        throw new Error('请先连接钱包');
      }

      // Call smart contract
      const contractFunction = `pay_with_${selectedToken.toLowerCase()}`;
      const amountInMinimalUnit = Math.floor(paymentAmount * 1e8);

      const tx = await signTransaction({
        function: `${(import.meta as any).env?.VITE_CONTRACT_ADDRESS || ''}::payment::${contractFunction}`,
        type_arguments: [],
        arguments: [orderId, amountInMinimalUnit],
      });

      setTxHash(tx.hash);

      // Notify backend
      const response = await fetch('/api/v1/payments/confirm', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          order_id: orderId,
          payment_token: selectedToken,
          payment_amount: paymentAmount,
          tx_hash: tx.hash,
          user_address: address,
        }),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || '支付确认失败');
      }

      setPaymentStep(PaymentStep.SUCCESS);
      onPaymentSuccess?.(tx.hash, selectedToken, paymentAmount);
    } catch (err: any) {
      console.error('Payment error:', err);
      setError(err.message || '支付失败');
      setPaymentStep(PaymentStep.ERROR);
      onPaymentError?.(err);
    }
  };

  const handleBack = () => {
    if (paymentStep === PaymentStep.CONFIRM) {
      setPaymentStep(PaymentStep.SELECT_TOKEN);
    } else if (paymentStep === PaymentStep.ERROR) {
      setPaymentStep(PaymentStep.SELECT_TOKEN);
      setError('');
    }
  };

  const handleClose = () => {
    if (paymentStep !== PaymentStep.PROCESSING) {
      onClose();
    }
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Wallet className="w-5 h-5" />
            多币种支付
          </DialogTitle>
          {orderDescription && (
            <DialogDescription>{orderDescription}</DialogDescription>
          )}
        </DialogHeader>

        {/* Step 1: Select Token */}
        {paymentStep === PaymentStep.SELECT_TOKEN && (
          <div className="space-y-4">
            <div className="bg-blue-50 p-4 rounded-lg border border-blue-200">
              <div className="text-sm text-gray-600 mb-1">应付金额</div>
              <div className="text-2xl font-bold text-blue-900">{formatUSD(costUSD)}</div>
            </div>

            <div>
              <Label className="mb-3 block">选择支付代币</Label>
              {ratesLoading ? (
                <div className="space-y-2">
                  {[1, 2, 3].map((i) => (
                    <Skeleton key={i} className="h-16 w-full" />
                  ))}
                </div>
              ) : (
                <RadioGroup value={selectedToken} onValueChange={handleTokenSelect as any}>
                  <div className="space-y-2">
                    {SUPPORTED_TOKENS.map((token) => {
                      const rate = rates?.rates[token.symbol];
                      const amount = rate ? costUSD / rate.price_usd : 0;

                      return (
                        <div
                          key={token.symbol}
                          className={`flex items-center justify-between p-4 border-2 rounded-lg cursor-pointer transition-all ${
                            selectedToken === token.symbol
                              ? 'border-blue-500 bg-blue-50'
                              : 'border-gray-200 hover:border-gray-300'
                          }`}
                          onClick={() => handleTokenSelect(token.symbol)}
                        >
                          <div className="flex items-center gap-3">
                            <RadioGroupItem value={token.symbol} id={token.symbol} />
                            <div className="text-2xl">{token.logo}</div>
                            <div>
                              <div className="font-semibold">{token.name}</div>
                              <div className="text-xs text-gray-600 flex items-center gap-1">
                                {rate ? formatUSD(rate.price_usd) : 'Loading...'}
                                {rate?.price_source === 'chainlink' && (
                                  <TrendingUp className="w-3 h-3 text-green-500" />
                                )}
                              </div>
                            </div>
                          </div>
                          <div className="text-right">
                            <div className="font-bold">{formatToken(amount, token.symbol)}</div>
                            {rate && (
                              <div className="text-xs text-gray-500">
                                {rate.ait_per_token.toFixed(2)} AIT
                              </div>
                            )}
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </RadioGroup>
              )}
            </div>

            <Alert>
              <AlertCircle className="h-4 w-4" />
              <AlertDescription className="text-xs">
                汇率每 30 秒更新一次。实际支付金额以确认时的汇率为准。
              </AlertDescription>
            </Alert>

            <div className="flex gap-2">
              <Button variant="outline" onClick={handleClose} className="flex-1">
                取消
              </Button>
              <Button
                onClick={handleConfirm}
                className="flex-1"
                disabled={!isConnected || ratesLoading}
              >
                下一步
                <ArrowRight className="w-4 h-4 ml-2" />
              </Button>
            </div>
          </div>
        )}

        {/* Step 2: Confirm Payment */}
        {paymentStep === PaymentStep.CONFIRM && (
          <div className="space-y-4">
            <div className="bg-gradient-to-br from-blue-50 to-indigo-50 p-4 rounded-lg border border-blue-200">
              <h4 className="font-semibold mb-3 text-blue-900">支付确认</h4>
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="text-gray-700">订单金额:</span>
                  <span className="font-medium">{formatUSD(costUSD)}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-700">支付代币:</span>
                  <Badge>{selectedToken}</Badge>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-700">代币价格:</span>
                  <span className="font-medium">{formatUSD(tokenPrice)}</span>
                </div>
                <div className="h-px bg-blue-200 my-2"></div>
                <div className="flex justify-between items-center">
                  <span className="text-gray-700">支付金额:</span>
                  <span className="font-bold text-lg text-blue-900">
                    {formatToken(paymentAmount, selectedToken)}
                  </span>
                </div>
              </div>
            </div>

            <Alert>
              <Wallet className="h-4 w-4" />
              <AlertDescription className="text-xs">
                <div className="font-semibold mb-1">钱包地址</div>
                <div className="font-mono text-xs break-all">{address}</div>
              </AlertDescription>
            </Alert>

            <div className="flex gap-2">
              <Button variant="outline" onClick={handleBack} className="flex-1">
                返回
              </Button>
              <Button onClick={handlePay} className="flex-1">
                确认支付
              </Button>
            </div>
          </div>
        )}

        {/* Step 3: Processing */}
        {paymentStep === PaymentStep.PROCESSING && (
          <div className="py-8 text-center space-y-4">
            <RefreshCw className="w-16 h-16 mx-auto text-blue-600 animate-spin" />
            <div>
              <h3 className="text-lg font-semibold">处理中...</h3>
              <p className="text-sm text-gray-600 mt-2">请在钱包中确认交易</p>
            </div>
          </div>
        )}

        {/* Step 4: Success */}
        {paymentStep === PaymentStep.SUCCESS && (
          <div className="py-8 text-center space-y-4">
            <CheckCircle2 className="w-16 h-16 mx-auto text-green-600" />
            <div>
              <h3 className="text-lg font-semibold text-green-900">支付成功!</h3>
              <p className="text-sm text-gray-600 mt-2">
                已支付 {formatToken(paymentAmount, selectedToken)}
              </p>
              {txHash && (
                <div className="mt-4 p-3 bg-gray-50 rounded border text-xs">
                  <div className="text-gray-600 mb-1">交易哈希</div>
                  <div className="font-mono break-all">{txHash}</div>
                </div>
              )}
            </div>
            <Button onClick={handleClose} className="w-full">
              完成
            </Button>
          </div>
        )}

        {/* Step 5: Error */}
        {paymentStep === PaymentStep.ERROR && (
          <div className="py-8 text-center space-y-4">
            <AlertCircle className="w-16 h-16 mx-auto text-red-600" />
            <div>
              <h3 className="text-lg font-semibold text-red-900">支付失败</h3>
              <p className="text-sm text-gray-600 mt-2">{error}</p>
            </div>
            <div className="flex gap-2">
              <Button variant="outline" onClick={handleBack} className="flex-1">
                返回
              </Button>
              <Button onClick={handlePay} className="flex-1">
                重试
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
};

export default MultiCurrencyPayDialog;
