import { useEffect, useState } from 'react';
import { Activity, Pause, Play, Search } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { apiClient } from '../../services/api';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export function OpenHandsOpsPage() {
  const { isZh } = useLanguage();
  const [query, setQuery] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [items, setItems] = useState<Array<any>>([]);

  useEffect(() => {
    (async () => {
      try {
        // 占位：待接入后端汇总”所有项目的 OpenHands 主程序状态”
        const pending: any = await apiClient.adminListPendingProjects();
        setItems(Array.isArray(pending?.items) ? pending.items : Array.isArray(pending) ? pending : []);
      } catch {
        setItems([]);
      } finally {
        setIsLoading(false);
      }
    })();
  }, []);

  const filtered = items.filter((p) => `${p.name}`.toLowerCase().includes(query.toLowerCase()));

  if (isLoading) return <PageSkeleton />;

  if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{isZh ? 'OpenHands 运行' : 'OpenHands Ops'}</h1>
          <p className="text-sm text-gray-500">{isZh ? '负载、审核与所有项目主程序管理' : 'Load, review and manage main instances across projects'}</p>
        </div>
      </div>

      <Card>
        <CardContent className="p-4">
          <div className="relative max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
            <Input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={isZh ? '搜索项目…' : 'Search projects…'} className="pl-9" />
          </div>
        </CardContent>
      </Card>

      <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
        {filtered.map((p) => (
          <Card key={p.id}>
            <CardHeader className="pb-2">
              <CardTitle className="text-base flex items-center justify-between">
                <span>{p.name}</span>
                <Badge variant="outline">{p.state || 'under_review'}</Badge>
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="flex items-center justify-between"><span>{isZh ? '主程序状态' : 'Main status'}</span><span className="font-medium">{p.oph_status || 'pending'}</span></div>
              <div className="flex items-center gap-2">
                <Button size="sm"><Play className="w-4 h-4 mr-1" />{isZh ? '启动' : 'Start'}</Button>
                <Button size="sm" variant="outline"><Pause className="w-4 h-4 mr-1" />{isZh ? '暂停' : 'Pause'}</Button>
                <Button size="sm" variant="outline"><Activity className="w-4 h-4 mr-1" />{isZh ? '事件' : 'Events'}</Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}

export default OpenHandsOpsPage;


