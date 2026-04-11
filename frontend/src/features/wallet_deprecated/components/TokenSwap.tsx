import React, { useState, useEffect } from 'react';
import { useAccount, useBalance, useWriteContract, useWaitForTransactionReceipt } from 'wagmi';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { ArrowDownUp, Loader2, CheckCircle2, AlertCircle } from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';
import { ethers } from 'ethers';

// 桥接合约地址 (需要配置)
const BRIDGE_CONTRACT_ADDRESS = import.meta.env.VITE_BRIDGE_CONTRACT_ADDRESS || '0x...';
const BRIDGE_ABI = [
  {
    name: 'lockTokens',
    type: 'function',
    stateMutability: 'payable',
    inputs: [
      { name: 'amount', type: 'uint256' },
      { name: 'aptosAddress', type: 'string' }
    ],
    outputs: [{ name: 'nonce', type: 'bytes32' }]
  }
];

// 支持的代币映射 (Arbitrum → AIZC)
const TOKEN_MAPPING = [
  {
    from: { symbol: 'USDC', name: 'USD Coin', address: '0xaf88d065e77c8cC2239327C5EDb3A432268e5831', decimals: 6 },
    to: { symbol: 'wUSDC', name: 'Wrapped USDC (AIZC)', decimals: 6 },
    rate: 1,
  },
  {
    from: { symbol: 'USDT', name: 'Tether USD', address: '0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9', decimals: 6 },
    to: { symbol: 'wUSDT', name: 'Wrapped USDT (AIZC)', decimals: 6 },
    rate: 1,
  },
];

interface TokenSwapProps {
  onClose?: () => void;
}

const TokenSwap: React.FC<TokenSwapProps> = ({ onClose }) => {
  const { isZh } = useLanguage();
  const { address, connector } = useAccount();
  const { data: ethBalance } = useBalance({ address });

  const [fromAmount, setFromAmount] = useState('');
  const [toAmount, setToAmount] = useState('');
  const [aptosAddress, setAptosAddress] = useState('');
  const [selectedToken, setSelectedToken] = useState(0);
  const [isSwapping, setIsSwapping] = useState(false);
  const [swapStatus, setSwapStatus] = useState<'idle' | 'pending' | 'success' | 'error'>('idle');
  const [errorMsg, setErrorMsg] = useState('');
  const [txNonce, setTxNonce] = useState('');
  const [tokenBalance, setTokenBalance] = useState('0');

  const currentMapping = TOKEN_MAPPING[selectedToken];
  const exchangeRate = currentMapping.rate;

  const { writeContractAsync } = useWriteContract();

  // 查询选中代币的余额
  useEffect(() => {
    const fetchTokenBalance = async () => {
      if (!address || !connector) return;

      try {
        const provider = await connector.getProvider();
        const ethersProvider = new ethers.BrowserProvider(provider as any);

        const tokenContract = new ethers.Contract(
          currentMapping.from.address,
          ['function balanceOf(address) view returns (uint256)'],
          ethersProvider
        );

        const balance = await tokenContract.balanceOf(address);
        const formatted = ethers.formatUnits(balance, currentMapping.from.decimals);
        setTokenBalance(formatted);
      } catch (error) {
        console.error('Failed to fetch token balance:', error);
        setTokenBalance('0');
      }
    };

    fetchTokenBalance();
  }, [address, connector, selectedToken, currentMapping]);

  // 自动获取 AIZC 链地址 (使用当前连接的钱包地址)
  useEffect(() => {
    // 直接使用当前连接的钱包地址作为AIZC地址
    // 因为EVM地址和APTOS地址是相同的
    if (address) {
      setAptosAddress(address);
    }
  }, [address]);

  // 自动计算兑换数量
  useEffect(() => {
    if (fromAmount) {
      const amount = parseFloat(fromAmount);
      if (!isNaN(amount)) {
        setToAmount((amount * exchangeRate).toFixed(6));
      }
    } else {
      setToAmount('');
    }
  }, [fromAmount, exchangeRate]);

  // 执行跨链转换
  const handleSwap = async () => {
    if (!address || !fromAmount || !aptosAddress) {
      setErrorMsg(isZh ? '请填写所有必填字段' : 'Please fill all required fields');
      return;
    }

    setIsSwapping(true);
    setSwapStatus('pending');
    setErrorMsg('');

    try {
      // 1. 在 Arbitrum 上锁定代币
      const amountWei = BigInt(Math.floor(parseFloat(fromAmount) * 1e18));

      const hash = await writeContractAsync({
        address: BRIDGE_CONTRACT_ADDRESS as `0x${string}`,
        abi: BRIDGE_ABI,
        functionName: 'lockTokens',
        args: [amountWei, aptosAddress],
        value: amountWei, // 如果是 ETH
      });

      // 2. 等待交易确认
      console.log('Transaction hash:', hash);

      // 3. 通知后端记录桥接事件
      const response = await apiClient.post('/api/bridge/lock', {
        evmTxHash: hash,
        userAddress: address,
        aptosAddress: aptosAddress,
        amount: fromAmount,
        assetAddress: '0x0000000000000000000000000000000000000000', // ETH
      });

      setTxNonce(response.data.nonce);
      setSwapStatus('success');

      // 4. 轮询检查 Aptos 链上的铸造状态
      pollBridgeStatus(response.data.nonce);

    } catch (error: any) {
      console.error('Swap failed:', error);
      setErrorMsg(error?.message || (isZh ? '转换失败' : 'Swap failed'));
      setSwapStatus('error');
    } finally {
      setIsSwapping(false);
    }
  };

  // 轮询桥接状态
  const pollBridgeStatus = async (nonce: string) => {
    const maxAttempts = 60; // 最多轮询 5 分钟
    let attempts = 0;

    const poll = setInterval(async () => {
      attempts++;

      try {
        const response = await apiClient.get(`/api/bridge/status/${nonce}`);
        const status = response.data.status;

        if (status === 'completed') {
          clearInterval(poll);
          setSwapStatus('success');
        } else if (status === 'failed') {
          clearInterval(poll);
          setSwapStatus('error');
          setErrorMsg(isZh ? 'Aptos 链上铸造失败' : 'Aptos minting failed');
        }

        if (attempts >= maxAttempts) {
          clearInterval(poll);
        }
      } catch (error) {
        console.error('Poll status failed:', error);
      }
    }, 5000); // 每 5 秒轮询一次
  };

  return (
    <Card className="w-full max-w-md mx-auto">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <ArrowDownUp className="w-5 h-5" />
          {isZh ? '跨链转换' : 'Cross-Chain Swap'}
        </CardTitle>
        <p className="text-sm text-gray-600">
          {isZh ? '将 Arbitrum 资产转换为 AIZC 链上的代币' : 'Convert Arbitrum assets to AIZC tokens'}
        </p>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* From (Arbitrum) */}
        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-700">
            {isZh ? '从 (Arbitrum)' : 'From (Arbitrum)'}
          </label>
          <div className="flex items-center gap-2">
            <Input
              type="number"
              placeholder="0.0"
              value={fromAmount}
              onChange={(e) => setFromAmount(e.target.value)}
              className="flex-1"
            />
            <select
              value={selectedToken}
              onChange={(e) => setSelectedToken(Number(e.target.value))}
              className="flex items-center gap-2 px-3 py-2 bg-gray-100 rounded-lg border-0 font-semibold cursor-pointer"
            >
              {TOKEN_MAPPING.map((mapping, index) => (
                <option key={index} value={index}>
                  {mapping.from.symbol}
                </option>
              ))}
            </select>
          </div>
          <div className="flex items-center justify-between text-xs text-gray-500">
            <span>
              {isZh ? '余额' : 'Balance'}: {tokenBalance} {currentMapping.from.symbol}
            </span>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setFromAmount(tokenBalance)}
              className="h-6 px-2 text-xs"
            >
              {isZh ? '全部' : 'Max'}
            </Button>
          </div>
        </div>

        {/* 交换图标 */}
        <div className="flex justify-center">
          <div className="w-10 h-10 bg-gradient-to-r from-purple-500 to-pink-500 rounded-full flex items-center justify-center">
            <ArrowDownUp className="w-5 h-5 text-white" />
          </div>
        </div>

        {/* To (AIZC) */}
        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-700">
            {isZh ? '到 (AIZC)' : 'To (AIZC)'}
          </label>
          <div className="flex items-center gap-2">
            <Input
              type="number"
              placeholder="0.0"
              value={toAmount}
              readOnly
              className="flex-1 bg-gray-50"
            />
            <div className="flex items-center gap-2 px-3 py-2 bg-gray-100 rounded-lg">
              <div className="w-6 h-6 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full" />
              <span className="font-semibold">{currentMapping.to.symbol}</span>
            </div>
          </div>
        </div>

        {/* AIZC 地址 */}
        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-700">
            {isZh ? 'AIZC 接收地址' : 'AIZC Receiving Address'}
          </label>
          <Input
            type="text"
            placeholder="0x..."
            value={aptosAddress}
            onChange={(e) => setAptosAddress(e.target.value)}
          />
          <p className="text-xs text-gray-500">
            {isZh ? '请输入您的 AIZC 钱包地址' : 'Enter your AIZC wallet address'}
          </p>
        </div>


        {/* 错误信息 */}
        {errorMsg && (
          <div className="p-3 bg-red-50 border border-red-200 rounded-lg flex items-center gap-2">
            <AlertCircle className="w-4 h-4 text-red-600" />
            <span className="text-sm text-red-600">{errorMsg}</span>
          </div>
        )}

        {/* 成功信息 */}
        {swapStatus === 'success' && (
          <div className="p-3 bg-green-50 border border-green-200 rounded-lg flex items-center gap-2">
            <CheckCircle2 className="w-4 h-4 text-green-600" />
            <span className="text-sm text-green-600">
              {isZh ? '转换成功！AIZC 代币将在几分钟内到账' : 'Swap successful! AIZC tokens will arrive in a few minutes'}
            </span>
          </div>
        )}

        {/* 转换按钮 */}
        <Button
          onClick={handleSwap}
          disabled={isSwapping || !fromAmount || !aptosAddress}
          className="w-full bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700"
        >
          {isSwapping ? (
            <>
              <Loader2 className="w-4 h-4 mr-2 animate-spin" />
              {isZh ? '转换中...' : 'Swapping...'}
            </>
          ) : (
            <>{isZh ? '开始转换' : 'Start Swap'}</>
          )}
        </Button>

        {/* 查看历史 */}
        {txNonce && (
          <Button
            variant="outline"
            onClick={() => window.open(`/console/wallet/bridge-history?nonce=${txNonce}`, '_blank')}
            className="w-full"
          >
            {isZh ? '查看转换状态' : 'View Swap Status'}
          </Button>
        )}
      </CardContent>
    </Card>
  );
};

export default TokenSwap;
