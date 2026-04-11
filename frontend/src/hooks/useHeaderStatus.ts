import { useEffect, useState } from 'react';
import { apiClient } from '../services/api-simple';

export interface HeaderStatus {
  system?: { ok: boolean; gpuAvailable: boolean; realtimeConnections: number };
  user?: { id: string; email: string; name?: string };
  wallet?: { address?: string | null; provider?: string | null; isBound: boolean };
  staking?: any;
  projects?: { approvedCount: number; pendingCount: number };
}

export function useHeaderStatus() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<HeaderStatus | null>(null);

  const refresh = async () => {
    try {
      setLoading(true);
      setError(null);
      const resp = await apiClient.get('/v2/user/header');
      setData(resp);
    } catch (e: any) {
      setError(e?.message || 'failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    refresh();
  }, []);

  return { loading, error, data, refresh };
}


