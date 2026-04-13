import { useEffect, useState } from 'react';
import { apiClient } from '../services/api-simple';

export function useStakingConfig() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<any>(null);
  const refresh = async () => {
    try {
      setLoading(true);
      setError(null);
      const resp = await apiClient.get<any>('/v2/projects/staking/config');
      setData(resp.data);
    } catch (e: any) {
      setError(e?.message || 'failed');
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => { refresh(); }, []);
  return { loading, error, data, refresh };
}

export function useProjectStakingStatus(projectId?: string) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<any>(null);
  const refresh = async () => {
    if (!projectId) return;
    try {
      setLoading(true);
      setError(null);
      const resp = await apiClient.get<any>(`/v2/projects/${encodeURIComponent(projectId)}/staking-status`);
      setData(resp.data);
    } catch (e: any) {
      setError(e?.message || 'failed');
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => { refresh(); }, [projectId]);
  return { loading, error, data, refresh };
}


