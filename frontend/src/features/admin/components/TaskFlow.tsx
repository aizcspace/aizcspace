import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { useLanguage } from '../../../context/LanguageContext';
import { CheckCircle, Clock, XCircle, AlertCircle, PlayCircle } from 'lucide-react';
import { Badge } from '../../../components/ui/badge';
import { formatAddress } from '../../../lib/utils';
import { formatRelativeTime } from '../../../lib/powerUtils';

interface TaskFlowStep {
  status: number;
  label: string;
  labelEn: string;
  timestamp?: number;
  miner?: string;
  user?: string;
  details?: string;
}

interface TaskFlowProps {
  steps: TaskFlowStep[];
}

const STATUS_CONFIG = {
  0: { icon: Clock, color: 'bg-gray-500', label: '待分配', labelEn: 'Pending' },
  1: { icon: PlayCircle, color: 'bg-blue-500', label: '已分配', labelEn: 'Assigned' },
  2: { icon: AlertCircle, color: 'bg-yellow-500', label: '计算中', labelEn: 'Computing' },
  3: { icon: CheckCircle, color: 'bg-green-500', label: '已完成', labelEn: 'Completed' },
  4: { icon: XCircle, color: 'bg-red-500', label: '失败', labelEn: 'Failed' },
  5: { icon: XCircle, color: 'bg-gray-400', label: '已取消', labelEn: 'Cancelled' },
};

export function TaskFlow({ steps }: TaskFlowProps) {
  const { isZh } = useLanguage();

  const currentStatus = steps[steps.length - 1]?.status ?? 0;
  const currentConfig = STATUS_CONFIG[currentStatus as keyof typeof STATUS_CONFIG];

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          {currentConfig && <currentConfig.icon className="w-5 h-5" />}
          {isZh ? '任务流程' : 'Task Flow'}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {steps.map((step, index) => {
            const config = STATUS_CONFIG[step.status as keyof typeof STATUS_CONFIG];
            const Icon = config?.icon || Clock;
            const isActive = index === steps.length - 1;
            const isCompleted = index < steps.length - 1;

            return (
              <div key={index} className="flex items-start gap-4">
                {/* 状态图标 */}
                <div className={`flex-shrink-0 w-10 h-10 rounded-full flex items-center justify-center ${
                  isCompleted 
                    ? 'bg-green-500' 
                    : isActive 
                      ? config?.color || 'bg-gray-500'
                      : 'bg-gray-200'
                }`}>
                  <Icon className="w-5 h-5 text-white" />
                </div>

                {/* 连接线 */}
                {index < steps.length - 1 && (
                  <div className="absolute left-5 top-14 w-0.5 h-8 bg-gray-300" />
                )}

                {/* 步骤内容 */}
                <div className="flex-1 pb-6">
                  <div className="flex items-center gap-2 mb-1">
                    <Badge className={config?.color || 'bg-gray-500'}>
                      {isZh ? step.label : step.labelEn}
                    </Badge>
                    {step.timestamp && (
                      <span className="text-xs text-gray-500">
                        {formatRelativeTime(step.timestamp, isZh)}
                      </span>
                    )}
                  </div>

                  {step.miner && (
                    <div className="text-sm text-gray-600 mb-1">
                      {isZh ? '矿工' : 'Miner'}: {formatAddress(step.miner)}
                    </div>
                  )}

                  {step.user && (
                    <div className="text-sm text-gray-600 mb-1">
                      {isZh ? '用户' : 'User'}: {formatAddress(step.user)}
                    </div>
                  )}

                  {step.details && (
                    <div className="text-xs text-gray-500 mt-1">
                      {step.details}
                    </div>
                  )}

                  {step.timestamp && (
                    <div className="text-xs text-gray-400 mt-1">
                      {new Date(step.timestamp * 1000).toLocaleString()}
                    </div>
                  )}
                </div>
              </div>
            );
          })}

          {steps.length === 0 && (
            <div className="text-center py-8 text-gray-500">
              {isZh ? '暂无流程数据' : 'No flow data'}
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}


