import { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { useLanguage } from '../../context/LanguageContext';
import { MessagesSquare, ShieldCheck, Settings, Search, RefreshCw, Plus, Download, TrendingUp } from 'lucide-react';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminCommunityPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [openAnn, setOpenAnn] = useState(false);
  const [openCreateForum, setOpenCreateForum] = useState(false);
  const [forumDraft, setForumDraft] = useState<any>({ projectId:'', name:'', status:'pending', visibility:'public' });
  const [openPfReview, setOpenPfReview] = useState(false);
  const [pfCurrent, setPfCurrent] = useState<any>(null);
  const [pfComment, setPfComment] = useState('');
  const [openEditBoard, setOpenEditBoard] = useState(false);
  const [boardDraft, setBoardDraft] = useState<any>({ id:'', name:'', status:'active' });
  const [boardStatus, setBoardStatus] = useState<'all'|'active'|'locked'>('all');
  const [postStatus, setPostStatus] = useState<'all'|'normal'|'featured'>('all');

  // 获取帖子列表
  const { data: postsData, isLoading: postsLoading, refetch: refetchPosts } = useQuery({
    queryKey: ['admin-community-posts', q, postStatus],
    queryFn: () => adminApi.community.getPosts({
      ...(q && { search: q }),
      ...(postStatus !== 'all' && { status: postStatus }),
    }),
  });

  // 获取社区统计（暂未使用）
  // const { data: statsData } = useQuery({
  //   queryKey: ['admin-community-stats'],
  //   queryFn: () => adminApi.community.getStatistics(),
  // });

  const posts = postsData?.posts || [];
  const comments: any[] = []; // 评论数据可以从stats获取
  const boards: any[] = []; // 版块数据可以从stats获取
  const reports: any[] = []; // 举报数据可以从stats获取
  const queue: any[] = []; // 审核队列数据可以从stats获取
  const [projectForums, setProjectForums] = useState<any[]>([]); // 项目论坛数据可以从stats获取
  const loading = postsLoading;

  const filteredBoards = useMemo(()=>{
    let arr = boards;
    if (boardStatus!=='all') arr = arr.filter((b: any)=> b.status===boardStatus);
    if (q) arr = arr.filter((b: any)=> b.name.includes(q));
    return arr;
  }, [boards, q, boardStatus]);

  const filteredPosts = useMemo(()=>{
    let arr = posts;
    if (postStatus!=='all') arr = arr.filter((p: any)=> p.status===postStatus);
    if (q) arr = arr.filter((p: any)=> (p.title+p.board+p.author).toLowerCase().includes(q.toLowerCase()));
    return arr;
  }, [posts, q, postStatus]);

  const kpis = useMemo(()=>[
    { k: isZh?'版块':'Boards', v: String(boards.length) },
    { k: isZh?'帖子':'Posts', v: String(posts.length) },
    { k: isZh?'评论':'Comments', v: String(comments.length) },
    { k: isZh?'待处理举报':'Pending Reports', v: String(reports.filter(r=>r.status==='pending').length) },
  ], [boards, posts, comments, reports, isZh]);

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
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><MessagesSquare className="w-6 h-6" />{isZh?'社区治理（管理员）':'Community (Admin)'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'板块/帖子/评论/举报/审核/公告/设置':'Boards, Posts, Comments, Reports, Queue, Announcements, Settings'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setOpenAnn(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'发布公告':'New Announcement'}</Button>
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出':'Export'}</Button>
            <Button onClick={() => {
              refetchPosts();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </div>

        {/* Toolbar */}
        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索板块/帖子/用户':'Search boards/posts/users'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="ml-auto flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'版块':'Boards'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={boardStatus==='all'?'default':'outline'} onClick={()=>setBoardStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={boardStatus==='active'?'default':'outline'} onClick={()=>setBoardStatus('active')} className="ml-1">Active</Button>
                <Button size="sm" variant={boardStatus==='locked'?'default':'outline'} onClick={()=>setBoardStatus('locked')} className="ml-1">Locked</Button>
              </div>
              <span className="text-gray-600 ml-3">{isZh?'帖子':'Posts'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={postStatus==='all'?'default':'outline'} onClick={()=>setPostStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={postStatus==='normal'?'default':'outline'} onClick={()=>setPostStatus('normal')} className="ml-1">Normal</Button>
                <Button size="sm" variant={postStatus==='featured'?'default':'outline'} onClick={()=>setPostStatus('featured')} className="ml-1">Featured</Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((m)=> (
            <Card key={m.k}>
              <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><TrendingUp className="w-4 h-4 text-emerald-600" />{m.k}</CardTitle></CardHeader>
              <CardContent className="text-2xl font-semibold">{m.v}</CardContent>
            </Card>
          ))}
        </div>

        {/* Tabs */}
        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="boards" className="w-full">
              <TabsList className="grid grid-cols-8">
                <TabsTrigger value="boards">{isZh?'版块':'Boards'}<Badge variant="outline" className="ml-2">{filteredBoards.length}</Badge></TabsTrigger>
                <TabsTrigger value="posts">{isZh?'帖子':'Posts'}<Badge variant="outline" className="ml-2">{filteredPosts.length}</Badge></TabsTrigger>
                <TabsTrigger value="comments">{isZh?'评论':'Comments'}<Badge variant="outline" className="ml-2">{comments.length}</Badge></TabsTrigger>
                <TabsTrigger value="reports">{isZh?'举报':'Reports'}<Badge variant="outline" className="ml-2">{reports.length}</Badge></TabsTrigger>
                <TabsTrigger value="queue">{isZh?'审核队列':'Queue'}<Badge variant="outline" className="ml-2">{queue.length}</Badge></TabsTrigger>
                <TabsTrigger value="pforums">{isZh?'项目论坛':'Project Forums'}<Badge variant="outline" className="ml-2">{projectForums.length}</Badge></TabsTrigger>
                <TabsTrigger value="ann">{isZh?'公告':'Announcements'}</TabsTrigger>
                <TabsTrigger value="settings">{isZh?'设置':'Settings'}</TabsTrigger>
              </TabsList>
              {/* Project Forums */}
              <TabsContent value="pforums" className="mt-4">
                <div className="flex items-center justify-between mb-3">
                  <div className="text-sm text-gray-600">{isZh?'每个项目可拥有独立论坛，用于讨论与协作':'Each project can have its own forum for discussion & collaboration'}</div>
                  <Button variant="outline" onClick={()=>setOpenCreateForum(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'创建论坛':'Create Forum'}</Button>
                </div>
                <div className="overflow-x-auto">
                  {projectForums.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无项目论坛':'No project forums'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Project ID</th><th className="py-2 text-left">{isZh?'项目名':'Project'}</th><th className="py-2 text-left">{isZh?'话题':'Topics'}</th><th className="py-2 text-left">{isZh?'帖子':'Posts'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'更新时间':'Updated'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{projectForums.map((p: any)=> (
                    <tr key={p.id} className="border-b last:border-0 hover:bg-gray-50">
                      <td className="py-2">{p.id}</td>
                      <td className="py-2">{p.name}</td>
                      <td className="py-2">{p.topics}</td>
                      <td className="py-2">{p.posts}</td>
                      <td className="py-2"><Badge variant={p.status==='active'?'default':'outline'} className={p.status==='pending'?'text-amber-700 border-amber-200':''}>{p.status}</Badge></td>
                      <td className="py-2">{p.updated}</td>
                      <td className="py-2 space-x-2">
                        {p.status==='pending' ? (
                          <>
                            <Button size="sm" variant="outline" onClick={()=>{ setPfCurrent(p); setOpenPfReview(true); }}>{isZh?'审核':'Review'}</Button>
                          </>
                        ) : (
                          <>
                            <Button size="sm" variant="outline" onClick={()=> window.open(`/console/community/project/${p.id}`, '_blank')}>{isZh?'打开论坛':'Open Forum'}</Button>
                            <Button size="sm" variant="outline">{isZh?'管理':'Manage'}</Button>
                          </>
                        )}
                      </td>
                    </tr>
                  ))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Boards */}
              <TabsContent value="boards" className="mt-4">
                <div className="overflow-x-auto">
                  {loading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'加载中...':'Loading...'}</div>
                  ) : filteredBoards.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无版块':'No boards'}</div>
                  ) : (
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'名称':'Name'}</th><th className="py-2 text-left">{isZh?'话题':'Topics'}</th><th className="py-2 text-left">{isZh?'帖子':'Posts'}</th><th className="py-2 text-left">{isZh?'版主':'Moderators'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'更新时间':'Updated'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead>
                    <tbody>
                      {filteredBoards.map((b: any)=> (
                        <tr key={b.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2">{b.id}</td>
                          <td className="py-2">{b.name}</td>
                          <td className="py-2">{b.topics}</td>
                          <td className="py-2">{b.posts}</td>
                          <td className="py-2">{b.mods}</td>
                          <td className="py-2"><Badge variant={b.status==='active'?'default':'outline'} className={b.status==='locked'?'text-amber-700 border-amber-200':''}>{b.status}</Badge></td>
                          <td className="py-2">{b.updated}</td>
                          <td className="py-2 space-x-2"><Button size="sm" variant="outline" onClick={()=>{ setBoardDraft({ id:b.id, name:b.name, status:b.status }); setOpenEditBoard(true); }}>{isZh?'编辑':'Edit'}</Button><Button size="sm" variant="outline">{isZh?'禁用':'Disable'}</Button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                  )}
                </div>
              </TabsContent>

              {/* Posts */}
              <TabsContent value="posts" className="mt-4">
                <div className="overflow-x-auto">
                  {loading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'加载中...':'Loading...'}</div>
                  ) : filteredPosts.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无帖子':'No posts'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'标题':'Title'}</th><th className="py-2 text-left">{isZh?'板块':'Board'}</th><th className="py-2 text-left">{isZh?'作者':'Author'}</th><th className="py-2 text-left">{isZh?'回复':'Replies'}</th><th className="py-2 text-left">{isZh?'点赞':'Likes'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'创建时间':'Created'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{filteredPosts.map((p: any)=> (<tr key={p.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.id}</td><td className="py-2">{p.title}</td><td className="py-2">{p.board}</td><td className="py-2">{p.author}</td><td className="py-2">{p.replies}</td><td className="py-2">{p.likes}</td><td className="py-2"><Badge variant={p.status==='featured'?'default':'outline'} className={p.status==='featured'?'':'text-gray-700'}>{p.status}</Badge></td><td className="py-2">{p.created}</td><td className="py-2 space-x-2"><Button size="sm" variant="outline">{isZh?'置顶':'Pin'}</Button><Button size="sm" variant="outline">{isZh?'精选':'Feature'}</Button><Button size="sm" variant="outline">{isZh?'删除':'Delete'}</Button></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Comments */}
              <TabsContent value="comments" className="mt-4">
                <div className="overflow-x-auto">
                  {comments.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无评论':'No comments'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'帖子':'Post'}</th><th className="py-2 text-left">{isZh?'作者':'Author'}</th><th className="py-2 text-left">{isZh?'内容':'Content'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'时间':'Time'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{comments.map((c: any)=> (<tr key={c.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{c.id}</td><td className="py-2">{c.post}</td><td className="py-2">{c.author}</td><td className="py-2 text-xs text-gray-600 truncate max-w-[380px]">{c.content}</td><td className="py-2"><Badge variant={c.status==='normal'?'default':'outline'}>{c.status}</Badge></td><td className="py-2">{c.created}</td><td className="py-2 space-x-2"><Button size="sm" variant="outline">{isZh?'删除':'Delete'}</Button><Button size="sm" variant="outline">{isZh?'禁言':'Mute'}</Button></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Reports */}
              <TabsContent value="reports" className="mt-4">
                <div className="overflow-x-auto">
                  {reports.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无举报':'No reports'}</div>
                  ) : (
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'类型':'Type'}</th><th className="py-2 text-left">{isZh?'目标':'Target'}</th><th className="py-2 text-left">{isZh?'原因':'Reason'}</th><th className="py-2 text-left">{isZh?'举报人':'Reporter'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'时间':'Time'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{reports.map(r=> (<tr key={r.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{r.id}</td><td className="py-2">{r.type}</td><td className="py-2">{r.target}</td><td className="py-2">{r.reason}</td><td className="py-2">{r.reporter}</td><td className="py-2"><Badge variant={r.status==='pending'?'outline':'default'}>{r.status}</Badge></td><td className="py-2">{r.created}</td><td className="py-2 space-x-2"><Button size="sm" variant="outline" className="border-green-200 text-green-700"><ShieldCheck className="w-4 h-4 mr-1" />{isZh?'通过':'Approve'}</Button><Button size="sm" variant="outline" className="border-rose-200 text-rose-700">{isZh?'忽略':'Ignore'}</Button></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Queue */}
              <TabsContent value="queue" className="mt-4">
                <div className="space-y-2 text-sm">
                  {queue.map(q=> (
                    <div key={q.id} className="p-2 border rounded flex items-center justify-between">
                      <div>
                        <div className="font-medium">{q.title}</div>
                        <div className="text-xs text-gray-600">{q.kind} · {q.action} · {q.created}</div>
                      </div>
                      <div className="space-x-2">
                        <Button size="sm" variant="outline" className="border-green-200 text-green-700">{isZh?'通过':'Approve'}</Button>
                        <Button size="sm" variant="outline" className="border-rose-200 text-rose-700">{isZh?'驳回':'Reject'}</Button>
                      </div>
                    </div>
                  ))}
                </div>
              </TabsContent>

              {/* Announcements */}
              <TabsContent value="ann" className="mt-4">
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'公告列表占位':'Announcements list placeholder'}</div>
              </TabsContent>

              {/* Settings */}
              <TabsContent value="settings" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><MessagesSquare className="w-4 h-4" />{isZh?'社区设置':'Community Settings'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'允许匿名阅读':'Allow anonymous read'}</label>
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'启用发帖审核':'Enable post pre-review'}</label>
                      <label className="flex items-center gap-2"><input type="checkbox" />{isZh?'开启敏感词过滤':'Enable sensitive word filter'}</label>
                    </CardContent>
                  </Card>
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Settings className="w-4 h-4" />{isZh?'风控与频率':'Risk & Rate Limits'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <div className="text-xs text-gray-600">{isZh?'每用户发帖/分钟':'Posts per minute per user'}: 3</div>
                      <div className="text-xs text-gray-600">{isZh?'每用户评论/分钟':'Comments per minute per user'}: 10</div>
                    </CardContent>
                  </Card>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 创建公告弹窗 */}
      <Dialog open={openAnn} onOpenChange={setOpenAnn}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'发布公告':'Publish Announcement'}</div>
          <div className="grid grid-cols-1 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'标题':'Title'}</label>
              <Input placeholder={isZh?'请输入公告标题':'Enter title'} />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'内容':'Content'}</label>
              <Input placeholder={isZh?'简要说明（支持Markdown）':'Brief (Markdown supported)'} />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenAnn(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button>{isZh?'发布':'Publish'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 审核项目论坛 */}
      <Dialog open={openPfReview} onOpenChange={setOpenPfReview}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'审核项目论坛':'Review Project Forum'} · {pfCurrent?.id}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><span className="text-gray-600">{isZh?'项目名':'Project'}：</span>{pfCurrent?.name}</div>
            <div><span className="text-gray-600">{isZh?'状态':'Status'}：</span>{pfCurrent?.status}</div>
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'审核意见(可选)':'Comment (optional)'}</label>
              <Input value={pfComment} onChange={e=>setPfComment(e.target.value)} placeholder={isZh?'填写审核意见':'Enter comment'} />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenPfReview(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button variant="outline" className="border-rose-200 text-rose-700" onClick={()=>{ setProjectForums(arr=>arr.map(x=> x.id===pfCurrent.id? { ...x, status:'rejected', updated:new Date().toTimeString().slice(0,5) } : x)); setOpenPfReview(false); }}>{isZh?'驳回':'Reject'}</Button>
            <Button onClick={()=>{ setProjectForums(arr=>arr.map(x=> x.id===pfCurrent.id? { ...x, status:'active', updated:new Date().toTimeString().slice(0,5) } : x)); setOpenPfReview(false); }}>{isZh?'通过':'Approve'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 创建项目论坛 */}
      <Dialog open={openCreateForum} onOpenChange={setOpenCreateForum}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'创建项目论坛':'Create Project Forum'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">Project ID</label><Input value={forumDraft.projectId} onChange={e=>setForumDraft({...forumDraft, projectId:e.target.value})} placeholder="P-101" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'状态':'Status'}</label><Input value={forumDraft.status} onChange={e=>setForumDraft({...forumDraft, status:e.target.value})} placeholder="pending/active" /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'名称':'Name'}</label><Input value={forumDraft.name} onChange={e=>setForumDraft({...forumDraft, name:e.target.value})} placeholder="Acme 项目" /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'可见性':'Visibility'}</label><Input value={forumDraft.visibility} onChange={e=>setForumDraft({...forumDraft, visibility:e.target.value})} placeholder="public/org/project" /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenCreateForum(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={()=>{ setProjectForums(arr=>[{ id:forumDraft.projectId, name:forumDraft.name||forumDraft.projectId, topics:0, posts:0, status:forumDraft.status||'pending', updated:new Date().toTimeString().slice(0,5) }, ...arr]); setOpenCreateForum(false); }}>{isZh?'创建':'Create'}</Button></div>
        </DialogContent>
      </Dialog>

      {/* 编辑版块 */}
      <Dialog open={openEditBoard} onOpenChange={setOpenEditBoard}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'编辑版块':'Edit Board'} · {boardDraft.id}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'名称':'Name'}</label><Input value={boardDraft.name} onChange={e=>setBoardDraft({...boardDraft, name:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Status</label><Input value={boardDraft.status} onChange={e=>setBoardDraft({...boardDraft, status:e.target.value})} /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenEditBoard(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={()=>setOpenEditBoard(false)}>{isZh?'保存':'Save'}</Button></div>
        </DialogContent>
      </Dialog>
    </div>
  );
}


