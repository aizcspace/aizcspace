import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { type ApiProductDetail, getProductDetail, type ApiPlan, rateProduct } from '../adapters/marketApi';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import rehypeHighlight from 'rehype-highlight';
import WalletPayDialog from '../components/WalletPayDialog';
import { createTrial } from '../adapters/marketApi';

type Props = { projectId: string; productId: string; onBack: () => void };

const ProductDetail: React.FC<Props> = ({ projectId, productId, onBack }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [detail, setDetail] = React.useState<ApiProductDetail | null>(null);
  const [selectedPlan, setSelectedPlan] = React.useState<ApiPlan | null>(null);
  const [tab, setTab] = React.useState<'overview'|'pricing'|'docs'|'sla'|'changelog'>('overview');
  const [payOpen, setPayOpen] = React.useState(false);
  const [trialInfo, setTrialInfo] = React.useState<{ apiKey: string; expiredAt: string } | null>(null);
  const [userRating, setUserRating] = React.useState<number | null>(null);
  const [sampleTab, setSampleTab] = React.useState<'curl'|'js'|'py'>('curl');

  React.useEffect(() => {
    setLoading(true);
    getProductDetail(projectId, productId).then(setDetail).finally(()=>setLoading(false));
  }, [projectId, productId]);

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-4">
      <div className="flex items-center justify-end mb-4">
        <button className="text-sm text-gray-600 hover:text-gray-900" onClick={onBack}>{t('detail.back')}</button>
      </div>
      {loading && <div className="text-gray-500 text-sm">{isZh ? '加载中…' : 'Loading…'}</div>}
      {!loading && detail && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-md bg-gradient-to-br from-blue-600 to-purple-600 text-white text-base font-semibold flex items-center justify-center">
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
                          const r = await rateProduct(String(detail.id), s);
                          setDetail(d => d ? ({...d, rating: r.rating} as any) : d);
                        } catch {}
                      }}
                    >★</button>
                  ))}
                  <span className="text-[11px] text-gray-500 ml-1">{isZh ? '点击评分' : 'Rate this API'}</span>
                </div>
                <div className="flex items-center gap-1 mt-1">
                  {(detail.tags || []).slice(0, 4).map(tag => (
                    <span key={tag} className="px-2 py-0.5 rounded-full bg-gray-100 text-gray-600 text-[11px]">{tag}</span>
                  ))}
                </div>
              </div>
            </div>

            <div className="border-b border-gray-200">
              <div className="flex items-center gap-4 text-sm">
                {([ 
                  { key:'overview', label: t('detail.tabs.overview') },
                  { key:'pricing', label: t('detail.tabs.pricing') },
                  { key:'docs', label: t('detail.tabs.docs') },
                  { key:'sla', label: t('detail.tabs.sla') },
                  { key:'changelog', label: t('detail.tabs.changelog') },
                ] as {key: typeof tab; label:string}[]).map(x => (
                  <button key={x.key} className={`h-9 px-3 -mb-px border-b-2 ${tab===x.key?'border-gray-900 text-gray-900':'border-transparent text-gray-500'}`} onClick={()=>setTab(x.key)}>
                    {x.label}
                  </button>
                ))}
              </div>
            </div>

            {tab==='overview' && (
              <div className="space-y-4">
                <div className="prose max-w-none text-sm text-gray-800 whitespace-pre-line">
                  {detail.description}
                </div>
                {/* 快速开始代码示例 */}
                <div className="border rounded-lg p-3">
                  <div className="flex items-center justify-between mb-2">
                    <div className="text-sm font-medium">{isZh ? '快速开始' : 'Quick Start'}</div>
                    <div className="flex items-center gap-1 text-xs">
                      {(['curl','js','py'] as const).map(k => (
                        <button key={k} className={`h-7 px-2 rounded border ${sampleTab===k?'bg-gray-900 text-white':'bg-white text-gray-700'}`} onClick={()=>setSampleTab(k)}>{k.toUpperCase()}</button>
                      ))}
                    </div>
                  </div>
                  <pre className="text-xs bg-gray-50 rounded p-2 overflow-x-auto"><code>{
                    sampleTab==='curl'
                      ? `curl -X POST https://api.example.com/v1/embeddings \\\n+  -H 'Authorization: Bearer YOUR_API_KEY' \\\n+  -H 'Content-Type: application/json' \\\n+  -d '{"input":"hello"}'`
                      : sampleTab==='js'
                      ? `await fetch('https://api.example.com/v1/embeddings', {\n  method: 'POST',\n  headers: { Authorization: 'Bearer YOUR_API_KEY', 'Content-Type': 'application/json' },\n  body: JSON.stringify({ input: 'hello' })\n});`
                      : `import requests\n\nresp = requests.post('https://api.example.com/v1/embeddings',\n  headers={'Authorization':'Bearer YOUR_API_KEY'},\n  json={'input':'hello'})\nprint(resp.json())`
                  }</code></pre>
                </div>
              </div>
            )}

            {tab==='pricing' && (
              <div className="space-y-2">
                <div className="text-sm text-gray-600">{t('pricing.tip')}</div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                  {detail.plans.map(p => (
                    <div key={p.id} className="border rounded p-3">
                      <div className="text-sm font-medium mb-1">{p.name}</div>
                      <div className="text-xs text-gray-600 mb-2">{p.currency} {p.priceR2R}{p.period?`/${p.period}`:''}</div>
                      {p.quota && (
                        <div className="text-xs text-gray-600">{t('pricing.quota')}: {Object.entries(p.quota).map(([k,v])=>`${k}:${v}`).join(', ')}</div>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            )}

            {tab==='docs' && (
              <div className="prose max-w-none">
                {detail.docs && detail.docs.length>0 ? (
                  <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={[rehypeHighlight]}>
                    {detail.docs[0].markdown}
                  </ReactMarkdown>
                ) : (
                  <div className="text-sm text-gray-600">{t('docs.empty')}</div>
                )}
              </div>
            )}

            {tab==='sla' && (
              <div className="text-sm text-gray-700 space-y-1">
                <div>{isZh ? '可用性' : 'Availability'}: {detail.sla.availability}</div>
                {detail.sla.compensation && <div>{isZh ? '赔付' : 'Compensation'}: {detail.sla.compensation}</div>}
                <div>{isZh ? '限制' : 'Limits'}: {detail.sla.limits.join(', ')}</div>
              </div>
            )}

            {tab==='changelog' && (
              <div className="text-sm text-gray-700 space-y-2">
                {detail.changelog.map((c, i)=> (
                  <div key={i} className="border rounded p-2">
                    <div className="font-medium">{c.version} · {new Date(c.date).toLocaleDateString()}</div>
                    <ul className="list-disc pl-5 text-gray-600">
                      {c.notes.map((n, j)=> <li key={j}>{n}</li>)}
                    </ul>
                  </div>
                ))}
              </div>
            )}
          </div>
          <div className="lg:col-span-1 lg:sticky lg:bottom-2 self-end">
            <div className="border rounded-lg p-4 space-y-3">
              <div className="text-sm font-medium">{t('detail.choosePlan')}</div>
              <div className="space-y-2">
                {detail.plans.map(p => (
                  <label key={p.id} className={`block border rounded p-2 cursor-pointer ${selectedPlan?.id===p.id?'border-gray-900':'border-gray-200'}`}>
                    <input type="radio" name="plan" className="mr-2" checked={selectedPlan?.id===p.id} onChange={()=>setSelectedPlan(p)} />
                    <span className="text-sm font-medium mr-2">{p.name}</span>
                    <span className="text-xs text-gray-600">{p.currency} {p.priceR2R}{p.period?`/${p.period}`:''}</span>
                  </label>
                ))}
              </div>
              <button
                className="w-full h-9 rounded-md bg-black text-white text-sm disabled:opacity-50"
                disabled={!selectedPlan || !projectId}
                onClick={()=> setPayOpen(true)}
              >
                {t('detail.buy')}
              </button>
              <button
                className="w-full h-9 rounded-md border text-sm"
                onClick={async()=>{
                  const r = await createTrial(projectId, detail.id);
                  setTrialInfo({ apiKey: r.apiKey, expiredAt: r.expiredAt });
                }}
              >
                {t('detail.getTrial')}
              </button>
              {trialInfo && (
                <div className="text-xs text-gray-600">
                  <div>{t('detail.trialOnce')}</div>
                  <div className="font-mono select-all break-all">{trialInfo.apiKey}</div>
                  <div>{t('detail.expiredAt')}: {new Date(trialInfo.expiredAt).toLocaleString()}</div>
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {detail && selectedPlan && (
        <WalletPayDialog
          open={payOpen}
          onClose={()=>setPayOpen(false)}
          projectId={projectId}
          productId={detail.id}
          planId={selectedPlan.id}
          onPaid={()=>{
            setPayOpen(false);
            onBack();
          }}
        />
      )}
    </div>
  );
};

export default ProductDetail;


