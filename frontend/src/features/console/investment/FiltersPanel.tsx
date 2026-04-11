import React from 'react';

export const FiltersPanel: React.FC<{
  status: string; saleType: string; kyc: string; chainId: string; paymentToken: string;
  onStatus: (v:string)=>void; onSaleType:(v:string)=>void; onKyc:(v:string)=>void; onChain:(v:string)=>void; onToken:(v:string)=>void;
  startFrom?: string; startTo?: string; endFrom?: string; endTo?: string;
  onStartFrom?: (v:string)=>void; onStartTo?: (v:string)=>void; onEndFrom?: (v:string)=>void; onEndTo?: (v:string)=>void;
  minRaise?: number; maxRaise?: number; onMinRaise?: (v:number)=>void; onMaxRaise?: (v:number)=>void;
  minProgress?: number; maxProgress?: number; onMinProgress?: (v:number)=>void; onMaxProgress?: (v:number)=>void;
  isZh?: boolean;
}> = ({ status, saleType, kyc, chainId, paymentToken, onStatus, onSaleType, onKyc, onChain, onToken, startFrom, startTo, endFrom, endTo, onStartFrom, onStartTo, onEndFrom, onEndTo, minRaise, maxRaise, onMinRaise, onMaxRaise, minProgress, maxProgress, onMinProgress, onMaxProgress, isZh = true }) => {
  const T = React.useMemo(()=>{
    const zh = {
      status: '状态', all: '全部', live: '进行中', upcoming: '即将开始', ended: '已结束',
      saleType: '发行方式',
      kyc: 'KYC', need: '需要', noKyc: '免 KYC',
      chain: '链',
      payToken: '支付资产',
      startRange: '开始时间区间', endRange: '结束时间区间', to: '至',
      raiseRange: '募集金额区间（单位）', min: '最小', max: '最大',
      progressRange: '进度区间（%）'
    };
    const en = {
      status: 'Status', all: 'All', live: 'Live', upcoming: 'Upcoming', ended: 'Ended',
      saleType: 'Sale Type',
      kyc: 'KYC', need: 'Required', noKyc: 'No KYC',
      chain: 'Chain',
      payToken: 'Payment Token',
      startRange: 'Start Time Range', endRange: 'End Time Range', to: 'to',
      raiseRange: 'Raise Amount Range (unit)', min: 'Min', max: 'Max',
      progressRange: 'Progress Range (%)'
    };
    return isZh ? zh : en;
  }, [isZh]);
  return (
    <div className="space-y-3">
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.status}</div>
        <select value={status} onChange={(e)=>onStatus(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full">
          <option value="all">{T.all}</option>
          <option value="live">{T.live}</option>
          <option value="upcoming">{T.upcoming}</option>
          <option value="ended">{T.ended}</option>
        </select>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.saleType}</div>
        <select value={saleType} onChange={(e)=>onSaleType(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full">
          <option value="all">{T.all}</option>
          <option value="auction">Auction</option>
          <option value="lbp">LBP</option>
        </select>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.kyc}</div>
        <select value={kyc} onChange={(e)=>onKyc(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full">
          <option value="all">{T.all}</option>
          <option value="yes">{T.need}</option>
          <option value="no">{T.noKyc}</option>
        </select>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.chain}</div>
        <select value={chainId} onChange={(e)=>onChain(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full">
          <option value="all">{T.all}</option>
          <option value="42161">Arbitrum</option>
          <option value="10">Optimism</option>
          <option value="137">Polygon</option>
        </select>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.payToken}</div>
        <select value={paymentToken} onChange={(e)=>onToken(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full">
          <option value="all">{T.all}</option>
          <option value="USDT">USDT</option>
          <option value="USDC">USDC</option>
          <option value="ETH">ETH</option>
        </select>
      </div>
      <div className="pt-2 border-t" />
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.startRange}</div>
        <div className="flex items-center gap-2">
          <input type="datetime-local" value={startFrom||''} onChange={(e)=>onStartFrom&&onStartFrom(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full"/>
          <span className="text-xs text-gray-500">{T.to}</span>
          <input type="datetime-local" value={startTo||''} onChange={(e)=>onStartTo&&onStartTo(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full"/>
        </div>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.endRange}</div>
        <div className="flex items-center gap-2">
          <input type="datetime-local" value={endFrom||''} onChange={(e)=>onEndFrom&&onEndFrom(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full"/>
          <span className="text-xs text-gray-500">{T.to}</span>
          <input type="datetime-local" value={endTo||''} onChange={(e)=>onEndTo&&onEndTo(e.target.value)} className="h-9 border rounded-md px-2 bg-white w-full"/>
        </div>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.raiseRange}</div>
        <div className="flex items-center gap-2">
          <input type="number" placeholder={T.min} value={minRaise??''} onChange={(e)=>onMinRaise&&onMinRaise(Number(e.target.value))} className="h-9 border rounded-md px-2 bg-white w-full"/>
          <span className="text-xs text-gray-500">{T.to}</span>
          <input type="number" placeholder={T.max} value={maxRaise??''} onChange={(e)=>onMaxRaise&&onMaxRaise(Number(e.target.value))} className="h-9 border rounded-md px-2 bg-white w-full"/>
        </div>
      </div>
      <div>
        <div className="text-xs text-gray-500 mb-1">{T.progressRange}</div>
        <div className="flex items-center gap-2">
          <input type="number" placeholder={T.min} value={minProgress??''} onChange={(e)=>onMinProgress&&onMinProgress(Number(e.target.value))} className="h-9 border rounded-md px-2 bg-white w-full"/>
          <span className="text-xs text-gray-500">{T.to}</span>
          <input type="number" placeholder={T.max} value={maxProgress??''} onChange={(e)=>onMaxProgress&&onMaxProgress(Number(e.target.value))} className="h-9 border rounded-md px-2 bg-white w-full"/>
        </div>
      </div>
    </div>
  );
};


