/**
 * 通知设置页面
 * 管理通知偏好设置
 */

import React, { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Separator } from '@/components/ui/separator';
import { useToast } from '@/hooks/use-toast';
import {
  Bell,
  Mail,
  MessageSquare,
  Smartphone,
  Shield,
  Wallet,
  Users,
  Activity,
  Zap,
  Save,
  RefreshCw,
  CheckCircle,
} from 'lucide-react';

// 模拟通知设置数据
const mockNotificationSettings: NotificationSettings = {
  // 系统通知
  systemNotifications: {
    inApp: true,
    email: true,
    push: false,
    sms: false,
  },
  // 安全通知
  securityNotifications: {
    inApp: true,
    email: true,
    push: true,
    sms: true,
  },
  // 账单通知
  billingNotifications: {
    inApp: true,
    email: true,
    push: false,
    sms: false,
  },
  // 项目通知
  projectNotifications: {
    inApp: true,
    email: false,
    push: true,
    sms: false,
  },
  // 社交通知
  socialNotifications: {
    inApp: true,
    email: false,
    push: false,
    sms: false,
  },
  // 营销通知
  marketingNotifications: {
    inApp: false,
    email: false,
    push: false,
    sms: false,
  },
  // 通知时间
  quietHours: {
    enabled: true,
    start: '22:00',
    end: '08:00',
  },
  // 通知频率
  digestFrequency: 'daily', // 'realtime' | 'hourly' | 'daily' | 'weekly'
};

interface NotificationChannel {
  inApp: boolean;
  email: boolean;
  push: boolean;
  sms: boolean;
}

interface NotificationSettings {
  systemNotifications: NotificationChannel;
  securityNotifications: NotificationChannel;
  billingNotifications: NotificationChannel;
  projectNotifications: NotificationChannel;
  socialNotifications: NotificationChannel;
  marketingNotifications: NotificationChannel;
  quietHours: {
    enabled: boolean;
    start: string;
    end: string;
  };
  digestFrequency: string;
}

export default function NotificationSettingsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [settings, setSettings] = useState<NotificationSettings>(mockNotificationSettings);
  const [hasChanges, setHasChanges] = useState(false);

  // 获取设置
  const { data, isLoading } = useQuery({
    queryKey: ['notification-settings'],
    queryFn: async () => {
      // 模拟API延迟
      await new Promise(resolve => setTimeout(resolve, 300));
      return { settings: mockNotificationSettings };
    },
  });

  // 更新设置
  const updateSettingsMutation = useMutation({
    mutationFn: async (newSettings: NotificationSettings) => {
      // 模拟API调用
      await new Promise(resolve => setTimeout(resolve, 500));
      return { success: true };
    },
    onSuccess: () => {
      toast({ title: '设置已保存' });
      queryClient.invalidateQueries({ queryKey: ['notification-settings'] });
      setHasChanges(false);
    },
  });

  useEffect(() => {
    if (data?.settings) {
      setSettings(data.settings);
    }
  }, [data]);

  const handleChannelToggle = (
    category: keyof NotificationSettings,
    channel: keyof NotificationChannel
  ) => {
    if (category === 'quietHours' || category === 'digestFrequency') return;

    setSettings(prev => ({
      ...prev,
      [category]: {
        ...prev[category],
        [channel]: !prev[category][channel],
      },
    }));
    setHasChanges(true);
  };

  const handleQuietHoursToggle = () => {
    setSettings(prev => ({
      ...prev,
      quietHours: {
        ...prev.quietHours,
        enabled: !prev.quietHours.enabled,
      },
    }));
    setHasChanges(true);
  };

  const handleSave = () => {
    updateSettingsMutation.mutate(settings);
  };

  if (isLoading) {
    return (
      <div className="w-full py-6">
        <div className="flex items-center justify-center h-64">
          <div className="w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full animate-spin mr-3" />
          <span className="text-gray-400">加载中...</span>
        </div>
      </div>
    );
  }

  return (
    <div className="w-full py-6 space-y-6">
      {/* 页面标题 */}
      <div className="flex items-center justify-between bg-slate-900/50 border border-white/10 backdrop-blur-sm rounded-xl p-6">
        <div className="flex items-center gap-4">
          <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
            <Bell className="h-6 w-6 text-blue-400" />
          </div>
          <div>
            <h1 className="text-2xl font-bold text-white">通知设置</h1>
            <p className="text-gray-400 mt-1">管理您的通知偏好和接收方式</p>
          </div>
        </div>
        <div className="flex gap-3">
          {hasChanges && (
            <Button
              variant="outline"
              onClick={() => {
                setSettings(data?.settings || mockNotificationSettings);
                setHasChanges(false);
              }}
              className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
            >
              <RefreshCw className="h-4 w-4 mr-2" />
              重置
            </Button>
          )}
          <Button
            onClick={handleSave}
            disabled={!hasChanges || updateSettingsMutation.isPending}
            className="bg-blue-500 hover:bg-blue-600"
          >
            {updateSettingsMutation.isPending ? (
              <>
                <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2" />
                保存中...
              </>
            ) : (
              <>
                <Save className="h-4 w-4 mr-2" />
                保存更改
              </>
            )}
          </Button>
        </div>
      </div>

      {/* 通知渠道说明 */}
      <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
        <CardContent className="p-6">
          <div className="grid grid-cols-4 gap-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500/20 to-cyan-500/20 flex items-center justify-center">
                <MessageSquare className="h-5 w-5 text-blue-400" />
              </div>
              <div>
                <div className="text-sm font-medium text-white">站内消息</div>
                <div className="text-xs text-gray-500">应用内通知中心</div>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-emerald-500/20 to-green-500/20 flex items-center justify-center">
                <Mail className="h-5 w-5 text-emerald-400" />
              </div>
              <div>
                <div className="text-sm font-medium text-white">邮件</div>
                <div className="text-xs text-gray-500">发送到您的邮箱</div>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-purple-500/20 to-pink-500/20 flex items-center justify-center">
                <Smartphone className="h-5 w-5 text-purple-400" />
              </div>
              <div>
                <div className="text-sm font-medium text-white">推送通知</div>
                <div className="text-xs text-gray-500">浏览器/设备推送</div>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-amber-500/20 to-orange-500/20 flex items-center justify-center">
                <Zap className="h-5 w-5 text-amber-400" />
              </div>
              <div>
                <div className="text-sm font-medium text-white">短信</div>
                <div className="text-xs text-gray-500">发送到您的手机</div>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 系统通知 */}
      <NotificationCategoryCard
        icon={Activity}
        title="系统通知"
        description="系统维护、更新和重要公告"
        channels={settings.systemNotifications}
        onToggle={(channel) => handleChannelToggle('systemNotifications', channel)}
      />

      {/* 安全通知 */}
      <NotificationCategoryCard
        icon={Shield}
        title="安全通知"
        description="登录提醒、安全警报和账户异常"
        channels={settings.securityNotifications}
        onToggle={(channel) => handleChannelToggle('securityNotifications', channel)}
        isCritical
      />

      {/* 账单通知 */}
      <NotificationCategoryCard
        icon={Wallet}
        title="账单通知"
        description="账单生成、支付提醒和额度警告"
        channels={settings.billingNotifications}
        onToggle={(channel) => handleChannelToggle('billingNotifications', channel)}
      />

      {/* 项目通知 */}
      <NotificationCategoryCard
        icon={Users}
        title="项目通知"
        description="项目邀请、更新和协作者动态"
        channels={settings.projectNotifications}
        onToggle={(channel) => handleChannelToggle('projectNotifications', channel)}
      />

      {/* 社交通知 */}
      <NotificationCategoryCard
        icon={MessageSquare}
        title="社交通知"
        description="评论、回复和关注动态"
        channels={settings.socialNotifications}
        onToggle={(channel) => handleChannelToggle('socialNotifications', channel)}
      />

      {/* 营销通知 */}
      <NotificationCategoryCard
        icon={Bell}
        title="营销通知"
        description="产品更新、优惠活动和新闻资讯"
        channels={settings.marketingNotifications}
        onToggle={(channel) => handleChannelToggle('marketingNotifications', channel)}
      />

      {/* 免打扰设置 */}
      <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2">
            <Zap className="h-5 w-5 text-amber-400" />
            免打扰模式
          </CardTitle>
          <CardDescription className="text-gray-400">
            在指定时间段内，仅接收重要通知
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-between">
            <div>
              <div className="text-sm font-medium text-white">
                {settings.quietHours.enabled ? '已启用' : '已禁用'}
              </div>
              <div className="text-sm text-gray-400">
                {settings.quietHours.enabled
                  ? `静音时间: ${settings.quietHours.start} - ${settings.quietHours.end}`
                  : '通知将随时发送'
                }
              </div>
            </div>
            <Switch
              checked={settings.quietHours.enabled}
              onCheckedChange={handleQuietHoursToggle}
            />
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

// 通知类别卡片组件
interface NotificationCategoryCardProps {
  icon: React.ElementType;
  title: string;
  description: string;
  channels: NotificationChannel;
  onToggle: (channel: keyof NotificationChannel) => void;
  isCritical?: boolean;
}

function NotificationCategoryCard({
  icon: Icon,
  title,
  description,
  channels,
  onToggle,
  isCritical,
}: NotificationCategoryCardProps) {
  return (
    <Card className={`bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/30 transition-all duration-300 ${isCritical ? 'ring-1 ring-amber-500/20' : ''}`}>
      <CardHeader>
        <CardTitle className="text-white flex items-center gap-2">
          <div className={`w-8 h-8 rounded-lg flex items-center justify-center ${
            isCritical
              ? 'bg-gradient-to-br from-amber-500/20 to-orange-500/20'
              : 'bg-gradient-to-br from-blue-500/20 to-purple-500/20'
          }`}>
            <Icon className={`h-4 w-4 ${isCritical ? 'text-amber-400' : 'text-blue-400'}`} />
          </div>
          {title}
          {isCritical && (
            <span className="px-2 py-0.5 rounded-full bg-amber-500/20 text-amber-400 text-xs">
              重要
            </span>
          )}
        </CardTitle>
        <CardDescription className="text-gray-400">{description}</CardDescription>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-4 gap-4">
          <ChannelToggle
            label="站内消息"
            checked={channels.inApp}
            onCheckedChange={() => onToggle('inApp')}
            icon={MessageSquare}
          />
          <ChannelToggle
            label="邮件"
            checked={channels.email}
            onCheckedChange={() => onToggle('email')}
            icon={Mail}
          />
          <ChannelToggle
            label="推送通知"
            checked={channels.push}
            onCheckedChange={() => onToggle('push')}
            icon={Smartphone}
            disabled={isCritical && !channels.push}
          />
          <ChannelToggle
            label="短信"
            checked={channels.sms}
            onCheckedChange={() => onToggle('sms')}
            icon={Zap}
            disabled={isCritical && !channels.sms}
          />
        </div>
      </CardContent>
    </Card>
  );
}

// 渠道切换组件
interface ChannelToggleProps {
  label: string;
  checked: boolean;
  onCheckedChange: () => void;
  icon: React.ElementType;
  disabled?: boolean;
}

function ChannelToggle({
  label,
  checked,
  onCheckedChange,
  icon: Icon,
  disabled,
}: ChannelToggleProps) {
  return (
    <div className={`flex items-center justify-between p-3 rounded-lg border transition-all duration-200 ${
      checked
        ? 'bg-blue-500/10 border-blue-500/30'
        : 'bg-slate-950/30 border-white/5'
    } ${disabled ? 'opacity-50 cursor-not-allowed' : 'hover:bg-slate-800/50'}`}>
      <div className="flex items-center gap-2">
        <Icon className={`h-4 w-4 ${checked ? 'text-blue-400' : 'text-gray-500'}`} />
        <span className={`text-sm ${checked ? 'text-white' : 'text-gray-400'}`}>{label}</span>
      </div>
      <Switch
        checked={checked}
        onCheckedChange={onCheckedChange}
        disabled={disabled}
      />
    </div>
  );
}
