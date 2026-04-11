import React from 'react';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { useWizardStore } from '../store/wizardStore';

export const PaymentSettlementStep: React.FC = () => {
  const { draft, updateDraft, setCurrent } = useWizardStore();
  const pay = draft.payment!;

  const updateNet = (idx: number, field: 'chainId' | 'token' | 'recvAddress', value: string) => {
    const networks = [...pay.networks];
    const n = { ...networks[idx] } as any;
    n[field] = field === 'chainId' ? Number(value) : value;
    networks[idx] = n;
    updateDraft({ payment: { ...pay, networks } });
  };

  const addNet = () => updateDraft({ payment: { ...pay, networks: [...pay.networks, { chainId: 42161, token: 'USDT', recvAddress: '' }] } });
  const removeNet = (i: number) => updateDraft({ payment: { ...pay, networks: pay.networks.filter((_, idx) => idx !== i) } });

  return (
    <div className="space-y-4">
      <div className="text-sm text-gray-600">配置支持的网络与支付资产，以及收款地址。</div>
      <div className="space-y-3">
        {pay.networks.map((n, idx) => (
          <div key={idx} className="grid grid-cols-1 md:grid-cols-3 gap-3 items-center">
            <div>
              <label className="text-sm text-gray-600">ChainId</label>
              <Input value={String(n.chainId)} onChange={(e) => updateNet(idx, 'chainId', e.target.value)} />
            </div>
            <div>
              <label className="text-sm text-gray-600">支付资产</label>
              <Input value={n.token} onChange={(e) => updateNet(idx, 'token', e.target.value)} placeholder="USDT/USDC/ETH..." />
            </div>
            <div className="flex items-end gap-2">
              <div className="flex-1">
                <label className="text-sm text-gray-600">收款地址</label>
                <Input value={n.recvAddress} onChange={(e) => updateNet(idx, 'recvAddress', e.target.value)} />
              </div>
              <Button variant="outline" onClick={() => removeNet(idx)}>删除</Button>
            </div>
          </div>
        ))}
      </div>
      <Button variant="outline" onClick={addNet}>新增网络</Button>

      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={() => setCurrent('whitelist')}>上一步</Button>
        <Button variant="outline" onClick={() => setCurrent('review')}>下一步：审核与发布</Button>
      </div>
    </div>
  );
};


