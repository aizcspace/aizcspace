/**
 * 代币领取按钮组件 - 真实 Aptos 钱包集成版本
 */

import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { useToast } from '@/hooks/use-toast';
import { useWallet } from '@/hooks/useWallet';
import { linearVestingService } from '@/services/linearVestingService-real';
import type { VestingInfo } from '@/services/linearVestingService-real';
import { Loader2, Coins, CheckCircle } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { getExplorerUrl } from '@/config/aptos';

interface ClaimTokensButtonProps {
  vesting: VestingInfo;
  onSuccess?: () => void;
}

export function ClaimTokensButton({ vesting, onSuccess }: ClaimTokensButtonProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [isClaiming, setIsClaiming] = useState(false);
  const [txHash, setTxHash] = useState<string | null>(null);
  const { toast } = useToast();
  const { connected, signAndSubmitTransaction } = useWallet();

  const canClaim = vesting.claimableAmount > 0;

  const handleClaim = async () => {
    if (!connected) {
      toast({
        title: '未连接钱包',
        description: '请先连接 Aptos 钱包',
        variant: 'destructive',
      });
      return;
    }

    setIsClaiming(true);

    try {
      // 调用真实的智能合约
      const result = await linearVestingService.claimVested(signAndSubmitTransaction);

      setTxHash(result.txHash);

      toast({
        title: '领取成功！',
        description: `成功领取 ${result.amount.toLocaleString()} 项目代币`,
      });

      // 等待3秒后关闭对话框
      setTimeout(() => {
        setIsOpen(false);
        setTxHash(null);
        if (onSuccess) onSuccess();
      }, 3000);
    } catch (error) {
      console.error('Claim failed:', error);
      toast({
        title: '领取失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    } finally {
      setIsClaiming(false);
    }
  };

  return (
    <>
      <Button
        onClick={() => setIsOpen(true)}
        disabled={!canClaim || !connected}
        size="lg"
        className="w-full"
      >
        <Coins className="h-5 w-5 mr-2" />
        {!connected
          ? '请先连接钱包'
          : canClaim
          ? `领取 ${vesting.claimableAmount.toLocaleString()} 代币`
          : '暂无可领取代币'}
      </Button>

      <Dialog open={isOpen} onOpenChange={setIsOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>领取代币</DialogTitle>
            <DialogDescription>
              确认领取已释放的项目代币
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            {!txHash ? (
              <>
                {/* 领取信息 */}
                <div className="space-y-3">
                  <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
                    <span className="text-sm text-muted-foreground">可领取数量</span>
                    <span className="text-lg font-bold text-primary">
                      {vesting.claimableAmount.toLocaleString()}
                    </span>
                  </div>

                  <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
                    <span className="text-sm text-muted-foreground">释放进度</span>
                    <Badge variant="secondary">
                      {vesting.vestingPercentage.toFixed(1)}%
                    </Badge>
                  </div>

                  <div className="flex justify-between items-center p-3 bg-muted/50 rounded-lg">
                    <span className="text-sm text-muted-foreground">已过天数</span>
                    <span className="text-sm font-medium">
                      {vesting.daysElapsed} / 180 天
                    </span>
                  </div>
                </div>

                {/* 提示信息 */}
                <div className="p-3 bg-blue-50 dark:bg-blue-950 rounded-lg border border-blue-200 dark:border-blue-800">
                  <p className="text-sm text-blue-800 dark:text-blue-200">
                    💡 领取后，代币将立即转入您的钱包。您可以随时回来领取新释放的代币。
                  </p>
                </div>
              </>
            ) : (
              /* 成功状态 */
              <div className="flex flex-col items-center justify-center py-6 space-y-4">
                <CheckCircle className="h-16 w-16 text-green-600" />
                <div className="text-center">
                  <h3 className="text-lg font-semibold">领取成功！</h3>
                  <p className="text-sm text-muted-foreground mt-2">
                    代币已转入您的钱包
                  </p>
                </div>

                <div className="w-full p-3 bg-muted/50 rounded-lg">
                  <p className="text-xs text-muted-foreground mb-1">交易哈希</p>
                  <p className="text-xs font-mono break-all">{txHash}</p>
                  <Button
                    variant="link"
                    size="sm"
                    className="mt-2 p-0 h-auto"
                    onClick={() => window.open(getExplorerUrl('transaction', txHash), '_blank')}
                  >
                    在区块链浏览器中查看 →
                  </Button>
                </div>
              </div>
            )}
          </div>

          <DialogFooter>
            {!txHash ? (
              <>
                <Button variant="outline" onClick={() => setIsOpen(false)}>
                  取消
                </Button>
                <Button onClick={handleClaim} disabled={isClaiming}>
                  {isClaiming && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
                  确认领取
                </Button>
              </>
            ) : (
              <Button onClick={() => setIsOpen(false)} className="w-full">
                完成
              </Button>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
