import { useState, useEffect } from 'react';
import { Smartphone, Check, AlertCircle, Power, Settings, ChevronRight, Loader2 } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useToast } from '@/hooks/use-toast';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  WorkbenchType,
  WorkbenchVPhoneConfig,
  VPhoneRequirement,
  VirtualPhone,
  VPhoneAllocationStrategy,
  DeviceStatus,
} from '../types';
import { vphoneApi } from '../services/vphoneApi';
import { VPhoneConfigPanel } from './VPhoneConfigPanel';

interface VPhoneControlCardProps {
  workbenchType: WorkbenchType;
  projectId: string;
  isZh?: boolean;
}

// 获取虚拟手机需求配置
const getVPhoneRequirement = (type: WorkbenchType): VPhoneRequirement => {
  const requirements: Record<WorkbenchType, VPhoneRequirement> = {
    dev: {
      workbench_type: 'dev',
      min_count: 0,
      recommended: 1,
      max_count: 2,
      required: false,
      use_cases: ['2FA验证', 'APP测试', '推送通知测试'],
    },
    video: {
      workbench_type: 'video',
      min_count: 1,
      recommended: 2,
      max_count: 3,
      required: true,
      use_cases: ['短视频平台运营', '扫码上传', '直播控制', '评论管理'],
    },
    quant: {
      workbench_type: 'quant',
      min_count: 2,
      recommended: 3,
      max_count: 5,
      required: true,
      use_cases: ['交易所APP操作', '资金密码验证', '2FA验证', '多账户隔离'],
    },
    ecommerce: {
      workbench_type: 'ecommerce',
      min_count: 2,
      recommended: 4,
      max_count: 8,
      required: true,
      use_cases: ['店铺管理', '扫码登录', '客服沟通', '订单处理', '多店铺运营'],
    },
  };
  return requirements[type];
};

export function VPhoneControlCard({ workbenchType, projectId, isZh = true }: VPhoneControlCardProps) {
  const { toast } = useToast();
  const [requirement, setRequirement] = useState<VPhoneRequirement | null>(null);
  const [vphones, setVphones] = useState<VirtualPhone[]>([]);
  const [config, setConfig] = useState<WorkbenchVPhoneConfig>({
    enabled: false,
    count: 0,
    strategy: 'round_robin',
    platform_bindings: [],
  });
  const [isConfigOpen, setIsConfigOpen] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // 从API加载虚拟手机列表
  const loadDevices = async () => {
    try {
      setIsLoading(true);
      setError(null);
      const response = await vphoneApi.getDevices({ workbench: workbenchType });
      setVphones(response.devices || []);
    } catch (err) {
      console.error('Failed to load devices:', err);
      setError(isZh ? '加载设备失败' : 'Failed to load devices');
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    setRequirement(getVPhoneRequirement(workbenchType));
    // 从localStorage加载配置
    const savedConfig = localStorage.getItem(`vphone-config-${projectId}`);
    if (savedConfig) {
      setConfig(JSON.parse(savedConfig));
    } else {
      const req = getVPhoneRequirement(workbenchType);
      setConfig({
        enabled: req.required,
        count: req.required ? req.recommended : 0,
        strategy: 'round_robin',
        platform_bindings: [],
      });
    }
    // 从API加载设备列表
    loadDevices();
  }, [workbenchType, projectId]);

  useEffect(() => {
    localStorage.setItem(`vphone-config-${projectId}`, JSON.stringify(config));
  }, [config, projectId]);

  // 分配设备
  const handleAllocateDevices = async () => {
    try {
      setIsLoading(true);
      const response = await vphoneApi.allocateDevice(workbenchType, {
        min_count: config.count,
        max_count: config.count,
      });
      setVphones(response);
      toast({
        title: isZh ? '设备分配成功' : 'Devices Allocated',
        description: isZh ? `已分配 ${response.length} 台设备` : `${response.length} devices allocated`,
      });
    } catch (err) {
      console.error('Failed to allocate devices:', err);
      toast({
        title: isZh ? '设备分配失败' : 'Allocation Failed',
        description: isZh ? '请稍后重试' : 'Please try again later',
        variant: 'destructive',
      });
    } finally {
      setIsLoading(false);
    }
  };

  // 释放设备
  const handleReleaseDevice = async (deviceId: string) => {
    try {
      await vphoneApi.releaseDevice(deviceId, workbenchType);
      toast({
        title: isZh ? '设备已释放' : 'Device Released',
      });
      // 刷新设备列表
      loadDevices();
    } catch (err) {
      console.error('Failed to release device:', err);
      toast({
        title: isZh ? '释放设备失败' : 'Failed to Release',
        variant: 'destructive',
      });
    }
  };

  const handleConfigChange = (newConfig: WorkbenchVPhoneConfig) => {
    setConfig(newConfig);
    // 如果启用了设备，自动分配
    if (newConfig.enabled && newConfig.count > vphones.length) {
      handleAllocateDevices();
    }
  };

  const busyPhones = vphones.filter((p) => p.status === 'busy').length;
  const idlePhones = vphones.filter((p) => p.status === 'idle').length;
  const onlinePhones = vphones.filter((p) => p.status === 'online').length;

  const getStatusBadge = (status: DeviceStatus) => {
    const statusMap: Record<DeviceStatus, { label: string; variant: 'secondary' | 'default' | 'outline' | 'destructive' }> = {
      idle: { label: isZh ? '空闲' : 'Idle', variant: 'secondary' },
      busy: { label: isZh ? '使用中' : 'Busy', variant: 'default' },
      online: { label: isZh ? '在线' : 'Online', variant: 'default' },
      offline: { label: isZh ? '离线' : 'Offline', variant: 'outline' },
      error: { label: isZh ? '错误' : 'Error', variant: 'destructive' },
      in_use: { label: isZh ? '使用中' : 'In Use', variant: 'default' },
    };
    const { label, variant } = statusMap[status] || statusMap.offline;
    return <Badge variant={variant}>{label}</Badge>;
  };

  if (!requirement) return null;

  return (
    <Card className="border-l-4 border-l-blue-500">
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <CardTitle className="flex items-center gap-2 text-base">
            <Smartphone className="w-5 h-5 text-blue-500" />
            {isZh ? '虚拟手机' : 'Virtual Phone'}
            {config.enabled && (
              <Badge variant="secondary" className="ml-2">
                {config.count} {isZh ? '台' : 'phones'}
              </Badge>
            )}
          </CardTitle>
          <div className="flex items-center gap-2">
            <Switch
              checked={config.enabled}
              onCheckedChange={(enabled) =>
                handleConfigChange({
                  ...config,
                  enabled,
                  count: enabled ? requirement.recommended : 0,
                })
              }
            />
            <Dialog open={isConfigOpen} onOpenChange={setIsConfigOpen}>
              <DialogTrigger asChild>
                <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                  <Settings className="w-4 h-4" />
                </Button>
              </DialogTrigger>
              <DialogContent className="max-w-2xl max-h-[90vh] overflow-y-auto">
                <DialogHeader>
                  <DialogTitle>{isZh ? '虚拟手机配置' : 'Virtual Phone Configuration'}</DialogTitle>
                  <DialogDescription>
                    {isZh
                      ? '配置工作台使用的虚拟手机参数'
                      : 'Configure virtual phone parameters for this workbench'}
                  </DialogDescription>
                </DialogHeader>
                <VPhoneConfigPanel
                  workbenchType={workbenchType}
                  value={config}
                  onChange={handleConfigChange}
                  isZh={isZh}
                />
              </DialogContent>
            </Dialog>
          </div>
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        {/* 需求提示 */}
        {requirement.required && !config.enabled && (
          <Alert variant="destructive" className="py-2">
            <AlertCircle className="w-4 h-4" />
            <AlertDescription className="text-sm">
              {isZh
                ? `${workbenchType} 工作台需要虚拟手机支持`
                : `${workbenchType} workbench requires virtual phone`}
            </AlertDescription>
          </Alert>
        )}

        {/* 状态概览 */}
        {config.enabled ? (
          <div className="space-y-3">
            {/* 统计信息 */}
            <div className="grid grid-cols-3 gap-2">
              <div className="bg-muted p-2 rounded text-center">
                <div className="text-lg font-bold text-primary">{vphones.length}</div>
                <div className="text-xs text-muted-foreground">{isZh ? '已分配' : 'Allocated'}</div>
              </div>
              <div className="bg-muted p-2 rounded text-center">
                <div className="text-lg font-bold text-green-600">{onlinePhones + busyPhones}</div>
                <div className="text-xs text-muted-foreground">{isZh ? '在线' : 'Online'}</div>
              </div>
              <div className="bg-muted p-2 rounded text-center">
                <div className="text-lg font-bold text-muted-foreground">{idlePhones}</div>
                <div className="text-xs text-muted-foreground">{isZh ? '空闲' : 'Idle'}</div>
              </div>
            </div>

            {/* 策略显示 */}
            <div className="flex items-center justify-between text-sm">
              <span className="text-muted-foreground">{isZh ? '分配策略' : 'Strategy'}</span>
              <Badge variant="outline">
                {config.strategy === 'round_robin' && (isZh ? '轮询分配' : 'Round Robin')}
                {config.strategy === 'least_used' && (isZh ? '最少使用' : 'Least Used')}
                {config.strategy === 'platform_bind' && (isZh ? '平台绑定' : 'Platform Bind')}
                {config.strategy === 'dedicated' && (isZh ? '专属分配' : 'Dedicated')}
              </Badge>
            </div>

            {/* 虚拟手机列表 */}
            <div className="space-y-2">
              <div className="text-sm font-medium text-foreground flex items-center justify-between">
                <span>{isZh ? '已配置手机' : 'Configured Phones'}</span>
                {isLoading && <Loader2 className="w-4 h-4 animate-spin" />}
              </div>
              <div className="space-y-1 max-h-32 overflow-y-auto">
                {isLoading ? (
                  <div className="flex items-center justify-center py-4">
                    <Loader2 className="w-5 h-5 animate-spin text-muted-foreground" />
                  </div>
                ) : error ? (
                  <div className="text-center py-2 text-sm text-red-500">
                    {error}
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={loadDevices}
                      className="ml-2"
                    >
                      {isZh ? '重试' : 'Retry'}
                    </Button>
                  </div>
                ) : vphones.length === 0 ? (
                  <div className="text-center py-2 text-sm text-muted-foreground">
                    {isZh ? '暂无设备' : 'No devices'}
                  </div>
                ) : (
                  vphones.map((phone, index) => (
                    <div
                      key={phone.id}
                      className="flex items-center justify-between p-2 bg-muted rounded border text-sm"
                    >
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-muted-foreground">#{index + 1}</span>
                        <Smartphone className="w-4 h-4 text-muted-foreground" />
                        <span className="truncate max-w-[100px]">{phone.name || phone.model || (isZh ? '未命名' : 'Unnamed')}</span>
                      </div>
                      <div className="flex items-center gap-2">
                        {getStatusBadge(phone.status)}
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-6 w-6 p-0"
                          onClick={() => handleReleaseDevice(phone.id)}
                          title={isZh ? '释放设备' : 'Release'}
                        >
                          <ChevronRight className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>

            {/* AutoGLM Agent 状态 */}
            <div className="flex items-center justify-between p-2 bg-blue-50 dark:bg-blue-900/20 rounded">
              <div className="flex items-center gap-2">
                <Power className="w-4 h-4 text-blue-500" />
                <span className="text-sm">AutoGLM Agent</span>
              </div>
              <Badge variant="secondary" className="text-xs">
                {isZh ? '就绪' : 'Ready'}
              </Badge>
            </div>
          </div>
        ) : (
          <div className="text-center py-4 text-muted-foreground">
            <Smartphone className="w-12 h-12 mx-auto mb-2 opacity-30" />
            <p className="text-sm">{isZh ? '虚拟手机未启用' : 'Virtual phone not enabled'}</p>
            <p className="text-xs mt-1">
              {isZh ? '开启后可配置专属虚拟手机' : 'Enable to configure dedicated virtual phones'}
            </p>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

export default VPhoneControlCard;
