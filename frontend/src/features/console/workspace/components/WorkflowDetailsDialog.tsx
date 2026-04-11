import { useEffect, useState } from 'react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '../../../../components/ui/dialog';
import { Badge } from '../../../../components/ui/badge';
// ...existing code...
// ScrollArea not available, using div with overflow
import { Loader2, Clock, CheckCircle, XCircle, AlertCircle } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { getWorkflowRun, getWorkflowRunTaskEvents, type WorkflowRunDetails } from '../../../../services/workflows';
import { format } from 'date-fns';

interface WorkflowDetailsDialogProps {
  runId: string | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export default function WorkflowDetailsDialog({
  runId,
  open,
  onOpenChange,
}: WorkflowDetailsDialogProps) {
  const { isZh } = useLanguage();
  const [details, setDetails] = useState<WorkflowRunDetails | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [taskEvents, setTaskEvents] = useState<any[]>([]);
  const [loadingEvents, setLoadingEvents] = useState(false);

  useEffect(() => {
    if (open && runId) {
      loadDetails();
    } else {
      setDetails(null);
      setError(null);
      setTaskEvents([]);
    }
  }, [open, runId]);

  const loadDetails = async () => {
    if (!runId) return;
    setLoading(true);
    setError(null);
    try {
      const data = await getWorkflowRun(runId);
      setDetails(data);
      if (data.tasks && data.tasks.length > 0) {
        await loadTaskEvents();
      }
    } catch (err: any) {
      setError(err.message || (isZh ? '加载详情失败' : 'Failed to load details'));
    } finally {
      setLoading(false);
    }
  };

  const loadTaskEvents = async () => {
    if (!runId) return;
    setLoadingEvents(true);
    try {
      const data = await getWorkflowRunTaskEvents(runId);
      setTaskEvents(data.rows || []);
    } catch (err) {
      console.error('Failed to load task events:', err);
    } finally {
      setLoadingEvents(false);
    }
  };

  const getStatusIcon = (status?: string) => {
    switch (status) {
      case 'COMPLETED':
        return <CheckCircle className="w-4 h-4 text-green-500" />;
      case 'FAILED':
      case 'CANCELLED':
        return <XCircle className="w-4 h-4 text-red-500" />;
      case 'RUNNING':
        return <Loader2 className="w-4 h-4 text-blue-500 animate-spin" />;
      case 'QUEUED':
        return <Clock className="w-4 h-4 text-yellow-500" />;
      default:
        return <AlertCircle className="w-4 h-4 text-gray-500" />;
    }
  };

  const getStatusBadge = (status?: string) => {
    const statusMap: Record<string, { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }> = {
      COMPLETED: { label: isZh ? '已完成' : 'Completed', variant: 'default' },
      FAILED: { label: isZh ? '失败' : 'Failed', variant: 'destructive' },
      CANCELLED: { label: isZh ? '已取消' : 'Cancelled', variant: 'secondary' },
      RUNNING: { label: isZh ? '运行中' : 'Running', variant: 'default' },
      QUEUED: { label: isZh ? '排队中' : 'Queued', variant: 'outline' },
    };
    
    const statusInfo = statusMap[status || ''] || { label: status || 'Unknown', variant: 'secondary' as const };
    return <Badge variant={statusInfo.variant}>{statusInfo.label}</Badge>;
  };

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return '-';
    try {
      return format(new Date(dateStr), 'yyyy-MM-dd HH:mm:ss');
    } catch {
      return dateStr;
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl max-h-[90vh]">
        <DialogHeader>
          <DialogTitle>
            {isZh ? '工作流运行详情' : 'Workflow Run Details'}
          </DialogTitle>
          <DialogDescription>
            {isZh ? '查看工作流执行的详细信息' : 'View detailed information about workflow execution'}
          </DialogDescription>
        </DialogHeader>

        {loading ? (
          <div className="flex items-center justify-center py-8">
            <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
            <span className="ml-2">{isZh ? '加载中...' : 'Loading...'}</span>
          </div>
        ) : error ? (
          <div className="flex items-center justify-center py-8 text-red-500">
            <AlertCircle className="w-6 h-6 mr-2" />
            <span>{error}</span>
          </div>
        ) : details ? (
          <div className="max-h-[70vh] overflow-y-auto pr-4">
            <div className="space-y-6">
              {/* 基本信息 */}
              <div className="space-y-3">
                <h3 className="text-lg font-semibold">{isZh ? '基本信息' : 'Basic Information'}</h3>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '运行ID' : 'Run ID'}</label>
                    <p className="font-mono text-sm">{details.run.id}</p>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '状态' : 'Status'}</label>
                    <div className="flex items-center space-x-2 mt-1">
                      {getStatusIcon(details.run.status)}
                      {getStatusBadge(details.run.status)}
                    </div>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '工作流名称' : 'Workflow Name'}</label>
                    <p className="text-sm">{details.run.workflowName || '-'}</p>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '显示名称' : 'Display Name'}</label>
                    <p className="text-sm">{details.run.displayName || '-'}</p>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '创建时间' : 'Created At'}</label>
                    <p className="text-sm">{formatDate(details.run.createdAt)}</p>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '开始时间' : 'Started At'}</label>
                    <p className="text-sm">{formatDate(details.run.startedAt)}</p>
                  </div>
                  <div>
                    <label className="text-sm text-gray-500">{isZh ? '结束时间' : 'Finished At'}</label>
                    <p className="text-sm">{formatDate(details.run.finishedAt)}</p>
                  </div>
                </div>
              </div>

              {/* 输入参数 */}
              {details.run.input && Object.keys(details.run.input).length > 0 && (
                <div className="space-y-3">
                  <h3 className="text-lg font-semibold">{isZh ? '输入参数' : 'Input'}</h3>
                  <pre className="bg-gray-50 p-4 rounded-lg text-xs overflow-auto">
                    {JSON.stringify(details.run.input, null, 2)}
                  </pre>
                </div>
              )}

              {/* 输出结果 */}
              {details.run.output && Object.keys(details.run.output).length > 0 && (
                <div className="space-y-3">
                  <h3 className="text-lg font-semibold">{isZh ? '输出结果' : 'Output'}</h3>
                  <pre className="bg-gray-50 p-4 rounded-lg text-xs overflow-auto">
                    {JSON.stringify(details.run.output, null, 2)}
                  </pre>
                </div>
              )}

              {/* 任务列表 */}
              {details.tasks && details.tasks.length > 0 && (
                <div className="space-y-3">
                  <h3 className="text-lg font-semibold">{isZh ? '任务列表' : 'Tasks'}</h3>
                  <div className="space-y-2">
                    {details.tasks.map((task: any, index: number) => (
                      <div key={index} className="border rounded-lg p-3">
                        <div className="flex items-center justify-between">
                          <span className="font-medium">{task.name || task.id || `Task ${index + 1}`}</span>
                          {getStatusBadge(task.status)}
                        </div>
                        {task.error && (
                          <p className="text-sm text-red-500 mt-2">{task.error}</p>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* 任务事件 */}
              {taskEvents.length > 0 && (
                <div className="space-y-3">
                  <h3 className="text-lg font-semibold">{isZh ? '任务事件' : 'Task Events'}</h3>
                  {loadingEvents ? (
                    <div className="flex items-center justify-center py-4">
                      <Loader2 className="w-5 h-5 animate-spin" />
                    </div>
                  ) : (
                    <div className="space-y-2">
                      {taskEvents.map((event: any, index: number) => (
                        <div key={index} className="border rounded-lg p-3 text-sm">
                          <div className="flex items-center justify-between">
                            <span className="font-mono text-xs">{event.eventType || event.type || 'Event'}</span>
                            <span className="text-xs text-gray-500">{formatDate(event.createdAt || event.timestamp)}</span>
                          </div>
                          {event.data && (
                            <pre className="mt-2 text-xs bg-gray-50 p-2 rounded overflow-auto">
                              {JSON.stringify(event.data, null, 2)}
                            </pre>
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
