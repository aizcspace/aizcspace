/**
 * VPhoneTaskPanel - 任务队列面板
 *
 * 显示指定设备的任务队列和状态
 */

import { useState, useEffect } from 'react';
import { ListTodo, Play, Pause, X, Clock, CheckCircle, AlertCircle } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { cn } from '@/lib/utils';
import { vphoneApi } from '../services/vphoneApi';
import type { Task } from '../types';

interface VPhoneTaskPanelProps {
  deviceId: string;
}

export function VPhoneTaskPanel({ deviceId }: VPhoneTaskPanelProps) {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [isLoading, setIsLoading] = useState(false);

  // 加载任务列表
  const loadTasks = async () => {
    setIsLoading(true);
    try {
      const data = await vphoneApi.getTasks({ device_id: deviceId });
      setTasks(data.tasks);
    } catch (error) {
      console.error('Failed to load tasks:', error);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    loadTasks();
    // 定期刷新
    const interval = setInterval(loadTasks, 3000);
    return () => clearInterval(interval);
  }, [deviceId]);

  // 取消任务
  const handleCancel = async (taskId: string) => {
    try {
      await vphoneApi.cancelTask(taskId);
      loadTasks();
    } catch (error) {
      console.error('Failed to cancel task:', error);
    }
  };

  // 获取状态样式
  const getStatusBadge = (status: Task['status']) => {
    const styles = {
      pending: { color: 'bg-yellow-500', icon: Clock, text: '待执行' },
      queued: { color: 'bg-blue-500', icon: ListTodo, text: '队列中' },
      executing: { color: 'bg-purple-500', icon: Play, text: '执行中' },
      completed: { color: 'bg-green-500', icon: CheckCircle, text: '已完成' },
      failed: { color: 'bg-red-500', icon: AlertCircle, text: '失败' },
      cancelled: { color: 'bg-gray-500', icon: X, text: '已取消' },
    };
    const style = styles[status];
    const Icon = style.icon;
    return (
      <Badge className={cn(style.color, 'text-white')}>
        <Icon className="w-3 h-3 mr-1" />
        {style.text}
      </Badge>
    );
  };

  return (
    <div className="h-full flex flex-col p-4">
      <div className="flex items-center justify-between mb-4">
        <h3 className="font-medium">任务队列</h3>
        <Button variant="outline" size="sm" onClick={loadTasks} disabled={isLoading}>
          刷新
        </Button>
      </div>

      <ScrollArea className="flex-1">
        <div className="space-y-2">
          {tasks.length === 0 ? (
            <div className="text-center text-muted-foreground py-8">
              <ListTodo className="w-12 h-12 mx-auto mb-2 opacity-30" />
              <p>暂无任务</p>
            </div>
          ) : (
            tasks.map((task) => (
              <Card key={task.id} className={cn(
                'transition-colors',
                task.status === 'executing' && 'border-primary'
              )}>
                <CardContent className="p-3">
                  <div className="flex items-start justify-between">
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2 mb-1">
                        {getStatusBadge(task.status)}
                        <Badge variant="outline">{task.workbench_id}</Badge>
                      </div>
                      <p className="text-sm truncate">{task.instruction}</p>
                      <div className="flex items-center gap-2 mt-1 text-xs text-muted-foreground">
                        <span>类型: {task.type}</span>
                        <span>•</span>
                        <span>优先级: {task.priority}</span>
                        <span>•</span>
                        <span>{new Date(task.created_at).toLocaleTimeString()}</span>
                      </div>
                    </div>
                    {(task.status === 'pending' || task.status === 'queued') && (
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-8 w-8 p-0 text-red-500"
                        onClick={() => handleCancel(task.id)}
                      >
                        <X className="w-4 h-4" />
                      </Button>
                    )}
                  </div>
                </CardContent>
              </Card>
            ))
          )}
        </div>
      </ScrollArea>
    </div>
  );
}

export default VPhoneTaskPanel;
