import PendingProjectsPage from '../../features/admin/PendingProjectsPage';
import { useState } from 'react';
import StakingConfigPage from '../../features/admin/StakingConfigPage';
import TokenEconomyMiningPage from '../../features/admin/TokenEconomyMiningPage';

export default function AdminDashboard() {
  const [tab, setTab] = useState<'pending'|'staking'|'mining'>('pending');
  return (
    <div className="p-4">
      <div className="flex items-center gap-2 border-b mb-4">
        <button className={`px-3 py-2 ${tab==='pending'?'border-b-2 border-blue-600 font-medium':''}`} onClick={()=>setTab('pending')}>待审项目</button>
        <button className={`px-3 py-2 ${tab==='staking'?'border-b-2 border-blue-600 font-medium':''}`} onClick={()=>setTab('staking')}>质押配置</button>
        <button className={`px-3 py-2 ${tab==='mining'?'border-b-2 border-blue-600 font-medium':''}`} onClick={()=>setTab('mining')}>挖矿管理</button>
      </div>
      {tab==='pending' && <PendingProjectsPage />}
      {tab==='staking' && <StakingConfigPage />}
      {tab==='mining' && <TokenEconomyMiningPage />}
    </div>
  );
}


