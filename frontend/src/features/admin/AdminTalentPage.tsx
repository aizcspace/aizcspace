import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Users, Search, RefreshCw, CheckCircle2, XCircle, BadgeCheck, Star, Download, Plus, Shield, TrendingUp, UserCheck, Briefcase } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminTalentPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [openReview, setOpenReview] = useState(false);
  const [current, setCurrent] = useState<any>(null);
  const [openEditCandidate, setOpenEditCandidate] = useState(false);
  const [openEditJob, setOpenEditJob] = useState(false);
  const [candidateDraft, setCandidateDraft] = useState<any>({ id:'', name:'', title:'', skills:'', status:'active', kyc:false });
  const [jobDraft, setJobDraft] = useState<any>({ id:'', title:'', org:'', bounty:'', status:'open' });
  const [candStatus, setCandStatus] = useState<'all'|'active'|'pending'>('all');
  const [jobStatus, setJobStatus] = useState<'all'|'open'|'review'>('all');

  // 获取候选人列表
  const { data: candidatesData, isLoading: candidatesLoading, refetch: refetchCandidates } = useQuery({
    queryKey: ['admin-talent-candidates', q, candStatus],
    queryFn: () => adminApi.talent.getCandidates({
      ...(q && { search: q }),
      ...(candStatus !== 'all' && { status: candStatus }),
    }),
  });

  // 获取岗位列表
  const { data: jobsData, isLoading: jobsLoading, refetch: refetchJobs } = useQuery({
    queryKey: ['admin-talent-jobs', q, jobStatus],
    queryFn: () => adminApi.talent.getJobs({
      ...(q && { search: q }),
      ...(jobStatus !== 'all' && { status: jobStatus }),
    }),
  });

  // 获取申请列表
  const { data: applicationsData, isLoading: applicationsLoading } = useQuery({
    queryKey: ['admin-talent-applications', q],
    queryFn: () => adminApi.talent.getApplications({
      ...(q && { search: q }),
    }),
  });

  const candidates = candidatesData?.candidates || [];
  const jobs = jobsData?.jobs || [];
  const applies = applicationsData?.applications || [];
  const skills: any[] = []; // 技能数据可以从stats获取
  const settlements: any[] = []; // 结算数据可以从stats获取
  const loading = candidatesLoading || jobsLoading || applicationsLoading;

  const filteredCandidates = useMemo(()=>{
    let arr = candidates;
    if (candStatus!=='all') arr = arr.filter((c: any)=> c.status===candStatus);
    if (q) arr = arr.filter((c: any)=> c.name.toLowerCase().includes(q.toLowerCase()) || c.title.includes(q));
    return arr;
  }, [candidates, q, candStatus]);

  const filteredJobs = useMemo(()=>{
    let arr = jobs;
    if (jobStatus!=='all') arr = arr.filter((j: any)=> j.status===jobStatus);
    if (q) arr = arr.filter((j: any)=> (j.title+j.org).toLowerCase().includes(q.toLowerCase()));
    return arr;
  }, [jobs, q, jobStatus]);

  const kpis = useMemo(()=>[
    { label:isZh?'候选人数':'Candidates', value:String(candidates.length), icon:Users, color:'text-blue-600' },
    { label:isZh?'开放岗位':'Open Jobs', value:String(jobs.filter((j: any)=>j.status==='open').length), icon:Briefcase, color:'text-emerald-600' },
    { label:isZh?'待审核投递':'Pending Applies', value:String(applies.filter((a: any)=>a.status==='pending').length), icon:UserCheck, color:'text-amber-600' },
    { label:isZh?'近24h更新':'Updated(24h)', value:'--', icon:TrendingUp, color:'text-purple-600' },
  ], [candidates, jobs, applies, isZh]);

  if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Users className="w-6 h-6" />{isZh?'人才市场（管理员）':'Talent Market (Admin)'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'候选人/岗位/投递/审核/技能库/结算一体化治理':'Candidates, Jobs, Applies, Reviews, Skills and Settlement'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出':'Export'}</Button>
            <Button onClick={() => {
              refetchCandidates();
              refetchJobs();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button>
              <Plus className="w-4 h-4 mr-1" />
              {isZh ? '新建岗位' : 'New Job'}
            </Button>
          </div>
        </div>

        {/* Toolbar */}
        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索候选人/岗位/技能':'Search candidates/jobs/skills'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="ml-auto flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'候选人':'Candidates'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={candStatus==='all'?'default':'outline'} onClick={()=>setCandStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={candStatus==='active'?'default':'outline'} onClick={()=>setCandStatus('active')} className="ml-1">Active</Button>
                <Button size="sm" variant={candStatus==='pending'?'default':'outline'} onClick={()=>setCandStatus('pending')} className="ml-1">Pending</Button>
              </div>
              <span className="text-gray-600 ml-3">{isZh?'岗位':'Jobs'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={jobStatus==='all'?'default':'outline'} onClick={()=>setJobStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={jobStatus==='open'?'default':'outline'} onClick={()=>setJobStatus('open')} className="ml-1">Open</Button>
                <Button size="sm" variant={jobStatus==='review'?'default':'outline'} onClick={()=>setJobStatus('review')} className="ml-1">Review</Button>
              </div>
            </div>
            <Button variant="outline"><RefreshCw className="w-4 h-4 mr-1" />{isZh?'刷新':'Refresh'}</Button>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k,i)=>{ const I = k.icon as any; return (
            <Card key={i}>
              <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><I className={`w-4 h-4 ${k.color}`} />{k.label}</CardTitle></CardHeader>
              <CardContent className="text-2xl font-semibold">{k.value}</CardContent>
            </Card>
          );})}
        </div>

        {/* Tabs */}
        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="candidates" className="w-full">
              <TabsList className="grid grid-cols-6">
                <TabsTrigger value="candidates">{isZh?'候选人':'Candidates'}<Badge variant="outline" className="ml-2">{filteredCandidates.length}</Badge></TabsTrigger>
                <TabsTrigger value="jobs">{isZh?'岗位':'Jobs'}<Badge variant="outline" className="ml-2">{filteredJobs.length}</Badge></TabsTrigger>
                <TabsTrigger value="applies">{isZh?'投递':'Applies'}<Badge variant="outline" className="ml-2">{applies.length}</Badge></TabsTrigger>
                <TabsTrigger value="reviews">{isZh?'审核':'Reviews'}<Badge variant="outline" className="ml-2">3</Badge></TabsTrigger>
                <TabsTrigger value="skills">{isZh?'技能库':'Skills'}<Badge variant="outline" className="ml-2">{skills.length}</Badge></TabsTrigger>
                <TabsTrigger value="settlement">{isZh?'结算':'Settlement'}<Badge variant="outline" className="ml-2">{settlements.length}</Badge></TabsTrigger>
              </TabsList>

              {/* Candidates */}
              <TabsContent value="candidates" className="mt-4">
                <div className="overflow-x-auto">
                  {loading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'加载中...':'Loading...'}</div>
                  ) : filteredCandidates.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无候选人':'No candidates'}</div>
                  ) : (
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'姓名':'Name'}</th><th className="py-2 text-left">{isZh?'头衔':'Title'}</th><th className="py-2 text-left">{isZh?'技能':'Skills'}</th><th className="py-2 text-left">{isZh?'评分':'Stars'}</th><th className="py-2 text-left">{isZh?'参与项目':'Jobs'}</th><th className="py-2 text-left">KYC</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'更新时间':'Updated'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead>
                    <tbody>
                      {filteredCandidates.map((c: any)=> (
                        <tr key={c.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2">{c.id}</td>
                          <td className="py-2">{c.name}</td>
                          <td className="py-2">{c.title}</td>
                          <td className="py-2 text-xs text-gray-600">{c.skills.join(', ')}</td>
                          <td className="py-2"><div className="inline-flex items-center gap-1"><Star className="w-4 h-4 text-amber-500 fill-current" />{c.stars}</div></td>
                          <td className="py-2">{c.jobs}</td>
                          <td className="py-2">{c.kyc ? <BadgeCheck className="w-4 h-4 text-green-600" /> : <Shield className="w-4 h-4 text-gray-400" />}</td>
                          <td className="py-2"><Badge variant={c.status==='active'?'default':'outline'} className={c.status==='active'?'':'text-amber-700 border-amber-200'}>{c.status}</Badge></td>
                          <td className="py-2">{c.updated}</td>
                          <td className="py-2 space-x-2"><Button size="sm" variant="outline" onClick={()=>{ setCurrent(c); setOpenReview(true); }}>{isZh?'审核':'Review'}</Button><Button size="sm" variant="outline" onClick={()=>{ setCandidateDraft({ id:c.id, name:c.name, title:c.title, skills:c.skills.join(', '), status:c.status, kyc:c.kyc }); setOpenEditCandidate(true); }}>{isZh?'编辑':'Edit'}</Button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                  )}
                </div>
              </TabsContent>

              {/* Jobs */}
              <TabsContent value="jobs" className="mt-4">
                <div className="overflow-x-auto">
                  {loading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'加载中...':'Loading...'}</div>
                  ) : filteredJobs.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无岗位':'No jobs'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'岗位':'Title'}</th><th className="py-2 text-left">{isZh?'组织/项目':'Org/Project'}</th><th className="py-2 text-left">{isZh?'赏金':'Bounty'}</th><th className="py-2 text-left">{isZh?'报名':'Applicants'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'更新时间':'Updated'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{filteredJobs.map((j: any)=> (<tr key={j.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{j.id}</td><td className="py-2">{j.title}</td><td className="py-2">{j.org}</td><td className="py-2">{j.bounty}</td><td className="py-2">{j.applicants}</td><td className="py-2"><Badge variant={j.status==='open'?'default':'outline'} className={j.status==='review'?'text-amber-700 border-amber-200':''}>{j.status}</Badge></td><td className="py-2">{j.updated}</td><td className="py-2"><Button size="sm" variant="outline" onClick={()=>{ setJobDraft({ id:j.id, title:j.title, org:j.org, bounty:j.bounty, status:j.status }); setOpenEditJob(true); }}>{isZh?'编辑':'Edit'}</Button></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Applies */}
              <TabsContent value="applies" className="mt-4">
                <div className="overflow-x-auto">
                  {applies.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无投递':'No applies'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'岗位':'Job'}</th><th className="py-2 text-left">{isZh?'候选人':'User'}</th><th className="py-2 text-left">Score</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'时间':'Created'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{applies.map((a: any)=> (<tr key={a.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{a.id}</td><td className="py-2">{a.job}</td><td className="py-2">{a.user}</td><td className="py-2">{a.score}</td><td className="py-2"><Badge variant={a.status==='pending'?'outline':'default'}>{a.status}</Badge></td><td className="py-2">{a.created}</td><td className="py-2 space-x-2"><Button size="sm" variant="outline" className="border-green-200 text-green-700">{isZh?'通过':'Approve'}</Button><Button size="sm" variant="outline" className="border-rose-200 text-rose-700">{isZh?'驳回':'Reject'}</Button></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Reviews */}
              <TabsContent value="reviews" className="mt-4">
                <div className="space-y-2 text-sm">
                  {[{name:'Alice', item:'身份/KYC'},{name:'Bob', item:'技能证明'},{name:'Carol', item:'历史评价'}].map((r,i)=> (
                    <div key={i} className="p-2 border rounded flex items-center justify-between">
                      <div>
                        <div className="font-medium">{r.name}</div>
                        <div className="text-xs text-gray-600">{isZh?'待审核：':'Pending: '}{r.item}</div>
                      </div>
                      <div className="space-x-2">
                        <Button size="sm" variant="outline" className="border-green-200 text-green-700"><CheckCircle2 className="w-4 h-4 mr-1" />{isZh?'通过':'Approve'}</Button>
                        <Button size="sm" variant="outline" className="border-rose-200 text-rose-700"><XCircle className="w-4 h-4 mr-1" />{isZh?'驳回':'Reject'}</Button>
                      </div>
                    </div>
                  ))}
                </div>
              </TabsContent>

              {/* Skills */}
              <TabsContent value="skills" className="mt-4">
                <div className="grid grid-cols-2 md:grid-cols-4 gap-3 text-sm">
                  {skills.map(s=> (
                    <Card key={s.name}><CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><BadgeCheck className="w-4 h-4" />{s.name}</CardTitle></CardHeader><CardContent className="text-xl font-semibold">{s.count}</CardContent></Card>
                  ))}
                </div>
              </TabsContent>

              {/* Settlement */}
              <TabsContent value="settlement" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'候选人':'User'}</th><th className="py-2 text-left">{isZh?'岗位':'Job'}</th><th className="py-2 text-left">AIZ</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'时间':'Time'}</th></tr></thead><tbody>{settlements.map(s=> (<tr key={s.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{s.id}</td><td className="py-2">{s.user}</td><td className="py-2">{s.job}</td><td className="py-2">{s.amount}</td><td className="py-2"><Badge variant={s.status==='paid'?'default':'outline'} className={s.status==='pending'?'text-amber-700 border-amber-200':''}>{s.status}</Badge></td><td className="py-2">{s.time}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 审核弹窗 */}
      <Dialog open={openReview} onOpenChange={setOpenReview}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'候选人审核':'Candidate Review'} · {current?.name}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><span className="text-gray-600">{isZh?'头衔':'Title'}：</span>{current?.title}</div>
            <div><span className="text-gray-600">KYC：</span>{current?.kyc? (isZh?'已完成':'Verified') : (isZh?'未完成':'Unverified')}</div>
            <div className="col-span-2"><span className="text-gray-600">{isZh?'技能':'Skills'}：</span>{(current?.skills||[]).join(', ')}</div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenReview(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button className="bg-green-600 hover:bg-green-700 text-white"><CheckCircle2 className="w-4 h-4 mr-1" />{isZh?'通过':'Approve'}</Button>
            <Button variant="outline" className="border-rose-200 text-rose-700"><XCircle className="w-4 h-4 mr-1" />{isZh?'驳回':'Reject'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 编辑候选人 */}
      <Dialog open={openEditCandidate} onOpenChange={setOpenEditCandidate}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'编辑候选人':'Edit Candidate'} · {candidateDraft.id}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'姓名':'Name'}</label><Input value={candidateDraft.name} onChange={e=>setCandidateDraft({...candidateDraft, name:e.target.value})} /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'头衔':'Title'}</label><Input value={candidateDraft.title} onChange={e=>setCandidateDraft({...candidateDraft, title:e.target.value})} /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'技能(逗号分隔)':'Skills(comma separated)'}</label><Input value={candidateDraft.skills} onChange={e=>setCandidateDraft({...candidateDraft, skills:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Status</label><Input value={candidateDraft.status} onChange={e=>setCandidateDraft({...candidateDraft, status:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">KYC</label><Input value={candidateDraft.kyc? 'true':'false'} onChange={e=>setCandidateDraft({...candidateDraft, kyc:e.target.value==='true'})} /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenEditCandidate(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={()=>setOpenEditCandidate(false)}>{isZh?'保存':'Save'}</Button></div>
        </DialogContent>
      </Dialog>

      {/* 编辑岗位 */}
      <Dialog open={openEditJob} onOpenChange={setOpenEditJob}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'编辑岗位':'Edit Job'} · {jobDraft.id}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'岗位':'Title'}</label><Input value={jobDraft.title} onChange={e=>setJobDraft({...jobDraft, title:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'组织/项目':'Org/Project'}</label><Input value={jobDraft.org} onChange={e=>setJobDraft({...jobDraft, org:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'赏金':'Bounty'}</label><Input value={jobDraft.bounty} onChange={e=>setJobDraft({...jobDraft, bounty:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Status</label><Input value={jobDraft.status} onChange={e=>setJobDraft({...jobDraft, status:e.target.value})} /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenEditJob(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={()=>setOpenEditJob(false)}>{isZh?'保存':'Save'}</Button></div>
        </DialogContent>
      </Dialog>
    </div>
  );
}


