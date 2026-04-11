import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { minerApi, type MinerProfile, type MinerAccount, type MinerReward, type MinerVM, type MinerSettings } from '../services/api/miner';
import { toast } from 'sonner';

// 查询键
const MINER_KEYS = {
  profile: ['miner', 'profile'] as const,
  accounts: ['miner', 'accounts'] as const,
  rewards: ['miner', 'rewards'] as const,
  vms: ['miner', 'vms'] as const,
  gatewayStats: ['miner', 'gateway', 'stats'] as const,
};

// 获取矿工信息
export function useMinerProfile() {
  return useQuery({
    queryKey: MINER_KEYS.profile,
    queryFn: () => minerApi.getProfile(),
    retry: 2,
  });
}

// 获取账号列表
export function useMinerAccounts() {
  return useQuery({
    queryKey: MINER_KEYS.accounts,
    queryFn: () => minerApi.getAccounts(),
    retry: 2,
  });
}

// 获取收益列表
export function useMinerRewards() {
  return useQuery({
    queryKey: MINER_KEYS.rewards,
    queryFn: () => minerApi.getRewards(),
    retry: 2,
  });
}

// 获取VM列表
export function useMinerVMs() {
  return useQuery({
    queryKey: MINER_KEYS.vms,
    queryFn: () => minerApi.getVMs(),
    retry: 2,
  });
}

// 获取网关统计
export function useMinerGatewayStats() {
  return useQuery({
    queryKey: MINER_KEYS.gatewayStats,
    queryFn: () => minerApi.getGatewayStats(),
    retry: 2,
    refetchInterval: 30000, // 30秒刷新一次
  });
}

// 注册矿工
export function useRegisterMiner() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: minerApi.register,
    onSuccess: () => {
      toast.success('矿工注册成功');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.profile });
    },
    onError: (error: any) => {
      toast.error(`注册失败: ${error.message}`);
    },
  });
}

// 更新设置
export function useUpdateMinerSettings() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: minerApi.updateSettings,
    onSuccess: () => {
      toast.success('设置更新成功');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.profile });
    },
    onError: (error: any) => {
      toast.error(`更新失败: ${error.message}`);
    },
  });
}

// 创建VM
export function useCreateMinerVM() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: minerApi.createVM,
    onSuccess: () => {
      toast.success('VM创建成功');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.vms });
    },
    onError: (error: any) => {
      toast.error(`创建失败: ${error.message}`);
    },
  });
}

// 扩缩容VM
export function useScaleMinerVM() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ vmId, config }: { vmId: string; config: { cpu?: number; memory?: number; storage?: number } }) =>
      minerApi.scaleVM(vmId, config),
    onSuccess: () => {
      toast.success('VM扩缩容成功');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.vms });
    },
    onError: (error: any) => {
      toast.error(`扩缩容失败: ${error.message}`);
    },
  });
}

// 删除VM
export function useDeleteMinerVM() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: minerApi.deleteVM,
    onSuccess: () => {
      toast.success('VM删除成功');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.vms });
    },
    onError: (error: any) => {
      toast.error(`删除失败: ${error.message}`);
    },
  });
}

// 提现收益
export function useWithdrawMinerRewards() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: minerApi.withdrawRewards,
    onSuccess: () => {
      toast.success('提现申请已提交');
      queryClient.invalidateQueries({ queryKey: MINER_KEYS.rewards });
    },
    onError: (error: any) => {
      toast.error(`提现失败: ${error.message}`);
    },
  });
}
