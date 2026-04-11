import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { getServerDetail, type McpServerDetail, createOrder, confirmOrder, rateServer } from '../adapters/mcpApi';

type Props = { projectId: string; serverId: string; onBack: () => void };

const ServerDetail: React.FC<Props> = ({ projectId, serverId, onBack }) => {
  const { isZh } = useLanguage();
  const [loading, setLoading] = React.useState(false);
  const [detail, setDetail] = React.useState<McpServerDetail | null>(null);
  const [tab, setTab] = React.useState<'overview'|'tools'|'docs'|'pricing'>('overview');
  const [selectedPlan, setSelectedPlan] = React.useState<string | null>(null);
  const [paying, setPaying] = React.useState(false);
  const [userRating, setUserRating] = React.useState<number | null>(null);

  React.useEffect(()=>{
    setLoading(true);
    getServerDetail(projectId, serverId).then(setDetail).finally(()=>setLoading(false));
  }, [projectId, serverId]);

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      <div className="flex items-center justify-end mb-4">
        <button className="text-sm text-gray-600 hover:text-gray-900" onClick={onBack}>{isZh ? '返回' : 'Back'}</button>
      </div>
      {loading && <div className="text-gray-500 text-sm">{isZh ? '加载中…' : 'Loading…'}</div>}
      {!loading && detail && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-md bg-gradient-to-br from-indigo-600 to-purple-600 text-white text-base font-semibold flex items-center justify-center">
                {detail.name.trim().charAt(0).toUpperCase()}
              </div>
              <div className="min-w-0">
                <div className="text-xl font-semibold mb-0.5 truncate" title={detail.name}>{detail.name}</div>
                <div className="text-xs text-gray-500 truncate" title={detail.provider}>{detail.provider}{detail.isOfficial ? ' · official' : ''} · ★ {detail.rating?.toFixed ? detail.rating.toFixed(1) : '4.5'}</div>
                <div className="mt-1 flex items-center gap-1">
                  {[1,2,3,4,5].map(s => (
                    <button
                      key={s}
                      aria-label={`rate ${s}`}
                      className={`text-sm ${ (userRating ?? 0) >= s ? 'text-amber-500' : 'text-gray-300'}`}
                      onClick={async()=>{
                        setUserRating(s);
                        try {
                          const r = await rateServer(projectId, serverId, s);
                          setDetail(d => d ? ({...d, rating: r.rating} as any) : d);
                        } catch {}
                      }}
                    >★</button>
                  ))}
                  <span className="text-[11px] text-gray-500 ml-1">{isZh ? '点击评分' : 'Rate this server'}</span>
                </div>
                <div className="flex items-center gap-1 mt-1">
                  {(detail.tags || []).slice(0, 4).map(tag => (
                    <span key={tag} className="px-2 py-0.5 rounded-full bg-gray-100 text-gray-600 text-[11px]">{tag}</span>
                  ))}
                  {detail.plans && detail.plans.length>0 && (
                    <span className="ml-2 px-2 py-0.5 rounded text-[11px] bg-amber-50 text-amber-700 border border-amber-200">{detail.plans[0].priceR2R===0 ? (isZh?'免费':'Free') : `R2R ${detail.plans.find(p=>p.name==='PayAsYouGo')?.priceR2R ?? detail.plans[0].priceR2R}${isZh?'/次调用':'/call'}`}</span>
                  )}
                </div>
              </div>
            </div>

            <div className="border-b border-gray-200">
              <div className="flex items-center gap-4 text-sm">
                {([
                  { key:'overview', label: isZh ? '概览' : 'Overview' },
                  { key:'tools', label: isZh ? '工具' : 'Tools' },
                  { key:'docs', label: isZh ? '文档' : 'Docs' },
                  { key:'pricing', label: isZh ? '价格' : 'Pricing' },
                ] as {key: typeof tab; label: string}[]).map(x => (
                  <button key={x.key} className={`h-9 px-3 -mb-px border-b-2 ${tab===x.key?'border-gray-900 text-gray-900':'border-transparent text-gray-500'}`} onClick={()=>setTab(x.key)}>
                    {x.label}
                  </button>
                ))}
              </div>
            </div>

            {tab==='overview' && (
              <div className="text-sm text-gray-700 space-y-3">
                <div>{detail.brief}</div>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs text-gray-600">
                  {detail.serverUrl && (
                    <div><span className="text-gray-500">URL：</span>{detail.serverUrl}</div>
                  )}
                  {detail.transport && (
                    <div><span className="text-gray-500">{isZh ? '传输' : 'Transport'}：</span>{detail.transport}</div>
                  )}
                  {detail.protocolVersion && (
                    <div><span className="text-gray-500">{isZh ? '协议版本' : 'Protocol'}：</span>{detail.protocolVersion}</div>
                  )}
                </div>
                <div className="text-xs text-gray-500">{isZh ? '更新时间' : 'Updated'}：{new Date(detail.updatedAt).toLocaleString()}</div>
              </div>
            )}
            {tab==='tools' && (
              <div className="text-sm text-gray-700 space-y-2">
                {detail.tools.map((t, i)=> (
                  <div key={i} className="border rounded p-2">
                    <div className="font-medium">{t.name}</div>
                    <div className="text-xs text-gray-600">{t.description}</div>
                  </div>
                ))}
              </div>
            )}
            {tab==='docs' && (
              <div className="text-sm text-gray-700 whitespace-pre-line">
                {detail.docs?.[0]?.markdown || (isZh ? '暂无文档' : 'No docs')}
              </div>
            )}
            {tab==='pricing' && (
              <div className="space-y-2">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                  {detail.plans?.map(p => (
                    <label key={p.id} className={`block border rounded p-2 cursor-pointer ${selectedPlan===p.id?'border-gray-900':'border-gray-200'}`}>
                      <input type="radio" name="plan" className="mr-2" checked={selectedPlan===p.id} onChange={()=>setSelectedPlan(p.id)} />
                      <span className="text-sm font-medium mr-2">{p.name}</span>
                      <span className="text-xs text-gray-600">R2R {p.priceR2R}{p.name==='Monthly'?'/month':''}</span>
                    </label>
                  ))}
                </div>
                <div className="flex items-center gap-2">
                  <button className="h-9 px-3 rounded-md bg-black text-white disabled:opacity-50" disabled={!selectedPlan || paying} onClick={async()=>{
                    if (!detail || !selectedPlan) return;
                    setPaying(true);
                    try {
                      const order = await createOrder({ projectId, serverId: detail.id, planId: selectedPlan });
                      // 简化：直接确认
                      await confirmOrder(order.orderId, '0x_demo');
                      alert(isZh ? '购买成功（占位）' : 'Purchased (mock)');
                    } finally {
                      setPaying(false);
                    }
                  }}>{isZh ? '购买（R2R）' : 'Buy (R2R)'}</button>
                  <button className="h-9 px-3 rounded-md border" onClick={()=>alert(isZh ? '试用 key 已生成（占位）' : 'Trial created (mock)')}>{isZh ? '获取试用 Key' : 'Get Trial Key'}</button>
                </div>
              </div>
            )}
          </div>
          <div className="lg:col-span-1 lg:sticky lg:bottom-2 self-end space-y-3">
            {/* 右侧快捷操作：选择套餐 + 立即购买/试用 */}
            <div className="border rounded-lg p-4 space-y-3">
              <div className="text-sm font-medium">{isZh ? '快速开始' : 'Quick Start'}</div>
              {detail.plans && detail.plans.length>0 && (
                <div>
                  <div className="text-xs text-gray-500 mb-1">{isZh ? '选择套餐' : 'Select plan'}</div>
                  <div className="space-y-2">
                    {detail.plans.slice(0,2).map(p => (
                      <label key={p.id} className={`block border rounded p-2 cursor-pointer ${selectedPlan===p.id?'border-gray-900':'border-gray-200'}`}>
                        <input type="radio" name="plan_side" className="mr-2" checked={selectedPlan===p.id} onChange={()=>setSelectedPlan(p.id)} />
                        <span className="text-sm font-medium mr-2">{p.name}</span>
                        <span className="text-xs text-gray-600">{p.priceR2R===0? (isZh?'免费':'Free') : `R2R ${p.priceR2R}`}</span>
                      </label>
                    ))}
                  </div>
                </div>
              )}
              <div className="flex items-center gap-2">
                <button className="h-9 px-3 rounded-md bg-black text-white disabled:opacity-50" disabled={!selectedPlan || paying} onClick={async()=>{
                  if (!detail || !selectedPlan) return;
                  setPaying(true);
                  try {
                    const order = await createOrder({ projectId, serverId: detail.id, planId: selectedPlan });
                    await confirmOrder(order.orderId, '0x_demo');
                    alert(isZh ? '购买成功（占位）' : 'Purchased (mock)');
                  } finally {
                    setPaying(false);
                  }
                }}>{isZh ? '购买（R2R）' : 'Buy (R2R)'}</button>
                <button className="h-9 px-3 rounded-md border" onClick={()=>alert(isZh ? '试用 Key 已生成（占位）' : 'Trial created (mock)')}>{isZh ? '获取试用 Key' : 'Get Trial Key'}</button>
              </div>
            </div>

            {/* 调用示例卡片已按需求移除 */}
          </div>
        </div>
      )}
    </div>
  );
};

export default ServerDetail;


