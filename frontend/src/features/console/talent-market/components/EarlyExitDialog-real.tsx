/**
 * 提前退出对话框组件 - 真实 Aptos 钱包集成版本
 */

import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { useToast } from '@/hooks/use-toast';
import { ToastAction } from '@/components/ui/toast';
import { useWallet } from '@/hooks/useWallet';
import { linearVestingService } from '@/services/linearVestingService-real';
import type { VestingInfo } from '@/services/linearVestingService-real';
import { CONTRACT_ADDRESSES } from '@/config/aptos';
import { Loader2, AlertTriangle, Info } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { getExplorerUrl } from '@/config/aptos';

interface EarlyExitDialogProps {
  vesting: VestingInfo;
  onSuccess?: () => void;
}

export function EarlyExitDialog({ vesting, onSuccess }: EarlyExitDialogProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [isProcessing, setIsProcessing] = useState(false);
  const [reason, setReason] = useState('');
  const [confirmText, setConfirmText] = useState('');
  const { toast } = useToast();
  const { connected, signAndSubmitTransaction } = useWallet();

  // 计算惩罚金额
  const unvestedAmount = vesting.totalAmount - vesting.vestedAmount;
  const burnAmount = unvestedAmount * 0.5;
  const treasuryAmount = unvestedAmount * 0.25;
  const minerRewardAmount = unvestedAmount * 0.25;

  const handleEarlyExit = async () => {
    if (!connected) {
      toast({
        title: '未连接钱包',
        description: '请先连接 Aptos 钱包',
        variant: 'destructive',
      });
      return;
    }

    if (confirmText !== '我确认提前退出') {
      toast({
        title: '确认文本不正确',
        description: '请输入 "我确认提前退出" 以继续',
        variant: 'destructive',
      });
      return;
    }

    if (!reason.trim()) {
      toast({
        title: '请填写退出原因',
        description: '退出原因是必填项',
        variant: 'destructive',
      });
      return;
    }

    setIsProcessing(true);

    try {
      // 调用真实的智能合约
      const result = await linearVestingService.earlyExit(
        signAndSubmitTransaction,
        CONTRACT_ADDRESSES.TREASURY,
        CONTRACT_ADDRESSES.HONEST_MINER_POOL
      );

      toast({
        title: '提前退出成功',
        description: `已领取 ${result.claimedAmount.toLocaleString()} 代币`,
        action: (
          <ToastAction altText="查看交易" onClick={() => window.open(getExplorerUrl('transaction', result.txHash), '_blank')}>
            查看交易
          </ToastAction>
        ),
      });

      // 同步到后端（记录退出原因）
      try {
        await fetch('/api/talent/vesting/early-exit-sync', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            txHash: result.txHash,
            reason,
            ...result,
          }),
        });
      } catch (syncError) {
        console.error('Failed to sync early exit to backend:', syncError);
      }

      setIsOpen(false);
      if (onSuccess) onSuccess();
    } catch (error) {
      console.error('Early exit failed:', error);
      toast({
        title: '提前退出失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    } finally {
      setIsProcessing(false);
    }
  };

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" size="lg" className="w-full" disabled={!connected}>
          <AlertTriangle className="h-5 w-5 mr-2" />
          提前退出
        </Button>
      </DialogTrigger>

      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-orange-600">
            <AlertTriangle className="h-5 w-5" />
            提前退出释放计划
          </DialogTitle>
          <DialogDescription>
            提前退出将受到惩罚，请仔细阅读以下信息
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4 py-4">
          {/* 警告信息 */}
          <Alert variant="destructive">
            <AlertTriangle className="h-4 w-4" />
            <AlertDescription>
              <strong>重要提示：</strong>提前退出将对未释放的代币执行惩罚分配。
              此操作不可撤销，请谨慎考虑。
            </AlertDescription>
          </Alert>

          {/* 当前状态 */}
          <div className="space-y-3">
            <h4 className="font-medium text-sm">当前释放状态</h4>

            <div className="grid grid-cols-2 gap-3">
              <div className="p-3 bg-muted/50 rounded-lg">
                <p className="text-xs text-muted-foreground mb-1">已释放</p>
                <p className="text-lg font-bold text-green-600">
                  {vesting.vestedAmount.toLocaleString()}
                </p>
              </div>

              <div className="p-3 bg-muted/50 rounded-lg">
                <p className="text-xs text-muted-foreground mb-1">未释放</p>
                <p className="text-lg font-bold text-orange-600">
                  {unvestedAmount.toLocaleString()}
                </p>
              </div>
            </div>
          </div>

          {/* 惩罚分配 */}
          <div className="space-y-3">
            <h4 className="font-medium text-sm">未释放部分将按以下方式分配</h4>

            <div className="space-y-2">
              <div className="flex justify-between items-center p-2 bg-red-50 dark:bg-red-950 rounded">
                <div className="flex items-center gap-2">
                  <Badge variant="destructive" className="text-xs">
                    销毁 50%
                  </Badge>
                  <span className="text-sm">永久销毁</span>
                </div>
                <span className="text-sm font-medium">{burnAmount.toLocaleString()}</span>
              </div>

              <div className="flex justify-between items-center p-2 bg-blue-50 dark:bg-blue-950 rounded">
                <div className="flex items-center gap-2">
                  <Badge variant="secondary" className="text-xs">
                    国库 25%
                  </Badge>
                  <span className="text-sm">转入国库</span>
                </div>
                <span className="text-sm font-medium">{treasuryAmount.toLocaleString()}</span>
              </div>

              <div className="flex justify-between items-center p-2 bg-green-50 dark:bg-green-950 rounded">
                <div className="flex items-center gap-2">
                  <Badge variant="outline" className="text-xs">
                    矿工 25%
                  </Badge>
                  <span className="text-sm">奖励诚实矿工</span>
                </div>
                <span className="text-sm font-medium">{minerRewardAmount.toLocaleString()}</span>
              </div>
            </div>
          </div>

          {/* 您将获得 */}
          <Alert>
            <Info className="h-4 w-4" />
            <AlertDescription>
              <strong>您将获得：</strong>已释放的{' '}
              {vesting.vestedAmount.toLocaleString()} 代币将全额转入您的钱包。
            </AlertDescription>
          </Alert>

          {/* 退出原因 */}
          <div className="space-y-2">
            <Label htmlFor="reason">
              退出原因 <span className="text-red-500">*</span>
            </Label>
            <Textarea
              id="reason"
              placeholder="请说明提前退出的原因..."
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              rows={3}
              className="resize-none"
            />
          </div>

          {/* 确认输入 */}
          <div className="space-y-2">
            <Label htmlFor="confirm">
              确认操作 <span className="text-red-500">*</span>
            </Label>
            <Input
              id="confirm"
              placeholder='请输入 "我确认提前退出"'
              value={confirmText}
              onChange={(e) => setConfirmText(e.target.value)}
            />
            <p className="text-xs text-muted-foreground">
              输入 "我确认提前退出" 以确认此操作
            </p>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => setIsOpen(false)}>
            取消
          </Button>
          <Button
            variant="destructive"
            onClick={handleEarlyExit}
            disabled={isProcessing || confirmText !== '我确认提前退出' || !reason.trim()}
          >
            {isProcessing && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
            确认提前退出
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
