import React, { useState } from 'react';
import { useAccount, useBalance, useSendTransaction, useWriteContract } from 'wagmi';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { 
  Send, 
  AlertTriangle, 
  CheckCircle,
  Copy,
  Clock,
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { parseEther, formatEther } from 'viem';

interface Token {
  symbol: string;
  name: string;
  address: string;
  decimals: number;
  balance: string;
  usdPrice: number;
}

const SendTransaction: React.FC<{ onClose?: () => void }> = ({ onClose }) => {
  const { isZh } = useLanguage();
  const { address } = useAccount();
  const { data: ethBalance } = useBalance({ address });
  const { sendTransaction, isPending, error } = useSendTransaction();
  const { writeContractAsync } = useWriteContract();

  const [recipient, setRecipient] = useState('');
  const [amount, setAmount] = useState('');
  const [selectedToken, setSelectedToken] = useState('ETH');
  const [gasPrice, setGasPrice] = useState('20');
  const [gasLimit, setGasLimit] = useState('21000');
  const [memo, setMemo] = useState('');
  const [step, setStep] = useState<'form' | 'confirm' | 'success'>('form');

  // 模拟代币列表
  const [tokens] = useState<Token[]>([
    {
      symbol: 'ETH',
      name: 'Ethereum',
      address: '0x0000000000000000000000000000000000000000',
      decimals: 18,
      balance: ethBalance ? formatEther(ethBalance.value) : '0',
      usdPrice: 2500,
    },
    {
      symbol: 'AIZC',
      name: 'AIZC Token',
      address: '0x1234567890123456789012345678901234567890',
      decimals: 18,
      balance: '1000.0',
      usdPrice: 2.5,
    },
    {
      symbol: 'USDC',
      name: 'USD Coin',
      address: '0xA0b86a33E6441b8C4C8C0d4B0cF4B4C4C4C4C4C4C',
      decimals: 6,
      balance: '5000.0',
      usdPrice: 1.0,
    },
  ]);

  const selectedTokenData = tokens.find(t => t.symbol === selectedToken);
  const maxAmount = selectedTokenData?.balance || '0';
  const usdValue = selectedTokenData ? parseFloat(amount || '0') * selectedTokenData.usdPrice : 0;
  const estimatedGasFee = (parseFloat(gasPrice) * parseFloat(gasLimit)) / 1e9; // Convert to ETH

  const validateForm = () => {
    if (!recipient) return isZh ? '请输入接收地址' : 'Please enter recipient address';
    if (!amount) return isZh ? '请输入发送数量' : 'Please enter amount';
    if (parseFloat(amount) <= 0) return isZh ? '数量必须大于0' : 'Amount must be greater than 0';
    if (parseFloat(amount) > parseFloat(maxAmount)) return isZh ? '余额不足' : 'Insufficient balance';
    if (!/^0x[a-fA-F0-9]{40}$/.test(recipient)) return isZh ? '请输入有效的以太坊地址' : 'Please enter a valid Ethereum address';
    return null;
  };

  const handleSend = async () => {
    const validationError = validateForm();
    if (validationError) {
      alert(validationError);
      return;
    }

    if (!selectedTokenData) return;

    try {
      if (selectedToken === 'ETH') {
        // 发送ETH
        await sendTransaction({
          to: recipient as `0x${string}`,
          value: parseEther(amount),
        });
      } else {
        // ERC-20 transfer(address to, uint256 amount)
        const erc20Abi = [{
          type: 'function',
          name: 'transfer',
          stateMutability: 'nonpayable',
          inputs: [
            { name: 'to', type: 'address' },
            { name: 'amount', type: 'uint256' }
          ],
          outputs: [{ name: '', type: 'bool' }]
        }] as const;
        const token = selectedTokenData!;
        const decimals = token.decimals;
        const valueWei = BigInt(Math.floor(parseFloat(amount) * 10 ** decimals));
        await writeContractAsync({
          abi: erc20Abi,
          address: token.address as `0x${string}`,
          functionName: 'transfer',
          args: [recipient as `0x${string}`, valueWei]
        });
      }
      setStep('success');
    } catch (err) {
      console.error('Transaction failed:', err);
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };

  if (step === 'success') {
    return (
      <Card className="max-w-md mx-auto">
        <CardContent className="p-6 text-center">
          <CheckCircle className="h-16 w-16 text-green-500 mx-auto mb-4" />
          <h3 className="text-lg font-semibold mb-2">
            {isZh ? '交易已发送' : 'Transaction Sent'}
          </h3>
          <p className="text-gray-600 mb-4">
            {isZh ? '您的交易已成功提交到网络' : 'Your transaction has been successfully submitted to the network'}
          </p>
          <div className="space-y-2">
            <Button onClick={() => setStep('form')} className="w-full">
              {isZh ? '发送新交易' : 'Send New Transaction'}
            </Button>
            {onClose && (
              <Button variant="outline" onClick={onClose} className="w-full">
                {isZh ? '关闭' : 'Close'}
              </Button>
            )}
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center space-x-2">
            <Send className="h-5 w-5" />
            <span>{isZh ? '发送代币' : 'Send Tokens'}</span>
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* 代币选择 */}
          <div className="space-y-2">
            <Label>{isZh ? '选择代币' : 'Select Token'}</Label>
            <Select value={selectedToken} onValueChange={setSelectedToken}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {tokens.map((token) => (
                  <SelectItem key={token.symbol} value={token.symbol}>
                    <div className="flex items-center space-x-2">
                      <span>{token.symbol}</span>
                      <span className="text-sm text-gray-500">
                        {parseFloat(token.balance).toFixed(4)} {token.symbol}
                      </span>
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <div className="text-sm text-gray-500">
              {isZh ? '余额' : 'Balance'}: {parseFloat(maxAmount).toFixed(4)} {selectedToken}
            </div>
          </div>

          {/* 接收地址 */}
          <div className="space-y-2">
            <Label>{isZh ? '接收地址' : 'Recipient Address'}</Label>
            <div className="relative">
              <Input
                placeholder={isZh ? '0x...' : '0x...'}
                value={recipient}
                onChange={(e) => setRecipient(e.target.value)}
                className="pr-10"
              />
              <Button
                variant="ghost"
                size="sm"
                className="absolute right-2 top-1/2 transform -translate-y-1/2"
                onClick={() => copyToClipboard(recipient)}
              >
                <Copy className="h-4 w-4" />
              </Button>
            </div>
            <div className="text-sm text-gray-500">
              {isZh ? '输入接收方的钱包地址' : 'Enter the recipient wallet address'}
            </div>
          </div>

          {/* 发送数量 */}
          <div className="space-y-2">
            <Label>{isZh ? '发送数量' : 'Amount'}</Label>
            <div className="relative">
              <Input
                type="number"
                placeholder="0.0"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                className="pr-20"
              />
              <div className="absolute right-2 top-1/2 transform -translate-y-1/2 flex items-center space-x-2">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setAmount(maxAmount)}
                >
                  {isZh ? '最大' : 'MAX'}
                </Button>
                <span className="text-sm text-gray-500">{selectedToken}</span>
              </div>
            </div>
            {usdValue > 0 && (
              <div className="text-sm text-gray-500">
                ≈ {formatCurrency(usdValue)}
              </div>
            )}
          </div>

          {/* Gas设置 */}
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label>{isZh ? 'Gas价格 (Gwei)' : 'Gas Price (Gwei)'}</Label>
              <Input
                type="number"
                value={gasPrice}
                onChange={(e) => setGasPrice(e.target.value)}
              />
            </div>
            <div className="space-y-2">
              <Label>{isZh ? 'Gas限制' : 'Gas Limit'}</Label>
              <Input
                type="number"
                value={gasLimit}
                onChange={(e) => setGasLimit(e.target.value)}
              />
            </div>
          </div>

          {/* 备注 */}
          <div className="space-y-2">
            <Label>{isZh ? '备注 (可选)' : 'Memo (Optional)'}</Label>
            <Input
              placeholder={isZh ? '添加备注...' : 'Add a memo...'}
              value={memo}
              onChange={(e) => setMemo(e.target.value)}
            />
          </div>

          {/* 交易摘要 */}
          {amount && recipient && (
            <Card className="bg-gray-50">
              <CardContent className="p-4">
                <h4 className="font-medium mb-3">{isZh ? '交易摘要' : 'Transaction Summary'}</h4>
                <div className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <span>{isZh ? '发送' : 'Send'}:</span>
                    <span>{amount} {selectedToken}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>{isZh ? '到' : 'To'}:</span>
                    <span className="font-mono text-xs">{recipient.slice(0, 10)}...{recipient.slice(-8)}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>{isZh ? '网络费用' : 'Network Fee'}:</span>
                    <span>{estimatedGasFee.toFixed(6)} ETH</span>
                  </div>
                  <div className="flex justify-between font-medium">
                    <span>{isZh ? '总计' : 'Total'}:</span>
                    <span>{amount} {selectedToken} + {estimatedGasFee.toFixed(6)} ETH</span>
                  </div>
                </div>
              </CardContent>
            </Card>
          )}

          {/* 错误提示 */}
          {error && (
            <Alert variant="destructive">
              <AlertTriangle className="h-4 w-4" />
              <AlertDescription>
                {error.message}
              </AlertDescription>
            </Alert>
          )}

          {/* 操作按钮 */}
          <div className="flex space-x-3">
            {onClose && (
              <Button variant="outline" onClick={onClose} className="flex-1">
                {isZh ? '取消' : 'Cancel'}
              </Button>
            )}
            <Button
              onClick={handleSend}
              disabled={isPending || !amount || !recipient}
              className="flex-1"
            >
              {isPending ? (
                <>
                  <Clock className="h-4 w-4 mr-2 animate-spin" />
                  {isZh ? '发送中...' : 'Sending...'}
                </>
              ) : (
                <>
                  <Send className="h-4 w-4 mr-2" />
                  {isZh ? '发送' : 'Send'}
                </>
              )}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default SendTransaction;
