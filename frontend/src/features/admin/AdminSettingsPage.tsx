import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { useLanguage } from '../../context/LanguageContext';
import { Settings, Image, Shield, Coins, Mail, Link2, Gauge, FileText, Database, RefreshCw, Save } from 'lucide-react';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminSettingsPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();

  // 获取系统设置
  const { data: settingsData, refetch: refetchSettings } = useQuery({
    queryKey: ['admin-settings'],
    queryFn: () => adminApi.settings.get(),
  });

  // 获取系统信息
  useQuery({
    queryKey: ['admin-settings-info'],
    queryFn: () => adminApi.settings.getInfo(),
  });

  // 更新设置
  const updateSettingsMutation = useMutation({
    mutationFn: (settings: any) => adminApi.settings.update(settings),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-settings'] });
    },
  });

  // 测试连接
  const testConnectionsMutation = useMutation({
    mutationFn: () => adminApi.settings.testConnections(),
  });

  const [site, setSite] = useState<any>(settingsData?.site || { name:'AI Innovation Hub', slogan:'Build with AI', logo:'', primary:'#2563eb' });
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [auth, setAuth] = useState<any>(settingsData?.auth || { mfa:true, sso:false, allowSignup:true });
  const [token, setToken] = useState<any>(settingsData?.token || { symbol:'AIZ', decimals:18 });
  const [email, setEmail] = useState<any>(settingsData?.email || { from:'noreply@example.com', provider:'smtp', host:'smtp.example.com' });
  const [limits, setLimits] = useState<any>(settingsData?.limits || { qps:1000, jobs:200, projects:100 });

  const handleSave = () => {
    updateSettingsMutation.mutate({
      site,
      auth,
      token,
      email,
      limits,
    });
  };

  if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Settings className="w-6 h-6" />{isZh?'平台设置（管理员）':'Platform Settings (Admin)'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'基础信息、品牌、认证、平台币、邮件、集成、限额、政策与备份':'General, Branding, Auth, Token, Email, Integrations, Limits, Policies, Backups'}</div>
          </div>
          <div className="flex gap-2">
            <Button 
              onClick={handleSave}
              disabled={updateSettingsMutation.isPending}
            >
              <Save className="w-4 h-4 mr-1" />
              {isZh ? '保存' : 'Save'}
            </Button>
            <Button 
              variant="outline" 
              onClick={() => {
                refetchSettings();
              }}
            >
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button 
              variant="outline" 
              onClick={() => testConnectionsMutation.mutate()}
              disabled={testConnectionsMutation.isPending}
            >
              {isZh ? '测试连接' : 'Test Connections'}
            </Button>
          </div>
        </div>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="general" className="w-full">
              <TabsList className="grid grid-cols-9">
                <TabsTrigger value="general">{isZh?'基础':'General'}</TabsTrigger>
                <TabsTrigger value="branding">{isZh?'品牌':'Branding'}</TabsTrigger>
                <TabsTrigger value="auth">{isZh?'认证':'Auth'}</TabsTrigger>
                <TabsTrigger value="token">{isZh?'平台币':'Token'}</TabsTrigger>
                <TabsTrigger value="email">{isZh?'邮件':'Email'}</TabsTrigger>
                <TabsTrigger value="integrations">{isZh?'集成':'Integrations'}</TabsTrigger>
                <TabsTrigger value="limits">{isZh?'限额':'Limits'}</TabsTrigger>
                <TabsTrigger value="policies">{isZh?'政策':'Policies'}</TabsTrigger>
                <TabsTrigger value="backups">{isZh?'备份':'Backups'}</TabsTrigger>
              </TabsList>

              {/* General */}
              <TabsContent value="general" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'基础信息':'General'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-2 gap-3 text-sm">
                    <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'站点名称':'Site Name'}</label><Input value={site.name} onChange={e=>setSite({...site,name:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'标语':'Slogan'}</label><Input value={site.slogan} onChange={e=>setSite({...site,slogan:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'主色':'Primary Color'}</label><Input value={site.primary} onChange={e=>setSite({...site,primary:e.target.value})} /></div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Branding */}
              <TabsContent value="branding" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Image className="w-4 h-4" />{isZh?'品牌与 Logo':'Branding & Logo'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-2 gap-3 text-sm">
                    <div><label className="text-gray-600 text-sm mb-1 block">Logo URL</label><Input value={site.logo} onChange={e=>setSite({...site,logo:e.target.value})} placeholder="https://..." /></div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Auth */}
              <TabsContent value="auth" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Shield className="w-4 h-4" />{isZh?'认证与登录':'Auth & Login'}</CardTitle></CardHeader>
                  <CardContent className="space-y-3 text-sm">
                    <label className="flex items-center gap-2"><input type="checkbox" checked={auth.mfa} onChange={e=>setAuth({...auth,mfa:e.target.checked})} />{isZh?'强制 MFA':'Enforce MFA'}</label>
                    <label className="flex items-center gap-2"><input type="checkbox" checked={auth.sso} onChange={e=>setAuth({...auth,sso:e.target.checked})} />SSO/OIDC</label>
                    <label className="flex items-center gap-2"><input type="checkbox" checked={auth.allowSignup} onChange={e=>setAuth({...auth,allowSignup:e.target.checked})} />{isZh?'允许注册':'Allow signup'}</label>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Token */}
              <TabsContent value="token" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Coins className="w-4 h-4" />{isZh?'平台币设置':'Token Settings'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-2 gap-3 text-sm">
                    <div><label className="text-gray-600 text-sm mb-1 block">Symbol</label><Input value={token.symbol} onChange={e=>setToken({...token,symbol:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">Decimals</label><Input value={token.decimals} onChange={e=>setToken({...token,decimals:e.target.value})} /></div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Email */}
              <TabsContent value="email" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Mail className="w-4 h-4" />{isZh?'邮件服务':'Email Service'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-2 gap-3 text-sm">
                    <div><label className="text-gray-600 text-sm mb-1 block">From</label><Input value={email.from} onChange={e=>setEmail({...email,from:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">Provider</label><Input value={email.provider} onChange={e=>setEmail({...email,provider:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">Host</label><Input value={email.host} onChange={e=>setEmail({...email,host:e.target.value})} /></div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Integrations */}
              <TabsContent value="integrations" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Link2 className="w-4 h-4" />{isZh?'外部集成':'Integrations'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'GitHub / Discord / Twitter / Webhook 等外部服务集成配置':'GitHub / Discord / Twitter / Webhook integrations configuration'}</CardContent>
                </Card>
              </TabsContent>

              {/* Limits */}
              <TabsContent value="limits" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Gauge className="w-4 h-4" />{isZh?'平台限额':'Platform Limits'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-3 gap-3 text-sm">
                    <div><label className="text-gray-600 text-sm mb-1 block">QPS</label><Input value={limits.qps} onChange={e=>setLimits({...limits,qps:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">Jobs</label><Input value={limits.jobs} onChange={e=>setLimits({...limits,jobs:e.target.value})} /></div>
                    <div><label className="text-gray-600 text-sm mb-1 block">Projects</label><Input value={limits.projects} onChange={e=>setLimits({...limits,projects:e.target.value})} /></div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Policies */}
              <TabsContent value="policies" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><FileText className="w-4 h-4" />{isZh?'平台政策':'Platform Policies'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'隐私条款、服务协议、审计可见性等配置':'Privacy/ToS/Audit visibility configuration'}</CardContent>
                </Card>
              </TabsContent>

              {/* Backups */}
              <TabsContent value="backups" className="mt-4">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Database className="w-4 h-4" />{isZh?'备份与恢复':'Backups & Restore'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'备份计划/位置/加密；恢复作业管理':'Backup schedule/location/encryption; restore jobs management'}</CardContent>
                </Card>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}


