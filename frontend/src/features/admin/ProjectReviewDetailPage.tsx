import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Check, ShieldBan, X } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { apiClient } from '../../services/api-simple';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export function ProjectReviewDetailPage() {
  const { isZh } = useLanguage();
  const { id = '' } = useParams();
  const navigation = useNavigationAdapter();
  const [data, setData] = useState<any>();
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [runtime, setRuntime] = useState<any>(null);
  const [wfName, setWfName] = useState('build-and-test');

  useEffect(() => {
    (async () => {
      try {
        const detail = await apiClient.get<any>(`/v2/projects/${encodeURIComponent(id)}`);
        setData(detail.data || detail);
        try {
          const r = await apiClient.get<any>(`/v2/projects/${encodeURIComponent(id)}/runtime`);
          setRuntime(r.data?.runtime || null);
        } catch {
          setRuntime(null);
        }
      } catch (err) {
        console.error(err);
      } finally {
        setIsLoading(false);
      }
    })();
  }, [id]);

  const approve = async () => {
    setIsLoading(true);
    try {
      await (apiClient as any).adminApproveProject(id);
      navigation.replace('/admin/projects');
    } finally {
      setIsLoading(false);
    }
  };

  const reject = async () => {
    setIsLoading(true);
    try {
      await (apiClient as any).adminRejectProject(id, 'not qualified');
      navigation.replace('/admin/projects');
    } finally {
      setIsLoading(false);
    }
  };

  if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error || 'An error occurred'}</p>
      </div>
    </div>
  );  return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">{isZh ? '项目审核' : 'Project Review'}</h1>
        <div className="flex gap-2">
          <Button size="sm" onClick={approve}><Check className="w-4 h-4 mr-1" />{isZh ? '通过' : 'Approve'}</Button>
          <Button size="sm" variant="outline" onClick={reject}><X className="w-4 h-4 mr-1" />{isZh ? '驳回' : 'Reject'}</Button>
          <Button size="sm" variant="outline"><ShieldBan className="w-4 h-4 mr-1" />{isZh ? '冻结' : 'Freeze'}</Button>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center justify-between">
            <span>{data?.name || '-'}</span>
            <Badge variant="outline">{data?.state || 'submitted'}</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-3 text-sm">
          <div><span className="text-gray-500">ID:</span> {data?.id}</div>
          <div><span className="text-gray-500">{isZh ? '简介' : 'Description'}:</span> {data?.description || '-'}</div>
          <div><span className="text-gray-500">{isZh ? '仓库' : 'Repository'}:</span> {data?.gitlab_repo_url || data?.repo_url || '-'}</div>
          <div><span className="text-gray-500">{isZh ? '质押' : 'Stake'}:</span> {data?.stake_amount ?? '--'} PTKN</div>
          <div className="flex items-center gap-2">
            {!!data?.openhands_runtime_url && (
              <a href={data.openhands_runtime_url} target="_blank" rel="noreferrer" className="px-3 py-1.5 rounded border bg-white hover:bg-gray-50 text-sm">{isZh?'进入运行时':'Open Runtime'}</a>
            )}
            {!!data?.openhands_runtime_id && (
              <Button size="sm" variant="outline" onClick={async()=>{
                try {
                  const r = await apiClient.get<any>(`/v2/projects/${encodeURIComponent(id)}/runtime`);
                  setRuntime(r.data?.runtime||null);
                } catch {
                  console.error('Failed to refresh runtime');
                } finally {
                  setIsLoading(false);
                }
              }}>{isZh?'刷新运行时':'Refresh Runtime'}</Button>
            )}
          </div>
          {runtime && (
            <div className="text-xs text-gray-700 p-3 border rounded bg-gray-50 whitespace-pre-wrap">{JSON.stringify(runtime, null, 2)}</div>
          )}
          <div className="pt-2 border-t">
            <div className="flex items-center gap-2">
              <input className="h-9 w-64 border rounded px-2" value={wfName} onChange={(e)=>setWfName(e.target.value)} placeholder="workflowName" />
              <Button size="sm" onClick={async()=>{
                try {
                  const body = { workflowName: wfName||'build-and-test', input: { repo_url: data?.gitlab_repo_url, branch: data?.default_branch||'main', project_id: data?.id } };
                  const resp = await apiClient.post<any>('/v2/integrations/hatchet/workflow-runs/trigger', body);
                  alert((isZh?'已触发：':'Triggered: ')+JSON.stringify(resp.data||{},null,2));
                } catch(e:any) {
                  alert(e?.message||'failed');
                } finally {
                  setIsLoading(false);
                }
              }}>{isZh?'触发工作流':'Trigger Workflow'}</Button>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

export default ProjectReviewDetailPage;


