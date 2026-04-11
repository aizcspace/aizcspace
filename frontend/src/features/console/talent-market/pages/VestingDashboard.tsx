/**
 * 代币释放管理仪表板
 * 用于候选人查看和管理代币释放计划
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { linearVestingService, type VestingInfo, type SalaryPayment } from '@/services/linearVestingService-real';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { VestingTimeline } from '../components/VestingTimeline';
import { ClaimTokensButton } from '../components/ClaimTokensButton-real';
import { EarlyExitDialog } from '../components/EarlyExitDialog-real';
import { PageLoading, EmptyState } from '@/components/ui/FeedbackComponents';
import { Coins, History, TrendingUp, Wallet } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useWallet } from '@/hooks/useWallet';

interface VestingDashboardProps {
  candidateId: string;
}

export function VestingDashboard({ candidateId }: VestingDashboardProps) {
  const [activeTab, setActiveTab] = useState('vesting');
  const { address, connected } = useWallet();

  // 获取释放信息
  const {
    data: vesting,
    isLoading: isLoadingVesting,
    refetch: refetchVesting,
  } = useQuery<VestingInfo | null>({
    queryKey: ['vesting-info', address],
    queryFn: async () => {
      try {
        if (!address) return null;
        return await linearVestingService.getVestingInfo(address);
      } catch (error) {
        console.error('Failed to fetch vesting info:', error);
        return null;
      }
    },
    enabled: !!address && connected,
  });

  // 获取薪资支付记录
  const {
    data: payments,
    isLoading: isLoadingPayments,
  } = useQuery<SalaryPayment[]>({
    queryKey: ['salary-payments', candidateId],
    queryFn: () => linearVestingService.getSalaryPayments(candidateId),
  });

  // 获取领取历史
  const {
    data: claimHistory,
    isLoading: isLoadingHistory,
  } = useQuery({
    queryKey: ['claim-history', candidateId],
    queryFn: () => linearVestingService.getClaimHistory(candidateId),
  });

  if (isLoadingVesting || isLoadingPayments) {
    return <PageLoading />;
  }

  // 如果未连接钱包，显示提示
  if (!connected || !address) {
    return (
      <div className="space-y-6">
        <EmptyState
          icon={<Wallet className="h-16 w-16" />}
          title="请先连接钱包"
          description="连接 Aptos 钱包以查看您的代币释放计划和薪资记录"
        />
      </div>
    );
  }

  // 计算统计数据
  const totalAizcReceived = payments?.reduce((sum, p) => sum + p.aizcAmount, 0) || 0;
  const totalProjectTokensAllocated = payments?.reduce((sum, p) => sum + p.projectTokenAmount, 0) || 0;
  const totalClaimed = vesting?.releasedAmount || 0;
  const activeVestings = payments?.filter((p) => p.vestingStatus === 'active').length || 0;

  return (
    <div className="space-y-6">
      {/* 顶部统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">AIZC 已收到</CardTitle>
            <Wallet className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{totalAizcReceived.toLocaleString()}</div>
            <p className="text-xs text-muted-foreground">立即发放</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">项目币分配</CardTitle>
            <Coins className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{totalProjectTokensAllocated.toLocaleString()}</div>
            <p className="text-xs text-muted-foreground">锁定释放</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">已领取</CardTitle>
            <TrendingUp className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-600">{totalClaimed.toLocaleString()}</div>
            <p className="text-xs text-muted-foreground">项目代币</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">活跃释放</CardTitle>
            <History className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{activeVestings}</div>
            <p className="text-xs text-muted-foreground">个释放计划</p>
          </CardContent>
        </Card>
      </div>

      {/* 主内容区域 */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="grid w-full grid-cols-3">
          <TabsTrigger value="vesting">释放计划</TabsTrigger>
          <TabsTrigger value="payments">薪资记录</TabsTrigger>
          <TabsTrigger value="history">领取历史</TabsTrigger>
        </TabsList>

        {/* Tab 1: 释放计划 */}
        <TabsContent value="vesting" className="space-y-4">
          {vesting ? (
            <>
              <Card>
                <CardHeader>
                  <CardTitle>我的释放计划</CardTitle>
                  <CardDescription>
                    180天线性释放，您可以随时领取已释放的代币
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <VestingTimeline vesting={vesting} />
                </CardContent>
              </Card>

              {/* 操作按钮 */}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <ClaimTokensButton vesting={vesting} onSuccess={refetchVesting} />
                <EarlyExitDialog vesting={vesting} onSuccess={refetchVesting} />
              </div>

              {/* 提示信息 */}
              <Alert>
                <AlertDescription>
                  💡 <strong>温馨提示：</strong>您可以随时领取已释放的代币，无需等到全部释放完成。
                  提前退出将受到惩罚，请谨慎选择。
                </AlertDescription>
              </Alert>
            </>
          ) : (
            <EmptyState
              icon={<Coins className="h-16 w-16" />}
              title="暂无释放计划"
              description="您当前没有活跃的代币释放计划"
            />
          )}
        </TabsContent>

        {/* Tab 2: 薪资记录 */}
        <TabsContent value="payments" className="space-y-4">
          {payments && payments.length > 0 ? (
            <div className="space-y-4">
              {payments.map((payment) => (
                <PaymentCard key={payment.paymentId} payment={payment} />
              ))}
            </div>
          ) : (
            <EmptyState
              icon={<Wallet className="h-16 w-16" />}
              title="暂无薪资记录"
              description="您还没有收到任何薪资"
            />
          )}
        </TabsContent>

        {/* Tab 3: 领取历史 */}
        <TabsContent value="history" className="space-y-4">
          {!isLoadingHistory && claimHistory && claimHistory.length > 0 ? (
            <Card>
              <CardHeader>
                <CardTitle>领取历史</CardTitle>
                <CardDescription>您的代币领取记录</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  {claimHistory.map((claim) => (
                    <ClaimHistoryItem key={claim.claimId} claim={claim} />
                  ))}
                </div>
              </CardContent>
            </Card>
          ) : (
            <EmptyState
              icon={<History className="h-16 w-16" />}
              title="暂无领取历史"
              description="您还没有领取过代币"
            />
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
}

// ================================================================
// 薪资记录卡片
// ================================================================

interface PaymentCardProps {
  payment: SalaryPayment;
}

function PaymentCard({ payment }: PaymentCardProps) {
  const statusColors = {
    pending: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
    partial: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
    completed: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    failed: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
  };

  const vestingStatusColors = {
    pending: 'secondary',
    active: 'default',
    completed: 'outline',
    early_exit: 'destructive',
    failed: 'destructive',
  } as const;

  return (
    <Card>
      <CardContent className="pt-6">
        <div className="space-y-4">
          {/* 头部信息 */}
          <div className="flex justify-between items-start">
            <div>
              <h3 className="font-semibold">{payment.metadata?.jobTitle || '职位薪资'}</h3>
              <p className="text-sm text-muted-foreground">
                {new Date(payment.createdAt).toLocaleDateString('zh-CN')}
              </p>
            </div>
            <Badge className={statusColors[payment.paymentStatus]}>
              {payment.paymentStatus === 'completed'
                ? '已完成'
                : payment.paymentStatus === 'partial'
                ? '进行中'
                : '待处理'}
            </Badge>
          </div>

          {/* AIZC 薪资 */}
          {payment.aizcAmount > 0 && (
            <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
              <div>
                <p className="text-sm font-medium">AIZC 薪资</p>
                <p className="text-xs text-muted-foreground">立即发放</p>
              </div>
              <div className="text-right">
                <p className="text-lg font-bold">{payment.aizcAmount.toLocaleString()}</p>
                <Badge variant={payment.aizcStatus === 'completed' ? 'default' : 'secondary'} className="text-xs">
                  {payment.aizcStatus === 'completed' ? '已到账' : '处理中'}
                </Badge>
              </div>
            </div>
          )}

          {/* 项目币薪资 */}
          {payment.projectTokenAmount > 0 && (
            <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
              <div>
                <p className="text-sm font-medium">
                  {payment.projectTokenSymbol || '项目代币'}
                </p>
                <p className="text-xs text-muted-foreground">180天线性释放</p>
              </div>
              <div className="text-right">
                <p className="text-lg font-bold">{payment.projectTokenAmount.toLocaleString()}</p>
                <Badge variant={vestingStatusColors[payment.vestingStatus]} className="text-xs">
                  {payment.vestingStatus === 'active'
                    ? '释放中'
                    : payment.vestingStatus === 'completed'
                    ? '已完成'
                    : payment.vestingStatus === 'early_exit'
                    ? '已退出'
                    : '待开始'}
                </Badge>
              </div>
            </div>
          )}

          {/* 释放进度 */}
          {payment.vestingStatus === 'active' && payment.projectTokenAmount > 0 && (
            <div className="space-y-2">
              <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">已领取</span>
                <span className="font-medium">{payment.totalClaimedAmount.toLocaleString()}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">未领取</span>
                <span className="font-medium">
                  {(payment.totalVestedAmount - payment.totalClaimedAmount).toLocaleString()}
                </span>
              </div>
            </div>
          )}

          {/* 交易哈希 */}
          {payment.aizcTxHash && (
            <div className="pt-2 border-t">
              <p className="text-xs text-muted-foreground mb-1">AIZC 交易哈希</p>
              <p className="text-xs font-mono break-all">{payment.aizcTxHash}</p>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}

// ================================================================
// 领取历史项
// ================================================================

interface ClaimHistoryItemProps {
  claim: any;
}

function ClaimHistoryItem({ claim }: ClaimHistoryItemProps) {
  return (
    <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
      <div>
        <p className="font-medium">{claim.amount.toLocaleString()} 代币</p>
        <p className="text-xs text-muted-foreground">
          {new Date(claim.timestamp * 1000).toLocaleString('zh-CN')}
        </p>
        <p className="text-xs text-muted-foreground">
          第 {claim.daysElapsed} 天 · {claim.vestedPercentage.toFixed(1)}% 已释放
        </p>
      </div>
      <div className="text-right">
        <Badge variant={claim.status === 'completed' ? 'default' : 'secondary'}>
          {claim.status === 'completed' ? '成功' : '处理中'}
        </Badge>
        <p className="text-xs text-muted-foreground mt-1 font-mono">
          {claim.txHash.substring(0, 10)}...
        </p>
      </div>
    </div>
  );
}
