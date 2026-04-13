import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Check, Clock, Search, X, Filter } from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { apiClient } from '../../services/api-simple';

export function ProjectReviewListPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [searchParams] = useSearchParams();
  const [items, setItems] = useState<Array<any>>([]);
  const [loading, setLoading] = useState(false);
  const [approvingId, setApprovingId] = useState<string | null>(null);
  const [rejectingId, setRejectingId] = useState<string | null>(null);
  const [query, setQuery] = useState('');
  const [status, setStatus] = useState<'all'|'pending'|'approved'|'rejected'>('all');
  const [stakingMap, setStakingMap] = useState<Record<string, { meets: boolean; required: number; actual: number }>>({});

  const fetchPending = async () => {
    try {
      setLoading(true);
      const tenantId = searchParams.get('tenantId') || undefined;
      const domain = searchParams.get('domain') || undefined;
      const res: any = await (apiClient as any).adminListPendingProjects({ tenantId, domain });
      const items = res?.data?.items || [];
      const list = Array.isArray(items) ? items : [];
      setItems(list);
      // 懒加载每个项目的质押状态（不影响主列表渲染）
      try {
        const results = await Promise.allSettled(
          list.map((p: any) => apiClient.get<any>(`/v2/projects/${encodeURIComponent(p.id)}/staking-status`).then(r => ({ id: p.id, data: r?.data })))
        );
        const map: Record<string, any> = {};
        for (const r of results) {
          if (r.status === 'fulfilled' && r.value && r.value.id) {
            const v = r.value.data || {};
            map[r.value.id] = { meets: !!v.meets, required: Number(v.required||0), actual: Number(v.actual||0) };
          }
        }
        setStakingMap(map);
      } catch {}
    } catch (e) {
      setItems([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchPending(); /* 监听 URL 参数变化 */ }, [searchParams]);

  const onApprove = async (id: string) => {
    try {
      setApprovingId(id);
      await (apiClient as any).adminApproveProject(id);
      await fetchPending();
    } catch (e: any) {
      // 质押不足时后端返回 400 { detail:'staking_required', required, actual }
      try {
        const msg = e?.message || '';
        if (msg.includes('HTTP error! status: 400')) {
          alert(isZh ? '质押不足，请先完成质押再审核通过' : 'Staking requirement not met. Please stake first.');
        } else {
          alert(msg || (isZh ? '操作失败，请重试' : 'Operation failed.'));
        }
      } catch {
        alert(isZh ? '操作失败，请重试' : 'Operation failed.');
      }
    } finally {
      setApprovingId(null);
    }
  };

  const onForceApprove = async (id: string) => {
    try {
      setApprovingId(id);
      await (apiClient as any).adminForceApproveProject(id);
      await fetchPending();
    } catch (e:any) {
      alert(e?.message || (isZh ? '操作失败，请重试' : 'Operation failed.'));
    } finally {
      setApprovingId(null);
    }
  };

  const onReject = async (id: string) => {
    const reason = prompt(isZh ? '请输入驳回原因（可留空）' : 'Reject reason (optional)') || undefined;
    try {
      setRejectingId(id);
      await (apiClient as any).adminRejectProject(id, reason || '');
      await fetchPending();
    } catch (e: any) {
      alert(e?.message || (isZh ? '操作失败，请重试' : 'Operation failed.'));
    } finally {
      setRejectingId(null);
    }
  };

  const filtered = items
    .filter((p) => `${p.name} ${p.description || ''}`.toLowerCase().includes(query.toLowerCase()))
    .filter((p) => status==='all' ? true : ((p.review_status||p.status||'pending')===status));  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{isZh ? '待审项目' : 'Pending Projects'}</h1>
          <p className="text-sm text-gray-500">{isZh ? '对项目执行通过/驳回/冻结等操作' : 'Approve, reject or freeze projects'}</p>
        </div>
      </div>

      <Card>
        <CardContent className="p-4">
          <div className="flex items-center gap-3 flex-wrap">
            <div className="relative max-w-md flex-1 min-w-[220px]">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
              <Input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={isZh ? '搜索项目…' : 'Search projects…'} className="pl-9" />
            </div>
            <div className="inline-flex items-center gap-2 text-sm">
              <Filter className="w-4 h-4 text-gray-600" />
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={status==='all'?'default':'outline'} onClick={()=>setStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={status==='pending'?'default':'outline'} onClick={()=>setStatus('pending')} className="ml-1">{isZh?'待审':'Pending'}</Button>
                <Button size="sm" variant={status==='approved'?'default':'outline'} onClick={()=>setStatus('approved')} className="ml-1">{isZh?'通过':'Approved'}</Button>
                <Button size="sm" variant={status==='rejected'?'default':'outline'} onClick={()=>setStatus('rejected')} className="ml-1">{isZh?'已拒绝':'Rejected'}</Button>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
        {loading && (
          <div className="text-gray-500">{isZh ? '加载中…' : 'Loading…'}</div>
        )}
        {filtered.map((p) => (
          <Card key={p.id} className="hover:shadow-md transition-shadow">
            <CardHeader className="pb-2">
              <CardTitle className="text-base flex items-center justify-between gap-2">
                <span className="truncate">{p.name}</span>
                <div className="flex items-center gap-2">
                  {/* 质押状态徽章 */}
                  {stakingMap[p.id] && (
                    <Badge variant={stakingMap[p.id].meets ? 'outline' : 'destructive'}>
                      {isZh ? (stakingMap[p.id].meets ? '质押达标' : `质押不足(${stakingMap[p.id].actual}/${stakingMap[p.id].required})`) : (stakingMap[p.id].meets ? 'Staking OK' : `Staking Low(${stakingMap[p.id].actual}/${stakingMap[p.id].required})`)}
                    </Badge>
                  )}
                  <Badge variant="outline">{p.review_status || p.status || 'pending'}</Badge>
                </div>
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="text-gray-600 line-clamp-2">{p.description || '-'}</div>
              <div className="flex items-center gap-3 text-xs text-gray-500">
                <span>{isZh?'可见性':'Visibility'}: <b>{p.visibility || 'private'}</b></span>
                {!!p.approved_at && <span>{isZh?'通过于':'Approved At'}: {p.approved_at}</span>}
                {!!p.rejected_at && <span>{isZh?'拒绝于':'Rejected At'}: {p.rejected_at}</span>}
              </div>
              <div className="flex items-center justify-between">
                <Button size="sm" onClick={() => navigation.push(`/admin/projects/${p.id}/review`)}>
                  <Clock className="w-4 h-4 mr-1" />{isZh ? '进入审核' : 'Review'}
                </Button>
                <div className="flex gap-2">
                  <Button size="sm" variant="outline" onClick={() => onApprove(p.id)} disabled={approvingId === p.id}>
                    <Check className="w-4 h-4 mr-1" />{approvingId === p.id ? (isZh ? '通过中…' : 'Approving…') : (isZh ? '通过' : 'Approve')}
                  </Button>
                  {/* 仅当质押不足时显示“强制通过” */}
                  {stakingMap[p.id] && !stakingMap[p.id].meets && (
                    <Button size="sm" variant="destructive" onClick={() => onForceApprove(p.id)} disabled={approvingId === p.id}>
                      {isZh ? '强制通过' : 'Force Approve'}
                    </Button>
                  )}
                  <Button size="sm" variant="outline" onClick={() => onReject(p.id)} disabled={rejectingId === p.id}>
                    <X className="w-4 h-4 mr-1" />{rejectingId === p.id ? (isZh ? '驳回中…' : 'Rejecting…') : (isZh ? '驳回' : 'Reject')}
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
        {!loading && filtered.length === 0 && (
          <div className="text-gray-500">{isZh ? '暂无待审项目' : 'No pending projects'}</div>
        )}
      </div>
    </div>
  );
}

export default ProjectReviewListPage;


