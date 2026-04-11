import React from 'react';
import type { InvestProject } from './api';
import { Card } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { TrendingUp, Users, Clock, Shield, Eye, ExternalLink, Heart } from 'lucide-react';

export const ProjectCard: React.FC<{ p: InvestProject; onPreview: (p: InvestProject) => void; onParticipate?: (p: InvestProject)=>void; isZh?: boolean }>= ({ p, onPreview, onParticipate, isZh = true }) => {
  const T = React.useMemo(() => {
    const zh = {
      kyc: 'KYC',
      noKyc: 'No KYC',
      people: '人',
      ended: '已结束',
      startCountdown: '开始倒计时 ',
      endCountdown: '结束倒计时 ',
      participate: '参与',
      favored: '已收藏',
      favorite: '收藏',
      view: '查看',
      project: '项目',
      chain: 'chain',
    };
    const en = {
      kyc: 'KYC',
      noKyc: 'No KYC',
      people: 'people',
      ended: 'Ended',
      startCountdown: 'Starts in ',
      endCountdown: 'Ends in ',
      participate: 'Participate',
      favored: 'Favored',
      favorite: 'Favorite',
      view: 'View',
      project: 'Project',
      chain: 'chain',
    };
    return isZh ? zh : en;
  }, [isZh]);

  const raised = p.raised || p.raisedAmount;
  const hardCap = p.hardCap || p.targetAmount;
  const percent = Math.min(100, Math.round((raised / Math.max(1, hardCap)) * 100));
  const [now, setNow] = React.useState(Date.now());
  React.useEffect(()=>{ const t = setInterval(()=>setNow(Date.now()), 1000); return ()=>clearInterval(t); },[]);
  const n = now;
  const start = new Date(p.startAt || p.startDate).getTime();
  const end = new Date(p.endAt || p.endDate).getTime();
  const remain = p.status==='upcoming' ? Math.max(0, start - n) : p.status==='in-progress' ? Math.max(0, end - n) : 0;
  const fmt = (ms:number) => {
    const s = Math.floor(ms/1000); const h=Math.floor(s/3600); const m=Math.floor((s%3600)/60); const ss=s%60;
    return `${h.toString().padStart(2,'0')}:${m.toString().padStart(2,'0')}:${ss.toString().padStart(2,'0')}`;
  };
  const [fav,setFav]=React.useState<boolean>(()=>{try{return localStorage.getItem('inv_fav_'+p.id)==='1';}catch{return false;}});
  const toggleFav=()=>{ const v=!fav; setFav(v); try{localStorage.setItem('inv_fav_'+p.id, v?'1':'0');}catch{} };
  return (
    <Card className="p-5 hover:shadow-xl border border-gray-200/80 transition-all duration-300 rounded-xl group hover:scale-[1.02]">
      <div className="flex items-start gap-4">
        <div className="h-12 w-12 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center text-sm font-bold shadow-lg group-hover:shadow-xl transition-shadow">
          {p.symbol.slice(0,3)}
        </div>
        <div className="flex-1 min-w-0">
          <div className="flex items-center justify-between mb-2">
            <div className="font-bold text-lg truncate text-gray-900">{p.name} · {p.symbol}</div>
            <span className={`text-xs px-3 py-1 rounded-full border font-medium ${
              p.status==='in-progress'?'text-green-700 bg-green-50 border-green-200':
              p.status==='upcoming'?'text-amber-700 bg-amber-50 border-amber-200':
              'text-slate-700 bg-slate-50 border-slate-200'
            }`}>
              {p.status}
            </span>
          </div>
          <div className="flex items-center gap-2 text-xs text-gray-500 mb-2">
            <span className="flex items-center gap-1">
              <TrendingUp className="w-3 h-3" />
              {p.saleType}
            </span>
            <span className="flex items-center gap-1">
              <Shield className="w-3 h-3" />
              {T.chain} {p.chainId}
            </span>
            <span>{p.paymentToken}</span>
          </div>
          {p.brief && (
            <div className="text-sm text-gray-600 mb-3 line-clamp-2" title={p.brief}>{p.brief}</div>
          )}
          <div className="mb-4">
            <div className="flex items-center justify-between mb-1">
              <span className="text-sm font-medium text-gray-700">进度</span>
              <span className="text-sm font-bold text-blue-600">{percent}%</span>
            </div>
            <div className="w-full bg-gray-200 h-2 rounded-full overflow-hidden">
              <div className="h-2 bg-gradient-to-r from-blue-500 to-blue-600 rounded-full transition-all duration-500" style={{width: `${percent}%`}}/>
            </div>
            <div className="text-xs text-gray-500 mt-1 flex justify-between">
              <span>{raised.toLocaleString()}</span>
              <span>{hardCap.toLocaleString()}</span>
            </div>
          </div>
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-3 text-xs text-gray-500">
              <span className="flex items-center gap-1">
                <Shield className="w-3 h-3" />
                {p.kycRequired? T.kyc : T.noKyc}
              </span>
              <span className="flex items-center gap-1">
                <Users className="w-3 h-3" />
                {p.participants} {T.people}
              </span>
              <span className="flex items-center gap-1">
                <Clock className="w-3 h-3" />
                {p.status==='ended'?T.ended:(p.status==='upcoming'?T.startCountdown:T.endCountdown)}{remain?fmt(remain):'00:00:00'}
              </span>
            </div>
          </div>
          <div className="flex items-center gap-2">
            {p.status==='in-progress' && (
              <Button size="sm" onClick={() => onParticipate ? onParticipate(p) : onPreview(p)} className="bg-green-600 hover:bg-green-700 text-white">
                <TrendingUp className="w-4 h-4 mr-1" />
                {T.participate}
              </Button>
            )}
            <Button variant={fav? 'default':'outline'} size="sm" onClick={toggleFav} className={fav ? 'bg-red-50 text-red-600 border-red-200 hover:bg-red-100' : ''}>
              <Heart className={`w-4 h-4 mr-1 ${fav ? 'fill-current' : ''}`} />
              {fav?T.favored:T.favorite}
            </Button>
            <Button size="sm" onClick={() => onPreview(p)} variant="outline">
              <Eye className="w-4 h-4 mr-1" />
              {T.view}
            </Button>
            <Button asChild size="sm" variant="outline">
              <a href={`/console/projects/${p.projectId || p.id}`} target="_blank" rel="noreferrer">
                <ExternalLink className="w-4 h-4 mr-1" />
                {T.project}
              </a>
            </Button>
          </div>
        </div>
      </div>
    </Card>
  );
};


