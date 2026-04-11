import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';
import { useQuery } from '@tanstack/react-query';
import { getIntegrationUsage, type Integration, type IntegrationUsage } from '../api/integrationsApi';
import { Activity, BarChart3, Clock, Settings, CheckCircle, AlertCircle, Info } from 'lucide-react';

const TEXT = {
  title: { zh: '集成详情', en: 'Integration Details' },
  overview: { zh: '概览', en: 'Overview' },
  usage: { zh: '使用统计', en: 'Usage Statistics' },
  logs: { zh: '调用日志', en: 'Call Logs' },
  status: { zh: '状态', en: 'Status' },
  type: { zh: '类型', en: 'Type' },
  category: { zh: '分类', en: 'Category' },
  created: { zh: '创建时间', en: 'Created' },
  updated: { zh: '更新时间', en: 'Updated' },
  totalCalls: { zh: '总调用次数', en: 'Total Calls' },
  lastUsed: { zh: '最后使用', en: 'Last Used' },
  recentLogs: { zh: '最近调用', en: 'Recent Calls' },
  action: { zh: '操作', en: 'Action' },
  endpoint: { zh: '端点', en: 'Endpoint' },
  statusCode: { zh: '状态码', en: 'Status Code' },
  responseTime: { zh: '响应时间', en: 'Response Time' },
  timestamp: { zh: '时间', en: 'Timestamp' },
  close: { zh: '关闭', en: 'Close' },
  noLogs: { zh: '暂无调用记录', en: 'No call logs yet' }
};

interface IntegrationDetailModalProps {
  integration: Integration;
  isOpen: boolean;
  onClose: () => void;
}

export default function IntegrationDetailModal({ integration, isOpen, onClose }: IntegrationDetailModalProps) {
  const { isZh } = useLanguage();

  const { data: usageData, isLoading } = useQuery<IntegrationUsage>({
    queryKey: ['integration-usage', integration.id],
    queryFn: () => getIntegrationUsage(integration.id),
    enabled: isOpen
  });

  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleString(isZh ? 'zh-CN' : 'en-US');
  };

  const getStatusInfo = (status: string) => {
    switch (status) {
      case 'configured':
        return { text: isZh ? '已配置' : 'Configured', color: 'bg-green-100 text-green-800', icon: CheckCircle };
      case 'active':
        return { text: isZh ? '运行中' : 'Active', color: 'bg-blue-100 text-blue-800', icon: Activity };
      case 'inactive':
        return { text: isZh ? '未激活' : 'Inactive', color: 'bg-gray-100 text-gray-800', icon: Info };
      default:
        return { text: status, color: 'bg-gray-100 text-gray-800', icon: AlertCircle };
    }
  };

  const statusInfo = getStatusInfo(integration.status);
  const StatusIcon = statusInfo.icon;

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-4xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-3">
            <span className="text-2xl">{integration.name}</span>
            <Badge className={statusInfo.color}>
              <StatusIcon className="w-3 h-3 mr-1" />
              {statusInfo.text}
            </Badge>
          </DialogTitle>
        </DialogHeader>

        <Tabs defaultValue="overview" className="w-full">
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="overview">{TEXT.overview[isZh ? 'zh' : 'en']}</TabsTrigger>
            <TabsTrigger value="usage">{TEXT.usage[isZh ? 'zh' : 'en']}</TabsTrigger>
            <TabsTrigger value="logs">{TEXT.logs[isZh ? 'zh' : 'en']}</TabsTrigger>
          </TabsList>

          <TabsContent value="overview" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle>{TEXT.overview[isZh ? 'zh' : 'en']}</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <p className="text-sm text-gray-600">{TEXT.type[isZh ? 'zh' : 'en']}</p>
                    <p className="font-medium">{integration.type}</p>
                  </div>
                  <div>
                    <p className="text-sm text-gray-600">{TEXT.category[isZh ? 'zh' : 'en']}</p>
                    <p className="font-medium">{integration.category}</p>
                  </div>
                  <div>
                    <p className="text-sm text-gray-600">{TEXT.created[isZh ? 'zh' : 'en']}</p>
                    <p className="font-medium">{formatDate(integration.createdAt)}</p>
                  </div>
                  <div>
                    <p className="text-sm text-gray-600">{TEXT.updated[isZh ? 'zh' : 'en']}</p>
                    <p className="font-medium">{formatDate(integration.updatedAt)}</p>
                  </div>
                </div>
                {integration.description && (
                  <div>
                    <p className="text-sm text-gray-600 mb-2">{isZh ? '描述' : 'Description'}</p>
                    <p className="text-gray-800">{integration.description}</p>
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="usage" className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <Card>
                <CardContent className="pt-6">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm text-gray-600">{TEXT.totalCalls[isZh ? 'zh' : 'en']}</p>
                      <p className="text-3xl font-bold">{usageData?.totalCalls || 0}</p>
                    </div>
                    <BarChart3 className="w-8 h-8 text-blue-500" />
                  </div>
                </CardContent>
              </Card>
              <Card>
                <CardContent className="pt-6">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm text-gray-600">{TEXT.lastUsed[isZh ? 'zh' : 'en']}</p>
                      <p className="text-lg font-medium">
                        {usageData?.lastUsed ? formatDate(usageData.lastUsed) : (isZh ? '从未使用' : 'Never')}
                      </p>
                    </div>
                    <Clock className="w-8 h-8 text-green-500" />
                  </div>
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          <TabsContent value="logs" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle>{TEXT.recentLogs[isZh ? 'zh' : 'en']}</CardTitle>
              </CardHeader>
              <CardContent>
                {isLoading ? (
                  <p className="text-center text-gray-500">{isZh ? '加载中...' : 'Loading...'}</p>
                ) : usageData?.recentLogs && usageData.recentLogs.length > 0 ? (
                  <div className="space-y-2">
                    {usageData.recentLogs.map((log, index) => (
                      <div key={index} className="p-3 bg-gray-50 rounded-lg">
                        <div className="flex items-center justify-between mb-2">
                          <span className="font-medium">{log.action}</span>
                          <Badge variant={log.statusCode && log.statusCode >= 200 && log.statusCode < 300 ? 'default' : 'destructive'}>
                            {log.statusCode || 'N/A'}
                          </Badge>
                        </div>
                        <div className="text-sm text-gray-600 space-y-1">
                          {log.endpoint && <p>{TEXT.endpoint[isZh ? 'zh' : 'en']}: {log.endpoint}</p>}
                          {log.responseTimeMs && <p>{TEXT.responseTime[isZh ? 'zh' : 'en']}: {log.responseTimeMs}ms</p>}
                          <p>{TEXT.timestamp[isZh ? 'zh' : 'en']}: {formatDate(log.timestamp)}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-center text-gray-500 py-8">{TEXT.noLogs[isZh ? 'zh' : 'en']}</p>
                )}
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>

        <div className="flex justify-end pt-4 border-t">
          <Button onClick={onClose}>{TEXT.close[isZh ? 'zh' : 'en']}</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
