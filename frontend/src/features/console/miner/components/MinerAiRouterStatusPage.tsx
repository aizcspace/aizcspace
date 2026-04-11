import { useEffect, useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Separator } from '../../../../components/ui/separator';
import { Loader2, RefreshCw, CheckCircle2, AlertTriangle, Activity, Cpu, Globe, Zap } from 'lucide-react';
import { aiRouterManagementApi } from '../api/aiRouterManagementApi';
import { useLanguage } from '../../../../context/LanguageContext';
import { motion } from 'framer-motion';

interface StatusData {
  ok: boolean;
  message?: string;
  providersCount?: number;
  apiKeysCount?: number;
  rawProviders?: any;
  rawApiKeys?: any;
}

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function MinerAiRouterStatusPage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [status, setStatus] = useState<StatusData>({ ok: false });

  const load = async () => {
    setLoading(true);
    const next: StatusData = { ok: false };
    try {
      await aiRouterManagementApi.ping().then(() => {
        next.ok = true;
      }).catch((err: any) => {
        next.ok = false;
        next.message = err?.message || 'Ping failed';
      });

      try {
        const providers: any = await aiRouterManagementApi.listProviders();
        if (Array.isArray(providers)) {
          next.providersCount = providers.length;
          next.rawProviders = providers;
        } else if (Array.isArray((providers as any)?.providers)) {
          next.providersCount = (providers as any).providers.length;
          next.rawProviders = (providers as any).providers;
        }
      } catch (err: any) {
        next.message = next.message || err?.message;
      }

      try {
        const keys: any = await aiRouterManagementApi.listApiKeys();
        if (Array.isArray(keys)) {
          next.apiKeysCount = keys.length;
          next.rawApiKeys = keys;
        } else if (Array.isArray((keys as any)?.keys)) {
          next.apiKeysCount = (keys as any).keys.length;
          next.rawApiKeys = (keys as any).keys;
        }
      } catch (err: any) {
        next.message = next.message || err?.message;
      }

      setStatus(next);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  return (
    <div className="w-full space-y-6">
      {/* 页面标题 */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <GlassCard className="p-6" hover={false}>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-amber-500 via-orange-500 to-red-500 flex items-center justify-center shadow-lg shadow-orange-500/25">
                <Activity className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? 'AI Router 连通性' : 'AI Router Connectivity'}
                </h1>
                <p className="text-sm text-gray-400">
                  {isZh ? '检查管理代理是否可用，并汇总提供商与密钥数量' : 'Check management proxy availability and summarize providers & keys.'}
                </p>
              </div>
            </div>

            <Button
              variant="outline"
              onClick={load}
              disabled={loading}
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
            >
              {loading ? <Loader2 className="w-4 h-4 mr-2 animate-spin" /> : <RefreshCw className="w-4 h-4 mr-2" />}
              {isZh ? '重新检查' : 'Recheck'}
            </Button>
          </div>
        </GlassCard>
      </motion.div>

      {/* 状态卡片 */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.2 }}
      >
        <GlassCard className="p-6">
          {/* 头部状态 */}
          <div className="flex items-center justify-between mb-6">
            <div className="flex items-center gap-3">
              <div className={`w-10 h-10 rounded-xl flex items-center justify-center ${
                status.ok
                  ? 'bg-gradient-to-br from-emerald-500 to-teal-500'
                  : 'bg-gradient-to-br from-amber-500 to-orange-500'
              }`}>
                {status.ok ? (
                  <CheckCircle2 className="w-5 h-5 text-white" />
                ) : (
                  <AlertTriangle className="w-5 h-5 text-white" />
                )}
              </div>
              <div>
                <h2 className="text-lg font-semibold text-white">{isZh ? '管理代理状态' : 'Management Proxy Status'}</h2>
                <p className="text-sm text-gray-400">
                  {isZh ? 'AI Router Service 服务状态' : 'AI Router Service Status'}
                </p>
              </div>
            </div>
            <div className={`px-4 py-2 rounded-full text-sm font-medium border ${
              status.ok
                ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                : 'bg-amber-500/10 text-amber-400 border-amber-500/30'
            }`}>
              <span className="flex items-center gap-2">
                <span className={`w-2 h-2 rounded-full ${status.ok ? 'bg-emerald-400 animate-pulse' : 'bg-amber-400'}`} />
                {status.ok ? (isZh ? '正常' : 'OK') : (isZh ? '异常' : 'Issue')}
              </span>
            </div>
          </div>

          {/* 统计信息 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
                  <Globe className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-sm text-gray-400">{isZh ? '提供商数量' : 'Providers'}</p>
                  <p className="text-xl font-bold text-white">{status.providersCount ?? '—'}</p>
                </div>
              </div>
            </div>

            <div className="p-4 rounded-xl bg-slate-800/30 border border-white/5">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                  <Zap className="w-5 h-5 text-white" />
                </div>
                <div>
                  <p className="text-sm text-gray-400">{isZh ? '代理 API Key 数量' : 'Proxy API Keys'}</p>
                  <p className="text-xl font-bold text-white">{status.apiKeysCount ?? '—'}</p>
                </div>
              </div>
            </div>
          </div>

          {/* 错误信息 */}
          {status.message && (
            <div className="p-4 rounded-xl bg-amber-500/10 border border-amber-500/30 text-amber-400 text-sm mb-6">
              <div className="flex items-center gap-2">
                <AlertTriangle className="w-4 h-4" />
                {status.message}
              </div>
            </div>
          )}

          <Separator className="bg-white/10 mb-6" />

          {/* 原始数据展示 */}
          <div className="space-y-4">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <Cpu className="w-4 h-4 text-gray-400" />
                <span className="text-sm font-medium text-gray-300">Raw Providers</span>
              </div>
              <pre className="whitespace-pre-wrap text-xs leading-4 bg-slate-950/50 p-4 rounded-xl border border-white/5 text-gray-400 font-mono overflow-auto max-h-48">
                {JSON.stringify(status.rawProviders || [], null, 2)}
              </pre>
            </div>

            <div>
              <div className="flex items-center gap-2 mb-2">
                <Zap className="w-4 h-4 text-gray-400" />
                <span className="text-sm font-medium text-gray-300">Raw API Keys</span>
              </div>
              <pre className="whitespace-pre-wrap text-xs leading-4 bg-slate-950/50 p-4 rounded-xl border border-white/5 text-gray-400 font-mono overflow-auto max-h-48">
                {JSON.stringify(status.rawApiKeys || [], null, 2)}
              </pre>
            </div>
          </div>
        </GlassCard>
      </motion.div>
    </div>
  );
}
