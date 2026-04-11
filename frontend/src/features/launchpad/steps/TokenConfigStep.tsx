import React from 'react';
import { Input } from '../../../components/ui/input';
import { Button } from '../../../components/ui/button';
import { useWizardStore } from '../store/wizardStore';

export const TokenConfigStep: React.FC = () => {
  const { draft, updateDraft, setCurrent } = useWizardStore();
  const t = draft.token;

  return (
    <div className="space-y-4">
      <div>
        <label className="text-sm text-gray-600">代币模式</label>
        <div className="text-sm">{t.mode === 'existing' ? '使用已有合约地址' : '使用模板部署'}</div>
      </div>
      <div>
        <label className="text-sm text-gray-600">合约地址</label>
        <Input value={t.address || ''} onChange={(e) => updateDraft({ token: { ...t, address: e.target.value } })} />
      </div>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div>
          <label className="text-sm text-gray-600">Symbol</label>
          <Input value={t.symbol || ''} onChange={(e) => updateDraft({ token: { ...t, symbol: e.target.value } })} />
        </div>
        <div>
          <label className="text-sm text-gray-600">Decimals</label>
          <Input type="number" value={t.decimals || 18} onChange={(e) => updateDraft({ token: { ...t, decimals: Number(e.target.value) } })} />
        </div>
        <div>
          <label className="text-sm text-gray-600">Total Supply</label>
          <Input value={t.totalSupply || ''} onChange={(e) => updateDraft({ token: { ...t, totalSupply: e.target.value } })} />
        </div>
      </div>
      <div className="flex gap-2 justify-end">
        <Button variant="outline" onClick={() => setCurrent('basic')}>上一步</Button>
        <Button variant="outline" onClick={() => setCurrent('round')}>下一步：轮次配置</Button>
      </div>
    </div>
  );
};


