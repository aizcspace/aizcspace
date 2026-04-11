/**
 * 渲染队列页面
 */

import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Clock,
  Play,
  Pause,
  RotateCcw,
  X,
  CheckCircle2,
  AlertCircle,
  Loader2,
  Video,
  MoreVertical,
  Download,
  Trash2,
  Filter,
  RefreshCw,
  Calendar,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { motion, AnimatePresence } from 'framer-motion';
import { formatDuration, formatDate } from '../utils';

type RenderStatus = 'queued' | 'rendering' | 'completed' | 'failed' | 'paused';
type RenderPriority = 'low' | 'normal' | 'high';

interface RenderTask {
  id: string;
  projectId: string;
  projectName: string;
  status: RenderStatus;
  progress: number;
  priority: RenderPriority;
  resolution: string;
  format: string;
  estimatedTime: number;
  elapsedTime: number;
  createdAt: string;
  completedAt?: string;
  error?: string;
  outputUrl?: string;
  thumbnail?: string;
}

const statusConfig: Record<RenderStatus, { label: string; color: string; icon: React.ReactNode }> = {
  queued: { label: '队列中', color: 'bg-gray-500', icon: <Clock className="w-4 h-4" /> },
  rendering: { label: '渲染中', color: 'bg-blue-500', icon: <Loader2 className="w-4 h-4 animate-spin" /> },
  completed: { label: '已完成', color: 'bg-green-500', icon: <CheckCircle2 className="w-4 h-4" /> },
  failed: { label: '失败', color: 'bg-red-500', icon: <AlertCircle className="w-4 h-4" /> },
  paused: { label: '已暂停', color: 'bg-yellow-500', icon: <Pause className="w-4 h-4" /> },
};

const priorityConfig: Record<RenderPriority, { label: string; color: string }> = {
  low: { label: '低', color: 'bg-gray-400' },
  normal: { label: '正常', color: 'bg-blue-400' },
  high: { label: '高', color: 'bg-red-400' },
};

const mockTasks: RenderTask[] = [
  {
    id: '1',
    projectId: 'p1',
    projectName: 'AI产品介绍视频',
    status: 'rendering',
    progress: 65,
    priority: 'high',
    resolution: '1920x1080',
    format: 'MP4',
    estimatedTime: 300,
    elapsedTime: 195,
    createdAt: '2026-03-29T10:00:00Z',
    thumbnail: '',
  },
  {
    id: '2',
    projectId: 'p2',
    projectName: '教程：量化交易策略',
    status: 'queued',
    progress: 0,
    priority: 'normal',
    resolution: '1920x1080',
    format: 'MP4',
    estimatedTime: 600,
    elapsedTime: 0,
    createdAt: '2026-03-29T09:30:00Z',
    thumbnail: '',
  },
  {
    id: '3',
    projectId: 'p3',
    projectName: '短视频：市场分析',
    status: 'completed',
    progress: 100,
    priority: 'normal',
    resolution: '1080x1920',
    format: 'MP4',
    estimatedTime: 120,
    elapsedTime: 120,
    createdAt: '2026-03-29T08:00:00Z',
    completedAt: '2026-03-29T08:02:00Z',
    outputUrl: '#',
    thumbnail: '',
  },
  {
    id: '4',
    projectId: 'p4',
    projectName: '产品演示',
    status: 'failed',
    progress: 45,
    priority: 'low',
    resolution: '3840x2160',
    format: 'MOV',
    estimatedTime: 900,
    elapsedTime: 405,
    createdAt: '2026-03-28T16:00:00Z',
    error: '内存不足，请降低分辨率重试',
    thumbnail: '',
  },
];

export default function RenderQueue() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigate = useNavigate();

  const [tasks, setTasks] = useState<RenderTask[]>(mockTasks);
  const [statusFilter, setStatusFilter] = useState<RenderStatus | 'all'>('all');
  const [selectedTask, setSelectedTask] = useState<RenderTask | null>(null);
  const [detailDialogOpen, setDetailDialogOpen] = useState(false);
  const [expandedTasks, setExpandedTasks] = useState<Set<string>>(new Set());

  // Simulate progress updates
  useEffect(() => {
    const interval = setInterval(() => {
      setTasks((prev) =>
        prev.map((task) => {
          if (task.status === 'rendering') {
            const newProgress = Math.min(task.progress + Math.random() * 2, 99);
            return {
              ...task,
              progress: newProgress,
              elapsedTime: task.elapsedTime + 1,
            };
          }
          return task;
        })
      );
    }, 1000);

    return () => clearInterval(interval);
  }, []);

  const filteredTasks = tasks.filter((task) =>
    statusFilter === 'all' ? true : task.status === statusFilter
  );

  const activeTasks = tasks.filter((t) => t.status === 'rendering' || t.status === 'queued');
  const completedTasks = tasks.filter((t) => t.status === 'completed');
  const failedTasks = tasks.filter((t) => t.status === 'failed');

  const handlePauseResume = (taskId: string) => {
    setTasks((prev) =>
      prev.map((task) =>
        task.id === taskId
          ? { ...task, status: task.status === 'paused' ? 'queued' : 'paused' }
          : task
      )
    );
  };

  const handleRetry = (taskId: string) => {
    setTasks((prev) =>
      prev.map((task) =>
        task.id === taskId
          ? { ...task, status: 'queued', progress: 0, error: undefined }
          : task
      )
    );
    toast({
      title: isZh ? '任务已重新加入队列' : 'Task requeued',
    });
  };

  const handleCancel = (taskId: string) => {
    setTasks((prev) => prev.filter((task) => task.id !== taskId));
    toast({
      title: isZh ? '任务已取消' : 'Task cancelled',
    });
  };

  const toggleExpanded = (taskId: string) => {
    setExpandedTasks((prev) => {
      const next = new Set(prev);
      if (next.has(taskId)) {
        next.delete(taskId);
      } else {
        next.add(taskId);
      }
      return next;
    });
  };

  const renderTaskCard = (task: RenderTask) => {
    const status = statusConfig[task.status];
    const priority = priorityConfig[task.priority];
    const isExpanded = expandedTasks.has(task.id);

    return (
      <motion.div
        key={task.id}
        layout
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
        className="border rounded-lg overflow-hidden hover:shadow-md transition-all"
      >
        <div className="p-4">
          <div className="flex items-start gap-4">
            {/* Thumbnail */}
            <div className="relative w-32 h-20 bg-muted rounded-lg overflow-hidden flex-shrink-0">
              {task.thumbnail ? (
                <img src={task.thumbnail} alt={task.projectName} className="w-full h-full object-cover" />
              ) : (
                <div className="w-full h-full flex items-center justify-center">
                  <Video className="w-8 h-8 text-muted-foreground" />
                </div>
              )}
              <Badge className={`absolute top-1 left-1 ${status.color} text-white text-xs`}>
                {isZh ? status.label : task.status}
              </Badge>
            </div>

            {/* Info */}
            <div className="flex-1 min-w-0">
              <div className="flex items-start justify-between">
                <div>
                  <h3 className="font-medium truncate">{task.projectName}</h3>
                  <p className="text-sm text-muted-foreground">
                    {task.resolution} • {task.format}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <Badge variant="outline" className={priority.color + ' text-white'}>
                    {isZh ? priority.label : task.priority}
                  </Badge>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="icon" className="h-8 w-8">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      {(task.status === 'queued' || task.status === 'paused') && (
                        <DropdownMenuItem onClick={() => handlePauseResume(task.id)}>
                          {task.status === 'paused' ? (
                            <>
                              <Play className="w-4 h-4 mr-2" />
                              {isZh ? '继续' : 'Resume'}
                            </>
                          ) : (
                            <>
                              <Pause className="w-4 h-4 mr-2" />
                              {isZh ? '暂停' : 'Pause'}
                            </>
                          )}
                        </DropdownMenuItem>
                      )}
                      {task.status === 'failed' && (
                        <DropdownMenuItem onClick={() => handleRetry(task.id)}>
                          <RotateCcw className="w-4 h-4 mr-2" />
                          {isZh ? '重试' : 'Retry'}
                        </DropdownMenuItem>
                      )}
                      {task.status === 'completed' && task.outputUrl && (
                        <DropdownMenuItem>
                          <Download className="w-4 h-4 mr-2" />
                          {isZh ? '下载' : 'Download'}
                        </DropdownMenuItem>
                      )}
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        className="text-destructive"
                        onClick={() => handleCancel(task.id)}
                      >
                        <Trash2 className="w-4 h-4 mr-2" />
                        {isZh ? '取消' : 'Cancel'}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </div>

              {/* Progress */}
              <div className="mt-3">
                <div className="flex items-center justify-between text-sm mb-1">
                  <span className="text-muted-foreground">
                    {task.status === 'rendering' && (
                      <>
                        {isZh ? '渲染中' : 'Rendering'} • {Math.round(task.progress)}%
                      </>
                    )}
                    {task.status === 'queued' && (isZh ? '等待中' : 'Queued')}
                    {task.status === 'completed' && (isZh ? '已完成' : 'Completed')}
                    {task.status === 'failed' && (
                      <span className="text-destructive">{task.error}</span>
                    )}
                  </span>
                  <span className="text-muted-foreground">
                    {task.status === 'rendering' && (
                      <>
                        {formatDuration(task.elapsedTime)} / {formatDuration(task.estimatedTime)}
                      </>
                    )}
                    {task.status === 'completed' && task.completedAt && (
                      formatDate(task.completedAt)
                    )}
                  </span>
                </div>
                <Progress value={task.progress} className="h-2" />
              </div>
            </div>
          </div>
        </div>
      </motion.div>
    );
  };

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-6 border-b">
        <div>
          <h1 className="text-2xl font-bold">{isZh ? '渲染队列' : 'Render Queue'}</h1>
          <p className="text-muted-foreground">
            {isZh
              ? `${activeTasks.length} 个进行中, ${completedTasks.length} 个已完成`
              : `${activeTasks.length} active, ${completedTasks.length} completed`}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v as RenderStatus | 'all')}>
            <SelectTrigger className="w-40">
              <Filter className="w-4 h-4 mr-2" />
              <SelectValue placeholder={isZh ? '筛选状态' : 'Filter status'} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
              <SelectItem value="queued">{isZh ? '队列中' : 'Queued'}</SelectItem>
              <SelectItem value="rendering">{isZh ? '渲染中' : 'Rendering'}</SelectItem>
              <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
              <SelectItem value="failed">{isZh ? '失败' : 'Failed'}</SelectItem>
            </SelectContent>
          </Select>
          <Button variant="outline" onClick={() => setTasks(mockTasks)}>
            <RefreshCw className="w-4 h-4 mr-2" />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 p-4 border-b">
        <Card>
          <CardContent className="p-4">
            <div className="text-2xl font-bold">{activeTasks.length}</div>
            <div className="text-sm text-muted-foreground">{isZh ? '进行中' : 'Active'}</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-2xl font-bold">{completedTasks.length}</div>
            <div className="text-sm text-muted-foreground">{isZh ? '已完成' : 'Completed'}</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-2xl font-bold">{failedTasks.length}</div>
            <div className="text-sm text-muted-foreground">{isZh ? '失败' : 'Failed'}</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-2xl font-bold">
              {formatDuration(activeTasks.reduce((acc, t) => acc + t.elapsedTime, 0))}
            </div>
            <div className="text-sm text-muted-foreground">{isZh ? '总渲染时间' : 'Total Render Time'}</div>
          </CardContent>
        </Card>
      </div>

      {/* Task List */}
      <div className="flex-1 overflow-auto p-6">
        <Tabs defaultValue="active" className="h-full flex flex-col">
          <TabsList className="mb-4">
            <TabsTrigger value="active">
              {isZh ? '进行中' : 'Active'}
              {activeTasks.length > 0 && (
                <Badge variant="secondary" className="ml-2">{activeTasks.length}</Badge>
              )}
            </TabsTrigger>
            <TabsTrigger value="completed">
              {isZh ? '已完成' : 'Completed'}
              {completedTasks.length > 0 && (
                <Badge variant="secondary" className="ml-2">{completedTasks.length}</Badge>
              )}
            </TabsTrigger>
            <TabsTrigger value="failed">
              {isZh ? '失败' : 'Failed'}
              {failedTasks.length > 0 && (
                <Badge variant="secondary" className="ml-2">{failedTasks.length}</Badge>
              )}
            </TabsTrigger>
          </TabsList>

          <TabsContent value="active" className="flex-1 space-y-4">
            <AnimatePresence mode="popLayout">
              {activeTasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center h-64 text-center">
                  <Clock className="w-12 h-12 text-muted-foreground mb-4" />
                  <h3 className="text-lg font-medium">{isZh ? '没有进行中的任务' : 'No active tasks'}</h3>
                  <p className="text-muted-foreground">{isZh ? '渲染队列空闲' : 'Render queue is idle'}</p>
                </div>
              ) : (
                activeTasks.map(renderTaskCard)
              )}
            </AnimatePresence>
          </TabsContent>

          <TabsContent value="completed" className="flex-1 space-y-4">
            <AnimatePresence mode="popLayout">
              {completedTasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center h-64 text-center">
                  <CheckCircle2 className="w-12 h-12 text-muted-foreground mb-4" />
                  <h3 className="text-lg font-medium">{isZh ? '没有已完成的任务' : 'No completed tasks'}</h3>
                </div>
              ) : (
                completedTasks.map(renderTaskCard)
              )}
            </AnimatePresence>
          </TabsContent>

          <TabsContent value="failed" className="flex-1 space-y-4">
            <AnimatePresence mode="popLayout">
              {failedTasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center h-64 text-center">
                  <AlertCircle className="w-12 h-12 text-muted-foreground mb-4" />
                  <h3 className="text-lg font-medium">{isZh ? '没有失败的任务' : 'No failed tasks'}</h3>
                </div>
              ) : (
                failedTasks.map(renderTaskCard)
              )}
            </AnimatePresence>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
