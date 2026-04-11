/**
 * 系统监控页面
 */

import { useLanguage } from '@/context/LanguageContext';
import { RealtimeMonitoringPanel } from './RealtimeMonitoringPanel';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Activity, Server, Cpu, MemoryStick, HardDrive, Globe } from 'lucide-react';

export function MonitoringPage() {
  const { isZh } = useLanguage();

  const stats = [
    { label: isZh ? '系统状态' : 'System Status', value: isZh ? '正常运行' : 'Running', icon: Server, color: 'text-emerald-400', bgColor: 'bg-emerald-500/20' },
    { label: isZh ? 'CPU 使用率' : 'CPU Usage', value: '45%', icon: Cpu, color: 'text-blue-400', bgColor: 'bg-blue-500/20' },
    { label: isZh ? '内存使用' : 'Memory', value: '62%', icon: MemoryStick, color: 'text-purple-400', bgColor: 'bg-purple-500/20' },
    { label: isZh ? '存储空间' : 'Storage', value: '38%', icon: HardDrive, color: 'text-amber-400', bgColor: 'bg-amber-500/20' },
  ];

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

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {stats.map((stat, index) => (
          <Card key={index} className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-400">{stat.label}</p>
                  <p className={`text-2xl font-bold ${stat.color}`}>{stat.value}</p>
                </div>
                <div className={`w-10 h-10 rounded-lg ${stat.bgColor} flex items-center justify-center`}>
                  <stat.icon className={`w-5 h-5 ${stat.color}`} />
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
        <CardHeader>
          <CardTitle className="text-gray-100 flex items-center gap-2">
            <Globe className="w-5 h-5 text-blue-400" />
            {isZh ? '实时监控' : 'Real-time Monitoring'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <RealtimeMonitoringPanel />
        </CardContent>
      </Card>
    </div>
  );
}

export default MonitoringPage;
