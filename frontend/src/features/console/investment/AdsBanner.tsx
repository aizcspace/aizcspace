import React from 'react';
import { Button } from '../../../components/ui/button';

export type AdItem = {
  id: string;
  title: string;
  desc?: string;
  cta?: string;
  href?: string;
  bg?: string; // tailwind gradient classes
};

// 简易广告"插件"：从 window.__ads 或 props.items 读取，支持轮播与关闭
export const AdsBanner: React.FC<{
  items?: AdItem[];
  heightClass?: string; // e.g. 'h-40'
  isZh?: boolean; // 添加语言参数
}> = ({ items, heightClass = 'h-40', isZh = true }) => {
  const T = React.useMemo(() => {
    const zh = {
      officialActivity: '官方活动',
      defaultTitle: '限时手续费减免 · 新项目首发周',
      defaultDesc: '参与指定项目享手续费 50% off，并获空投抽奖资格。',
      defaultCta: '立即参与',
      learnMore: '了解更多',
    };
    const en = {
      officialActivity: 'Official Activity',
      defaultTitle: 'Limited-time Fee Reduction · New Project Launch Week',
      defaultDesc: 'Participate in designated projects to enjoy 50% off fees and qualify for airdrop lottery.',
      defaultCta: 'Participate Now',
      learnMore: 'Learn More',
    };
    return isZh ? zh : en;
  }, [isZh]);

  const external: AdItem[] = React.useMemo(() => {
    try { return (window as any).__ads?.investment ?? []; } catch { return []; }
  }, []);
  const data = (items && items.length ? items : external);
  const [index, setIndex] = React.useState(0);
  const [closed, setClosed] = React.useState<boolean>(()=>{
    try { return localStorage.getItem('inv_ad_closed')==='1'; } catch { return false; }
  });
  React.useEffect(()=>{
    if (!data || data.length<=1) return;
    const t = setInterval(()=> setIndex((i)=> (i+1)%data.length), 5000);
    return ()=> clearInterval(t);
  }, [data]);
  if (closed) return null as any;
  const ad = data && data.length ? data[index] : {
    id: 'default',
    title: T.defaultTitle,
    desc: T.defaultDesc,
    cta: T.defaultCta,
    href: '/console/investment?status=live',
    bg: 'from-indigo-500 via-blue-500 to-cyan-400'
  } as AdItem;
  return (
    <div className={`relative overflow-hidden rounded-2xl border border-blue-200 bg-gradient-to-r ${ad.bg||'from-indigo-500 via-blue-500 to-cyan-400'} text-white px-6 py-5 ${heightClass} shadow-lg hover:shadow-xl transition-shadow duration-300`}>
      <div className="flex h-full items-center justify-between gap-4">
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 bg-white/80 rounded-full"></div>
            <div className="text-sm font-medium opacity-90">{T.officialActivity}</div>
          </div>
          <div className="text-2xl font-bold leading-tight">{ad.title}</div>
          {ad.desc && <div className="text-sm opacity-90 max-w-md">{ad.desc}</div>}
        </div>
        <div className="flex items-center gap-3 shrink-0">
          {ad.href && (
            <Button asChild size="sm" className="bg-white text-blue-600 hover:bg-white/90 shadow-lg hover:shadow-xl transition-all duration-200 hover:scale-105">
              <a href={ad.href} rel="noreferrer">{ad.cta||T.learnMore}</a>
            </Button>
          )}
          <Button variant="ghost" size="icon" onClick={()=>{ setClosed(true); try{localStorage.setItem('inv_ad_closed','1');}catch{} }} className="text-white/90 hover:bg-white/10 hover:scale-110 transition-all duration-200">
            <span className="text-lg">✕</span>
          </Button>
        </div>
      </div>
      <div className="absolute -right-10 -top-10 h-40 w-40 rounded-full bg-white/20 blur-2xl animate-pulse" />
      <div className="absolute right-10 -bottom-10 h-32 w-32 rounded-full bg-white/20 blur-xl animate-pulse" />
      <div className="absolute -left-5 top-1/2 transform -translate-y-1/2 h-24 w-24 rounded-full bg-white/10 blur-xl" />
    </div>
  );
};

export default AdsBanner;


