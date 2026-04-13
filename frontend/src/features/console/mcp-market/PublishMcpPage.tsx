import { z } from "zod";
import React from 'react';
import { useLanguage } from '../../../context/LanguageContext';
import { useNavigationAdapter } from '@/packages/core/platform';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

const PublishMcpPage: React.FC = () => {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();

  const [form, setForm] = React.useState({
    name: '',
    brief: '',
    category: 'dev',
    tags: '',
    pricing: 'free' as 'free'|'payg'|'monthly',
    price: '0.2',
    unit: 'call' as 'call'|'minute',
    trialDaily: '0',
    quotaQps: '0',
    quotaCalls: '0',
    serverUrl: '',
    protocolVersion: '2024-06-01',
    transport: 'http' as 'http'|'websocket'|'stdio',
    requiresAuth: true,
    credentialType: 'apiKey' as 'none'|'apiKey'|'bearer'|'basic',
    docsUrl: '',
    logoData: '',
    payoutAddress: '',
    revenueSharePct: '90',
    contactEmail: '',
    sla: '99.9%',
    tools: '',
    notes: '',
  });
  const [logoFileName, setLogoFileName] = React.useState<string>('');

  const formRef = React.useRef<HTMLFormElement>(null);

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const resp = await fetch(`${(import.meta as any).env?.VITE_API_BASE || ''}/api/v1/publish/mcp`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(form),
      });
      const json = await resp.json();
      alert((isZh ? '提交成功，申请单号：' : 'Submitted, listingId: ') + (json?.data?.listingId || 'demo'));
    } catch {
      alert(isZh ? '提交失败（占位）' : 'Submit failed (mock)');
    }
  };

  // 分区 refs + 隐藏锚点
  const secBasic = React.useRef<HTMLDivElement>(null);
  const secDocs = React.useRef<HTMLDivElement>(null);
  const secServer = React.useRef<HTMLDivElement>(null);
  const secPricing = React.useRef<HTMLDivElement>(null);
  const secQuota = React.useRef<HTMLDivElement>(null);
  const secSettlement = React.useRef<HTMLDivElement>(null);
  const secNotes = React.useRef<HTMLDivElement>(null);

  const sections = [
    { ref: secBasic, key: 'basic', zh: '基础信息', en: 'Basic' },
    { ref: secDocs, key: 'docs', zh: '文档与品牌', en: 'Docs' },
    { ref: secServer, key: 'server', zh: 'MCP 服务信息', en: 'Server' },
    { ref: secPricing, key: 'pricing', zh: '价格', en: 'Pricing' },
    { ref: secQuota, key: 'quota', zh: '配额与限流', en: 'Quota' },
    { ref: secSettlement, key: 'settlement', zh: '结算与联系', en: 'Settlement' },
    { ref: secNotes, key: 'notes', zh: '对接说明', en: 'Notes' },
  ];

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
      <div className="flex-1 overflow-y-auto pt-0 px-6 pb-6 space-y-4 hide-scrollbar">
        <div className="sticky top-0 z-10 -mx-6 px-6 py-2 bg-white/80 dark:bg-neutral-900/70 backdrop-blur border-b flex items-center justify-between">
          <div className="flex items-center gap-3">
            <button type="button" className="h-9 px-3 rounded-md border text-gray-700 hover:bg-gray-50" onClick={()=>navigation.back()}>
              {isZh ? '返回' : 'Back'}
            </button>
            <div className="text-lg font-semibold">{isZh ? '发布 MCP 服务器（上架申请）' : 'Publish MCP Server (Listing Request)'}</div>
          </div>
          <button className="h-9 px-4 rounded-md bg-black text-white" onClick={()=>formRef.current?.requestSubmit()}>{isZh ? '提交审核' : 'Submit'}</button>
        </div>

        <div className="flex gap-6">
          <form ref={formRef} onSubmit={onSubmit} className="flex-1 space-y-4">
            {/* 基础信息 */}
            <div ref={secBasic}>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '名称' : 'Name'}</label>
              <input className="w-full h-9 border rounded px-3" value={form.name} onChange={e=>setForm({...form, name:e.target.value})} required />
            </div>
            <div>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '简介' : 'Brief'}</label>
              <textarea className="w-full border rounded px-3 py-2" rows={3} value={form.brief} onChange={e=>setForm({...form, brief:e.target.value})} />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '分类' : 'Category'}</label>
                <select className="w-full h-9 border rounded px-2" value={form.category} onChange={e=>setForm({...form, category:e.target.value})}>
                  <option value="dev">{isZh ? '开发' : 'Dev'}</option>
                  <option value="productivity">{isZh ? '效率' : 'Productivity'}</option>
                  <option value="data">{isZh ? '数据' : 'Data'}</option>
                </select>
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '标签（逗号分隔）' : 'Tags (comma separated)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.tags} onChange={e=>setForm({...form, tags:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '文档地址（可选）' : 'Docs URL (optional)'}</label>
                <input className="w-full h-9 border rounded px-3" placeholder="https://docs.example.com" value={form.docsUrl} onChange={e=>setForm({...form, docsUrl:e.target.value})} />
              </div>
            </div>

            {/* 品牌/Logo */}
            <div ref={secDocs}>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '图标/Logo（正方形）' : 'Icon/Logo (square)'}</label>
              <div className="flex items-center gap-3">
                <input id="mcp-logo-file" className="sr-only" type="file" accept="image/*" onChange={(e)=>{
                  const f = e.target.files?.[0];
                  if (!f) return;
                  const reader = new FileReader();
                  reader.onload = () => setForm({...form, logoData: String(reader.result||'')});
                  reader.readAsDataURL(f);
                  setLogoFileName(f.name);
                }} />
                <label htmlFor="mcp-logo-file" className="h-9 px-3 inline-flex items-center rounded-md border cursor-pointer hover:bg-gray-50">
                  {isZh ? '选择文件' : 'Choose file'}
                </label>
                <span className="text-sm text-gray-600">{logoFileName || (isZh ? '未选择文件' : 'No file chosen')}</span>
              </div>
              {form.logoData && (<img src={form.logoData} alt="logo" className="mt-2 w-16 h-16 rounded" />)}
            </div>

            {/* MCP 服务 */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3" ref={secServer}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '服务器地址' : 'Server URL'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.serverUrl} onChange={e=>setForm({...form, serverUrl:e.target.value})} placeholder="https://..." />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '协议版本' : 'Protocol version'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.protocolVersion} onChange={e=>setForm({...form, protocolVersion:e.target.value})} placeholder="2024-06-01" />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '传输方式' : 'Transport'}</label>
                <select className="w-full h-9 border rounded px-2" value={form.transport} onChange={e=>setForm({...form, transport: e.target.value as any})}>
                  <option value="http">HTTP</option>
                  <option value="websocket">WebSocket</option>
                  <option value="stdio">STDIO</option>
                </select>
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '能力/工具（逗号分隔）' : 'Capabilities/Tools (comma separated)'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.tools} onChange={e=>setForm({...form, tools:e.target.value})} placeholder="search,fetch,write-file" />
              </div>
            </div>

            {/* 鉴权 */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '是否需要鉴权' : 'Requires auth'}</label>
                <select className="w-full h-9 border rounded px-2" value={String(form.requiresAuth)} onChange={e=>setForm({...form, requiresAuth: e.target.value === 'true'})}>
                  <option value="true">{isZh ? '是' : 'Yes'}</option>
                  <option value="false">{isZh ? '否' : 'No'}</option>
                </select>
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '凭证类型' : 'Credential type'}</label>
                <select className="w-full h-9 border rounded px-2" value={form.credentialType} onChange={e=>setForm({...form, credentialType: e.target.value as any})}>
                  <option value="none">{isZh ? '无需' : 'None'}</option>
                  <option value="apiKey">API Key</option>
                  <option value="bearer">Bearer</option>
                  <option value="basic">Basic</option>
                </select>
              </div>
            </div>

            {/* 定价 */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3" ref={secPricing}>
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '价格' : 'Pricing'}</label>
                <div className="flex items-center gap-2">
                  <select className="h-9 border rounded px-2" value={form.pricing} onChange={e=>setForm({...form, pricing: e.target.value as any})}>
                    <option value="free">{isZh ? '免费' : 'Free'}</option>
                    <option value="payg">Pay-as-you-go</option>
                    <option value="monthly">{isZh ? '包月' : 'Monthly'}</option>
                  </select>
                  {form.pricing!=='free' && (
                    <>
                      <input className="h-9 border rounded px-2 w-28" value={form.price} onChange={e=>setForm({...form, price:e.target.value})} />
                      <select className="h-9 border rounded px-2" value={form.unit} onChange={e=>setForm({...form, unit: e.target.value as any})}>
                        <option value="call">{isZh ? '每次调用' : 'per call'}</option>
                        <option value="minute">{isZh ? '每分钟' : 'per minute'}</option>
                      </select>
                    </>
                  )}
                </div>
              </div>
            </div>

            {/* 配额与限流 */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3" ref={secQuota}>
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

            {/* 结算 */}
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
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              <div>
                <label className="block text-sm text-gray-600 mb-1">{isZh ? '联系人邮箱' : 'Contact email'}</label>
                <input className="w-full h-9 border rounded px-3" value={form.contactEmail} onChange={e=>setForm({...form, contactEmail:e.target.value})} />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">SLA</label>
                <input className="w-full h-9 border rounded px-3" value={form.sla} onChange={e=>setForm({...form, sla:e.target.value})} />
              </div>
            </div>

            {/* 备注/对接说明 */}
            <div ref={secNotes}>
              <label className="block text-sm text-gray-600 mb-1">{isZh ? '对接说明（示例/备注）' : 'Integration notes (examples/remarks)'}</label>
              <textarea className="w-full border rounded px-3 py-2" rows={6} placeholder={isZh ? '可填写工具声明、鉴权位置、调用示例等' : 'Declare tools, auth placement, sample calls, etc.'} value={form.notes} onChange={e=>setForm({...form, notes:e.target.value})} />
            </div>

            <div className="pt-2">
              <button className="h-9 px-4 rounded-md bg-black text-white" type="submit">{isZh ? '提交审核' : 'Submit for Review'}</button>
            </div>
          </form>

          {/* 右侧隐藏锚点导航（保留以便后续需要） */}
          <div className="hidden">
            {sections.map(s => (
              <button key={s.key} className="text-xs" onClick={()=>s.ref.current?.scrollIntoView({ behavior:'smooth', block:'start' })}>
                {isZh ? s.zh : s.en}
              </button>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
};

export default PublishMcpPage;


