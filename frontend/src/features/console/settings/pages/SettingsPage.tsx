import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  User,
  Bell,
  Shield,
  Palette,
  Globe,
  Key,
  ChevronRight,
  Moon,
  Sun,
  Smartphone,
  Mail,
  Lock,
  Eye,
  EyeOff,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';
import { personalSettingsService } from '@/services/personalSettingsService';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

export function SettingsPage() {
  const { isZh, language, setLanguage } = useLanguage();
  const [activeTab, setActiveTab] = useState('profile');
  const [darkMode, setDarkMode] = useState(true);
  const [showPassword, setShowPassword] = useState(false);

  // Password change state
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [isChangingPassword, setIsChangingPassword] = useState(false);

  // Handle password change
  const handleChangePassword = async () => {
    // Validation
    if (!currentPassword) {
      alert(isZh ? '请输入当前密码' : 'Please enter your current password');
      return;
    }

    if (!newPassword) {
      alert(isZh ? '请输入新密码' : 'Please enter a new password');
      return;
    }

    if (newPassword.length < 8) {
      alert(isZh ? '新密码至少需要8个字符' : 'New password must be at least 8 characters');
      return;
    }

    if (newPassword !== confirmPassword) {
      alert(isZh ? '两次输入的新密码不一致' : 'New passwords do not match');
      return;
    }

    setIsChangingPassword(true);
    try {
      await personalSettingsService.changePassword(currentPassword, newPassword);
      alert(isZh ? '密码已更新' : 'Password updated successfully');
      // Clear form
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (error: any) {
      alert(error.response?.data?.error || (isZh ? '密码更新失败' : 'Failed to update password'));
    } finally {
      setIsChangingPassword(false);
    }
  };

  const settingsTabs = [
    { id: 'profile', label: isZh ? '个人资料' : 'Profile', icon: User },
    { id: 'notifications', label: isZh ? '通知' : 'Notifications', icon: Bell },
    { id: 'security', label: isZh ? '安全' : 'Security', icon: Shield },
    { id: 'appearance', label: isZh ? '外观' : 'Appearance', icon: Palette },
    { id: 'language', label: isZh ? '语言' : 'Language', icon: Globe },
    { id: 'api', label: isZh ? 'API 密钥' : 'API Keys', icon: Key },
  ];

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div>
          <h1 className="text-2xl font-bold text-white">
            {isZh ? '设置' : 'Settings'}
          </h1>
          <p className="text-slate-400 mt-1">
            {isZh ? '管理您的账户设置和偏好' : 'Manage your account settings and preferences'}
          </p>
        </div>
      </FadeIn>

      {/* Settings Layout */}
      <FadeIn delay={0.1}>
        <div className="flex flex-col lg:flex-row gap-6">
          {/* Sidebar */}
          <div className="lg:w-64 space-y-2">
            {settingsTabs.map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={cn(
                  'w-full flex items-center gap-3 px-4 py-3 rounded-xl transition-all',
                  activeTab === tab.id
                    ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 border border-blue-500/30'
                    : 'hover:bg-slate-800/50'
                )}
              >
                <tab.icon className={cn(
                  'w-5 h-5',
                  activeTab === tab.id ? 'text-blue-400' : 'text-slate-400'
                )} />
                <span className={cn(
                  'font-medium',
                  activeTab === tab.id ? 'text-white' : 'text-slate-400'
                )}>
                  {tab.label}
                </span>
                {activeTab === tab.id && (
                  <ChevronRight className="w-4 h-4 text-blue-400 ml-auto" />
                )}
              </button>
            ))}
          </div>

          {/* Content */}
          <div className="flex-1">
            {/* Profile Settings */}
            {activeTab === 'profile' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? '个人资料' : 'Profile Settings'}
                </h2>
                <div className="space-y-6">
                  <div className="flex items-center gap-4">
                    <div className="w-20 h-20 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                      <User className="w-10 h-10 text-white" />
                    </div>
                    <div>
                      <Button variant="outline" size="sm" className="border-slate-700 text-slate-300">
                        {isZh ? '更换头像' : 'Change Avatar'}
                      </Button>
                      <p className="text-slate-400 text-sm mt-2">
                        {isZh ? '支持 JPG, PNG, GIF 格式' : 'Supports JPG, PNG, GIF formats'}
                      </p>
                    </div>
                  </div>
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div className="space-y-2">
                      <Label className="text-slate-300">{isZh ? '显示名称' : 'Display Name'}</Label>
                      <Input
                        defaultValue="John Doe"
                        className="bg-slate-800/50 border-slate-700 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <Label className="text-slate-300">{isZh ? '用户名' : 'Username'}</Label>
                      <Input
                        defaultValue="@johndoe"
                        className="bg-slate-800/50 border-slate-700 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <Label className="text-slate-300">{isZh ? '邮箱' : 'Email'}</Label>
                      <Input
                        type="email"
                        defaultValue="john@example.com"
                        className="bg-slate-800/50 border-slate-700 text-white"
                      />
                    </div>
                    <div className="space-y-2">
                      <Label className="text-slate-300">{isZh ? '电话' : 'Phone'}</Label>
                      <Input
                        defaultValue="+1 234 567 890"
                        className="bg-slate-800/50 border-slate-700 text-white"
                      />
                    </div>
                  </div>
                  <div className="flex justify-end">
                    <Button className="bg-gradient-to-r from-blue-500 to-purple-500">
                      {isZh ? '保存更改' : 'Save Changes'}
                    </Button>
                  </div>
                </div>
              </GlassCard>
            )}

            {/* Notification Settings */}
            {activeTab === 'notifications' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? '通知设置' : 'Notification Settings'}
                </h2>
                <div className="space-y-4">
                  {[
                    {
                      icon: Mail,
                      title: isZh ? '邮件通知' : 'Email Notifications',
                      desc: isZh ? '接收重要更新和公告' : 'Receive important updates and announcements',
                      defaultChecked: true,
                    },
                    {
                      icon: Smartphone,
                      title: isZh ? '推送通知' : 'Push Notifications',
                      desc: isZh ? '在您的设备上接收实时通知' : 'Receive real-time notifications on your device',
                      defaultChecked: true,
                    },
                    {
                      icon: Bell,
                      title: isZh ? '交易提醒' : 'Transaction Alerts',
                      desc: isZh ? '当交易完成时收到通知' : 'Get notified when transactions are completed',
                      defaultChecked: true,
                    },
                    {
                      icon: Shield,
                      title: isZh ? '安全提醒' : 'Security Alerts',
                      desc: isZh ? '接收安全相关的通知' : 'Receive security-related notifications',
                      defaultChecked: true,
                    },
                  ].map((item, index) => (
                    <div
                      key={index}
                      className="flex items-center justify-between p-4 bg-slate-800/30 rounded-lg"
                    >
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                          <item.icon className="w-5 h-5 text-white" />
                        </div>
                        <div>
                          <p className="text-white font-medium">{item.title}</p>
                          <p className="text-slate-400 text-sm">{item.desc}</p>
                        </div>
                      </div>
                      <Switch defaultChecked={item.defaultChecked} />
                    </div>
                  ))}
                </div>
              </GlassCard>
            )}

            {/* Security Settings */}
            {activeTab === 'security' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? '安全设置' : 'Security Settings'}
                </h2>
                <div className="space-y-6">
                  <div className="space-y-2">
                    <Label className="text-slate-300">{isZh ? '当前密码' : 'Current Password'}</Label>
                    <div className="relative">
                      <Input
                        type={showPassword ? 'text' : 'password'}
                        value={currentPassword}
                        onChange={(e) => setCurrentPassword(e.target.value)}
                        className="bg-slate-800/50 border-slate-700 text-white pr-10"
                      />
                      <button
                        onClick={() => setShowPassword(!showPassword)}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400"
                      >
                        {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                      </button>
                    </div>
                  </div>
                  <div className="space-y-2">
                    <Label className="text-slate-300">{isZh ? '新密码' : 'New Password'}</Label>
                    <Input
                      type="password"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      className="bg-slate-800/50 border-slate-700 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-slate-300">{isZh ? '确认新密码' : 'Confirm New Password'}</Label>
                    <Input
                      type="password"
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                      className="bg-slate-800/50 border-slate-700 text-white"
                    />
                  </div>
                  <div className="p-4 bg-slate-800/30 rounded-lg">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                          <Lock className="w-5 h-5 text-white" />
                        </div>
                        <div>
                          <p className="text-white font-medium">{isZh ? '两步验证' : 'Two-Factor Authentication'}</p>
                          <p className="text-slate-400 text-sm">{isZh ? '增强账户安全性' : 'Enhance your account security'}</p>
                        </div>
                      </div>
                      <Button variant="outline" size="sm" className="border-slate-700 text-slate-300">
                        {isZh ? '启用' : 'Enable'}
                      </Button>
                    </div>
                  </div>
                  <div className="flex justify-end">
                    <Button
                      className="bg-gradient-to-r from-blue-500 to-purple-500"
                      onClick={handleChangePassword}
                      disabled={isChangingPassword}
                    >
                      {isChangingPassword
                        ? (isZh ? '更新中...' : 'Updating...')
                        : (isZh ? '更新密码' : 'Update Password')}
                    </Button>
                  </div>
                </div>
              </GlassCard>
            )}

            {/* Appearance Settings */}
            {activeTab === 'appearance' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? '外观设置' : 'Appearance Settings'}
                </h2>
                <div className="space-y-4">
                  <div className="flex items-center justify-between p-4 bg-slate-800/30 rounded-lg">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                        {darkMode ? <Moon className="w-5 h-5 text-white" /> : <Sun className="w-5 h-5 text-white" />}
                      </div>
                      <div>
                        <p className="text-white font-medium">{isZh ? '深色模式' : 'Dark Mode'}</p>
                        <p className="text-slate-400 text-sm">{isZh ? '切换深色/浅色主题' : 'Toggle dark/light theme'}</p>
                      </div>
                    </div>
                    <Switch checked={darkMode} onCheckedChange={setDarkMode} />
                  </div>
                </div>
              </GlassCard>
            )}

            {/* Language Settings */}
            {activeTab === 'language' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? '语言设置' : 'Language Settings'}
                </h2>
                <div className="space-y-4">
                  <div
                    className={cn(
                      'flex items-center justify-between p-4 rounded-lg cursor-pointer border transition-all',
                      language === 'zh'
                        ? 'bg-blue-500/10 border-blue-500/30'
                        : 'bg-slate-800/30 border-transparent hover:border-slate-700'
                    )}
                    onClick={() => setLanguage('zh')}
                  >
                    <div className="flex items-center gap-3">
                      <span className="text-2xl">🇨🇳</span>
                      <div>
                        <p className="text-white font-medium">简体中文</p>
                        <p className="text-slate-400 text-sm">Simplified Chinese</p>
                      </div>
                    </div>
                    {language === 'zh' && (
                      <div className="w-5 h-5 rounded-full bg-blue-500 flex items-center justify-center">
                        <svg className="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                        </svg>
                      </div>
                    )}
                  </div>
                  <div
                    className={cn(
                      'flex items-center justify-between p-4 rounded-lg cursor-pointer border transition-all',
                      language === 'en'
                        ? 'bg-blue-500/10 border-blue-500/30'
                        : 'bg-slate-800/30 border-transparent hover:border-slate-700'
                    )}
                    onClick={() => setLanguage('en')}
                  >
                    <div className="flex items-center gap-3">
                      <span className="text-2xl">🇺🇸</span>
                      <div>
                        <p className="text-white font-medium">English</p>
                        <p className="text-slate-400 text-sm">English (US)</p>
                      </div>
                    </div>
                    {language === 'en' && (
                      <div className="w-5 h-5 rounded-full bg-blue-500 flex items-center justify-center">
                        <svg className="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                        </svg>
                      </div>
                    )}
                  </div>
                </div>
              </GlassCard>
            )}

            {/* API Keys */}
            {activeTab === 'api' && (
              <GlassCard className="p-6">
                <h2 className="text-lg font-semibold text-white mb-6">
                  {isZh ? 'API 密钥' : 'API Keys'}
                </h2>
                <div className="space-y-4">
                  <div className="p-4 bg-slate-800/30 rounded-lg">
                    <div className="flex items-center justify-between mb-4">
                      <div>
                        <p className="text-white font-medium">{isZh ? '生产环境密钥' : 'Production Key'}</p>
                        <p className="text-slate-400 text-sm">{isZh ? '用于生产环境 API 调用' : 'For production API calls'}</p>
                      </div>
                      <Badge className="bg-emerald-500/10 text-emerald-400">{isZh ? '活跃' : 'Active'}</Badge>
                    </div>
                    <div className="flex gap-2">
                      <Input
                        value="sk_live_xxxxxxxxxxxxxxxx"
                        readOnly
                        className="bg-slate-800/50 border-slate-700 text-white font-mono"
                      />
                      <Button variant="outline" className="border-slate-700 text-slate-300">
                        {isZh ? '复制' : 'Copy'}
                      </Button>
                    </div>
                  </div>
                  <div className="p-4 bg-slate-800/30 rounded-lg">
                    <div className="flex items-center justify-between mb-4">
                      <div>
                        <p className="text-white font-medium">{isZh ? '测试环境密钥' : 'Test Key'}</p>
                        <p className="text-slate-400 text-sm">{isZh ? '用于测试环境 API 调用' : 'For test API calls'}</p>
                      </div>
                      <Badge className="bg-emerald-500/10 text-emerald-400">{isZh ? '活跃' : 'Active'}</Badge>
                    </div>
                    <div className="flex gap-2">
                      <Input
                        value="sk_test_xxxxxxxxxxxxxxxx"
                        readOnly
                        className="bg-slate-800/50 border-slate-700 text-white font-mono"
                      />
                      <Button variant="outline" className="border-slate-700 text-slate-300">
                        {isZh ? '复制' : 'Copy'}
                      </Button>
                    </div>
                  </div>
                  <Button variant="outline" className="w-full border-slate-700 text-slate-300">
                    {isZh ? '生成新密钥' : 'Generate New Key'}
                  </Button>
                </div>
              </GlassCard>
            )}
          </div>
        </div>
      </FadeIn>
    </div>
  );
}

export default SettingsPage;
