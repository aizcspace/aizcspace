import { useEffect, useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Separator } from '../../../../components/ui/separator';
import { Loader2, RefreshCw } from 'lucide-react';
import { aiRouterManagementApi } from '../api/aiRouterManagementApi';
import { useLanguage } from '../../../../context/LanguageContext';

interface ApiKeyItem {
  id?: string;
  name?: string;
  key?: string;
  token?: string;
  user_id?: string | number;
  enabled?: boolean;
  expire_at?: string;
  created_at?: string;
  quota?: number;
  [key: string]: any;
}

export function MinerAiRouterApiKeysPage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [apiKeys, setApiKeys] = useState<ApiKeyItem[]>([]);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const data: unknown = await aiRouterManagementApi.listApiKeys();
      if (Array.isArray(data)) {
        setApiKeys(data as ApiKeyItem[]);
      } else if (data && typeof data === 'object' && Array.isArray((data as any).keys)) {
        setApiKeys((data as any).keys as ApiKeyItem[]);
      } else if (data && typeof data === 'object' && Array.isArray((data as any).data)) {
        // Fallback: some APIs return { data: [...] }
        setApiKeys((data as any).data as ApiKeyItem[]);
      } else {
        setApiKeys([]);
      }
    } catch (err: any) {
      setError(err?.message || 'Failed to load API keys');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">
            {isZh ? 'AI Router API Key' : 'AI Router API Keys'}
          </h1>
          <p className="text-sm text-muted-foreground">
            {isZh ? '查看当前账户可用的代理密钥（来自管理端代理）' : 'View proxy keys available for this account (via management proxy).'}
          </p>
        </div>
        <Button variant="outline" onClick={load} disabled={loading}>
          {loading ? <Loader2 className="w-4 h-4 mr-2 animate-spin" /> : <RefreshCw className="w-4 h-4 mr-2" />} 
          {isZh ? '刷新' : 'Refresh'}
        </Button>
      </div>

      {error && (
        <Card className="border-red-200 bg-red-50">
          <CardContent className="p-4 text-sm text-red-700">
            {error}
          </CardContent>
        </Card>
      )}

      {loading && !apiKeys.length ? (
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 className="w-4 h-4 animate-spin" />
          {isZh ? '加载中...' : 'Loading...'}
        </div>
      ) : null}

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {apiKeys.map((item, idx) => {
          const masked = item.key || item.token || '';
          const visible = masked ? `${masked.slice(0, 6)}...${masked.slice(-4)}` : 'N/A';
          return (
            <Card key={idx} className="h-full">
              <CardHeader>
                <CardTitle className="flex items-center gap-2 text-lg">
                  <Badge variant="secondary">{item.name || item.id || 'key'}</Badge>
                  {item.enabled === false && <Badge variant="outline" className="text-amber-600 border-amber-200">{isZh ? '已禁用' : 'Disabled'}</Badge>}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-2 text-sm text-muted-foreground">
                <div>
                  <span className="font-medium text-foreground">{isZh ? 'Key：' : 'Key: '}</span>
                  <span className="font-mono">{visible}</span>
                </div>
                {item.user_id && (
                  <div>
                    <span className="font-medium text-foreground">User ID: </span>
                    <span>{item.user_id}</span>
                  </div>
                )}
                {item.quota && (
                  <div>
                    <span className="font-medium text-foreground">Quota: </span>
                    <span>{item.quota}</span>
                  </div>
                )}
                {item.expire_at && (
                  <div>
                    <span className="font-medium text-foreground">{isZh ? '过期时间：' : 'Expires: '}</span>
                    <span>{item.expire_at}</span>
                  </div>
                )}
                <Separator />
                <div className="text-xs break-all text-muted-foreground">
                  <div className="font-medium text-foreground mb-1">Raw</div>
                  <pre className="whitespace-pre-wrap text-[11px] leading-4 bg-muted/60 p-2 rounded border border-dashed">{JSON.stringify(item, null, 2)}</pre>
                </div>
              </CardContent>
            </Card>
          );
        })}
      </div>

      {!loading && !apiKeys.length && !error && (
        <div className="text-sm text-muted-foreground">
          {isZh ? '暂无可用 API Key' : 'No API keys available.'}
        </div>
      )}
    </div>
  );
}
