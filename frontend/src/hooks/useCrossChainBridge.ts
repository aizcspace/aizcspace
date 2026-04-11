import { useState, useCallback, useEffect } from 'react';
import { useAccount } from 'wagmi';
import { ethers } from 'ethers';
import { toast } from 'sonner';
import { useAptosAccount } from './useAptosAccount';

const BRIDGE_ADDRESS = import.meta.env.VITE_ARBITRUM_BRIDGE_ADDRESS || '0x0000000000000000000000000000000000000000';
const USDC_ADDRESS = '0x75faf114eafb1BDbe2F0316DF893fd58CE46AA4d';

const BRIDGE_ABI = [
  'function lock(address asset, uint256 amount, bytes32 aptosRecipient) returns (uint64 nonce)',
  'event Lock(address indexed user, address indexed asset, uint256 amount, uint64 indexed nonce)'
];

const ERC20_ABI = [
  'function approve(address spender, uint256 amount) returns (bool)',
  'function allowance(address owner, address spender) view returns (uint256)',
  'function balanceOf(address account) view returns (uint256)'
];

export interface BridgeTransaction {
  nonce: string;
  status: 'pending' | 'signed' | 'minted' | 'completed' | 'failed';
  evmTxHash: string;
  aptosTxHash?: string;
  amount: string;
  userAddress: string;
  createdAt: string;
  updatedAt: string;
}

export function useCrossChainBridge() {
  const { address, connector } = useAccount();
  const { aptosAccount } = useAptosAccount();
  const [bridging, setBridging] = useState(false);
  const [progress, setProgress] = useState<string>('');
  const [usdcBalance, setUsdcBalance] = useState('0');
  const [usdcAllowance, setUsdcAllowance] = useState('0');
  const [history, setHistory] = useState<BridgeTransaction[]>([]);

  // 查询USDC余额
  const fetchUsdcBalance = useCallback(async () => {
    if (!address || !connector) return;

    try {
      const provider = await connector.getProvider();
      const ethersProvider = new ethers.BrowserProvider(provider as any);
      const usdcContract = new ethers.Contract(USDC_ADDRESS, ERC20_ABI, ethersProvider);
      const balance = await usdcContract.balanceOf(address);
      setUsdcBalance(ethers.formatUnits(balance, 6));
    } catch (error) {
      console.error('查询USDC余额失败:', error);
    }
  }, [address, connector]);

  // 查询USDC授权额度
  const fetchUsdcAllowance = useCallback(async () => {
    if (!address || !connector) return;

    try {
      const provider = await connector.getProvider();
      const ethersProvider = new ethers.BrowserProvider(provider as any);
      const usdcContract = new ethers.Contract(USDC_ADDRESS, ERC20_ABI, ethersProvider);
      const allowance = await usdcContract.allowance(address, BRIDGE_ADDRESS);
      setUsdcAllowance(ethers.formatUnits(allowance, 6));
    } catch (error) {
      console.error('查询USDC授权失败:', error);
    }
  }, [address, connector]);

  // 查询桥接历史
  const fetchHistory = useCallback(async () => {
    if (!address) return;

    try {
      const response = await fetch(`/api/bridge/history?address=${address}`);
      const data = await response.json();
      setHistory(data.transactions || []);
    } catch (error) {
      console.error('查询桥接历史失败:', error);
    }
  }, [address]);

  useEffect(() => {
    fetchUsdcBalance();
    fetchUsdcAllowance();
    fetchHistory();
  }, [fetchUsdcBalance, fetchUsdcAllowance, fetchHistory]);

  // 授权USDC
  const approveUsdc = useCallback(async (amount: string) => {
    if (!address || !connector) {
      toast.error('请先连接钱包');
      return false;
    }

    try {
      setProgress('授权USDC...');
      const provider = await connector.getProvider();
      const ethersProvider = new ethers.BrowserProvider(provider as any);
      const signer = await ethersProvider.getSigner();
      const usdcContract = new ethers.Contract(USDC_ADDRESS, ERC20_ABI, signer);

      const tx = await usdcContract.approve(
        BRIDGE_ADDRESS,
        ethers.parseUnits(amount, 6)
      );
      await tx.wait();

      await fetchUsdcAllowance();
      toast.success('USDC授权成功');
      return true;
    } catch (error: any) {
      console.error('授权USDC失败:', error);
      toast.error(`授权失败: ${error.message}`);
      return false;
    }
  }, [address, connector, fetchUsdcAllowance]);

  // 桥接到APTOS
  const bridgeToAptos = useCallback(async (amount: string) => {
    if (!address || !connector || !aptosAccount) {
      toast.error('请先连接钱包');
      return;
    }

    setBridging(true);
    setProgress('准备中...');

    try {
      const provider = await connector.getProvider();
      const ethersProvider = new ethers.BrowserProvider(provider as any);
      const signer = await ethersProvider.getSigner();

      // 1. 检查授权
      const amountWei = ethers.parseUnits(amount, 6);
      const allowanceWei = ethers.parseUnits(usdcAllowance, 6);

      if (allowanceWei < amountWei) {
        const approved = await approveUsdc(amount);
        if (!approved) {
          setBridging(false);
          setProgress('');
          return;
        }
      }

      // 2. 调用Lock
      setProgress('锁定资产...');
      const bridgeContract = new ethers.Contract(BRIDGE_ADDRESS, BRIDGE_ABI, signer);

      // 将APTOS地址转为bytes32
      const aptosAddressHex = aptosAccount.aptos_address.startsWith('0x')
        ? aptosAccount.aptos_address
        : '0x' + aptosAccount.aptos_address;
      const aptosRecipientBytes32 = ethers.zeroPadValue(aptosAddressHex, 32);

      const lockTx = await bridgeContract.lock(
        USDC_ADDRESS,
        amountWei,
        aptosRecipientBytes32
      );

      const receipt = await lockTx.wait();

      // 提取nonce
      const lockEvent = receipt.events?.find((e: any) => e.event === 'Lock');
      const nonce = lockEvent?.args?.nonce;

      console.log(`✅ Lock成功，Nonce: ${nonce}`);

      // 3. 等待APTOS铸造
      setProgress('等待跨链确认...');
      const aptosHash = await pollForMint(nonce.toString());

      toast.success(`桥接成功！APTOS交易: ${aptosHash.substring(0, 10)}...`);

      // 刷新数据
      await fetchUsdcBalance();
      await fetchHistory();

      return aptosHash;
    } catch (error: any) {
      console.error('桥接失败:', error);
      toast.error(`桥接失败: ${error.message}`);
      throw error;
    } finally {
      setBridging(false);
      setProgress('');
    }
  }, [address, connector, aptosAccount, usdcAllowance, approveUsdc, fetchUsdcBalance, fetchHistory]);

  return {
    bridgeToAptos,
    approveUsdc,
    bridging,
    progress,
    usdcBalance,
    usdcAllowance,
    history,
    refreshBalance: fetchUsdcBalance,
    refreshHistory: fetchHistory
  };
}

async function pollForMint(nonce: string): Promise<string> {
  for (let i = 0; i < 60; i++) {
    try {
      const response = await fetch(`/api/bridge/status/${nonce}`);
      const data = await response.json();

      if (data.status === 'completed' && data.aptosTxHash) {
        return data.aptosTxHash;
      }

      if (data.status === 'failed') {
        throw new Error('桥接失败，请联系支持');
      }
    } catch (error) {
      console.error('查询桥接状态失败:', error);
    }

    await new Promise(resolve => setTimeout(resolve, 2000));
  }

  throw new Error('等待超时，请稍后查看桥接历史');
}
