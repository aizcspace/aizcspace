/**
 * 工作流调度配置面板
 * 支持 Cron 定时调度和 Webhook 触发配置
 */

import { useState, useEffect, useCallback } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/components/ui/use-toast';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Clock,
  Webhook,
  Zap,
  Plus,
  Trash2,
  Edit2,
  Play,
  Pause,
  Copy,
  Check,
  AlertCircle,
  RefreshCw,
} from 'lucide-react';
import {
  listCronSchedules,
  createCronSchedule,
  updateCronSchedule,
  deleteCronSchedule,
  toggleCronSchedule,
  listWebhooks,
  createWebhook,
  updateWebhook,
  deleteWebhook,
  testWebhook,
  regenerateWebhookSecret,
  type CronScheduleDetail,
  type WebhookDetail,
} from '@/services/workflows';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

interface ScheduleConfigPanelProps {
  workflowId: string;
  workflowName: string;
}

// 常用 Cron 表达式预设
const CRON_PRESETS = [
  { label: { zh: '每分钟', en: 'Every minute' }, value: '* * * * *' },
  { label: { zh: '每5分钟', en: 'Every 5 minutes' }, value: '*/5 * * * *' },
  { label: { zh: '每15分钟', en: 'Every 15 minutes' }, value: '*/15 * * * *' },
  { label: { zh: '每小时', en: 'Every hour' }, value: '0 * * * *' },
  { label: { zh: '每天', en: 'Daily' }, value: '0 0 * * *' },
  { label: { zh: '每周', en: 'Weekly' }, value: '0 0 * * 0' },
  { label: { zh: '每月', en: 'Monthly' }, value: '0 0 1 * *' },
];

// Webhook 事件类型
const WEBHOOK_EVENTS = [
  { key: 'workflow.completed', label: { zh: '工作流完成', en: 'Workflow Completed' } },
  { key: 'workflow.failed', label: { zh: '工作流失败', en: 'Workflow Failed' } },
  { key: 'node.completed', label: { zh: '节点完成', en: 'Node Completed' } },
  { key: 'node.failed', label: { zh: '节点失败', en: 'Node Failed' } },
];

export function ScheduleConfigPanel({ workflowId, workflowName }: ScheduleConfigPanelProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState<'cron' | 'webhook'>('cron');

  // Cron 相关状态
  const [cronDialogOpen, setCronDialogOpen] = useState(false);
  const [editingCron, setEditingCron] = useState<CronScheduleDetail | null>(null);
  const [cronForm, setCronForm] = useState({
    name: '',
    cron: '0 * * * *',
    enabled: true,
  });

  // Webhook 相关状态
  const [webhookDialogOpen, setWebhookDialogOpen] = useState(false);
  const [editingWebhook, setEditingWebhook] = useState<WebhookDetail | null>(null);
  const [webhookForm, setWebhookForm] = useState({
    name: '',
    url: '',
    events: ['workflow.completed'] as string[],
    enabled: true,
  });
  const [showSecret, setShowSecret] = useState(false);
  const [copiedSecret, setCopiedSecret] = useState(false);

  // 获取 Cron 调度列表
  const {
    data: cronSchedules,
    isLoading: cronLoading,
    refetch: refetchCron,
  } = useQuery({
    queryKey: ['workflow-cron-schedules', workflowId],
    queryFn: () => listCronSchedules({ workflowId }),
    enabled: !!workflowId && workflowId !== 'new',
  });

  // 获取 Webhook 列表
  const {
    data: webhooks,
    isLoading: webhookLoading,
    refetch: refetchWebhooks,
  } = useQuery({
    queryKey: ['workflow-webhooks', workflowId],
    queryFn: () => listWebhooks({ workflowId }),
    enabled: !!workflowId && workflowId !== 'new',
  });

  // Cron 操作 Mutation
  const createCronMutation = useMutation({
    mutationFn: (data: typeof cronForm) => createCronSchedule(workflowId, data),
    onSuccess: () => {
      toast({
        title: isZh ? '创建成功' : 'Created Successfully',
        description: isZh ? '定时调度已创建' : 'Cron schedule created',
      });
      setCronDialogOpen(false);
      resetCronForm();
      queryClient.invalidateQueries({ queryKey: ['workflow-cron-schedules', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '创建失败' : 'Creation Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const updateCronMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<typeof cronForm> }) =>
      updateCronSchedule(id, data),
    onSuccess: () => {
      toast({
        title: isZh ? '更新成功' : 'Updated Successfully',
        description: isZh ? '定时调度已更新' : 'Cron schedule updated',
      });
      setCronDialogOpen(false);
      setEditingCron(null);
      resetCronForm();
      queryClient.invalidateQueries({ queryKey: ['workflow-cron-schedules', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '更新失败' : 'Update Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const deleteCronMutation = useMutation({
    mutationFn: deleteCronSchedule,
    onSuccess: () => {
      toast({
        title: isZh ? '删除成功' : 'Deleted Successfully',
        description: isZh ? '定时调度已删除' : 'Cron schedule deleted',
      });
      queryClient.invalidateQueries({ queryKey: ['workflow-cron-schedules', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '删除失败' : 'Deletion Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const toggleCronMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      toggleCronSchedule(id, enabled),
    onSuccess: (_, variables) => {
      toast({
        title: isZh ? '状态已更新' : 'Status Updated',
        description: variables.enabled
          ? isZh ? '定时调度已启用' : 'Cron schedule enabled'
          : isZh ? '定时调度已暂停' : 'Cron schedule paused',
      });
      queryClient.invalidateQueries({ queryKey: ['workflow-cron-schedules', workflowId] });
    },
  });

  // Webhook 操作 Mutation
  const createWebhookMutation = useMutation({
    mutationFn: (data: typeof webhookForm) => createWebhook(workflowId, data),
    onSuccess: () => {
      toast({
        title: isZh ? '创建成功' : 'Created Successfully',
        description: isZh ? 'Webhook 已创建' : 'Webhook created',
      });
      setWebhookDialogOpen(false);
      resetWebhookForm();
      queryClient.invalidateQueries({ queryKey: ['workflow-webhooks', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '创建失败' : 'Creation Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const updateWebhookMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<typeof webhookForm> }) =>
      updateWebhook(id, data),
    onSuccess: () => {
      toast({
        title: isZh ? '更新成功' : 'Updated Successfully',
        description: isZh ? 'Webhook 已更新' : 'Webhook updated',
      });
      setWebhookDialogOpen(false);
      setEditingWebhook(null);
      resetWebhookForm();
      queryClient.invalidateQueries({ queryKey: ['workflow-webhooks', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '更新失败' : 'Update Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const deleteWebhookMutation = useMutation({
    mutationFn: deleteWebhook,
    onSuccess: () => {
      toast({
        title: isZh ? '删除成功' : 'Deleted Successfully',
        description: isZh ? 'Webhook 已删除' : 'Webhook deleted',
      });
      queryClient.invalidateQueries({ queryKey: ['workflow-webhooks', workflowId] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '删除失败' : 'Deletion Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const testWebhookMutation = useMutation({
    mutationFn: testWebhook,
    onSuccess: (result) => {
      if (result.success) {
        toast({
          title: isZh ? '测试成功' : 'Test Successful',
          description: isZh ? `HTTP ${result.statusCode}: 连接正常` : `HTTP ${result.statusCode}: Connection OK`,
        });
      } else {
        toast({
          title: isZh ? '测试失败' : 'Test Failed',
          description: result.error || 'Unknown error',
          variant: 'destructive',
        });
      }
    },
  });

  const resetCronForm = () => {
    setCronForm({ name: '', cron: '0 * * * *', enabled: true });
  };

  const resetWebhookForm = () => {
    setWebhookForm({ name: '', url: '', events: ['workflow.completed'], enabled: true });
  };

  const handleEditCron = (schedule: CronScheduleDetail) => {
    setEditingCron(schedule);
    setCronForm({
      name: schedule.name || '',
      cron: schedule.cron || '0 * * * *',
      enabled: schedule.enabled ?? true,
    });
    setCronDialogOpen(true);
  };

  const handleEditWebhook = (webhook: WebhookDetail) => {
    setEditingWebhook(webhook);
    setWebhookForm({
      name: webhook.name || '',
      url: webhook.url || '',
      events: webhook.events || ['workflow.completed'],
      enabled: webhook.enabled ?? true,
    });
    setWebhookDialogOpen(true);
  };

  const handleSaveCron = () => {
    if (!cronForm.name.trim()) {
      toast({
        title: isZh ? '请输入名称' : 'Name required',
        variant: 'destructive',
      });
      return;
    }
    if (!cronForm.cron.trim()) {
      toast({
        title: isZh ? '请输入 Cron 表达式' : 'Cron expression required',
        variant: 'destructive',
      });
      return;
    }

    if (editingCron) {
      updateCronMutation.mutate({ id: editingCron.id, data: cronForm });
    } else {
      createCronMutation.mutate(cronForm);
    }
  };

  const handleSaveWebhook = () => {
    if (!webhookForm.name.trim()) {
      toast({
        title: isZh ? '请输入名称' : 'Name required',
        variant: 'destructive',
      });
      return;
    }
    if (!webhookForm.url.trim()) {
      toast({
        title: isZh ? '请输入 URL' : 'URL required',
        variant: 'destructive',
      });
      return;
    }

    if (editingWebhook) {
      updateWebhookMutation.mutate({ id: editingWebhook.id, data: webhookForm });
    } else {
      createWebhookMutation.mutate(webhookForm);
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    setCopiedSecret(true);
    setTimeout(() => setCopiedSecret(false), 2000);
  };

  const formatNextRun = (nextRunAt?: string) => {
    if (!nextRunAt) return isZh ? '未安排' : 'Not scheduled';
    const date = new Date(nextRunAt);
    return date.toLocaleString(isZh ? 'zh-CN' : 'en-US');
  };

  if (workflowId === 'new') {
    return (
      <div className="p-8 text-center text-gray-500">
        <AlertCircle className="w-12 h-12 mx-auto mb-4 opacity-50" />
        <p>{isZh ? '请先保存工作流后再配置调度' : 'Please save the workflow before configuring schedules'}</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'cron' | 'webhook')}>
        <TabsList className="grid w-full grid-cols-2">
          <TabsTrigger value="cron" className="flex items-center gap-2">
            <Clock className="w-4 h-4" />
            {isZh ? '定时调度' : 'Cron Schedule'}
          </TabsTrigger>
          <TabsTrigger value="webhook" className="flex items-center gap-2">
            <Webhook className="w-4 h-4" />
            {isZh ? 'Webhook' : 'Webhook'}
          </TabsTrigger>
        </TabsList>

        {/* Cron 调度配置 */}
        <TabsContent value="cron" className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="text-lg font-semibold">{isZh ? '定时调度' : 'Cron Schedules'}</h3>
              <p className="text-sm text-gray-500">
                {isZh ? '配置定时自动执行工作流' : 'Configure automatic workflow execution'}
              </p>
            </div>
            <Button
              onClick={() => {
                setEditingCron(null);
                resetCronForm();
                setCronDialogOpen(true);
              }}
              className="bg-gradient-to-r from-blue-500 to-cyan-500"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建调度' : 'New Schedule'}
            </Button>
          </div>

          {cronLoading ? (
            <div className="text-center py-8 text-gray-500">{isZh ? '加载中...' : 'Loading...'}</div>
          ) : !cronSchedules?.length ? (
            <div className="text-center py-12 text-gray-500 border-2 border-dashed border-gray-200 rounded-lg">
              <Clock className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无定时调度' : 'No cron schedules'}</p>
              <p className="text-sm mt-1">
                {isZh ? '点击上方按钮创建第一个调度' : 'Click the button above to create one'}
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {cronSchedules.map((schedule) => (
                <Card key={schedule.id} className="hover:shadow-md transition-shadow">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-4">
                        <div
                          className={`w-10 h-10 rounded-full flex items-center justify-center ${
                            schedule.enabled ? 'bg-green-100 text-green-600' : 'bg-gray-100 text-gray-400'
                          }`}
                        >
                          <Clock className="w-5 h-5" />
                        </div>
                        <div>
                          <div className="font-medium">{schedule.name}</div>
                          <div className="text-sm text-gray-500 font-mono">{schedule.cron}</div>
                          <div className="text-xs text-gray-400 mt-1">
                            {isZh ? '下次运行: ' : 'Next run: '}
                            {formatNextRun(schedule.nextRunAt)}
                          </div>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Switch
                          checked={schedule.enabled}
                          onCheckedChange={(enabled) =>
                            toggleCronMutation.mutate({ id: schedule.id, enabled })
                          }
                        />
                        <Button variant="ghost" size="sm" onClick={() => handleEditCron(schedule)}>
                          <Edit2 className="w-4 h-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-red-500 hover:text-red-600"
                          onClick={() => {
                            if (confirm(isZh ? '确定删除此调度?' : 'Delete this schedule?')) {
                              deleteCronMutation.mutate(schedule.id);
                            }
                          }}
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>

        {/* Webhook 配置 */}
        <TabsContent value="webhook" className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="text-lg font-semibold">{isZh ? 'Webhook 触发器' : 'Webhooks'}</h3>
              <p className="text-sm text-gray-500">
                {isZh ? '配置外部事件触发工作流' : 'Configure external event triggers'}
              </p>
            </div>
            <Button
              onClick={() => {
                setEditingWebhook(null);
                resetWebhookForm();
                setWebhookDialogOpen(true);
              }}
              className="bg-gradient-to-r from-purple-500 to-pink-500"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建 Webhook' : 'New Webhook'}
            </Button>
          </div>

          {webhookLoading ? (
            <div className="text-center py-8 text-gray-500">{isZh ? '加载中...' : 'Loading...'}</div>
          ) : !webhooks?.length ? (
            <div className="text-center py-12 text-gray-500 border-2 border-dashed border-gray-200 rounded-lg">
              <Webhook className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>{isZh ? '暂无 Webhook' : 'No webhooks'}</p>
              <p className="text-sm mt-1">
                {isZh ? '点击上方按钮创建第一个 Webhook' : 'Click the button above to create one'}
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {webhooks.map((webhook) => (
                <Card key={webhook.id} className="hover:shadow-md transition-shadow">
                  <CardContent className="p-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-4">
                        <div
                          className={`w-10 h-10 rounded-full flex items-center justify-center ${
                            webhook.enabled ? 'bg-purple-100 text-purple-600' : 'bg-gray-100 text-gray-400'
                          }`}
                        >
                          <Webhook className="w-5 h-5" />
                        </div>
                        <div>
                          <div className="font-medium">{webhook.name}</div>
                          <div className="text-sm text-gray-500 truncate max-w-md">{webhook.url}</div>
                          <div className="flex gap-2 mt-1">
                            {webhook.events?.map((event) => (
                              <Badge key={event} variant="secondary" className="text-xs">
                                {event}
                              </Badge>
                            ))}
                          </div>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => testWebhookMutation.mutate(webhook.id)}
                          disabled={testWebhookMutation.isPending}
                        >
                          <RefreshCw
                            className={`w-4 h-4 ${testWebhookMutation.isPending ? 'animate-spin' : ''}`}
                          />
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => handleEditWebhook(webhook)}>
                          <Edit2 className="w-4 h-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-red-500 hover:text-red-600"
                          onClick={() => {
                            if (confirm(isZh ? '确定删除此 Webhook?' : 'Delete this webhook?')) {
                              deleteWebhookMutation.mutate(webhook.id);
                            }
                          }}
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>
      </Tabs>

      {/* Cron 编辑对话框 */}
      <Dialog open={cronDialogOpen} onOpenChange={setCronDialogOpen}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle>
              {editingCron ? (isZh ? '编辑定时调度' : 'Edit Cron Schedule') : (isZh ? '新建定时调度' : 'New Cron Schedule')}
            </DialogTitle>
            <DialogDescription>
              {isZh ? '配置定时自动执行工作流' : 'Configure automatic workflow execution'}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '名称' : 'Name'}</label>
              <Input
                value={cronForm.name}
                onChange={(e) => setCronForm({ ...cronForm, name: e.target.value })}
                placeholder={isZh ? '例如：每小时数据同步' : 'e.g., Hourly data sync'}
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? 'Cron 表达式' : 'Cron Expression'}</label>
              <Input
                value={cronForm.cron}
                onChange={(e) => setCronForm({ ...cronForm, cron: e.target.value })}
                placeholder="0 * * * *"
                className="font-mono"
              />
              <p className="text-xs text-gray-500 mt-1">
                {isZh ? '格式: 分 时 日 月 周' : 'Format: minute hour day month weekday'}
              </p>
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '快速选择' : 'Quick Select'}</label>
              <div className="flex flex-wrap gap-2">
                {CRON_PRESETS.map((preset) => (
                  <Button
                    key={preset.value}
                    variant={cronForm.cron === preset.value ? 'default' : 'outline'}
                    size="sm"
                    onClick={() => setCronForm({ ...cronForm, cron: preset.value })}
                  >
                    {isZh ? preset.label.zh : preset.label.en}
                  </Button>
                ))}
              </div>
            </div>

            <div className="flex items-center justify-between">
              <label className="text-sm font-medium">{isZh ? '启用' : 'Enabled'}</label>
              <Switch
                checked={cronForm.enabled}
                onCheckedChange={(enabled) => setCronForm({ ...cronForm, enabled })}
              />
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setCronDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleSaveCron}
              disabled={createCronMutation.isPending || updateCronMutation.isPending}
              className="bg-gradient-to-r from-blue-500 to-cyan-500"
            >
              {createCronMutation.isPending || updateCronMutation.isPending
                ? isZh ? '保存中...' : 'Saving...'
                : isZh ? '保存' : 'Save'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Webhook 编辑对话框 */}
      <Dialog open={webhookDialogOpen} onOpenChange={setWebhookDialogOpen}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle>
              {editingWebhook ? (isZh ? '编辑 Webhook' : 'Edit Webhook') : (isZh ? '新建 Webhook' : 'New Webhook')}
            </DialogTitle>
            <DialogDescription>
              {isZh ? '配置外部事件触发工作流' : 'Configure external event triggers'}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '名称' : 'Name'}</label>
              <Input
                value={webhookForm.name}
                onChange={(e) => setWebhookForm({ ...webhookForm, name: e.target.value })}
                placeholder={isZh ? '例如：Slack 通知' : 'e.g., Slack Notification'}
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? 'URL' : 'URL'}</label>
              <Input
                value={webhookForm.url}
                onChange={(e) => setWebhookForm({ ...webhookForm, url: e.target.value })}
                placeholder="https://hooks.slack.com/services/..."
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '事件类型' : 'Events'}</label>
              <div className="space-y-2">
                {WEBHOOK_EVENTS.map((event) => (
                  <label key={event.key} className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={webhookForm.events.includes(event.key)}
                      onChange={(e) => {
                        if (e.target.checked) {
                          setWebhookForm({
                            ...webhookForm,
                            events: [...webhookForm.events, event.key],
                          });
                        } else {
                          setWebhookForm({
                            ...webhookForm,
                            events: webhookForm.events.filter((ev) => ev !== event.key),
                          });
                        }
                      }}
                      className="rounded border-gray-300"
                    />
                    <span className="text-sm">{isZh ? event.label.zh : event.label.en}</span>
                  </label>
                ))}
              </div>
            </div>

            {editingWebhook?.secret && (
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? 'Secret' : 'Secret'}</label>
                <div className="flex gap-2">
                  <Input
                    type={showSecret ? 'text' : 'password'}
                    value={editingWebhook.secret}
                    readOnly
                    className="font-mono text-sm"
                  />
                  <Button variant="outline" size="sm" onClick={() => setShowSecret(!showSecret)}>
                    {showSecret ? 'Hide' : 'Show'}
                  </Button>
                  <Button variant="outline" size="sm" onClick={() => copyToClipboard(editingWebhook.secret!)}>
                    {copiedSecret ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                  </Button>
                </div>
                <p className="text-xs text-gray-500 mt-1">
                  {isZh
                    ? '用于验证 Webhook 请求的签名'
                    : 'Used to verify webhook request signatures'}
                </p>
              </div>
            )}

            <div className="flex items-center justify-between">
              <label className="text-sm font-medium">{isZh ? '启用' : 'Enabled'}</label>
              <Switch
                checked={webhookForm.enabled}
                onCheckedChange={(enabled) => setWebhookForm({ ...webhookForm, enabled })}
              />
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setWebhookDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleSaveWebhook}
              disabled={createWebhookMutation.isPending || updateWebhookMutation.isPending}
              className="bg-gradient-to-r from-purple-500 to-pink-500"
            >
              {createWebhookMutation.isPending || updateWebhookMutation.isPending
                ? isZh ? '保存中...' : 'Saving...'
                : isZh ? '保存' : 'Save'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default ScheduleConfigPanel;
