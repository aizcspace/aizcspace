/**
 * Skill 执行对话框
 */

import { useState } from 'react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, Plus, Trash2, CheckCircle, XCircle } from 'lucide-react';
import { executeSkill, type SkillDetail, type SkillExecution } from '../adapters/skillApi';

interface ExecuteDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  skill: SkillDetail | null;
}

export function ExecuteDialog({ open, onOpenChange, skill }: ExecuteDialogProps) {
  const [params, setParams] = useState<Array<{ key: string; value: string }>>([
    { key: '', value: '' },
  ]);
  const [executing, setExecuting] = useState(false);
  const [result, setResult] = useState<SkillExecution | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleAddParam = () => {
    setParams([...params, { key: '', value: '' }]);
  };

  const handleRemoveParam = (index: number) => {
    setParams(params.filter((_, i) => i !== index));
  };

  const handleParamChange = (index: number, field: 'key' | 'value', value: string) => {
    const newParams = [...params];
    newParams[index][field] = value;
    setParams(newParams);
  };

  const handleExecute = async () => {
    if (!skill) return;

    setExecuting(true);
    setError(null);
    setResult(null);

    try {
      // 转换参数为对象
      const paramsObj: any = {};
      params.forEach((p) => {
        if (p.key.trim()) {
          try {
            // 尝试解析 JSON 值
            paramsObj[p.key.trim()] = JSON.parse(p.value);
          } catch {
            // 回退到字符串
            paramsObj[p.key.trim()] = p.value;
          }
        }
      });

      // 执行 Skill
      const execution = await executeSkill(skill.id, paramsObj);
      setResult(execution);
    } catch (err: any) {
      setError(err.message || '执行失败');
    } finally {
      setExecuting(false);
    }
  };

  const handleClose = () => {
    setParams([{ key: '', value: '' }]);
    setResult(null);
    setError(null);
    onOpenChange(false);
  };

  if (!skill) return null;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>执行 Skill: {skill.name}</DialogTitle>
          <DialogDescription>{skill.brief}</DialogDescription>
        </DialogHeader>

        {!result && !error && (
          <div className="space-y-4">
            {/* 参数输入 */}
            <div>
              <Label className="mb-2 block">输入参数</Label>
              <div className="space-y-2">
                {params.map((param, index) => (
                  <div key={index} className="flex gap-2">
                    <Input
                      placeholder="参数名"
                      value={param.key}
                      onChange={(e) => handleParamChange(index, 'key', e.target.value)}
                      className="flex-1"
                    />
                    <Input
                      placeholder="参数值（JSON 或字符串）"
                      value={param.value}
                      onChange={(e) => handleParamChange(index, 'value', e.target.value)}
                      className="flex-[2]"
                    />
                    {params.length > 1 && (
                      <Button
                        variant="outline"
                        size="icon"
                        onClick={() => handleRemoveParam(index)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    )}
                  </div>
                ))}
              </div>
              <Button
                variant="outline"
                size="sm"
                className="mt-2"
                onClick={handleAddParam}
              >
                <Plus className="w-4 h-4 mr-1" />
                添加参数
              </Button>
            </div>

            {/* 配置 Schema 提示 */}
            {skill.latestManifest && skill.latestManifest.configSchema && (
              <Alert>
                <AlertDescription>
                  <p className="font-medium mb-2">配置 Schema:</p>
                  <pre className="text-xs bg-muted p-2 rounded overflow-x-auto">
                    {JSON.stringify(skill.latestManifest.configSchema, null, 2)}
                  </pre>
                </AlertDescription>
              </Alert>
            )}
          </div>
        )}

        {/* 执行结果 */}
        {result && (
          <div className="space-y-4">
            {result.status === 'completed' && (
              <Alert className="border-green-500">
                <CheckCircle className="h-4 w-4 text-green-600" />
                <AlertDescription>
                  <p className="font-medium text-green-600">执行成功</p>
                  {result.durationMs && (
                    <p className="text-sm text-muted-foreground mt-1">
                      耗时: {result.durationMs}ms
                    </p>
                  )}
                </AlertDescription>
              </Alert>
            )}

            {result.status === 'failed' && (
              <Alert variant="destructive">
                <XCircle className="h-4 w-4" />
                <AlertDescription>
                  <p className="font-medium">执行失败</p>
                  {result.error && (
                    <p className="text-sm mt-1">{result.error}</p>
                  )}
                </AlertDescription>
              </Alert>
            )}

            {result.status === 'running' && (
              <Alert>
                <Loader2 className="h-4 w-4 animate-spin" />
                <AlertDescription>
                  <p className="font-medium">执行中...</p>
                </AlertDescription>
              </Alert>
            )}

            {/* 输出 */}
            {result.output && (
              <div>
                <Label className="mb-2 block">输出结果</Label>
                <Textarea
                  value={JSON.stringify(result.output, null, 2)}
                  readOnly
                  className="font-mono text-sm"
                  rows={10}
                />
              </div>
            )}
          </div>
        )}

        {/* 错误信息 */}
        {error && (
          <Alert variant="destructive">
            <XCircle className="h-4 w-4" />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        <DialogFooter>
          {!result && !error && (
            <>
              <Button variant="outline" onClick={handleClose} disabled={executing}>
                取消
              </Button>
              <Button onClick={handleExecute} disabled={executing}>
                {executing && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
                执行
              </Button>
            </>
          )}

          {(result || error) && (
            <>
              <Button
                variant="outline"
                onClick={() => {
                  setResult(null);
                  setError(null);
                }}
              >
                重新执行
              </Button>
              <Button onClick={handleClose}>关闭</Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
