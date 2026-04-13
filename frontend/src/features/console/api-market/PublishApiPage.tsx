import { z } from "zod";
import React from 'react';
import { useLanguage } from '../../../context/LanguageContext';
import { useNavigationAdapter } from '@/packages/core/platform';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

const PublishApiPage: React.FC = () => {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [form, setForm] = React.useState({
    name: '',
    brief: '',
    category: 'ocr',
    tags: '',
    pricing: 'free' as 'free'|'payg'|'monthly',
    price: '0.2',
    unit: '1kTokens' as 'call'|'1kTokens',
    trialDaily: '0',
    quotaQps: '0',
    quotaCalls: '0',
    openapiUrl: '',
    baseUrl: '',
    authType: 'apiKey' as 'apiKey'|'bearer'|'basic'|'openai',
    payoutAddress: '',
    revenueSharePct: '90',
    contactEmail: '',
    sla: '99.9%',
    docsUrl: '',
    logoData: '', // base64 data url
    docsNotes: ''
  });
  const [logoFileName, setLogoFileName] = React.useState<string>('');
  const [isLoading, setIsLoading] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);
  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const resp = await fetch(`${(import.meta as any).env?.VITE_API_BASE || ''}/api/v1/publish/api`, { method:'POST', headers:{'content-type':'application/json'}, body: JSON.stringify(form)});
      const json = await resp.json();
      alert((isZh? '提交成功，申请单号：' : 'Submitted, listingId: ') + (json?.data?.listingId || 'demo'));
    } catch {
      alert(isZh ? '提交失败（占位）' : 'Submit failed (mock)');
    }
  };
  const formRef = React.useRef<HTMLFormElement>(null);
  const secBasic = React.useRef<HTMLDivElement>(null);
  const secDocs = React.useRef<HTMLDivElement>(null);
  const secPricing = React.useRef<HTMLDivElement>(null);
  const secIntegration = React.useRef<HTMLDivElement>(null);
  const secSettlement = React.useRef<HTMLDivElement>(null);
  const secNotes = React.useRef<HTMLDivElement>(null);
  const sections = [
    { ref: secBasic, key: 'basic', zh: '基础信息', en: 'Basic' },
    { ref: secDocs, key: 'docs', zh: '文档与品牌', en: 'Docs' },
    { ref: secPricing, key: 'pricing', zh: '价格与配额', en: 'Pricing' },
    { ref: secIntegration, key: 'integration', zh: '接入信息', en: 'Integration' },
    { ref: secSettlement, key: 'settlement', zh: '结算与联系', en: 'Settlement' },
    { ref: secNotes, key: 'notes', zh: '对接说明', en: 'Notes' },
  ];

  const scrollPrev = () => {
    const list = sections.map(s => ({ el: s.ref.current, top: s.ref.current?.getBoundingClientRect().top || 0 }));
    const negatives = list.filter(x => x.top < 0);
    const target = negatives.length ? negatives[negatives.length-1].el : null;
    (target || list[0].el)?.scrollIntoView({ behavior:'smooth', block:'start' });
  };
  const scrollNext = () => {
    const list = sections.map(s => ({ el: s.ref.current, top: s.ref.current?.getBoundingClientRect().top || 0 }));
    const positives = list.filter(x => x.top > 8);
    const target = positives.length ? positives[0].el : null;
    (target || list[list.length-1].el)?.scrollIntoView({ behavior:'smooth', block:'start' });
  };
  if (isLoading) return <PageSkeleton />;

  if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="p-0 h-full flex flex-col">
      {/* 可滚动容器包一层，避免外层布局限制 */}
      <div className="flex-1 overflow-y-auto pt-0 px-6 pb-6 space-y-4 hide-scrollbar">
        <div className="sticky top-0 z-10 -mx-6 px-6 py-2 bg-white/80 dark:bg-neutral-900/70 backdrop-blur border-b flex items-center justify-between">
          <div className="flex items-center gap-3">
            <button type="button" className="h-9 px-3 rounded-md border text-gray-700 hover:bg-gray-50" onClick={()=>navigation.back()}>
              {isZh ? '返回' : 'Back'}
            </button>
            <div className="text-lg font-semibold">{isZh ? '发布 API（上架申请）' : 'Publish API (Listing Request)'}</div>
          </div>
          <button className="h-9 px-4 rounded-md bg-black text-white" onClick={()=>formRef.current?.requestSubmit()}>{isZh ? '提交审核' : 'Submit'}</button>
        </div>
        <div className="flex gap-6">
          <form ref={formRef} onSubmit={onSubmit} className="flex-1 space-y-4">
            <div ref={secBasic}>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '名称' : 'Name'}</label>
              <input className="w-full h-9 border rounded px-3" value={form.name} onChange={e=>setForm({...form, name:e.target.value})} required />
            </div>
            {/* 对接说明（右侧也可使用，此处先追加一个备注输入区域） */}
            <div ref={secDocs}>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '对接说明（示例/备注）' : 'Integration notes (examples/remarks)'}</label>
              <textarea className="w-full border rounded px-3 py-2" rows={6} placeholder={isZh ? '可填写示例请求/headers/签名步骤等' : 'Add sample requests, headers, signing steps, etc.'} value={form.docsNotes} onChange={e=>setForm({...form, docsNotes:e.target.value})} />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3" ref={secDocs}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '图标/Logo（正方形）' : 'Icon/Logo (square)'}</label>
                <div className="flex items-center gap-3">
                  <input id="api-logo-file" className="sr-only" type="file" accept="image/*" onChange={(e)=>{
                    const f = e.target.files?.[0];
                    if (!f) return;
                    const reader = new FileReader();
                    reader.onload = () => setForm({...form, logoData: String(reader.result||'')});
                    reader.readAsDataURL(f);
                    setLogoFileName(f.name);
                  }} />
                  <label htmlFor="api-logo-file" className="h-9 px-3 inline-flex items-center rounded-md border cursor-pointer hover:bg-gray-50">
                    {isZh ? '选择文件' : 'Choose file'}
                  </label>
                  <span className="text-sm text-gray-600">{logoFileName || (isZh ? '未选择文件' : 'No file chosen')}</span>
                </div>
                {form.logoData && (
                  <img src={form.logoData} alt="logo" className="mt-2 w-16 h-16 rounded" />
                )}
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '文档地址（可选）' : 'Docs URL (optional)'}</label>
                <input className="w-full h-9 border rounded px-3" placeholder="https://docs.example.com" value={form.docsUrl} onChange={e=>setForm({...form, docsUrl:e.target.value})} />
              </div>
            </div>
            <div>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '简介' : 'Brief'}</label>
              <textarea className="w-full border rounded px-3 py-2" rows={3} value={form.brief} onChange={e=>setForm({...form, brief:e.target.value})} />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3" ref={secPricing}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '分类' : 'Category'}</label>
                <select className="w-full h-9 border rounded px-2" value={form.category} onChange={e=>setForm({...form, category:e.target.value})}>
                  <option value="ocr">OCR</option>
                  <option value="speech">{isZh ? '语音' : 'Speech'}</option>
                  <option value="vector">{isZh ? '向量' : 'Vector'}</option>
                </select>
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '标签（逗号分隔）' : 'Tags (comma separated)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.tags} onChange={e=>setForm({...form, tags:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '价格' : 'Pricing'}</label>
                <div className="flex items-center gap-2">
                  <select className="h-9 border rounded px-2" value={form.pricing} onChange={e=>setForm({...form, pricing:e.target.value as any})}>
                    <option value="free">{isZh ? '免费' : 'Free'}</option>
                    <option value="payg">Pay-as-you-go</option>
                    <option value="monthly">{isZh ? '包月' : 'Monthly'}</option>
                  </select>
                  {form.pricing!=='free' && (
                    <>
                      <input className="h-9 border rounded px-2 w-28" value={form.price} onChange={e=>setForm({...form, price:e.target.value})} />
                      <select className="h-9 border rounded px-2" value={form.unit} onChange={e=>setForm({...form, unit: e.target.value as any})}>
                        <option value="call">{isZh ? '每次调用' : 'per call'}</option>
                        <option value="1kTokens">{isZh ? '每 1k tokens' : 'per 1k tokens'}</option>
                      </select>
                    </>
                  )}
                </div>
              </div>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3" ref={secPricing}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '试用每日调用数' : 'Trial daily calls'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.trialDaily} onChange={e=>setForm({...form, trialDaily:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '限流(QPS)' : 'Rate limit (QPS)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.quotaQps} onChange={e=>setForm({...form, quotaQps:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '月度配额(调用数)' : 'Monthly quota (calls)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.quotaCalls} onChange={e=>setForm({...form, quotaCalls:e.target.value})} />
              </div>
            </div>
            <div ref={secDocs}>
              <label className="block text-sm text-gray-600 mb-1">OpenAPI URL</label>
              <input className="w-full h-9 border rounded px-3" value={form.openapiUrl} onChange={e=>setForm({...form, openapiUrl:e.target.value})} placeholder="https://.../openapi.yaml" />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3" ref={secIntegration}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '基础地址' : 'Base URL'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.baseUrl} onChange={e=>setForm({...form, baseUrl:e.target.value})} placeholder="https://api.example.com" />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '鉴权方式' : 'Auth type'}</label>
                <select className="w-full h-9 border rounded px-2" value={form.authType} onChange={e=>setForm({...form, authType:e.target.value as any})}>
                  <option value="apiKey">API Key</option>
                  <option value="bearer">Bearer</option>
                  <option value="basic">Basic</option>
                  <option value="openai">OpenAI-Compat</option>
                </select>
              </div>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3" ref={secSettlement}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '收款地址（R2R）' : 'Payout address (R2R)'}*</label>
                <input className="w-full h-9 border rounded px-3" required value={form.payoutAddress} onChange={e=>setForm({...form, payoutAddress:e.target.value})} placeholder="0x..." />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '分成比例(%)' : 'Revenue share (%)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.revenueSharePct} onChange={e=>setForm({...form, revenueSharePct:e.target.value})} />
              </div>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3" ref={secSettlement}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '联系人邮箱' : 'Contact email'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.contactEmail} onChange={e=>setForm({...form, contactEmail:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">SLA</label>
                <input className="w-full h-9 border rounded px-3" value={form.sla} onChange={e=>setForm({...form, sla:e.target.value})} />
              </div>
            </div>
            <div className="pt-2" ref={secNotes}>
              <button className="h-9 px-4 rounded-md bg-black text-white" type="submit">{isZh ? '提交审核' : 'Submit for Review'}</button>
            </div>
          </form>
          {/* 右侧锚点导航（隐藏，但保留存在以便触发滚动） */}
          <div className="hidden">
            {sections.map(s => (
              <button key={s.key} className="text-xs text-gray-600 hover:text-gray-900 py-1" onClick={()=>s.ref.current?.scrollIntoView({ behavior:'smooth', block:'start' })}>
                {isZh ? s.zh : s.en}
              </button>
            ))}
            <div className="mt-2 flex gap-2">
              <button className="text-xs underline" onClick={scrollPrev}>{isZh ? '上一节' : 'Prev'}</button>
              <button className="text-xs underline" onClick={scrollNext}>{isZh ? '下一节' : 'Next'}</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default PublishApiPage;


