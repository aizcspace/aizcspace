/**
 * 执行历史页面
 */

import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Textarea } from '@/components/ui/textarea';
import { Activity, CheckCircle, XCircle, Loader2 } from 'lucide-react';
import { listExecutions, type SkillExecution } from '../adapters/skillApi';

const statusIcons = {
  running: <Loader2 className="w-4 h-4 animate-spin text-blue-500" />,
  completed: <CheckCircle className="w-4 h-4 text-green-500" />,
  failed: <XCircle className="w-4 h-4 text-red-500" />,
};

const statusLabels = {
  running: '运行中',
  completed: '已完成',
  failed: '失败',
};

const statusColors = {
  running: 'bg-blue-100 text-blue-800',
  completed: 'bg-green-100 text-green-800',
  failed: 'bg-red-100 text-red-800',
};

export function Executions() {
  const [executions, setExecutions] = useState<SkillExecution[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedExecution, setSelectedExecution] = useState<SkillExecution | null>(null);
  const [outputDialogOpen, setOutputDialogOpen] = useState(false);

  useEffect(() => {
    loadExecutions();
  }, []);

  const loadExecutions = async () => {
    setLoading(true);
    try {
      const data = await listExecutions({ limit: 50 });
      setExecutions(data);
    } catch (error) {
      console.error('加载执行历史失败:', error);
      setExecutions([]); // 设置为空数组，显示空状态
    } finally {
      setLoading(false);
    }
  };

  const handleViewOutput = (execution: SkillExecution) => {
    setSelectedExecution(execution);
    setOutputDialogOpen(true);
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary" />
      </div>
    );
  }

  if (executions.length === 0) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center justify-center py-12">
          <Activity className="w-16 h-16 text-muted-foreground mb-4" />
          <h3 className="text-lg font-medium mb-2">没有执行记录</h3>
          <p className="text-muted-foreground">执行 Skill 后记录会显示在这里</p>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold">执行历史</h2>
        <p className="text-muted-foreground">查看 Skill 执行记录</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>所有执行 ({executions.length})</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Skill 名称</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>开始时间</TableHead>
                <TableHead>耗时</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {executions.map((execution) => (
                <TableRow key={execution.id}>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      {statusIcons[execution.status]}
                      <span>{execution.skillName}</span>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge className={statusColors[execution.status]}>
                      {statusLabels[execution.status]}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    {new Date(execution.startedAt).toLocaleString()}
                  </TableCell>
                  <TableCell>
                    {execution.durationMs
                      ? `${execution.durationMs}ms`
                      : '-'}
                  </TableCell>
                  <TableCell>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => handleViewOutput(execution)}
                      disabled={execution.status === 'running'}
                    >
                      查看输出
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* 输出对话框 */}
      <Dialog open={outputDialogOpen} onOpenChange={setOutputDialogOpen}>
        <DialogContent className="max-w-3xl max-h-[80vh]">
          <DialogHeader>
            <DialogTitle>执行输出</DialogTitle>
          </DialogHeader>

          {selectedExecution && (
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="font-medium">Skill:</span>
                  <span className="ml-2 text-muted-foreground">
                    {selectedExecution.skillName}
                  </span>
                </div>
                <div>
                  <span className="font-medium">状态:</span>
                  <Badge className={`ml-2 ${statusColors[selectedExecution.status]}`}>
                    {statusLabels[selectedExecution.status]}
                  </Badge>
                </div>
                <div>
                  <span className="font-medium">开始时间:</span>
                  <span className="ml-2 text-muted-foreground">
                    {new Date(selectedExecution.startedAt).toLocaleString()}
                  </span>
                </div>
                {selectedExecution.durationMs && (
                  <div>
                    <span className="font-medium">耗时:</span>
                    <span className="ml-2 text-muted-foreground">
                      {selectedExecution.durationMs}ms
                    </span>
                  </div>
                )}
              </div>

              {selectedExecution.output && (
                <div>
                  <p className="font-medium mb-2">输出:</p>
                  <Textarea
                    value={JSON.stringify(selectedExecution.output, null, 2)}
                    readOnly
                    className="font-mono text-sm"
                    rows={15}
                  />
                </div>
              )}

              {selectedExecution.error && (
                <div>
                  <p className="font-medium mb-2 text-red-600">错误:</p>
                  <Textarea
                    value={selectedExecution.error}
                    readOnly
                    className="font-mono text-sm border-red-300"
                    rows={10}
                  />
                </div>
              )}
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}
