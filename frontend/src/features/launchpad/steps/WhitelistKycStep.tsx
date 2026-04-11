import React, { useMemo, useRef, useState } from 'react';
import { useWizardStore } from '../store/wizardStore';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';

function parseCsv(text: string): { address: string; quota?: string }[] {
  const lines = text.split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
  const result: { address: string; quota?: string }[] = [];
  for (const line of lines) {
    const [addr, quota] = line.split(/[;,\t,]/).map((s) => s.trim());
    if (!addr) continue;
    result.push({ address: addr, quota });
  }
  return result;
}

export const WhitelistKycStep: React.FC = () => {
  const { draft, updateDraft, setCurrent } = useWizardStore();
  const wl = draft.whitelist || { kycRequired: true, restrictedRegions: [], items: [] };
  const [text, setText] = useState('');
  const fileRef = useRef<HTMLInputElement>(null);

  const preview = useMemo(() => parseCsv(text), [text]);

  const importPreview = () => {
    updateDraft({ whitelist: { ...wl, items: preview } });
  };

  const onFile = async (f?: File | null) => {
    if (!f) return;
    const t = await f.text();
    setText(t);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        <label className="text-sm text-gray-600">是否需要 KYC</label>
        <input type="checkbox" checked={wl.kycRequired} onChange={(e) => updateDraft({ whitelist: { ...wl, kycRequired: e.target.checked } })} />
      </div>

      <div>
        <label className="text-sm text-gray-600">受限国家/地区（以逗号分隔）</label>
        <Input
          placeholder="US, KP, IR, SY, CU, ..."
          value={wl.restrictedRegions.join(', ')}
          onChange={(e) => updateDraft({ whitelist: { ...wl, restrictedRegions: e.target.value.split(',').map(s => s.trim()).filter(Boolean) } })}
        />
      </div>

      <div className="space-y-2">
        <div className="text-sm text-gray-600">白名单导入（CSV/文本：address[,quota]，支持粘贴或选择文件）</div>
        <textarea value={text} onChange={(e) => setText(e.target.value)} className="w-full h-32 border rounded-md p-2 text-sm" placeholder={`0xabc...,100\n0xdef...`}/>
        <div className="flex items-center gap-2">
          <input ref={fileRef} type="file" accept=".csv,.txt" className="hidden" onChange={(e) => onFile(e.target.files?.[0])} />
          <Button variant="outline" onClick={() => fileRef.current?.click()}>选择文件</Button>
          <Button onClick={importPreview} disabled={preview.length === 0}>导入到白名单</Button>
        </div>
      </div>

      <div className="text-sm text-gray-600">白名单共 {wl.items.length} 条（预览前 10 条）</div>
      <div className="border rounded-md overflow-hidden">
        <table className="w-full text-sm">
          <thead className="bg-gray-50">
            <tr>
              <th className="text-left px-3 py-2">#</th>
              <th className="text-left px-3 py-2">Address</th>
              <th className="text-left px-3 py-2">Quota</th>
            </tr>
          </thead>
          <tbody>
            {(wl.items.slice(0, 10)).map((it, idx) => (
              <tr key={idx} className="border-t">
                <td className="px-3 py-2">{idx + 1}</td>
                <td className="px-3 py-2 font-mono text-xs">{it.address}</td>
                <td className="px-3 py-2">{it.quota || '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={() => setCurrent('round')}>上一步</Button>
        <Button variant="outline" onClick={() => setCurrent('payment')}>下一步：支付与结算</Button>
      </div>
    </div>
  );
};


