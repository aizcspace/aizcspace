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
import { Loader2, Play } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { triggerWorkflow, type TriggerWorkflowRequest } from '../../../../services/workflows';

interface TriggerWorkflowDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSuccess?: () => void;
  defaultWorkflowName?: string;
}

export default function TriggerWorkflowDialog({
  open,
  onOpenChange,
  onSuccess,
  defaultWorkflowName = '',
}: TriggerWorkflowDialogProps) {
  const { isZh } = useLanguage();
  const [workflowName, setWorkflowName] = useState(defaultWorkflowName);
  const [inputJson, setInputJson] = useState('{}');
  const [priority, setPriority] = useState<number>(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    // 验证工作流名称
    if (!workflowName.trim()) {
      setError(isZh ? '请输入工作流名称' : 'Please enter workflow name');
      return;
    }

    // 解析输入 JSON
    try {
      JSON.parse(inputJson || '{}');
    } catch (err) {
      setError(isZh ? '输入参数必须是有效的 JSON 格式' : 'Input must be valid JSON');
      return;
    }

    setLoading(true);
    try {
      const input = JSON.parse(inputJson || '{}');
      const request: TriggerWorkflowRequest = {
        workflowName: workflowName.trim(),
        input,
        priority: priority || undefined,
      };

      await triggerWorkflow(request);
      
      if (onSuccess) {
        onSuccess();
      }
      
      onOpenChange(false);
      
      // 重置表单
      setWorkflowName(defaultWorkflowName);
      setInputJson('{}');
      setPriority(0);
    } catch (err: any) {
      setError(err.message || (isZh ? '触发工作流失败' : 'Failed to trigger workflow'));
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    if (!loading) {
      onOpenChange(false);
      setError(null);
      setWorkflowName(defaultWorkflowName);
      setInputJson('{}');
      setPriority(0);
    }
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center space-x-2">
            <Play className="w-5 h-5" />
            <span>{isZh ? '触发工作流' : 'Trigger Workflow'}</span>
          </DialogTitle>
          <DialogDescription>
            {isZh ? '输入工作流名称和参数来触发工作流执行' : 'Enter workflow name and parameters to trigger workflow execution'}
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
            <p className="text-xs text-gray-500">
              {isZh ? '数字越大优先级越高，默认为 0' : 'Higher number means higher priority, default is 0'}
            </p>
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
              rows={8}
              required
              disabled={loading}
            />
            <p className="text-xs text-gray-500">
              {isZh ? '请输入有效的 JSON 格式参数' : 'Please enter valid JSON format parameters'}
            </p>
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
                  {isZh ? '触发中...' : 'Triggering...'}
                </>
              ) : (
                <>
                  <Play className="w-4 h-4 mr-2" />
                  {isZh ? '触发工作流' : 'Trigger Workflow'}
                </>
              )}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}

