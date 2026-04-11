import React from 'react';
import { useWizardStore } from '../store/wizardStore';
import { Input } from '../../../components/ui/input';
import { Button } from '../../../components/ui/button';
import { inRange01, positive, validTimeWindow, isAddress } from '../utils/validation';

export const SaleParamsStep: React.FC = () => {
  const { draft, updateDraft, setCurrent } = useWizardStore();
  const sale = draft.sale!;

  const setSale = (p: Partial<typeof sale>) => updateDraft({ sale: { ...sale, ...p } as any });

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div>
          <label className="text-sm text-gray-600">发行方式</label>
          <select value={sale.mode} onChange={(e) => setSale({ mode: e.target.value as any })} className="h-9 w-full border rounded-md px-2 bg-white">
            <option value="auction">Gnosis Auction</option>
            <option value="lbp">Balancer LBP</option>
          </select>
        </div>
        <div>
          <label className="text-sm text-gray-600">开始时间(UTC)</label>
          <Input type="datetime-local" value={sale.startAt || ''} onChange={(e) => setSale({ startAt: e.target.value })} />
        </div>
        <div>
          <label className="text-sm text-gray-600">结束时间(UTC)</label>
          <Input type="datetime-local" value={sale.endAt || ''} onChange={(e) => setSale({ endAt: e.target.value })} />
        </div>
      </div>

      {sale.mode === 'auction' ? (
        <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
          <div>
            <label className="text-sm text-gray-600">起拍价</label>
            <Input value={sale.auction?.price || ''} onChange={(e) => setSale({ auction: { ...sale.auction, price: e.target.value } })} />
            {!positive(sale.auction?.price) && <div className="text-xs text-red-500 mt-1">请输入大于 0 的数字</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">最小申购</label>
            <Input value={sale.auction?.min || ''} onChange={(e) => setSale({ auction: { ...sale.auction, min: e.target.value } })} />
            {!positive(sale.auction?.min) && <div className="text-xs text-red-500 mt-1">请输入大于 0 的数字</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">最大申购</label>
            <Input value={sale.auction?.max || ''} onChange={(e) => setSale({ auction: { ...sale.auction, max: e.target.value } })} />
            {!positive(sale.auction?.max) && <div className="text-xs text-red-500 mt-1">请输入大于 0 的数字</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">硬顶</label>
            <Input value={sale.auction?.hardCap || ''} onChange={(e) => setSale({ auction: { ...sale.auction, hardCap: e.target.value } })} />
            {!positive(sale.auction?.hardCap) && <div className="text-xs text-red-500 mt-1">请输入大于 0 的数字</div>}
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-5 gap-3">
          <div>
            <label className="text-sm text-gray-600">TokenA</label>
            <Input value={sale.lbp?.tokenA || ''} onChange={(e) => setSale({ lbp: { ...sale.lbp, tokenA: e.target.value } })} />
            {!!sale.lbp?.tokenA && !isAddress(sale.lbp?.tokenA!) && <div className="text-xs text-red-500 mt-1">地址格式错误</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">TokenB</label>
            <Input value={sale.lbp?.tokenB || ''} onChange={(e) => setSale({ lbp: { ...sale.lbp, tokenB: e.target.value } })} />
            {!!sale.lbp?.tokenB && !isAddress(sale.lbp?.tokenB!) && <div className="text-xs text-red-500 mt-1">地址格式错误</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">起始权重(0~1)</label>
            <Input value={sale.lbp?.startWeight || ''} onChange={(e) => setSale({ lbp: { ...sale.lbp, startWeight: e.target.value } })} />
            {!inRange01(sale.lbp?.startWeight) && <div className="text-xs text-red-500 mt-1">范围 0~1</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">目标权重(0~1)</label>
            <Input value={sale.lbp?.endWeight || ''} onChange={(e) => setSale({ lbp: { ...sale.lbp, endWeight: e.target.value } })} />
            {!inRange01(sale.lbp?.endWeight) && <div className="text-xs text-red-500 mt-1">范围 0~1</div>}
          </div>
          <div>
            <label className="text-sm text-gray-600">起始价格</label>
            <Input value={sale.lbp?.startPrice || ''} onChange={(e) => setSale({ lbp: { ...sale.lbp, startPrice: e.target.value } })} />
            {!positive(sale.lbp?.startPrice) && <div className="text-xs text-red-500 mt-1">请输入大于 0 的数字</div>}
          </div>
        </div>
      )}

      {!validTimeWindow(sale.startAt, sale.endAt) && (
        <div className="text-xs text-red-500">开始时间需早于结束时间</div>
      )}

      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={() => setCurrent('token')}>上一步</Button>
        <Button variant="outline" onClick={() => setCurrent('whitelist')}>下一步：白名单/KYC</Button>
      </div>
    </div>
  );
};


