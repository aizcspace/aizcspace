/**
 * VPhoneWorkbenchPanel - 工作台共享面板
 *
 * 显示设备绑定的工作台和共享状态
 */

import { useState } from 'react';
import { Users, Check, X, Settings, AlertCircle } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Checkbox } from '@/components/ui/checkbox';
import { cn } from '@/lib/utils';
import { vphoneApi } from '../services/vphoneApi';
import type { VirtualPhone, WorkbenchType } from '../types';

interface VPhoneWorkbenchPanelProps {
  device: VirtualPhone;
}

const WORKBENCHES: { id: WorkbenchType; name: string; color: string; desc: string }[] = [
  { id: 'dev', name: '开发工作台', color: 'bg-blue-500', desc: 'APP测试、代码推送' },
  { id: 'video', name: '视频工作台', color: 'bg-purple-500', desc: '短视频运营、直播控制' },
  { id: 'quant', name: '量化工作台', color: 'bg-green-500', desc: '交易操作、2FA验证' },
  { id: 'ecommerce', name: '电商工作台', color: 'bg-orange-500', desc: '店铺管理、客服沟通' },
];

export function VPhoneWorkbenchPanel({ device }: VPhoneWorkbenchPanelProps) {
  const [isEditing, setIsEditing] = useState(false);
  const [selectedWorkbenches, setSelectedWorkbenches] = useState<WorkbenchType[]>(
    device.bound_workbenches || []
  );
  const [isSaving, setIsSaving] = useState(false);

  // 切换工作台选择
  const toggleWorkbench = (id: WorkbenchType) => {
    setSelectedWorkbenches((prev) =>
      prev.includes(id)
        ? prev.filter((w) => w !== id)
        : [...prev, id]
    );
  };

  // 保存绑定
  const handleSave = async () => {
    setIsSaving(true);
    try {
      await vphoneApi.updateDevice(device.id, {
        boundWorkbenches: selectedWorkbenches,
      });
      setIsEditing(false);
    } catch (error) {
      console.error('Failed to update workbenches:', error);
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <div className="h-full flex flex-col p-4">
      <div className="flex items-center justify-between mb-4">
        <div>
          <h3 className="font-medium">工作台绑定</h3>
          <p className="text-sm text-muted-foreground">
            选中的工作台都可以向此设备发送控制指令
          </p>
        </div>
        {!isEditing ? (
          <Button variant="outline" size="sm" onClick={() => setIsEditing(true)}>
            <Settings className="w-4 h-4 mr-2" />
            编辑
          </Button>
        ) : (
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={() => setIsEditing(false)}>
              <X className="w-4 h-4 mr-2" />
              取消
            </Button>
            <Button size="sm" onClick={handleSave} disabled={isSaving}>
              <Check className="w-4 h-4 mr-2" />
              保存
            </Button>
          </div>
        )}
      </div>

      <div className="space-y-2">
        {WORKBENCHES.map((wb) => {
          const isBound = device.bound_workbenches?.includes(wb.id);
          const isSelected = selectedWorkbenches.includes(wb.id);
          const isCurrent = device.current_workbench === wb.id;

          return (
            <Card
              key={wb.id}
              className={cn(
                'transition-colors',
                isBound && !isEditing && 'border-primary/50 bg-primary/5',
                isCurrent && 'ring-2 ring-primary'
              )}
            >
              <CardContent className="p-4">
                <div className="flex items-start gap-3">
                  {isEditing ? (
                    <Checkbox
                      checked={isSelected}
                      onCheckedChange={() => toggleWorkbench(wb.id)}
                      className="mt-1"
                    />
                  ) : (
                    <div
                      className={cn(
                        'w-4 h-4 rounded-full mt-1',
                        isBound ? wb.color : 'bg-gray-300'
                      )}
                    />
                  )}
                  <div className="flex-1">
                    <div className="flex items-center gap-2">
                      <span className="font-medium">{wb.name}</span>
                      {isCurrent && (
                        <Badge variant="default" className="text-xs">
                          当前使用中
                        </Badge>
                      )}
                      {isBound && !isCurrent && (
                        <Badge variant="outline" className="text-xs">
                          已绑定
                        </Badge>
                      )}
                    </div>
                    <p className="text-sm text-muted-foreground mt-1">
                      {wb.desc}
                    </p>
                  </div>
                </div>
              </CardContent>
            </Card>
          );
        })}
      </div>

      {device.current_task && (
        <Card className="mt-4 border-yellow-500/50 bg-yellow-50">
          <CardContent className="p-4">
            <div className="flex items-start gap-3">
              <AlertCircle className="w-5 h-5 text-yellow-600 mt-0.5" />
              <div>
                <h4 className="font-medium text-yellow-900">设备正在使用中</h4>
                <p className="text-sm text-yellow-700 mt-1">
                  当前由 <strong>{device.current_task.workbench}</strong> 控制
                </p>
                <p className="text-sm text-yellow-700">
                  指令: {device.current_task.instruction}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

export default VPhoneWorkbenchPanel;
