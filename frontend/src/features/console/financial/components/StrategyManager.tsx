/**
 * 策略管理组件
 * 管理量化策略的创建、编辑、回测和部署
 */

import { useState, useEffect } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  listStrategies,
  createStrategy,
  updateStrategy,
  deleteStrategy,
  toggleStrategy,
  listStrategyTemplates,
  type QuantStrategy,
  type CreateStrategyRequest,
  type StrategyTemplate,
} from '@/services/financial';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  Plus,
  Play,
  Pause,
  Edit2,
  Trash2,
  TrendingUp,
  Grid3X3,
  ArrowLeftRight,
  Settings,
  Sparkles,
  ChevronRight,
  BarChart3,
  Target,
  Shield,
  Loader2,
} from 'lucide-react';

interface StrategyManagerProps {
  onSelectStrategy?: (strategy: QuantStrategy) => void;
  onBacktestStrategy?: (strategy: QuantStrategy) => void;
}

const STRATEGY_TYPES = [
  { value: 'trend', label: { zh: '趋势跟踪', en: 'Trend Following' }, icon: TrendingUp, color: 'blue' },
  { value: 'grid', label: { zh: '网格交易', en: 'Grid Trading' }, icon: Grid3X3, color: 'green' },
  { value: 'arbitrage', label: { zh: '套利策略', en: 'Arbitrage' }, icon: ArrowLeftRight, color: 'purple' },
  { value: 'options', label: { zh: '期权策略', en: 'Options' }, icon: Settings, color: 'orange' },
  { value: 'custom', label: { zh: '自定义', en: 'Custom' }, icon: Sparkles, color: 'pink' },
];

const RISK_LEVELS = [
  { value: 'low', label: { zh: '低风险', en: 'Low Risk' }, color: 'bg-green-500' },
  { value: 'medium', label: { zh: '中风险', en: 'Medium Risk' }, color: 'bg-yellow-500' },
  { value: 'high', label: { zh: '高风险', en: 'High Risk' }, color: 'bg-red-500' },
];

export function StrategyManager({ onSelectStrategy, onBacktestStrategy }: StrategyManagerProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState('my-strategies');
  const [searchQuery, setSearchQuery] = useState('');

  // 对话框状态
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [editDialogOpen, setEditDialogOpen] = useState(false);
  const [templateDialogOpen, setTemplateDialogOpen] = useState(false);
  const [editingStrategy, setEditingStrategy] = useState<QuantStrategy | null>(null);

  // 表单状态
  const [formData, setFormData] = useState<Partial<CreateStrategyRequest>>({
    name: '',
    description: '',
    type: 'trend',
    config: {
      symbols: ['BTC/USDT'],
      timeframe: '1h',
      initialCapital: 10000,
      positionSize: 10,
      maxPositions: 5,
      stopLoss: 5,
      takeProfit: 10,
    },
  });

  // 获取策略列表
  const { data: strategies, isLoading: strategiesLoading } = useQuery({
    queryKey: ['financial-strategies'],
    queryFn: () => listStrategies(),
  });

  // 获取策略模板
  const { data: templates, isLoading: templatesLoading } = useQuery({
    queryKey: ['strategy-templates'],
    queryFn: () => listStrategyTemplates(),
    enabled: templateDialogOpen,
  });

  // 创建策略
  const createMutation = useMutation({
    mutationFn: createStrategy,
    onSuccess: () => {
      toast({
        title: isZh ? '策略创建成功' : 'Strategy created',
        description: isZh ? '新策略已添加到您的列表' : 'New strategy added to your list',
      });
      setCreateDialogOpen(false);
      resetForm();
      queryClient.invalidateQueries({ queryKey: ['financial-strategies'] });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '创建失败' : 'Creation failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 更新策略
  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: any }) => updateStrategy(id, data),
    onSuccess: () => {
      toast({
        title: isZh ? '策略更新成功' : 'Strategy updated',
      });
      setEditDialogOpen(false);
      setEditingStrategy(null);
      queryClient.invalidateQueries({ queryKey: ['financial-strategies'] });
    },
  });

  // 删除策略
  const deleteMutation = useMutation({
    mutationFn: deleteStrategy,
    onSuccess: () => {
      toast({
        title: isZh ? '策略已删除' : 'Strategy deleted',
      });
      queryClient.invalidateQueries({ queryKey: ['financial-strategies'] });
    },
  });

  // 切换策略状态
  const toggleMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'active' | 'paused' }) =>
      toggleStrategy(id, status),
    onSuccess: (_, variables) => {
      toast({
        title: variables.status === 'active'
          ? (isZh ? '策略已启动' : 'Strategy started')
          : (isZh ? '策略已暂停' : 'Strategy paused'),
      });
      queryClient.invalidateQueries({ queryKey: ['financial-strategies'] });
    },
  });

  const resetForm = () => {
    setFormData({
      name: '',
      description: '',
      type: 'trend',
      config: {
        symbols: ['BTC/USDT'],
        timeframe: '1h',
        initialCapital: 10000,
        positionSize: 10,
        maxPositions: 5,
        stopLoss: 5,
        takeProfit: 10,
      },
    });
  };

  const handleEdit = (strategy: QuantStrategy) => {
    setEditingStrategy(strategy);
    setFormData({
      name: strategy.name,
      description: strategy.description,
      type: strategy.type,
      config: strategy.config,
    });
    setEditDialogOpen(true);
  };

  const handleCreate = () => {
    if (!formData.name?.trim()) {
      toast({
        title: isZh ? '请输入策略名称' : 'Please enter strategy name',
        variant: 'destructive',
      });
      return;
    }
    createMutation.mutate(formData as CreateStrategyRequest);
  };

  const handleUpdate = () => {
    if (!editingStrategy) return;
    updateMutation.mutate({
      id: editingStrategy.id,
      data: formData,
    });
  };

  const getStrategyTypeInfo = (type: string) => {
    return STRATEGY_TYPES.find(t => t.value === type) || STRATEGY_TYPES[4];
  };

  const getRiskLevel = (performance?: QuantStrategy['performance']) => {
    if (!performance) return RISK_LEVELS[1];
    if (performance.maxDrawdown < 10) return RISK_LEVELS[0];
    if (performance.maxDrawdown > 20) return RISK_LEVELS[2];
    return RISK_LEVELS[1];
  };

  const filteredStrategies = strategies?.filter(s =>
    s.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    s.description?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="h-full flex flex-col">
      {/* 头部 */}
      <div className="flex items-center justify-between p-4 border-b border-slate-800">
        <div>
          <h2 className="text-xl font-semibold text-white">
            {isZh ? '策略管理' : 'Strategy Manager'}
          </h2>
          <p className="text-sm text-slate-400">
            {isZh ? '创建和管理您的量化交易策略' : 'Create and manage your quantitative trading strategies'}
          </p>
        </div>
        <div className="flex gap-2">
          <Button
            variant="outline"
            onClick={() => setTemplateDialogOpen(true)}
          >
            <Sparkles className="w-4 h-4 mr-2" />
            {isZh ? '从模板创建' : 'From Template'}
          </Button>
          <Button
            onClick={() => {
              resetForm();
              setCreateDialogOpen(true);
            }}
            className="bg-gradient-to-r from-blue-500 to-cyan-500"
          >
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '新建策略' : 'New Strategy'}
          </Button>
        </div>
      </div>

      {/* 搜索和筛选 */}
      <div className="p-4 border-b border-slate-800">
        <Input
          placeholder={isZh ? '搜索策略...' : 'Search strategies...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="bg-slate-900 border-slate-700"
        />
      </div>

      {/* 策略列表 */}
      <div className="flex-1 overflow-auto p-4">
        {strategiesLoading ? (
          <div className="flex items-center justify-center h-64">
            <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
          </div>
        ) : !filteredStrategies?.length ? (
          <div className="text-center py-16 text-slate-500">
            <Target className="w-16 h-16 mx-auto mb-4 opacity-50" />
            <p className="text-lg">{isZh ? '暂无策略' : 'No strategies'}</p>
            <p className="text-sm mt-2">
              {isZh ? '点击上方按钮创建您的第一个策略' : 'Click the button above to create your first strategy'}
            </p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {filteredStrategies.map((strategy) => {
              const typeInfo = getStrategyTypeInfo(strategy.type);
              const riskLevel = getRiskLevel(strategy.performance);
              const Icon = typeInfo.icon;

              return (
                <Card
                  key={strategy.id}
                  className="bg-slate-900 border-slate-800 hover:border-slate-700 transition-all cursor-pointer group"
                  onClick={() => onSelectStrategy?.(strategy)}
                >
                  <CardHeader className="pb-3">
                    <div className="flex items-start justify-between">
                      <div className={`p-2 rounded-lg bg-${typeInfo.color}-500/20`}>
                        <Icon className={`w-5 h-5 text-${typeInfo.color}-400`} />
                      </div>
                      <div className="flex items-center gap-1">
                        {strategy.status === 'active' ? (
                          <Badge className="bg-green-500/20 text-green-400 border-green-500/30">
                            {isZh ? '运行中' : 'Active'}
                          </Badge>
                        ) : strategy.status === 'paused' ? (
                          <Badge className="bg-yellow-500/20 text-yellow-400 border-yellow-500/30">
                            {isZh ? '已暂停' : 'Paused'}
                          </Badge>
                        ) : (
                          <Badge className="bg-slate-500/20 text-slate-400 border-slate-500/30">
                            {isZh ? '已归档' : 'Archived'}
                          </Badge>
                        )}
                      </div>
                    </div>
                    <CardTitle className="text-lg mt-3">{strategy.name}</CardTitle>
                    <CardDescription className="line-clamp-2">
                      {strategy.description || (isZh ? '暂无描述' : 'No description')}
                    </CardDescription>
                  </CardHeader>

                  <CardContent>
                    {/* 绩效指标 */}
                    {strategy.performance ? (
                      <div className="grid grid-cols-2 gap-3 mb-4">
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <div className="text-xs text-slate-400">{isZh ? '总收益' : 'Total Return'}</div>
                          <div className={`text-lg font-semibold ${strategy.performance.totalReturn >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                            {strategy.performance.totalReturn >= 0 ? '+' : ''}
                            {strategy.performance.totalReturn.toFixed(2)}%
                          </div>
                        </div>
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <div className="text-xs text-slate-400">{isZh ? '夏普比率' : 'Sharpe Ratio'}</div>
                          <div className="text-lg font-semibold text-blue-400">
                            {strategy.performance.sharpeRatio.toFixed(2)}
                          </div>
                        </div>
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <div className="text-xs text-slate-400">{isZh ? '最大回撤' : 'Max Drawdown'}</div>
                          <div className="text-lg font-semibold text-red-400">
                            -{strategy.performance.maxDrawdown.toFixed(2)}%
                          </div>
                        </div>
                        <div className="bg-slate-800/50 rounded-lg p-2">
                          <div className="text-xs text-slate-400">{isZh ? '胜率' : 'Win Rate'}</div>
                          <div className="text-lg font-semibold text-cyan-400">
                            {(strategy.performance.winRate * 100).toFixed(1)}%
                          </div>
                        </div>
                      </div>
                    ) : (
                      <div className="text-center py-4 text-slate-500 text-sm mb-4">
                        {isZh ? '暂无绩效数据' : 'No performance data'}
                      </div>
                    )}

                    {/* 操作按钮 */}
                    <div className="flex gap-2">
                      {strategy.status === 'active' ? (
                        <Button
                          variant="outline"
                          size="sm"
                          className="flex-1"
                          onClick={(e) => {
                            e.stopPropagation();
                            toggleMutation.mutate({ id: strategy.id, status: 'paused' });
                          }}
                        >
                          <Pause className="w-4 h-4 mr-1" />
                          {isZh ? '暂停' : 'Pause'}
                        </Button>
                      ) : (
                        <Button
                          variant="outline"
                          size="sm"
                          className="flex-1"
                          onClick={(e) => {
                            e.stopPropagation();
                            toggleMutation.mutate({ id: strategy.id, status: 'active' });
                          }}
                        >
                          <Play className="w-4 h-4 mr-1" />
                          {isZh ? '启动' : 'Start'}
                        </Button>
                      )}
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={(e) => {
                          e.stopPropagation();
                          onBacktestStrategy?.(strategy);
                        }}
                      >
                        <BarChart3 className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleEdit(strategy);
                        }}
                      >
                        <Edit2 className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        className="text-red-500 hover:text-red-600"
                        onClick={(e) => {
                          e.stopPropagation();
                          if (confirm(isZh ? '确定删除此策略?' : 'Delete this strategy?')) {
                            deleteMutation.mutate(strategy.id);
                          }
                        }}
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        )}
      </div>

      {/* 创建策略对话框 */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="max-w-2xl max-h-[90vh] overflow-auto">
          <DialogHeader>
            <DialogTitle>{isZh ? '创建新策略' : 'Create New Strategy'}</DialogTitle>
            <DialogDescription>
              {isZh ? '配置您的量化交易策略参数' : 'Configure your quantitative trading strategy'}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '策略名称' : 'Strategy Name'}</label>
              <Input
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                placeholder={isZh ? '例如：BTC趋势跟踪策略' : 'e.g., BTC Trend Following'}
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '描述' : 'Description'}</label>
              <Input
                value={formData.description}
                onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                placeholder={isZh ? '策略说明...' : 'Strategy description...'}
              />
            </div>

            <div>
              <label className="text-sm font-medium mb-2 block">{isZh ? '策略类型' : 'Strategy Type'}</label>
              <Select
                value={formData.type}
                onValueChange={(value) => setFormData({ ...formData, type: value as any })}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {STRATEGY_TYPES.map((type) => (
                    <SelectItem key={type.value} value={type.value}>
                      {isZh ? type.label.zh : type.label.en}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '交易对' : 'Trading Pair'}</label>
                <Input
                  value={formData.config?.symbols?.[0]}
                  onChange={(e) => setFormData({
                    ...formData,
                    config: { ...formData.config, symbols: [e.target.value] }
                  })}
                  placeholder="BTC/USDT"
                />
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '时间周期' : 'Timeframe'}</label>
                <Select
                  value={formData.config?.timeframe}
                  onValueChange={(value) => setFormData({
                    ...formData,
                    config: { ...formData.config, timeframe: value }
                  })}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="1m">1m</SelectItem>
                    <SelectItem value="5m">5m</SelectItem>
                    <SelectItem value="15m">15m</SelectItem>
                    <SelectItem value="1h">1h</SelectItem>
                    <SelectItem value="4h">4h</SelectItem>
                    <SelectItem value="1d">1d</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '初始资金' : 'Initial Capital'}</label>
                <Input
                  type="number"
                  value={formData.config?.initialCapital}
                  onChange={(e) => setFormData({
                    ...formData,
                    config: { ...formData.config, initialCapital: Number(e.target.value) }
                  })}
                />
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '仓位大小(%)' : 'Position Size(%)'}</label>
                <Input
                  type="number"
                  value={formData.config?.positionSize}
                  onChange={(e) => setFormData({
                    ...formData,
                    config: { ...formData.config, positionSize: Number(e.target.value) }
                  })}
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '止损(%)' : 'Stop Loss(%)'}</label>
                <Input
                  type="number"
                  value={formData.config?.stopLoss}
                  onChange={(e) => setFormData({
                    ...formData,
                    config: { ...formData.config, stopLoss: Number(e.target.value) }
                  })}
                />
              </div>
              <div>
                <label className="text-sm font-medium mb-2 block">{isZh ? '止盈(%)' : 'Take Profit(%)'}</label>
                <Input
                  type="number"
                  value={formData.config?.takeProfit}
                  onChange={(e) => setFormData({
                    ...formData,
                    config: { ...formData.config, takeProfit: Number(e.target.value) }
                  })}
                />
              </div>
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleCreate}
              disabled={createMutation.isPending}
              className="bg-gradient-to-r from-blue-500 to-cyan-500"
            >
              {createMutation.isPending ? (
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
              ) : null}
              {isZh ? '创建' : 'Create'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 模板对话框 */}
      <Dialog open={templateDialogOpen} onOpenChange={setTemplateDialogOpen}>
        <DialogContent className="max-w-3xl max-h-[90vh] overflow-auto">
          <DialogHeader>
            <DialogTitle>{isZh ? '策略模板' : 'Strategy Templates'}</DialogTitle>
            <DialogDescription>
              {isZh ? '选择一个预设模板快速开始' : 'Choose a preset template to get started quickly'}
            </DialogDescription>
          </DialogHeader>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 py-4">
            {templatesLoading ? (
              <div className="col-span-2 text-center py-8">
                <Loader2 className="w-8 h-8 animate-spin mx-auto" />
              </div>
            ) : templates?.map((template) => {
              const typeInfo = getStrategyTypeInfo(template.type);
              const Icon = typeInfo.icon;

              return (
                <Card
                  key={template.id}
                  className="cursor-pointer hover:border-blue-500 transition-all"
                  onClick={() => {
                    setFormData({
                      ...formData,
                      name: template.name,
                      description: template.description,
                      type: template.type,
                      config: { ...formData.config, ...template.defaultConfig },
                    });
                    setTemplateDialogOpen(false);
                    setCreateDialogOpen(true);
                  }}
                >
                  <CardHeader>
                    <div className={`p-2 rounded-lg bg-${typeInfo.color}-500/20 w-fit`}>
                      <Icon className={`w-5 h-5 text-${typeInfo.color}-400`} />
                    </div>
                    <CardTitle className="text-lg">{template.name}</CardTitle>
                    <CardDescription>{template.description}</CardDescription>
                  </CardHeader>
                  <CardContent>
                    <div className="flex flex-wrap gap-2">
                      {template.tags.map((tag) => (
                        <Badge key={tag} variant="secondary" className="text-xs">
                          {tag}
                        </Badge>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default StrategyManager;
