import React from 'react';
import { useWizardStore } from '../store/wizardStore';
import { Button } from '../../../components/ui/button';
import { validateDraft, submitForReview, finalizeDraft, prepareOnchain } from '../api/launchpad';

export const ReviewPublishStep: React.FC<{ projectId?: string }>= ({ projectId = 'draft' }) => {
  const { draft, setCurrent } = useWizardStore();
  const [loading, setLoading] = React.useState(false);
  const [msg, setMsg] = React.useState<string>('');

  const onValidate = async () => {
    setLoading(true);
    const r = await validateDraft(projectId);
    setLoading(false);
    setMsg(r.ok ? '预校验通过' : '预校验失败');
  };

  const onSubmit = async () => {
    setLoading(true);
    const r = await submitForReview(projectId);
    setLoading(false);
    setMsg(r.ok ? `已提交审核，ticket: ${r.ticketId}` : '提交失败');
  };

  const onFinalize = async () => {
    setLoading(true);
    const r = await finalizeDraft(projectId, draft as any);
    setLoading(false);
    setMsg(r.ok ? '参数已冻结（示意）' : '冻结失败');
  };

  const onPrepare = async () => {
    setLoading(true);
    const r = await prepareOnchain(projectId, draft as any);
    setLoading(false);
    if (r.ok) {
      setMsg('已生成交易数据（示意），请按下方列表在钱包中签名执行');
      setTxs(r.txs);
    } else {
      setMsg('生成交易失败');
    }
  };

  const [txs, setTxs] = React.useState<{ to: string; data: string; value?: string; note?: string }[]>([]);

  return (
    <div className="space-y-4">
      <div className="text-sm text-gray-600">请核对以下摘要无误后提交审核。</div>
      <div className="border rounded-md">
        <table className="w-full text-sm">
          <tbody>
            <tr className="border-b"><td className="px-3 py-2 w-40 text-gray-500">项目</td><td className="px-3 py-2">{draft.basic.name} / {draft.basic.slug}</td></tr>
            <tr className="border-b"><td className="px-3 py-2 text-gray-500">代币</td><td className="px-3 py-2">{draft.token.symbol || '-'} / {draft.token.address || '-'}</td></tr>
            <tr className="border-b"><td className="px-3 py-2 text-gray-500">发行方式</td><td className="px-3 py-2">{draft.sale?.mode}</td></tr>
            <tr className="border-b"><td className="px-3 py-2 text-gray-500">白名单</td><td className="px-3 py-2">{draft.whitelist?.items.length || 0} 条；KYC：{draft.whitelist?.kycRequired ? '是' : '否'}</td></tr>
            <tr><td className="px-3 py-2 text-gray-500">支付</td><td className="px-3 py-2">{draft.payment?.networks.map(n => `${n.chainId}-${n.token}`).join(', ') || '-'}</td></tr>
          </tbody>
        </table>
      </div>
      {msg && <div className="text-sm text-blue-600">{msg}</div>}
      {txs.length > 0 && (
        <div className="border rounded-md">
          <table className="w-full text-xs">
            <thead className="bg-gray-50"><tr><th className="text-left px-3 py-2">Note</th><th className="text-left px-3 py-2">To</th><th className="text-left px-3 py-2">Value</th><th className="text-left px-3 py-2">Data</th></tr></thead>
            <tbody>
              {txs.map((t, i) => (
                <tr key={i} className="border-t">
                  <td className="px-3 py-2">{t.note || '-'}</td>
                  <td className="px-3 py-2 font-mono">{t.to}</td>
                  <td className="px-3 py-2 font-mono">{t.value || '0'}</td>
                  <td className="px-3 py-2 font-mono truncate">{t.data}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <div className="p-3 flex justify-end gap-2">
            <button
              className="text-xs px-2 py-1 border rounded"
              onClick={() => navigator.clipboard.writeText(JSON.stringify(txs, null, 2))}
            >复制 JSON</button>
          </div>
        </div>
      )}
      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={() => setCurrent('payment')}>上一步</Button>
        <Button variant="outline" onClick={onValidate} disabled={loading}>预校验</Button>
        <Button variant="outline" onClick={onFinalize} disabled={loading}>冻结参数</Button>
        <Button variant="outline" onClick={onPrepare} disabled={loading}>生成交易</Button>
        <Button onClick={onSubmit} disabled={loading}>提交审核</Button>
      </div>
    </div>
  );
};


