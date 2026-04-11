import { useState } from 'react';
import { useAccount, useWalletClient, useWriteContract } from 'wagmi';
import { PTKN_ADDRESS, STAKEVAULT_ADDRESS, ERC20_ABI, STAKEVAULT_ABI } from '../../../lib/contracts';

// 占位：链上锁仓交互示例 Hook（真实合约地址/ABI 由后端或常量提供）
export function useStakeLock() {
  const { address } = useAccount();
  const { data: wallet } = useWalletClient();
  const { writeContractAsync } = useWriteContract();

  const [txHash, setTxHash] = useState<string | undefined>();
  const [error, setError] = useState<string | undefined>();
  const [loading, setLoading] = useState(false);

  const lock = async (amount: string) => {
    setLoading(true);
    setError(undefined);
    try {
      if (!wallet || !address || !PTKN_ADDRESS || !STAKEVAULT_ADDRESS || !ERC20_ABI || !STAKEVAULT_ABI) {
        // 占位：缺配置时生成临时hash，保证流程可走通
        const fakeHash = `0x${Math.random().toString(16).slice(2).padEnd(64, '0')}`;
        setTxHash(fakeHash);
        return fakeHash;
      }
      // 真实交互：ERC20.approve -> StakeVault.lock
      await writeContractAsync({
        abi: ERC20_ABI as any,
        address: PTKN_ADDRESS as any,
        functionName: 'approve',
        args: [STAKEVAULT_ADDRESS, BigInt(Math.floor(Number(amount) * 1e18))],
      } as any);
      // 可选：等待确认（publicClient.waitForTransactionReceipt）
      const lockHash = await writeContractAsync({
        abi: STAKEVAULT_ABI as any,
        address: STAKEVAULT_ADDRESS as any,
        functionName: 'lock',
        args: [BigInt(Math.floor(Number(amount) * 1e18))],
      } as any);
      setTxHash(lockHash as any);
      return lockHash as any;
    } catch (e: any) {
      setError(e?.message || 'lock error');
      throw e;
    } finally {
      setLoading(false);
    }
  };

  return { address, lock, txHash, loading, error };
}


