import { useLanguage } from '@/context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Activity, Server } from 'lucide-react';

export function SimpleMonitoringPage() {
  const { isZh } = useLanguage();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2">
            <Activity className="w-6 h-6 text-blue-400" />
            {isZh ? '系统监控' : 'System Monitoring'}
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            {isZh ? '实时监控系统性能和健康状态' : 'Real-time system performance and health monitoring'}
          </p>
        </div>
      </div>

      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
        <CardHeader>
          <CardTitle className="text-gray-100 flex items-center gap-2">
            <Server className="w-5 h-5 text-emerald-400" />
            {isZh ? '系统状态' : 'System Status'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="text-gray-400">
            {isZh ? '监控页面正在开发中...' : 'Monitoring page is under development...'}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

export default SimpleMonitoringPage;
