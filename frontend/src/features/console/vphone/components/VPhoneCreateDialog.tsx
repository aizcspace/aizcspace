/**
 * VPhoneCreateDialog - 创建虚拟手机对话框
 *
 * 功能:
 * - 输入 ADB 连接信息 (IP:Port)
 * - 选择绑定的工作台 (可多选)
 * - 设备名称设置
 */

import { useState } from 'react';
import { Smartphone, Plus, Loader2 } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Checkbox } from '@/components/ui/checkbox';
import { Badge } from '@/components/ui/badge';
import { useToast } from '@/components/ui/use-toast';
import { cn } from '@/lib/utils';
import { vphoneApi } from '../services/vphoneApi';
import type { WorkbenchType } from '../types';

const WORKBENCHES: { id: WorkbenchType; name: string; color: string; desc: string }[] = [
  { id: 'dev', name: '开发工作台', color: 'bg-blue-500', desc: 'APP测试、推送通知测试' },
  { id: 'video', name: '视频工作台', color: 'bg-purple-500', desc: '短视频平台运营、直播控制' },
  { id: 'quant', name: '量化工作台', color: 'bg-green-500', desc: '交易所APP操作、2FA验证' },
  { id: 'ecommerce', name: '电商工作台', color: 'bg-orange-500', desc: '店铺管理、客服沟通' },
];

interface VPhoneCreateDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function VPhoneCreateDialog({ open, onOpenChange }: VPhoneCreateDialogProps) {
  const { toast } = useToast();
  const [isLoading, setIsLoading] = useState(false);
  const [form, setForm] = useState({
    name: '',
    serialNumber: '',
    model: 'Android Device',
    resolution: '1080x1920',
    androidVersion: '12',
    boundWorkbenches: ['dev', 'video', 'quant', 'ecommerce'] as WorkbenchType[],
  });

  const handleSubmit = async () => {
    if (!form.name || !form.serialNumber) {
      toast({
        title: '请填写完整信息',
        description: '设备名称和序列号不能为空',
        variant: 'destructive',
      });
      return;
    }

    if (form.boundWorkbenches.length === 0) {
      toast({
        title: '至少选择一个工作台',
        variant: 'destructive',
      });
      return;
    }

    setIsLoading(true);
    try {
      await vphoneApi.createDevice({
        name: form.name,
        serial_number: form.serialNumber,
        model: form.model,
        resolution: form.resolution,
        android_version: form.androidVersion,
        bound_workbenches: form.boundWorkbenches,
      });
      toast({
        title: '设备创建成功',
        description: `${form.name} 已添加到设备列表`,
      });
      onOpenChange(false);
      // 重置表单
      setForm({
        name: '',
        serialNumber: '',
        model: 'Android Device',
        resolution: '1080x1920',
        androidVersion: '12',
        boundWorkbenches: ['dev', 'video', 'quant', 'ecommerce'],
      });
    } catch (error) {
      toast({
        title: '创建设备失败',
        description: String(error),
        variant: 'destructive',
      });
    } finally {
      setIsLoading(false);
    }
  };

  const toggleWorkbench = (id: WorkbenchType) => {
    setForm((prev) => ({
      ...prev,
      boundWorkbenches: prev.boundWorkbenches.includes(id)
        ? prev.boundWorkbenches.filter((w) => w !== id)
        : [...prev.boundWorkbenches, id],
    }));
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Smartphone className="w-5 h-5" />
            添加虚拟手机
          </DialogTitle>
          <DialogDescription>
            通过 ADB 连接信息添加 Android 设备，可被多个工作台共享使用
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4 py-4">
          {/* 设备名称 */}
          <div className="space-y-2">
            <Label htmlFor="name">设备名称</Label>
            <Input
              id="name"
              placeholder="如：手机-01"
              value={form.name}
              onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
            />
          </div>

          {/* 设备信息 */}
          <div className="space-y-3">
            <Label>设备信息</Label>
            <div className="grid grid-cols-2 gap-2">
              <Input
                placeholder="序列号 (如 emulator-5554)"
                value={form.serialNumber}
                onChange={(e) => setForm((prev) => ({ ...prev, serialNumber: e.target.value }))}
              />
              <Input
                placeholder="设备型号"
                value={form.model}
                onChange={(e) => setForm((prev) => ({ ...prev, model: e.target.value }))}
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <Input
                placeholder="分辨率 (如 1080x1920)"
                value={form.resolution}
                onChange={(e) => setForm((prev) => ({ ...prev, resolution: e.target.value }))}
              />
              <Input
                placeholder="Android 版本"
                value={form.androidVersion}
                onChange={(e) => setForm((prev) => ({ ...prev, androidVersion: e.target.value }))}
              />
            </div>
            <p className="text-xs text-muted-foreground">
              序列号是设备的唯一标识，Agent 将通过 ADB 连接此设备
            </p>
          </div>

          {/* 绑定工作台 */}
          <div className="space-y-3">
            <Label>绑定工作台（可多选）</Label>
            <p className="text-xs text-muted-foreground">
              选中的工作台都可以向此设备发送控制指令
            </p>
            <div className="grid grid-cols-1 gap-2">
              {WORKBENCHES.map((wb) => (
                <div
                  key={wb.id}
                  onClick={() => toggleWorkbench(wb.id)}
                  className={cn(
                    'flex items-start gap-3 p-3 rounded-lg border cursor-pointer transition-colors',
                    form.boundWorkbenches.includes(wb.id)
                      ? 'border-primary bg-primary/5'
                      : 'hover:bg-muted'
                  )}
                >
                  <Checkbox
                    checked={form.boundWorkbenches.includes(wb.id)}
                    onChange={() => {}}
                    className="mt-0.5"
                  />
                  <div className="flex-1">
                    <div className="flex items-center gap-2">
                      <Badge className={cn('w-2 h-2 p-0 rounded-full', wb.color)} />
                      <span className="font-medium">{wb.name}</span>
                    </div>
                    <p className="text-xs text-muted-foreground mt-1">{wb.desc}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={isLoading}>
            {isLoading ? (
              <>
                <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                创建中...
              </>
            ) : (
              <>
                <Plus className="w-4 h-4 mr-2" />
                添加设备
              </>
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
