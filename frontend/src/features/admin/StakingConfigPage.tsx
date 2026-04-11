import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useEffect, useState } from 'react';
import { getStakingConfig, setStakingConfig } from '../../services/admin';

export default function StakingConfigPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['stakingconfigs'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/stakingconfigs');
      return response.data;
    }
  });

  const [rpcUrl, setRpcUrl] = useState('');
  const [address, setAddress] = useState('');
  const [method, setMethod] = useState<'stakeOf'|'balanceOf'>('stakeOf');
  const [decimals, setDecimals] = useState(18);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  const load = async () => {
    try {
      setLoading(true);
      setMsg(null);
      const resp = await getStakingConfig();
      const cfg = resp?.config || {} as any;
      setRpcUrl(cfg.rpc_url || '');
      setAddress(cfg.contract_address || '');
      setMethod((cfg.method || 'stakeOf') as any);
      setDecimals(Number(cfg.decimals ?? 18));
    } catch (e: any) {
      setMsg(e?.message || '加载失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const save = async () => {
    try {
      setSaving(true);
      setMsg(null);
      await setStakingConfig({ rpc_url: rpcUrl, contract_address: address, method, decimals });
      setMsg('已保存');
    } catch (e: any) {
      setMsg(e?.message || '保存失败');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="p-6 max-w-2xl">
      <h1 className="text-lg font-semibold mb-4">质押合约配置（Vertex 或 AIZC）</h1>
      {loading ? <div>加载中...</div> : (
        <div className="space-y-4">
          <div>
            <label className="block text-sm text-gray-700 mb-1">RPC URL</label>
            <input className="w-full border rounded px-3 py-2" value={rpcUrl} onChange={e => setRpcUrl(e.target.value)} placeholder="https://arb1.arbitrum.io/rpc" />
          </div>
          <div>
            <label className="block text-sm text-gray-700 mb-1">合约地址</label>
            <input className="w-full border rounded px-3 py-2" value={address} onChange={e => setAddress(e.target.value)} placeholder="0x..." />
          </div>
          <div className="flex gap-4">
            <div className="flex-1">
              <label className="block text-sm text-gray-700 mb-1">方法</label>
              <select className="w-full border rounded px-3 py-2" value={method} onChange={e => setMethod(e.target.value as any)}>
                <option value="stakeOf">stakeOf(address)</option>
                <option value="balanceOf">balanceOf(address)</option>
              </select>
            </div>
            <div className="w-40">
              <label className="block text-sm text-gray-700 mb-1">Decimals</label>
              <input type="number" className="w-full border rounded px-3 py-2" value={decimals} onChange={e => setDecimals(parseInt(e.target.value || '18', 10))} />
            </div>
          </div>
          <div className="pt-2">
            <button onClick={save} disabled={saving} className="px-4 py-2 rounded bg-blue-600 text-white hover:bg-blue-700 disabled:opacity-60">{saving ? '保存中...' : '保存'}</button>
            {msg && <span className="ml-3 text-sm text-gray-600">{msg}</span>}
          </div>
        </div>
      )}
    </div>
  );
}


