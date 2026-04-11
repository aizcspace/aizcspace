/**
 * 工作空间创建对话框 - 集成 AIZC 计费
 */

import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useToast } from '@/hooks/use-toast';
import { Loader2, Plus, Cpu, HardDrive, MemoryStick, Clock, Wallet, AlertTriangle } from 'lucide-react';

interface WorkspacePricing {
  pricing_id: string;
  workspace_type: string;
  price_aizc: number;
  cpu_cores: number;
  memory_gb: number;
  storage_gb: number;
  hourly_rate_aizc: number;
  description: string;
}

interface CreateWorkspaceDialogProps {
  projectId: string;
  onSuccess?: () => void;
}

export function CreateWorkspaceDialog({ projectId, onSuccess }: CreateWorkspaceDialogProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [name, setName] = useState('');
  const [workspaceType, setWorkspaceType] = useState('basic');
  const { toast } = useToast();
  const queryClient = useQueryClient();

  // 获取用户 AIZC 余额
  const { data: balanceData } = useQuery({
    queryKey: ['aizc-balance'],
    queryFn: async () => {
      const res = await fetch('/api/v1/billing/wallets/balance');
      return res.json();
    },
  });

  const userBalance = parseFloat(balanceData?.balance || 0);

  // 获取工作空间定价
  const pricingOptions: WorkspacePricing[] = [
    {
      pricing_id: '1',
      workspace_type: 'basic',
      price_aizc: 100,
      cpu_cores: 1,
      memory_gb: 2,
      storage_gb: 10,
      hourly_rate_aizc: 0.5,
      description: '基础工作空间：适合个人开发'
    },
    {
      pricing_id: '2',
      workspace_type: 'standard',
      price_aizc: 300,
      cpu_cores: 2,
      memory_gb: 4,
      storage_gb: 20,
      hourly_rate_aizc: 1.5,
      description: '标准工作空间：适合小型项目'
    },
    {
      pricing_id: '3',
      workspace_type: 'professional',
      price_aizc: 800,
      cpu_cores: 4,
      memory_gb: 8,
      storage_gb: 50,
      hourly_rate_aizc: 4.0,
      description: '专业工作空间：适合中型项目'
    },
    {
      pricing_id: '4',
      workspace_type: 'enterprise',
      price_aizc: 2000,
      cpu_cores: 8,
      memory_gb: 16,
      storage_gb: 100,
      hourly_rate_aizc: 10.0,
      description: '企业工作空间：适合大型项目'
    }
  ];

  const selectedPricing = pricingOptions.find(p => p.workspace_type === workspaceType);

  // 创建工作空间
  const createMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/v2/projects/${projectId}/aizc/workspace`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          name,
          type: workspaceType,
        }),
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.detail || '创建失败');
      }

      return res.json();
    },
    onSuccess: (data) => {
      toast({
        title: '创建成功！',
        description: `已扣除 ${data.creation_fee} AIZC，工作空间正在启动...`,
      });
      queryClient.invalidateQueries({ queryKey: ['aizc-balance'] });
      queryClient.invalidateQueries({ queryKey: ['workspace', projectId] });
      setIsOpen(false);
      setName('');
      if (onSuccess) onSuccess();
    },
    onError: (error: Error) => {
      toast({
        title: '创建失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!name.trim()) {
      toast({
        title: '请输入工作空间名称',
        variant: 'destructive',
      });
      return;
    }

    if (!selectedPricing) {
      toast({
        title: '请选择工作空间类型',
        variant: 'destructive',
      });
      return;
    }

    // 检查余额
    if (userBalance < selectedPricing.price_aizc) {
      toast({
        title: 'AIZC 余额不足',
        description: `需要 ${selectedPricing.price_aizc} AIZC，当前余额 ${userBalance.toFixed(2)} AIZC`,
        variant: 'destructive',
      });
      return;
    }

    createMutation.mutate();
  };

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>
        <Button>
          <Plus className="h-4 w-4 mr-2" />
          创建工作空间
        </Button>
      </DialogTrigger>

      <DialogContent className="sm:max-w-2xl">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>创建 AIZC 工作空间</DialogTitle>
            <DialogDescription>
              选择工作空间配置，将使用 AIZC 支付创建费用和按小时计费
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            {/* 余额显示 */}
            <Alert>
              <Wallet className="h-4 w-4" />
              <AlertDescription>
                当前 AIZC 余额: <strong>{userBalance.toFixed(2)} AIZC</strong>
              </AlertDescription>
            </Alert>

            {/* 工作空间名称 */}
            <div className="space-y-2">
              <Label htmlFor="name">工作空间名称</Label>
              <Input
                id="name"
                placeholder="例如：我的开发环境"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            {/* 工作空间类型 */}
            <div className="space-y-2">
              <Label>工作空间类型</Label>
              <div className="grid grid-cols-2 gap-3">
                {pricingOptions.map((pricing) => (
                  <Card
                    key={pricing.workspace_type}
                    className={`cursor-pointer transition-all ${
                      workspaceType === pricing.workspace_type
                        ? 'ring-2 ring-primary'
                        : 'hover:shadow-md'
                    }`}
                    onClick={() => setWorkspaceType(pricing.workspace_type)}
                  >
                    <CardContent className="pt-4">
                      <div className="space-y-2">
                        <div className="flex items-center justify-between">
                          <h4 className="font-semibold capitalize">{pricing.workspace_type}</h4>
                          {workspaceType === pricing.workspace_type && (
                            <Badge>已选择</Badge>
                          )}
                        </div>

                        <div className="space-y-1 text-sm text-muted-foreground">
                          <div className="flex items-center gap-2">
                            <Cpu className="h-4 w-4" />
                            {pricing.cpu_cores} 核 CPU
                          </div>
                          <div className="flex items-center gap-2">
                            <MemoryStick className="h-4 w-4" />
                            {pricing.memory_gb} GB 内存
                          </div>
                          <div className="flex items-center gap-2">
                            <HardDrive className="h-4 w-4" />
                            {pricing.storage_gb} GB 存储
                          </div>
                        </div>

                        <div className="pt-2 border-t space-y-1">
                          <div className="flex justify-between text-sm">
                            <span>创建费用</span>
                            <span className="font-semibold">{pricing.price_aizc} AIZC</span>
                          </div>
                          <div className="flex justify-between text-sm">
                            <span className="flex items-center gap-1">
                              <Clock className="h-3 w-3" />
                              每小时
                            </span>
                            <span className="font-semibold">{pricing.hourly_rate_aizc} AIZC</span>
                          </div>
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            </div>

            {/* 费用预估 */}
            {selectedPricing && (
              <Alert>
                <AlertDescription className="space-y-2">
                  <div className="font-semibold">费用预估</div>
                  <div className="grid grid-cols-2 gap-2 text-sm">
                    <div>创建费用:</div>
                    <div className="text-right font-medium">{selectedPricing.price_aizc} AIZC</div>

                    <div>每小时:</div>
                    <div className="text-right font-medium">{selectedPricing.hourly_rate_aizc} AIZC</div>

                    <div>每天 (24h):</div>
                    <div className="text-right font-medium">
                      {(selectedPricing.hourly_rate_aizc * 24).toFixed(2)} AIZC
                    </div>

                    <div>每月 (30d):</div>
                    <div className="text-right font-medium">
                      {(selectedPricing.hourly_rate_aizc * 24 * 30).toFixed(2)} AIZC
                    </div>
                  </div>

                  {userBalance < selectedPricing.price_aizc && (
                    <div className="flex items-center gap-2 text-destructive pt-2">
                      <AlertTriangle className="h-4 w-4" />
                      <span className="text-sm">余额不足，请先充值</span>
                    </div>
                  )}
                </AlertDescription>
              </Alert>
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setIsOpen(false)}>
              取消
            </Button>
            <Button
              type="submit"
              disabled={createMutation.isPending || (selectedPricing && userBalance < selectedPricing.price_aizc)}
            >
              {createMutation.isPending && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
              创建并支付
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
