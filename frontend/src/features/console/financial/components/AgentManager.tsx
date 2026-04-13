/**
 * AI 交易代理管理组件
 * 提供代理列表、创建/编辑、启动/停止/暂停控制、实时仓位监控
 */

import React, { useState } from 'react';
import {
  useAgents,
  useCreateAgent,
  useUpdateAgent,
  useDeleteAgent,
  useStartAgent,
  useStopAgent,
  usePauseAgent,
  useAgentPositions,
  type TradingAgent,
  type CreateAgentRequest,
  type AgentConfig,
} from '../hooks/useFinancial';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Bot,
  Plus,
  Play,
  Pause,
  Square,
  Settings,
  TrendingUp,
  TrendingDown,
  Activity,
  Clock,
  Target,
  Trash2,
  Edit,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import { toast } from 'sonner';
import { formatNumber, formatPercent, formatDateTime } from '@/lib/utils';

// 代理类型选项
const agentTypes = [
  { value: 'scalping', label: ' scalp', description: '高频短线交易' },
  { value: 'swing', label: '波段交易', description: '中短期趋势跟踪' },
  { value: 'position', label: '趋势持仓', description: '长期趋势交易' },
  { value: 'arbitrage', label: '套利交易', description: '跨市场套利' },
  { value: 'market_making', label: '做市策略', description: '提供流动性' },
];

// 订单类型选项
const orderTypes = [
  { value: 'market', label: '市价单' },
  { value: 'limit', label: '限价单' },
  { value: 'twap', label: 'TWAP' },
  { value: 'vwap', label: 'VWAP' },
];

// 表单验证 schema
const agentFormSchema = z.object({
  name: z.string().min(1, '请输入代理名称'),
  description: z.string().optional(),
  type: z.enum(['scalping', 'swing', 'position', 'arbitrage', 'market_making']),
  symbols: z.string().min(1, '请输入交易对'),
  exchanges: z.string().min(1, '请输入交易所'),
  maxPositionSize: z.number().min(0, '仓位大小必须大于0'),
  maxPositions: z.number().min(1, '最大持仓数至少为1'),
  leverage: z.number().optional(),
  dailyLossLimit: z.number().optional(),
  weeklyLossLimit: z.number().optional(),
  maxDrawdownStop: z.number().optional(),
  orderType: z.enum(['market', 'limit', 'twap', 'vwap']),
  slippageTolerance: z.number().optional(),
  aiEnabled: z.boolean().default(false),
  aiModel: z.string().optional(),
  confidenceThreshold: z.number().min(0).max(1).optional(),
});

type AgentFormData = z.infer<typeof agentFormSchema>;

// 状态徽章组件
function StatusBadge({ status }: { status: TradingAgent['status'] }) {
  const variants = {
    idle: { label: '空闲', className: 'bg-gray-500' },
    running: { label: '运行中', className: 'bg-green-500' },
    paused: { label: '已暂停', className: 'bg-yellow-500' },
    error: { label: '错误', className: 'bg-red-500' },
  };
  const { label, className } = variants[status];

  return (
    <Badge className={className}>
      <span className="flex items-center gap-1">
        <span className="w-1.5 h-1.5 rounded-full bg-white animate-pulse" />
        {label}
      </span>
    </Badge>
  );
}

// 代理类型标签
function TypeBadge({ type }: { type: TradingAgent['type'] }) {
  const labels: Record<string, string> = {
    scalping: ' scalp',
    swing: '波段',
    position: '趋势',
    arbitrage: '套利',
    market_making: '做市',
  };
  return <Badge variant="outline">{labels[type] || type}</Badge>;
}

// 代理卡片组件
function AgentCard({
  agent,
  onEdit,
  onDelete,
  onStart,
  onStop,
  onPause,
  onViewPositions,
}: {
  agent: TradingAgent;
  onEdit: (agent: TradingAgent) => void;
  onDelete: (id: string) => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onPause: (id: string) => void;
  onViewPositions: (agent: TradingAgent) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const performance = agent.performance;

  return (
    <Card className="hover:shadow-md transition-shadow">
      <CardContent className="p-4">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-primary/10 rounded-lg">
              <Bot className="w-5 h-5 text-primary" />
            </div>
            <div>
              <h4 className="font-medium">{agent.name}</h4>
              <div className="flex items-center gap-2 mt-1">
                <TypeBadge type={agent.type} />
                <StatusBadge status={agent.status} />
                {agent.config?.aiEnabled && (
                  <Badge variant="secondary" className="text-xs">AI</Badge>
                )}
              </div>
            </div>
          </div>
          <div className="flex items-center gap-1">
            {agent.status === 'idle' && (
              <Button
                size="icon"
                variant="ghost"
                onClick={() => onStart(agent.id)}
                title="启动"
              >
                <Play className="w-4 h-4 text-green-500" />
              </Button>
            )}
            {agent.status === 'running' && (
              <>
                <Button
                  size="icon"
                  variant="ghost"
                  onClick={() => onPause(agent.id)}
                  title="暂停"
                >
                  <Pause className="w-4 h-4 text-yellow-500" />
                </Button>
                <Button
                  size="icon"
                  variant="ghost"
                  onClick={() => onStop(agent.id)}
                  title="停止"
                >
                  <Square className="w-4 h-4 text-red-500" />
                </Button>
              </>
            )}
            {agent.status === 'paused' && (
              <>
                <Button
                  size="icon"
                  variant="ghost"
                  onClick={() => onStart(agent.id)}
                  title="恢复"
                >
                  <Play className="w-4 h-4 text-green-500" />
                </Button>
                <Button
                  size="icon"
                  variant="ghost"
                  onClick={() => onStop(agent.id)}
                  title="停止"
                >
                  <Square className="w-4 h-4 text-red-500" />
                </Button>
              </>
            )}
            <Button
              size="icon"
              variant="ghost"
              onClick={() => onEdit(agent)}
              title="编辑"
            >
              <Edit className="w-4 h-4" />
            </Button>
            <Button
              size="icon"
              variant="ghost"
              onClick={() => onDelete(agent.id)}
              title="删除"
            >
              <Trash2 className="w-4 h-4 text-red-500" />
            </Button>
          </div>
        </div>

        {performance && (
          <div className="grid grid-cols-4 gap-4 mt-4 pt-4 border-t">
            <div>
              <p className="text-xs text-muted-foreground">今日盈亏</p>
              <p className={`text-sm font-medium ${performance.todayPnl >= 0 ? 'text-green-500' : 'text-red-500'}`}>
                {performance.todayPnl >= 0 ? '+' : ''}{formatNumber(performance.todayPnl)}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">总盈亏</p>
              <p className={`text-sm font-medium ${performance.totalPnl >= 0 ? 'text-green-500' : 'text-red-500'}`}>
                {performance.totalPnl >= 0 ? '+' : ''}{formatNumber(performance.totalPnl)}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">胜率</p>
              <p className="text-sm font-medium">{formatPercent(performance.winRate)}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">总交易</p>
              <p className="text-sm font-medium">{performance.totalTrades}</p>
            </div>
          </div>
        )}

        <div className="mt-4">
          <Button
            variant="ghost"
            size="sm"
            className="w-full"
            onClick={() => setExpanded(!expanded)}
          >
            {expanded ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}
            {expanded ? '收起详情' : '展开详情'}
          </Button>
        </div>

        {expanded && (
          <div className="mt-4 pt-4 border-t space-y-4">
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-muted-foreground">交易对:</span>
                <span className="ml-2">{agent.config.symbols.join(', ')}</span>
              </div>
              <div>
                <span className="text-muted-foreground">交易所:</span>
                <span className="ml-2">{agent.config.exchanges.join(', ')}</span>
              </div>
              <div>
                <span className="text-muted-foreground">最大仓位:</span>
                <span className="ml-2">{formatNumber(agent.config.maxPositionSize)}</span>
              </div>
              <div>
                <span className="text-muted-foreground">最大持仓数:</span>
                <span className="ml-2">{agent.config.maxPositions}</span>
              </div>
              {agent.config.leverage && (
                <div>
                  <span className="text-muted-foreground">杠杆:</span>
                  <span className="ml-2">{agent.config.leverage}x</span>
                </div>
              )}
              <div>
                <span className="text-muted-foreground">订单类型:</span>
                <span className="ml-2">{agent.config.orderType}</span>
              </div>
            </div>

            <Button
              variant="outline"
              className="w-full"
              onClick={() => onViewPositions(agent)}
            >
              <Activity className="w-4 h-4 mr-2" />
              查看当前持仓 ({agent.currentPositions?.length || 0})
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

// 代理表单组件
function AgentForm({
  initialData,
  onSubmit,
  onCancel,
}: {
  initialData?: TradingAgent;
  onSubmit: (data: CreateAgentRequest) => void;
  onCancel: () => void;
}) {
  const form = useForm<AgentFormData>({
    resolver: zodResolver(agentFormSchema),
    defaultValues: initialData
      ? {
          name: initialData.name,
          description: initialData.description || '',
          type: initialData.type,
          symbols: initialData.config.symbols.join(', '),
          exchanges: initialData.config.exchanges.join(', '),
          maxPositionSize: initialData.config.maxPositionSize,
          maxPositions: initialData.config.maxPositions,
          leverage: initialData.config.leverage,
          dailyLossLimit: initialData.config.dailyLossLimit,
          weeklyLossLimit: initialData.config.weeklyLossLimit,
          maxDrawdownStop: initialData.config.maxDrawdownStop,
          orderType: initialData.config.orderType,
          slippageTolerance: initialData.config.slippageTolerance,
          aiEnabled: initialData.config.aiEnabled,
          aiModel: initialData.config.aiModel,
          confidenceThreshold: initialData.config.confidenceThreshold,
        }
      : {
          name: '',
          description: '',
          type: 'swing',
          symbols: '',
          exchanges: '',
          maxPositionSize: 1000,
          maxPositions: 5,
          orderType: 'market',
          aiEnabled: false,
        },
  });

  const handleSubmit = (data: AgentFormData) => {
    const config: AgentConfig = {
      symbols: data.symbols.split(',').map(s => s.trim()).filter(Boolean),
      exchanges: data.exchanges.split(',').map(s => s.trim()).filter(Boolean),
      maxPositionSize: data.maxPositionSize,
      maxPositions: data.maxPositions,
      leverage: data.leverage,
      dailyLossLimit: data.dailyLossLimit,
      weeklyLossLimit: data.weeklyLossLimit,
      maxDrawdownStop: data.maxDrawdownStop,
      orderType: data.orderType,
      slippageTolerance: data.slippageTolerance,
      aiEnabled: data.aiEnabled,
      aiModel: data.aiModel,
      confidenceThreshold: data.confidenceThreshold,
    };

    onSubmit({
      name: data.name,
      description: data.description,
      type: data.type,
      config,
    });
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4 max-h-[600px] overflow-y-auto pr-2">
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>代理名称</FormLabel>
              <FormControl>
                <Input placeholder="输入代理名称" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="description"
          render={({ field }) => (
            <FormItem>
              <FormLabel>描述</FormLabel>
              <FormControl>
                <Input placeholder="可选描述" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="type"
          render={({ field }) => (
            <FormItem>
              <FormLabel>代理类型</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择类型" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  {agentTypes.map((type) => (
                    <SelectItem key={type.value} value={type.value}>
                      <div>
                        <div>{type.label}</div>
                        <div className="text-xs text-muted-foreground">{type.description}</div>
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <Tabs defaultValue="basic" className="w-full">
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="basic">基础配置</TabsTrigger>
            <TabsTrigger value="risk">风控设置</TabsTrigger>
            <TabsTrigger value="ai">AI 设置</TabsTrigger>
          </TabsList>

          <TabsContent value="basic" className="space-y-4">
            <FormField
              control={form.control}
              name="symbols"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>交易对</FormLabel>
                  <FormControl>
                    <Input placeholder="BTC-USD, ETH-USD (逗号分隔)" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="exchanges"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>交易所</FormLabel>
                  <FormControl>
                    <Input placeholder="binance, coinbase (逗号分隔)" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="maxPositionSize"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>最大仓位</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        {...field}
                        onChange={(e) => field.onChange(Number(e.target.value))}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="maxPositions"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>最大持仓数</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        {...field}
                        onChange={(e) => field.onChange(Number(e.target.value))}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="orderType"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>订单类型</FormLabel>
                  <Select onValueChange={field.onChange} defaultValue={field.value}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="选择订单类型" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {orderTypes.map((type) => (
                        <SelectItem key={type.value} value={type.value}>
                          {type.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="leverage"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>杠杆倍数 (可选)</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="1-100"
                      {...field}
                      onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </TabsContent>

          <TabsContent value="risk" className="space-y-4">
            <FormField
              control={form.control}
              name="dailyLossLimit"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>日亏损限制 (可选)</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="每日最大亏损金额"
                      {...field}
                      onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="weeklyLossLimit"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>周亏损限制 (可选)</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="每周最大亏损金额"
                      {...field}
                      onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="maxDrawdownStop"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>最大回撤止损 (可选)</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="百分比，如 10"
                      {...field}
                      onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="slippageTolerance"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>滑点容忍度 (可选)</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="百分比"
                      {...field}
                      onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </TabsContent>

          <TabsContent value="ai" className="space-y-4">
            <FormField
              control={form.control}
              name="aiEnabled"
              render={({ field }) => (
                <FormItem className="flex items-center justify-between">
                  <div>
                    <FormLabel>启用 AI</FormLabel>
                    <p className="text-sm text-muted-foreground">使用 AI 模型辅助交易决策</p>
                  </div>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </FormControl>
                </FormItem>
              )}
            />

            {form.watch('aiEnabled') && (
              <>
                <FormField
                  control={form.control}
                  name="aiModel"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>AI 模型</FormLabel>
                      <FormControl>
                        <Input placeholder="gpt-4, claude-3 等" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="confidenceThreshold"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>置信度阈值 (0-1)</FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          step="0.1"
                          min="0"
                          max="1"
                          placeholder="0.7"
                          {...field}
                          onChange={(e) => field.onChange(e.target.value ? Number(e.target.value) : undefined)}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </>
            )}
          </TabsContent>
        </Tabs>

        <div className="flex justify-end gap-2 pt-4">
          <Button type="button" variant="outline" onClick={onCancel}>
            取消
          </Button>
          <Button type="submit">
            {initialData ? '更新' : '创建'}
          </Button>
        </div>
      </form>
    </Form>
  );
}

// 持仓列表组件
function PositionsPanel({ agentId, agentName }: { agentId: string; agentName: string }) {
  const { data: positions = [], isLoading } = useAgentPositions(agentId);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-40">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
      </div>
    );
  }

  if (positions.length === 0) {
    return (
      <div className="text-center py-8 text-muted-foreground">
        <Target className="w-12 h-12 mx-auto mb-4 opacity-50" />
        <p>暂无持仓</p>
      </div>
    );
  }

  const totalUnrealizedPnl = positions.reduce((sum, p) => sum + p.unrealizedPnl, 0);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h4 className="font-medium">{agentName} - 当前持仓</h4>
        <div className="text-sm">
          <span className="text-muted-foreground">总未实现盈亏:</span>
          <span className={`ml-2 font-medium ${totalUnrealizedPnl >= 0 ? 'text-green-500' : 'text-red-500'}`}>
            {totalUnrealizedPnl >= 0 ? '+' : ''}{formatNumber(totalUnrealizedPnl)}
          </span>
        </div>
      </div>

      <div className="space-y-2">
        {positions.map((position) => (
          <Card key={position.id}>
            <CardContent className="p-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <Badge variant={position.side === 'long' ? 'default' : 'destructive'}>
                    {position.side === 'long' ? '多' : '空'}
                  </Badge>
                  <div>
                    <p className="font-medium">{position.symbol}</p>
                    <p className="text-xs text-muted-foreground">
                      {formatNumber(position.size)} @ {formatNumber(position.entryPrice)}
                    </p>
                  </div>
                </div>
                <div className="text-right">
                  <p className={`font-medium ${position.unrealizedPnl >= 0 ? 'text-green-500' : 'text-red-500'}`}>
                    {position.unrealizedPnl >= 0 ? '+' : ''}{formatNumber(position.unrealizedPnl)}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {position.unrealizedPnlPercent >= 0 ? '+' : ''}{formatPercent(position.unrealizedPnlPercent)}
                  </p>
                </div>
              </div>
              <div className="mt-2 pt-2 border-t text-xs text-muted-foreground">
                <span>开仓时间: {formatDateTime(position.openedAt)}</span>
                {(position.stopLoss || position.takeProfit) && (
                  <span className="ml-4">
                    {position.stopLoss && `止损: ${formatNumber(position.stopLoss)} `}
                    {position.takeProfit && `止盈: ${formatNumber(position.takeProfit)}`}
                  </span>
                )}
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}

// 主组件
export function AgentManager() {
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingAgent, setEditingAgent] = useState<TradingAgent | null>(null);
  const [positionsAgent, setPositionsAgent] = useState<TradingAgent | null>(null);

  const { data: agents = [], isLoading } = useAgents();
  const createAgent = useCreateAgent();
  const updateAgent = useUpdateAgent();
  const deleteAgent = useDeleteAgent();
  const startAgent = useStartAgent();
  const stopAgent = useStopAgent();
  const pauseAgent = usePauseAgent();

  const handleCreate = (data: CreateAgentRequest) => {
    createAgent.mutate(data, {
      onSuccess: () => {
        toast.success('代理创建成功');
        setDialogOpen(false);
      },
      onError: () => toast.error('创建失败'),
    });
  };

  const handleUpdate = (data: CreateAgentRequest) => {
    if (!editingAgent) return;
    updateAgent.mutate(
      { id: editingAgent.id, data },
      {
        onSuccess: () => {
          toast.success('代理更新成功');
          setDialogOpen(false);
          setEditingAgent(null);
        },
        onError: () => toast.error('更新失败'),
      }
    );
  };

  const handleDelete = (id: string) => {
    if (!confirm('确定要删除这个代理吗？')) return;
    deleteAgent.mutate(id, {
      onSuccess: () => toast.success('代理已删除'),
      onError: () => toast.error('删除失败'),
    });
  };

  const handleStart = (id: string) => {
    startAgent.mutate(id, {
      onSuccess: () => toast.success('代理已启动'),
      onError: () => toast.error('启动失败'),
    });
  };

  const handleStop = (id: string) => {
    stopAgent.mutate(id, {
      onSuccess: () => toast.success('代理已停止'),
      onError: () => toast.error('停止失败'),
    });
  };

  const handlePause = (id: string) => {
    pauseAgent.mutate(id, {
      onSuccess: () => toast.success('代理已暂停'),
      onError: () => toast.error('暂停失败'),
    });
  };

  const openEditDialog = (agent: TradingAgent) => {
    setEditingAgent(agent);
    setDialogOpen(true);
  };

  const openCreateDialog = () => {
    setEditingAgent(null);
    setDialogOpen(true);
  };

  // 统计信息
  const runningCount = agents.filter((a) => a.status === 'running').length;
  const totalPnl = agents.reduce((sum, a) => sum + (a.performance?.totalPnl || 0), 0);
  const totalTrades = agents.reduce((sum, a) => sum + (a.performance?.totalTrades || 0), 0);

  return (
    <div className="space-y-6">
      {/* 统计概览 */}
      <div className="grid grid-cols-4 gap-4">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              代理总数
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              <Bot className="w-5 h-5 text-primary" />
              <span className="text-2xl font-bold">{agents.length}</span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              运行中
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              <Activity className="w-5 h-5 text-green-500" />
              <span className="text-2xl font-bold">{runningCount}</span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              总盈亏
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              {totalPnl >= 0 ? (
                <TrendingUp className="w-5 h-5 text-green-500" />
              ) : (
                <TrendingDown className="w-5 h-5 text-red-500" />
              )}
              <span className={`text-2xl font-bold ${totalPnl >= 0 ? 'text-green-500' : 'text-red-500'}`}>
                {totalPnl >= 0 ? '+' : ''}{formatNumber(totalPnl)}
              </span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              总交易次数
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2">
              <Clock className="w-5 h-5 text-primary" />
              <span className="text-2xl font-bold">{totalTrades}</span>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 代理列表 */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>AI 交易代理</CardTitle>
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={openCreateDialog}>
                <Plus className="w-4 h-4 mr-2" />
                创建代理
              </Button>
            </DialogTrigger>
            <DialogContent className="max-w-2xl">
              <DialogHeader>
                <DialogTitle>
                  {editingAgent ? '编辑代理' : '创建代理'}
                </DialogTitle>
              </DialogHeader>
              <AgentForm
                initialData={editingAgent || undefined}
                onSubmit={editingAgent ? handleUpdate : handleCreate}
                onCancel={() => {
                  setDialogOpen(false);
                  setEditingAgent(null);
                }}
              />
            </DialogContent>
          </Dialog>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex items-center justify-center h-40">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
            </div>
          ) : agents.length === 0 ? (
            <div className="text-center py-12 text-muted-foreground">
              <Bot className="w-16 h-16 mx-auto mb-4 opacity-50" />
              <p className="text-lg font-medium mb-2">暂无交易代理</p>
              <p className="text-sm mb-4">创建你的第一个 AI 交易代理</p>
              <Button onClick={openCreateDialog}>
                <Plus className="w-4 h-4 mr-2" />
                创建代理
              </Button>
            </div>
          ) : (
            <div className="grid gap-4">
              {agents.map((agent) => (
                <AgentCard
                  key={agent.id}
                  agent={agent}
                  onEdit={openEditDialog}
                  onDelete={handleDelete}
                  onStart={handleStart}
                  onStop={handleStop}
                  onPause={handlePause}
                  onViewPositions={setPositionsAgent}
                />
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* 持仓详情对话框 */}
      <Dialog open={!!positionsAgent} onOpenChange={() => setPositionsAgent(null)}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>持仓详情</DialogTitle>
          </DialogHeader>
          {positionsAgent && (
            <PositionsPanel agentId={positionsAgent.id} agentName={positionsAgent.name} />
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}
