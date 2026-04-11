/**
 * BotCreateForm - Bot 创建表单
 */

import React, { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { Bot, Webhook, Terminal, Cpu, ChevronRight } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { communityApi, type Bot } from '../../services/communityApi';
import { useCommunityStore } from '../../store/communityStore';

interface BotCreateFormProps {
  onSuccess?: (bot: Bot) => void;
  onCancel?: () => void;
}

type BotType = 'internal' | 'webhook' | 'slash_command' | 'ai_agent';

interface BotFormData {
  username: string;
  displayName: string;
  description: string;
  type: BotType;
  defaultChannelId?: string;
  aiAgentId?: string;
  skills?: string[];
}

const botTypes = [
  {
    value: 'internal' as BotType,
    label: '内部 Bot',
    description: '用于内部自动化任务和消息推送',
    icon: Bot,
  },
  {
    value: 'webhook' as BotType,
    label: 'Webhook Bot',
    description: '接收外部 Webhook 并转发到频道',
    icon: Webhook,
  },
  {
    value: 'slash_command' as BotType,
    label: '命令 Bot',
    description: '响应 / 开头的斜杠命令',
    icon: Terminal,
  },
  {
    value: 'ai_agent' as BotType,
    label: 'AI Agent',
    description: '集成 AI Agent，智能回复消息',
    icon: Cpu,
  },
];

export function BotCreateForm({ onSuccess, onCancel }: BotCreateFormProps) {
  const queryClient = useQueryClient();
  const { currentTeam, channels } = useCommunityStore();
  const [step, setStep] = useState(1);
  const [formData, setFormData] = useState<BotFormData>({
    username: '',
    displayName: '',
    description: '',
    type: 'internal',
  });

  const createMutation = useMutation({
    mutationFn: (data: Partial<Bot>) => communityApi.bot.createBot(data),
    onSuccess: (bot) => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'teams', currentTeam?.id, 'bots'],
      });
      toast.success('Bot 创建成功');
      onSuccess?.(bot);
    },
    onError: (error) => {
      toast.error('创建失败: ' + (error as Error).message);
    },
  });

  const handleSubmit = () => {
    if (!currentTeam?.id) return;

    createMutation.mutate({
      ...formData,
      team_id: currentTeam.id,
    });
  };

  const isStep1Valid = formData.username && formData.displayName;
  const isStep2Valid = formData.type;

  return (
    <div className="space-y-6">
      {/* 步骤指示器 */}
      <div className="flex items-center gap-2 text-sm">
        <div
          className={`flex items-center gap-1 ${
            step >= 1 ? 'text-primary' : 'text-gray-500'
          }`}
        >
          <span className="w-6 h-6 rounded-full bg-primary/20 flex items-center justify-center text-xs">
            1
          </span>
          <span>基本信息</span>
        </div>
        <ChevronRight className="w-4 h-4 text-gray-500" />
        <div
          className={`flex items-center gap-1 ${
            step >= 2 ? 'text-primary' : 'text-gray-500'
          }`}
        >
          <span className="w-6 h-6 rounded-full bg-primary/20 flex items-center justify-center text-xs">
            2
          </span>
          <span>类型配置</span>
        </div>
      </div>

      {step === 1 && (
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="username">
              用户名 <span className="text-red-500">*</span>
            </Label>
            <Input
              id="username"
              placeholder="例如: gaas-helper"
              value={formData.username}
              onChange={(e) =>
                setFormData({ ...formData, username: e.target.value })
              }
            />
            <p className="text-xs text-gray-500">
              用于 @提及，只能包含字母、数字、下划线和连字符
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="displayName">
              显示名称 <span className="text-red-500">*</span>
            </Label>
            <Input
              id="displayName"
              placeholder="例如: GAAS 助手"
              value={formData.displayName}
              onChange={(e) =>
                setFormData({ ...formData, displayName: e.target.value })
              }
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="description">描述</Label>
            <Textarea
              id="description"
              placeholder="描述这个 Bot 的功能..."
              value={formData.description}
              onChange={(e) =>
                setFormData({ ...formData, description: e.target.value })
              }
              rows={3}
            />
          </div>

          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={onCancel}>
              取消
            </Button>
            <Button onClick={() => setStep(2)} disabled={!isStep1Valid}>
              下一步
            </Button>
          </div>
        </div>
      )}

      {step === 2 && (
        <div className="space-y-4">
          <RadioGroup
            value={formData.type}
            onValueChange={(value) =>
              setFormData({ ...formData, type: value as BotType })
            }
            className="space-y-3"
          >
            {botTypes.map((type) => {
              const Icon = type.icon;
              return (
                <label
                  key={type.value}
                  className={`flex items-start gap-3 p-4 rounded-lg border cursor-pointer transition-colors ${
                    formData.type === type.value
                      ? 'border-primary bg-primary/5'
                      : 'border-white/10 hover:border-white/20'
                  }`}
                >
                  <RadioGroupItem value={type.value} className="mt-1" />
                  <div className="flex items-center gap-3 flex-1">
                    <div className="w-10 h-10 rounded-lg bg-slate-800 flex items-center justify-center">
                      <Icon className="w-5 h-5 text-gray-400" />
                    </div>
                    <div>
                      <p className="font-medium text-white">{type.label}</p>
                      <p className="text-sm text-gray-500">
                        {type.description}
                      </p>
                    </div>
                  </div>
                </label>
              );
            })}
          </RadioGroup>

          {/* AI Agent 特定配置 */}
          {formData.type === 'ai_agent' && (
            <div className="space-y-4 p-4 bg-slate-800/50 rounded-lg">
              <div className="space-y-2">
                <Label>选择 AI Agent</Label>
                <Select
                  value={formData.aiAgentId}
                  onValueChange={(value) =>
                    setFormData({ ...formData, aiAgentId: value })
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="选择一个 AI Agent" />
                  </SelectTrigger>
                  <SelectContent>
                    {/* TODO: 从 API 获取 AI Agent 列表 */}
                    <SelectItem value="agent1">通用助手</SelectItem>
                    <SelectItem value="agent2">代码助手</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>默认频道</Label>
                <Select
                  value={formData.defaultChannelId}
                  onValueChange={(value) =>
                    setFormData({ ...formData, defaultChannelId: value })
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="选择默认频道（可选）" />
                  </SelectTrigger>
                  <SelectContent>
                    {channels.map((channel) => (
                      <SelectItem key={channel.id} value={channel.id}>
                        #{channel.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
          )}

          {/* Webhook 特定配置 */}
          {formData.type === 'webhook' && (
            <div className="space-y-4 p-4 bg-slate-800/50 rounded-lg">
              <div className="space-y-2">
                <Label>目标频道</Label>
                <Select
                  value={formData.defaultChannelId}
                  onValueChange={(value) =>
                    setFormData({ ...formData, defaultChannelId: value })
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="选择接收消息的频道" />
                  </SelectTrigger>
                  <SelectContent>
                    {channels.map((channel) => (
                      <SelectItem key={channel.id} value={channel.id}>
                        #{channel.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
          )}

          <div className="flex justify-between">
            <Button variant="outline" onClick={() => setStep(1)}>
              上一步
            </Button>
            <div className="flex gap-2">
              <Button variant="outline" onClick={onCancel}>
                取消
              </Button>
              <Button
                onClick={handleSubmit}
                disabled={!isStep2Valid || createMutation.isPending}
                loading={createMutation.isPending}
              >
                创建 Bot
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default BotCreateForm;
