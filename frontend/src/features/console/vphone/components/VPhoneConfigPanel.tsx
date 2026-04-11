import { useState, useEffect } from 'react';
import { AlertCircle, Smartphone, Check, ChevronDown, ChevronUp, Info } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Switch } from '../../../../components/ui/switch';
import { Slider } from '../../../../components/ui/slider';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../../components/ui/select';
import { Badge } from '../../../../components/ui/badge';
import { Alert, AlertDescription } from '../../../../components/ui/alert';
import {
  WorkbenchType,
  WorkbenchVPhoneConfig,
  VPhoneRequirement,
  VPhonePlatformBinding,
  VPhoneAllocationStrategy
} from '../types';

interface VPhoneConfigPanelProps {
  workbenchType: WorkbenchType;
  value: WorkbenchVPhoneConfig;
  onChange: (config: WorkbenchVPhoneConfig) => void;
  isZh?: boolean;
}

const strategyLabels: Record<VPhoneAllocationStrategy, { zh: string; en: string }> = {
  round_robin: { zh: '轮询分配', en: 'Round Robin' },
  least_used: { zh: '最少使用', en: 'Least Used' },
  platform_bind: { zh: '平台绑定', en: 'Platform Bind' },
  dedicated: { zh: '专属分配', en: 'Dedicated' },
};

const strategyDescriptions: Record<VPhoneAllocationStrategy, { zh: string; en: string }> = {
  round_robin: {
    zh: '按顺序轮流使用各台手机，适合均衡负载场景',
    en: 'Rotate phones in sequence, suitable for balanced load'
  },
  least_used: {
    zh: '优先使用使用次数最少的手机，延长手机寿命',
    en: 'Prioritize least used phone, extend phone lifespan'
  },
  platform_bind: {
    zh: '每台手机绑定特定平台账号，防止账号关联',
    en: 'Bind specific platform account to each phone, prevent account linking'
  },
  dedicated: {
    zh: '专属分配，一台手机固定给一个平台使用',
    en: 'Dedicated allocation, one phone for one platform'
  },
};

// 模拟获取工作台虚拟手机需求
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

// 默认平台列表
const getDefaultPlatforms = (type: WorkbenchType): string[] => {
  const platforms: Record<WorkbenchType, string[]> = {
    dev: ['Google Authenticator', '短信验证'],
    video: ['抖音', '快手', 'TikTok', 'YouTube'],
    quant: ['币安', 'OKX', 'Bybit', 'Bitget', 'Gate'],
    ecommerce: ['淘宝', '京东', '拼多多', '抖音电商', '快手电商'],
  };
  return platforms[type];
};

export function VPhoneConfigPanel({ workbenchType, value, onChange, isZh = true }: VPhoneConfigPanelProps) {
  const [showDetails, setShowDetails] = useState(false);
  const [requirement, setRequirement] = useState<VPhoneRequirement | null>(null);

  useEffect(() => {
    setRequirement(getVPhoneRequirement(workbenchType));
  }, [workbenchType]);

  if (!requirement) return null;

  const handleEnabledChange = (enabled: boolean) => {
    onChange({
      ...value,
      enabled,
      count: enabled ? requirement.recommended : 0,
    });
  };

  const handleCountChange = (count: number) => {
    onChange({ ...value, count });
  };

  const handleStrategyChange = (strategy: VPhoneAllocationStrategy) => {
    onChange({ ...value, strategy });
  };

  const handlePlatformBind = (index: number, platform: string) => {
    const bindings = value.platform_bindings || [];
    const existingIndex = bindings.findIndex(b => b.phone_index === index);

    if (existingIndex >= 0) {
      bindings[existingIndex] = { ...bindings[existingIndex], platform };
    } else {
      bindings.push({ phone_index: index, platform });
    }

    onChange({ ...value, platform_bindings: bindings });
  };

  const getBoundPlatform = (index: number): string => {
    const binding = value.platform_bindings?.find(b => b.phone_index === index);
    return binding?.platform || '';
  };

  const platforms = getDefaultPlatforms(workbenchType);

  // 计算预估月费
  const calculateCost = (count: number): number => {
    const basePrice: Record<WorkbenchType, number> = {
      dev: 0,
      video: 49,
      quant: 69,
      ecommerce: 49,
    };
    return count * basePrice[workbenchType];
  };

  return (
    <Card className="border-l-4 border-l-blue-500">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-lg">
          <Smartphone className="w-5 h-5 text-blue-500" />
          {isZh ? '虚拟手机配置' : 'Virtual Phone Configuration'}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* 需求说明 */}
        <Alert variant={requirement.required ? "destructive" : "default"} className="bg-blue-50">
          <Info className="w-4 h-4" />
          <AlertDescription>
            <div className="font-medium">
              {requirement.required
                ? (isZh ? `${workbenchType} 工作台需要虚拟手机支持` : `${workbenchType} workbench requires virtual phone`)
                : (isZh ? `${workbenchType} 工作台可选虚拟手机` : `${workbenchType} workbench optional virtual phone`)
              }
            </div>
            <div className="text-sm mt-1">
              {isZh ? '推荐配置' : 'Recommended'}: {requirement.recommended} {isZh ? '台' : 'phones'} |
              {isZh ? '使用场景' : 'Use cases'}: {requirement.use_cases.join('、')}
            </div>
          </AlertDescription>
        </Alert>

        {/* 启用开关 */}
        <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
          <div>
            <div className="font-medium">{isZh ? '启用虚拟手机' : 'Enable Virtual Phone'}</div>
            <div className="text-sm text-gray-500">
              {isZh ? '配置专属虚拟手机用于工作台操作' : 'Configure dedicated virtual phone for workbench operations'}
            </div>
          </div>
          <Switch
            checked={value.enabled}
            onCheckedChange={handleEnabledChange}
          />
        </div>

        {value.enabled && (
          <div className="space-y-4">
            {/* 数量选择 */}
            <div className="space-y-3">
              <div className="flex justify-between items-center">
                <label className="font-medium">{isZh ? '手机数量' : 'Phone Count'}</label>
                <Badge variant="secondary" className="text-lg">
                  {value.count} {isZh ? '台' : 'phones'}
                </Badge>
              </div>
              <Slider
                value={[value.count]}
                onValueChange={([v]) => handleCountChange(v)}
                min={requirement.min_count}
                max={requirement.max_count}
                step={1}
                className="w-full"
              />
              <div className="flex justify-between text-sm text-gray-500">
                <span>{isZh ? '最低' : 'Min'}: {requirement.min_count}</span>
                <span className="text-blue-600 font-medium">{isZh ? '推荐' : 'Recommended'}: {requirement.recommended}</span>
                <span>{isZh ? '最大' : 'Max'}: {requirement.max_count}</span>
              </div>
            </div>

            {/* 分配策略 */}
            <div className="space-y-2">
              <label className="font-medium">{isZh ? '分配策略' : 'Allocation Strategy'}</label>
              <Select value={value.strategy} onValueChange={(v) => handleStrategyChange(v as VPhoneAllocationStrategy)}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(strategyLabels).map(([key, labels]) => (
                    <SelectItem key={key} value={key}>
                      {isZh ? labels.zh : labels.en}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <p className="text-sm text-gray-500">
                {isZh ? strategyDescriptions[value.strategy].zh : strategyDescriptions[value.strategy].en}
              </p>
            </div>

            {/* 平台绑定配置 */}
            {value.strategy === 'platform_bind' && (
              <div className="space-y-3 border rounded-lg p-4 bg-gray-50">
                <div className="font-medium flex items-center gap-2">
                  {isZh ? '平台绑定' : 'Platform Binding'}
                  <span className="text-sm text-gray-500">({isZh ? '每台手机绑定一个平台' : 'Bind one platform per phone'})</span>
                </div>
                <div className="grid grid-cols-1 gap-2">
                  {Array.from({ length: value.count }).map((_, index) => (
                    <div key={index} className="flex items-center gap-3 p-2 bg-white rounded border">
                      <span className="text-sm font-medium w-16">#{index + 1}</span>
                      <Select
                        value={getBoundPlatform(index)}
                        onValueChange={(v) => handlePlatformBind(index, v)}
                      >
                        <SelectTrigger className="flex-1">
                          <SelectValue placeholder={isZh ? '选择平台' : 'Select platform'} />
                        </SelectTrigger>
                        <SelectContent>
                          {platforms.map((platform) => (
                            <SelectItem key={platform} value={platform}>
                              {platform}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      {getBoundPlatform(index) && (
                        <Check className="w-4 h-4 text-green-500" />
                      )}
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* 高级选项 */}
            <div className="border rounded-lg">
              <button
                className="w-full flex items-center justify-between p-3 hover:bg-gray-50"
                onClick={() => setShowDetails(!showDetails)}
              >
                <span className="font-medium">{isZh ? '高级选项' : 'Advanced Options'}</span>
                {showDetails ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}
              </button>
              {showDetails && (
                <div className="p-4 space-y-3 border-t">
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '固定IP地址' : 'Fixed IP Address'}</span>
                    <Switch defaultChecked={workbenchType === 'quant'} />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '自动清理缓存' : 'Auto Clear Cache'}</span>
                    <Switch defaultChecked />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">{isZh ? '消息推送通知' : 'Push Notifications'}</span>
                    <Switch defaultChecked />
                  </div>
                </div>
              )}
            </div>

            {/* 费用估算 */}
            <div className="bg-green-50 p-4 rounded-lg">
              <div className="flex justify-between items-center">
                <span className="font-medium">{isZh ? '预估月费' : 'Estimated Monthly Cost'}</span>
                <span className="text-xl font-bold text-green-600">
                  ¥{calculateCost(value.count)}
                </span>
              </div>
              <p className="text-sm text-gray-500 mt-1">
                {isZh ? '按实际使用时长计费，休眠状态不收费' : 'Billed by actual usage, no charge when hibernated'}
              </p>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

export default VPhoneConfigPanel;
