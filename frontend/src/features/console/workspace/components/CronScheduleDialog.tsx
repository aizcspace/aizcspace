  // ...existing code...
import { useState } from 'react';

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '../../../../components/ui/dialog';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { Label } from '../../../../components/ui/label';
import { Textarea } from '../../../../components/ui/textarea';
import { Loader2, Clock } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { createCronSchedule, type CronSchedule } from '../../../../services/workflows';

interface CronScheduleDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSuccess?: () => void;
}

export default function CronScheduleDialog({
  open,
  onOpenChange,
  onSuccess,
}: CronScheduleDialogProps) {
  const { isZh } = useLanguage();
  const [workflowName, setWorkflowName] = useState('');
  const [cronName, setCronName] = useState('');
  const [cronExpression, setCronExpression] = useState('0 0 * * *'); // 默认每天午夜
  const [inputJson, setInputJson] = useState('{}');
  const [priority, setPriority] = useState<number>(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!workflowName.trim()) {
      setError(isZh ? '请输入工作流名称' : 'Please enter workflow name');
      return;
    }

    if (!cronName.trim()) {
      setError(isZh ? '请输入Cron计划名称' : 'Please enter cron schedule name');
      return;
    }

    if (!cronExpression.trim()) {
      setError(isZh ? '请输入Cron表达式' : 'Please enter cron expression');
      return;
    }

    setLoading(true);
    try {
      JSON.parse(inputJson || '{}');
      const schedule: CronSchedule = {
        name: cronName.trim(),
        cron: cronExpression.trim(),
      };
      await createCronSchedule(workflowName.trim(), schedule);
      if (onSuccess) {
        onSuccess();
      }
      // 重置表单
      setWorkflowName('');
      setCronName('');
      setCronExpression('0 0 * * *');
      setInputJson('{}');
      setPriority(0);
    } catch (err: any) {
      setError(err.message || (isZh ? '创建Cron计划失败' : 'Failed to create cron schedule'));
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    if (!loading) {
      onOpenChange(false);
      setError(null);
      setWorkflowName('');
      setCronName('');
      setCronExpression('0 0 * * *');
      setInputJson('{}');
      setPriority(0);
    }
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center space-x-2">
            <Clock className="w-5 h-5" />
            <span>{isZh ? '创建Cron调度任务' : 'Create Cron Schedule'}</span>
          </DialogTitle>
          <DialogDescription>
            {isZh ? '创建定时执行的工作流计划' : 'Create a scheduled workflow that runs on a cron schedule'}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="workflow-name">
              {isZh ? '工作流名称' : 'Workflow Name'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="workflow-name"
              value={workflowName}
              onChange={(e) => setWorkflowName(e.target.value)}
              placeholder={isZh ? '例如: my-workflow' : 'e.g., my-workflow'}
              required
              disabled={loading}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="cron-name">
              {isZh ? 'Cron计划名称' : 'Cron Schedule Name'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="cron-name"
              value={cronName}
              onChange={(e) => setCronName(e.target.value)}
              placeholder={isZh ? '例如: daily-backup' : 'e.g., daily-backup'}
              required
              disabled={loading}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="cron-expression">
              {isZh ? 'Cron表达式' : 'Cron Expression'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="cron-expression"
              value={cronExpression}
              onChange={(e) => setCronExpression(e.target.value)}
              placeholder="0 0 * * *"
              required
              disabled={loading}
            />
            <p className="text-xs text-gray-500">
              {isZh ? '格式: 分 时 日 月 周 (例如: 0 0 * * * 表示每天午夜)' : 'Format: minute hour day month weekday (e.g., 0 0 * * * for daily at midnight)'}
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="priority">
              {isZh ? '优先级' : 'Priority'} ({isZh ? '可选' : 'Optional'})
            </Label>
            <Input
              id="priority"
              type="number"
              value={priority}
              onChange={(e) => setPriority(parseInt(e.target.value) || 0)}
              placeholder="0"
              disabled={loading}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="input-json">
              {isZh ? '输入参数 (JSON)' : 'Input Parameters (JSON)'} <span className="text-red-500">*</span>
            </Label>
            <Textarea
              id="input-json"
              value={inputJson}
              onChange={(e) => setInputJson(e.target.value)}
              placeholder='{"key": "value"}'
              className="font-mono text-sm"
              rows={6}
              required
              disabled={loading}
            />
          </div>

          {error && (
            <div className="bg-red-50 border border-red-200 rounded-lg p-3 text-sm text-red-600">
              {error}
            </div>
          )}

          <div className="flex justify-end space-x-2 pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={handleClose}
              disabled={loading}
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button type="submit" disabled={loading}>
              {loading ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '创建中...' : 'Creating...'}
                </>
              ) : (
                <>
                  <Clock className="w-4 h-4 mr-2" />
                  {isZh ? '创建计划' : 'Create Schedule'}
                </>
              )}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}

