// WorkbenchMemories.tsx - 统一工作台记忆管理
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Brain, Sparkles, Clock, Trash2, RefreshCw, ChevronRight, Database, Bot } from 'lucide-react';
import { useState } from 'react';

const WorkbenchMemories = () => {
  const [selectedWorkbench, setSelectedWorkbench] = useState<string | null>(null);

  // 模拟工作台数据
  const workbenches = [
    { id: 'financial', name: '金融工作台', icon: '📈', memoryCount: 128 },
    { id: 'video', name: '视频工作台', icon: '🎬', memoryCount: 64 },
    { id: 'ecommerce', name: '电商工作台', icon: '🛒', memoryCount: 89 },
    { id: 'marketing', name: '营销工作台', icon: '📢', memoryCount: 45 },
    { id: 'dev', name: '开发工作台', icon: '💻', memoryCount: 234 },
  ];

  // 模拟记忆数据
  const memories = [
    { id: '1', key: 'user_preference', type: 'preference', value: '喜欢使用 GPT-4 进行代码审查', source: 'financial', createdAt: '2026-03-27' },
    { id: '2', key: 'strategy_pattern', type: 'skill', value: '网格交易策略适合震荡行情', source: 'financial', createdAt: '2026-03-26' },
    { id: '3', key: 'video_style', type: 'context', value: '用户偏好竖屏短视频', source: 'video', createdAt: '2026-03-25' },
    { id: '4', key: 'learning_skill', type: 'skill', value: '已学习 A/B 测试技能', source: 'ecommerce', createdAt: '2026-03-24' },
  ];

  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'session': return <Clock className="w-4 h-4" />;
      case 'context': return <Brain className="w-4 h-4" />;
      case 'preference': return <Sparkles className="w-4 h-4" />;
      case 'skill': return <Bot className="w-4 h-4" />;
      default: return <Database className="w-4 h-4" />;
    }
  };

  const getTypeColor = (type: string) => {
    switch (type) {
      case 'session': return 'bg-blue-500/20 text-blue-400 border-blue-500/30';
      case 'context': return 'bg-purple-500/20 text-purple-400 border-purple-500/30';
      case 'preference': return 'bg-amber-500/20 text-amber-400 border-amber-500/30';
      case 'skill': return 'bg-green-500/20 text-green-400 border-green-500/30';
      default: return 'bg-slate-500/20 text-slate-400 border-slate-500/30';
    }
  };

  return (
    <div className="space-y-6">
      {/* 工作台选择 */}
      <div className="grid grid-cols-5 gap-4">
        {workbenches.map((wb) => (
          <Card 
            key={wb.id}
            className={`cursor-pointer transition-all hover:border-blue-500/50 ${selectedWorkbench === wb.id ? 'border-blue-500 bg-blue-500/10' : 'border-slate-700'}`}
            onClick={() => setSelectedWorkbench(wb.id)}
          >
            <CardContent className="p-4 text-center">
              <div className="text-2xl mb-2">{wb.icon}</div>
              <div className="text-sm font-medium">{wb.name}</div>
              <Badge variant="secondary" className="mt-2">{wb.memoryCount} 条记忆</Badge>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* 记忆列表 */}
      {selectedWorkbench && (
        <Card className="border-slate-700">
          <CardHeader>
            <CardTitle className="flex items-center justify-between">
              <span>工作台记忆</span>
              <div className="flex gap-2">
                <Button size="sm" variant="outline">
                  <RefreshCw className="w-4 h-4 mr-1" />
                  同步
                </Button>
              </div>
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {memories.filter(m => !selectedWorkbench || m.source === selectedWorkbench).map((mem) => (
                <div 
                  key={mem.id}
                  className="flex items-center justify-between p-3 rounded-lg bg-slate-800/50 border border-slate-700 hover:border-slate-600"
                >
                  <div className="flex items-center gap-3">
                    <div className={`p-2 rounded-lg border ${getTypeColor(mem.type)}`}>
                      {getTypeIcon(mem.type)}
                    </div>
                    <div>
                      <div className="font-medium">{mem.key}</div>
                      <div className="text-sm text-slate-400 line-clamp-1">{mem.value}</div>
                    </div>
                  </div>
                  <div className="flex items-center gap-3">
                    <Badge variant="outline">{mem.createdAt}</Badge>
                    <Button size="sm" variant="ghost">
                      <Trash2 className="w-4 h-4 text-red-400" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* 统一记忆同步按钮 */}
      <Card className="border-blue-500/30 bg-blue-500/5">
        <CardContent className="p-4 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Brain className="w-6 h-6 text-blue-400" />
            <div>
              <div className="font-medium">同步到 OpenClaw</div>
              <div className="text-sm text-slate-400">将所有工作台记忆统一同步到 OpenClaw</div>
            </div>
          </div>
          <Button>
            <Sparkles className="w-4 h-4 mr-2" />
            同步
          </Button>
        </CardContent>
      </Card>
    </div>
  );
};

export default WorkbenchMemories;
