import { useEffect, useRef, useState } from 'react';
import { getJobsStreamURL } from '../adapters/api';
import { useLanguage } from '../../../../context/LanguageContext';

type JobRow = { id:string; kb:string; status:string; progress:number; rate:string; startedAt:string; finishedAt:string };

export default function IndexJobsList({ projectId }: { projectId: string }) {
  const { isZh } = useLanguage();
  const [rows, setRows] = useState<JobRow[]>([{
    id:'job-boot', kb:'初始化', status:'running', progress:0.1, rate:'—', startedAt:new Date().toLocaleTimeString(), finishedAt:'-'
  }]);
  const evtRef = useRef<EventSource|null>(null);

  useEffect(()=>{
    const url = getJobsStreamURL(projectId || 'default');
    let timer: NodeJS.Timeout | null = null;

    try {
      const es = new EventSource(url, { withCredentials: false });
      evtRef.current = es;
      es.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg && msg.id) {
            setRows(prev => {
              const map = new Map(prev.map(it => [it.id, it] as const));
              map.set(msg.id, {
                id: msg.id,
                kb: msg.kb || '未知',
                status: msg.status || 'running',
                progress: typeof msg.progress === 'number' ? msg.progress : 0,
                rate: msg.rate || '—',
                startedAt: msg.startedAt || '-',
                finishedAt: msg.finishedAt || '-',
              });
              return Array.from(map.values()).sort((a,b)=>a.id > b.id ? -1 : 1);
            });
          }
        } catch {}
      };
      es.onerror = () => {
        es.close();
        timer = setInterval(()=>{
          setRows(prev => prev.map(r => r.status==='running' ? { ...r, progress: Math.min(1, r.progress + 0.05) } : r));
        }, 5000);
      };
    } catch {
      timer = setInterval(()=>{
        setRows(prev => prev.map(r => r.status==='running' ? { ...r, progress: Math.min(1, r.progress + 0.05) } : r));
      }, 5000);
    }

    return () => {
      evtRef.current?.close();
      evtRef.current = null;
      if (timer) clearInterval(timer);
    };
  }, [projectId]);

  const statusColor: Record<string,string> = { running:'text-amber-600', success:'text-emerald-600', failed:'text-rose-600' };

  return (
    <div className="w-full">
      <div className="text-xs text-slate-500 mb-2">{isZh ? '索引任务（关联项目）' : 'Index Jobs (by project)'}</div>
      <div className="grid grid-cols-12 text-xs font-medium text-slate-500 px-2 py-2 border-b">
        <div className="col-span-3">{isZh ? '任务ID' : 'Job ID'}</div>
        <div className="col-span-3">{isZh ? '目标知识库' : 'Target KB'}</div>
        <div className="col-span-2">{isZh ? '状态' : 'Status'}</div>
        <div className="col-span-2">{isZh ? '进度' : 'Progress'}</div>
        <div className="col-span-1">{isZh ? '速率' : 'Rate'}</div>
        <div className="col-span-1">{isZh ? '开始/结束' : 'Start/End'}</div>
      </div>
      <div className="divide-y">
        {rows.map(r => (
          <div key={r.id} className="grid grid-cols-12 items-center px-2 py-2 text-sm hover:bg-gray-50">
            <div className="col-span-3 font-mono text-slate-700">{r.id}</div>
            <div className="col-span-3 text-slate-800">{r.kb}</div>
            <div className={`col-span-2 ${statusColor[r.status]}`}>{r.status}</div>
            <div className="col-span-2"><div className="h-2 bg-gray-200 rounded-full overflow-hidden"><div className="h-2 bg-blue-500" style={{width: `${Math.round(r.progress*100)}%`}}/></div></div>
            <div className="col-span-1 text-slate-700">{r.rate}</div>
            <div className="col-span-1 text-slate-700">{r.startedAt} / {r.finishedAt}</div>
          </div>
        ))}
      </div>
    </div>
  );
}


