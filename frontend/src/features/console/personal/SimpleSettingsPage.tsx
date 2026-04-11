import { useLanguage } from '@/context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { User, Settings } from 'lucide-react';

export function SimpleSettingsPage() {
  const { isZh } = useLanguage();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2">
            <Settings className="w-6 h-6 text-blue-400" />
            {isZh ? '个人设置' : 'Personal Settings'}
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            {isZh ? '管理您的账户和偏好设置' : 'Manage your account and preferences'}
          </p>
        </div>
      </div>

      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
        <CardHeader>
          <CardTitle className="text-gray-100 flex items-center gap-2">
            <User className="w-5 h-5 text-emerald-400" />
            {isZh ? '账户信息' : 'Account Info'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="text-gray-400">
            {isZh ? '设置页面正在开发中...' : 'Settings page is under development...'}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

export default SimpleSettingsPage;
