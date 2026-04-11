import { Activity } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { useLanguage } from '../../../../context/LanguageContext';

interface ProjectProgressCardProps {
  data?: any;
}

export function ProjectProgressCard({ data }: ProjectProgressCardProps) {
  const { isZh } = useLanguage();

  return (
    <Card className="border-0 shadow-2xl rounded-2xl bg-gradient-to-br from-white via-orange-50/30 to-amber-50/50">
      <CardHeader className="pb-4 border-b border-orange-100/50 bg-gradient-to-r from-orange-50/80 via-amber-50/60 to-yellow-50/40 rounded-t-2xl backdrop-blur-sm">
        <CardTitle className="flex items-center gap-4 text-2xl font-bold">
          <div className="p-3 bg-gradient-to-br from-orange-500 to-amber-600 rounded-xl shadow-lg">
            <Activity className="w-7 h-7 text-white" />
          </div>
          <div>
            <div className="text-gray-800">{isZh ? '项目开发进度' : 'Project Progress'}</div>
            <div className="text-sm text-gray-500 font-normal mt-1">{isZh ? '项目开发状态和里程碑' : 'Project development status and milestones'}</div>
          </div>
          <div className="ml-auto flex items-center gap-3">
            <div className="text-right">
              <div className="text-3xl text-orange-600 font-bold">{Math.min(100, Number(data?.progress || 0))}%</div>
              <div className="text-xs text-gray-500">{isZh ? '完成度' : 'Completion'}</div>
            </div>
            <div className="w-12 h-12 bg-gradient-to-r from-orange-500 to-amber-500 rounded-xl flex items-center justify-center shadow-lg">
              <span className="text-white text-lg font-bold">✓</span>
            </div>
          </div>
        </CardTitle>
      </CardHeader>
      <CardContent className="p-8">
        <div className="space-y-6">
          {/* 进度条 */}
          <div className="relative">
            <div className="relative w-full bg-gray-200 h-6 rounded-full shadow-inner overflow-hidden">
              <div className="absolute inset-0 bg-gradient-to-r from-orange-500 via-amber-500 to-yellow-500 h-6 rounded-full transition-all duration-1000 ease-out shadow-lg" 
                   style={{ width: `${Math.min(100, Number(data?.progress || 0))}%` }} />
              <div className="absolute inset-0 bg-gradient-to-r from-transparent via-white/30 to-transparent h-6 rounded-full animate-pulse"></div>
            </div>
            <div className="flex justify-between text-sm text-gray-500 mt-3">
              <span className="flex items-center gap-2">
                <div className="w-2 h-2 bg-orange-500 rounded-full"></div>
                {isZh ? '开始' : 'Start'}
              </span>
              <span className="flex items-center gap-2">
                <div className="w-2 h-2 bg-amber-500 rounded-full"></div>
                {isZh ? '进行中' : 'In Progress'}
              </span>
              <span className="flex items-center gap-2">
                <div className="w-2 h-2 bg-yellow-500 rounded-full"></div>
                {isZh ? '完成' : 'Complete'}
              </span>
            </div>
          </div>

          {/* 开发阶段 */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="p-4 bg-gradient-to-r from-orange-50 to-amber-50 rounded-xl border border-orange-200/50">
              <div className="flex items-center gap-3 mb-2">
                <div className="w-3 h-3 bg-orange-500 rounded-full"></div>
                <span className="text-sm font-semibold text-gray-700">{isZh ? '需求分析' : 'Requirements'}</span>
              </div>
              <div className="text-xs text-gray-600">{isZh ? '已完成' : 'Completed'}</div>
            </div>
            <div className="p-4 bg-gradient-to-r from-amber-50 to-yellow-50 rounded-xl border border-amber-200/50">
              <div className="flex items-center gap-3 mb-2">
                <div className="w-3 h-3 bg-amber-500 rounded-full"></div>
                <span className="text-sm font-semibold text-gray-700">{isZh ? '开发实现' : 'Development'}</span>
              </div>
              <div className="text-xs text-gray-600">{isZh ? '进行中' : 'In Progress'}</div>
            </div>
            <div className="p-4 bg-gradient-to-r from-yellow-50 to-orange-50 rounded-xl border border-yellow-200/50">
              <div className="flex items-center gap-3 mb-2">
                <div className="w-3 h-3 bg-yellow-500 rounded-full"></div>
                <span className="text-sm font-semibold text-gray-700">{isZh ? '测试部署' : 'Testing & Deploy'}</span>
              </div>
              <div className="text-xs text-gray-600">{isZh ? '待开始' : 'Pending'}</div>
            </div>
          </div>

        </div>
      </CardContent>
    </Card>
  );
}
