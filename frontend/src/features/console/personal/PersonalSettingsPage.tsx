/**
 * PersonalSettingsPage.tsx - 个人设置页面
 * 已接入真实 API：/v2/user/profile (GET/PUT) 和 /v2/user/change-password (POST)
 * 后端 API 字段映射说明：
 * - displayName 映射到 firstName（后端无 displayName 字段）
 * - bio/timezone/language/theme 后端暂未支持，保留在前端 state 中
 */

import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import {
  User,
  Mail,
  Bell,
  Shield,
  Palette,
  Globe,
  Clock,
  Key,
  Save,
  Camera,
  Lock,
  Eye,
  EyeOff,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Switch } from '@/components/ui/switch';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { personalSettingsService, type UserProfile as ApiUserProfile } from '@/services/personalSettingsService';

const DEFAULT_PROFILE = {
  id: '',
  username: '',
  email: '',
  displayName: '',
  bio: '',
  avatar: '',
  timezone: 'Asia/Shanghai',
  language: 'zh' as const,
  theme: 'dark' as const,
  emailVerified: false,
  twoFactorEnabled: false,
};

// Animation
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// Glass Card
const GlassCard = ({ children, className = '' }: { children: React.ReactNode; className?: string }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${className}`}>
    <div className="relative z-10">{children}</div>
  </div>
);

export default function PersonalSettingsPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [loading, setLoading] = useState(true);
  const [profile, setProfile] = useState(DEFAULT_PROFILE);
  const [saving, setSaving] = useState(false);

  // Password change state
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [isChangingPassword, setIsChangingPassword] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [showChangePasswordForm, setShowChangePasswordForm] = useState(false);

  // 加载真实用户资料
  useEffect(() => {
    let cancelled = false;
    const loadProfile = async () => {
      try {
        const data: ApiUserProfile = await personalSettingsService.getProfile();
        if (cancelled) return;
        setProfile({
          id: data.id,
          username: data.username,
          email: data.email,
          displayName: data.displayName || data.username,
          avatar: data.avatar || '',
          // 后端 API 暂无以下字段，透传或保留默认值
          bio: (data as any).bio || '',
          timezone: (data as any).timezone || 'Asia/Shanghai',
          language: (data as any).language || 'zh',
          theme: (data as any).theme || 'dark',
          emailVerified: data.emailVerified,
          twoFactorEnabled: data.twoFactorEnabled,
        });
      } catch (err: any) {
        if (cancelled) return;
        toast({
          title: isZh ? '加载失败' : 'Error',
          description: err.response?.data?.error || (isZh ? '无法加载用户资料' : 'Failed to load profile'),
          variant: 'destructive',
        });
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    loadProfile();
    return () => { cancelled = true; };
  }, [isZh, toast]);

  const handleSave = async () => {
    setSaving(true);
    try {
      // 后端 API 使用 firstName/lastName，将 displayName 映射到 firstName
      const payload: Partial<ApiUserProfile> & { bio?: string; timezone?: string; language?: 'zh' | 'en'; theme?: 'light' | 'dark' | 'system' } = {
        displayName: profile.displayName,
        avatar: profile.avatar || undefined,
        bio: profile.bio || undefined,
      };
      await personalSettingsService.updateProfile(payload);
      toast({
        title: isZh ? '保存成功' : 'Saved',
        description: isZh ? '个人资料已更新' : 'Profile updated successfully',
      });
    } catch (err: any) {
      toast({
        title: isZh ? '保存失败' : 'Error',
        description: err.response?.data?.error || (isZh ? '个人资料保存失败' : 'Failed to save profile'),
        variant: 'destructive',
      });
    } finally {
      setSaving(false);
    }
  };

  // Handle password change
  const handleChangePassword = async () => {
    // Validation
    if (!currentPassword) {
      toast({
        title: isZh ? '请输入当前密码' : 'Error',
        description: isZh ? '当前密码不能为空' : 'Please enter your current password',
        variant: 'destructive',
      });
      return;
    }

    if (!newPassword) {
      toast({
        title: isZh ? '请输入新密码' : 'Error',
        description: isZh ? '新密码不能为空' : 'Please enter a new password',
        variant: 'destructive',
      });
      return;
    }

    if (newPassword.length < 8) {
      toast({
        title: isZh ? '密码太短' : 'Error',
        description: isZh ? '新密码至少需要8个字符' : 'New password must be at least 8 characters',
        variant: 'destructive',
      });
      return;
    }

    if (newPassword !== confirmPassword) {
      toast({
        title: isZh ? '密码不匹配' : 'Error',
        description: isZh ? '两次输入的新密码不一致' : 'New passwords do not match',
        variant: 'destructive',
      });
      return;
    }

    setIsChangingPassword(true);
    try {
      await personalSettingsService.changePassword(currentPassword, newPassword);
      toast({
        title: isZh ? '成功' : 'Success',
        description: isZh ? '密码已更新' : 'Password updated successfully',
      });
      // Clear form
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
      setShowChangePasswordForm(false);
    } catch (error: any) {
      toast({
        title: isZh ? '更新失败' : 'Failed',
        description: error.response?.data?.error || (isZh ? '密码更新失败' : 'Failed to update password'),
        variant: 'destructive',
      });
    } finally {
      setIsChangingPassword(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-center">
          <div className="w-12 h-12 border-4 border-blue-500 border-t-transparent rounded-full animate-spin mx-auto mb-4" />
          <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-[calc(100vh-2rem)] space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
              <User className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                {isZh ? '个人设置' : 'Personal Settings'}
              </h1>
              <p className="text-sm text-gray-500 mt-1">
                {isZh ? '管理您的个人资料和偏好设置' : 'Manage your profile and preferences'}
              </p>
            </div>
          </div>
          <Button
            onClick={handleSave}
            disabled={saving}
            className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
          >
            <Save className="w-4 h-4 mr-2" />
            {saving ? (isZh ? '保存中...' : 'Saving...') : (isZh ? '保存更改' : 'Save Changes')}
          </Button>
        </div>
      </FadeIn>

      {/* Profile Card */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-8">
          <div className="flex items-center gap-6">
            <div className="relative">
              <Avatar className="w-24 h-24 border-4 border-slate-800">
                <AvatarImage src={profile.avatar} />
                <AvatarFallback className="bg-gradient-to-br from-blue-500 to-cyan-500 text-white text-2xl">
                  {profile.displayName?.[0] || profile.username?.[0] || 'U'}
                </AvatarFallback>
              </Avatar>
              <button className="absolute -bottom-2 -right-2 w-8 h-8 bg-slate-800 rounded-full border border-white/10 flex items-center justify-center text-gray-400 hover:text-white hover:bg-slate-700 transition-colors">
                <Camera className="w-4 h-4" />
              </button>
            </div>
            <div className="flex-1">
              <h2 className="text-2xl font-bold text-white">{profile.displayName}</h2>
              <p className="text-gray-400">@{profile.username}</p>
              <p className="text-gray-500 mt-1">{profile.bio}</p>
            </div>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Tabs */}
      <FadeIn delay={0.2}>
        <Tabs defaultValue="profile" className="w-full">
          <TabsList className="w-full bg-slate-900/50 border border-white/10 rounded-xl p-1 mb-6">
            <TabsTrigger
              value="profile"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <User className="w-4 h-4 mr-2" />
              {isZh ? '个人资料' : 'Profile'}
            </TabsTrigger>
            <TabsTrigger
              value="notifications"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <Bell className="w-4 h-4 mr-2" />
              {isZh ? '通知' : 'Notifications'}
            </TabsTrigger>
            <TabsTrigger
              value="security"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <Shield className="w-4 h-4 mr-2" />
              {isZh ? '安全' : 'Security'}
            </TabsTrigger>
            <TabsTrigger
              value="preferences"
              className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500 data-[state=active]:text-white"
            >
              <Palette className="w-4 h-4 mr-2" />
              {isZh ? '偏好' : 'Preferences'}
            </TabsTrigger>
          </TabsList>

          {/* Profile Tab */}
          <TabsContent value="profile" className="space-y-6">
            <GlassCard className="p-6">
              <div className="space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-300 mb-2">
                      {isZh ? '显示名称' : 'Display Name'}
                    </label>
                    <Input
                      value={profile.displayName}
                      onChange={(e) => setProfile({ ...profile, displayName: e.target.value })}
                      className="bg-slate-800/50 border-white/10 text-white"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-300 mb-2">
                      {isZh ? '用户名' : 'Username'}
                    </label>
                    <Input
                      value={profile.username}
                      disabled
                      className="bg-slate-800/30 border-white/10 text-gray-400"
                    />
                  </div>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">
                    <Mail className="w-4 h-4 inline mr-2" />
                    {isZh ? '邮箱' : 'Email'}
                  </label>
                  <Input
                    value={profile.email}
                    disabled
                    className="bg-slate-800/30 border-white/10 text-gray-400"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">
                    {isZh ? '个人简介' : 'Bio'}
                  </label>
                  <textarea
                    value={profile.bio}
                    onChange={(e) => setProfile({ ...profile, bio: e.target.value })}
                    className="w-full h-24 rounded-lg bg-slate-800/50 border border-white/10 text-white p-3 resize-none focus:border-blue-500/50 focus:ring-1 focus:ring-blue-500/20"
                  />
                </div>
              </div>
            </GlassCard>
          </TabsContent>

          {/* Notifications Tab */}
          <TabsContent value="notifications" className="space-y-6">
            <GlassCard className="p-6">
              <div className="space-y-4">
                {[
                  { key: 'email', label: isZh ? '邮件通知' : 'Email Notifications', desc: isZh ? '接收重要更新和提醒' : 'Receive important updates and alerts' },
                  { key: 'push', label: isZh ? '推送通知' : 'Push Notifications', desc: isZh ? '在浏览器中接收实时通知' : 'Receive real-time notifications in browser' },
                  { key: 'marketing', label: isZh ? '营销邮件' : 'Marketing Emails', desc: isZh ? '接收产品更新和优惠信息' : 'Receive product updates and offers' },
                ].map((item) => (
                  <div key={item.key} className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                    <div>
                      <h4 className="font-medium text-white">{item.label}</h4>
                      <p className="text-sm text-gray-500">{item.desc}</p>
                    </div>
                    <Switch defaultChecked={item.key !== 'marketing'} />
                  </div>
                ))}
              </div>
            </GlassCard>
          </TabsContent>

          {/* Security Tab */}
          <TabsContent value="security" className="space-y-6">
            <GlassCard className="p-6">
              <div className="space-y-4">
                {/* Change Password Section */}
                <div className="p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center justify-between mb-4">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-orange-500 to-red-500 flex items-center justify-center">
                        <Lock className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h4 className="font-medium text-white">{isZh ? '修改密码' : 'Change Password'}</h4>
                        <p className="text-sm text-gray-500">{isZh ? '更新您的账户密码' : 'Update your account password'}</p>
                      </div>
                    </div>
                    <Button
                      variant="outline"
                      className="border-white/10 bg-white/5 text-white hover:bg-white/10"
                      onClick={() => setShowChangePasswordForm(!showChangePasswordForm)}
                    >
                      {showChangePasswordForm ? (isZh ? '取消' : 'Cancel') : (isZh ? '修改' : 'Change')}
                    </Button>
                  </div>

                  {showChangePasswordForm && (
                    <div className="space-y-4 mt-4 pt-4 border-t border-white/10">
                      <div>
                        <label className="block text-sm font-medium text-gray-300 mb-2">
                          {isZh ? '当前密码' : 'Current Password'}
                        </label>
                        <div className="relative">
                          <Input
                            type={showPassword ? 'text' : 'password'}
                            value={currentPassword}
                            onChange={(e) => setCurrentPassword(e.target.value)}
                            placeholder={isZh ? '请输入当前密码' : 'Enter current password'}
                            className="bg-slate-800/50 border-white/10 text-white pr-10"
                          />
                          <button
                            onClick={() => setShowPassword(!showPassword)}
                            className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white"
                          >
                            {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                          </button>
                        </div>
                      </div>
                      <div>
                        <label className="block text-sm font-medium text-gray-300 mb-2">
                          {isZh ? '新密码' : 'New Password'}
                        </label>
                        <Input
                          type="password"
                          value={newPassword}
                          onChange={(e) => setNewPassword(e.target.value)}
                          placeholder={isZh ? '至少8个字符' : 'At least 8 characters'}
                          className="bg-slate-800/50 border-white/10 text-white"
                        />
                      </div>
                      <div>
                        <label className="block text-sm font-medium text-gray-300 mb-2">
                          {isZh ? '确认新密码' : 'Confirm New Password'}
                        </label>
                        <Input
                          type="password"
                          value={confirmPassword}
                          onChange={(e) => setConfirmPassword(e.target.value)}
                          placeholder={isZh ? '再次输入新密码' : 'Confirm new password'}
                          className="bg-slate-800/50 border-white/10 text-white"
                        />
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
                  )}
                </div>

                <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                      <Shield className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h4 className="font-medium text-white">{isZh ? '双重认证' : 'Two-Factor Authentication'}</h4>
                      <p className="text-sm text-gray-500">{isZh ? '增强账户安全性' : 'Enhance account security'}</p>
                    </div>
                  </div>
                  <Button variant="outline" className="border-white/10 bg-white/5 text-white hover:bg-white/10">
                    {isZh ? '启用' : 'Enable'}
                  </Button>
                </div>

                <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                      <Key className="w-5 h-5 text-white" />
                    </div>
                    <div>
                      <h4 className="font-medium text-white">{isZh ? 'API 密钥' : 'API Keys'}</h4>
                      <p className="text-sm text-gray-500">{isZh ? '管理 API 访问密钥' : 'Manage API access keys'}</p>
                    </div>
                  </div>
                  <Button variant="outline" className="border-white/10 bg-white/5 text-white hover:bg-white/10">
                    {isZh ? '管理' : 'Manage'}
                  </Button>
                </div>
              </div>
            </GlassCard>
          </TabsContent>

          {/* Preferences Tab */}
          <TabsContent value="preferences" className="space-y-6">
            <GlassCard className="p-6">
              <div className="space-y-4">
                <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-3">
                    <Palette className="w-5 h-5 text-blue-400" />
                    <div>
                      <h4 className="font-medium text-white">{isZh ? '主题' : 'Theme'}</h4>
                      <p className="text-sm text-gray-500">{isZh ? '深色模式' : 'Dark Mode'}</p>
                    </div>
                  </div>
                  <Switch defaultChecked />
                </div>

                <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-3">
                    <Globe className="w-5 h-5 text-purple-400" />
                    <div>
                      <h4 className="font-medium text-white">{isZh ? '语言' : 'Language'}</h4>
                      <p className="text-sm text-gray-500">{isZh ? '简体中文' : 'Simplified Chinese'}</p>
                    </div>
                  </div>
                  <Button variant="outline" className="border-white/10 bg-white/5 text-white hover:bg-white/10">
                    {isZh ? '更改' : 'Change'}
                  </Button>
                </div>

                <div className="flex items-center justify-between p-4 rounded-xl bg-white/5 border border-white/10">
                  <div className="flex items-center gap-3">
                    <Clock className="w-5 h-5 text-emerald-400" />
                    <div>
                      <h4 className="font-medium text-white">{isZh ? '时区' : 'Timezone'}</h4>
                      <p className="text-sm text-gray-500">{profile.timezone}</p>
                    </div>
                  </div>
                  <Button variant="outline" className="border-white/10 bg-white/5 text-white hover:bg-white/10">
                    {isZh ? '更改' : 'Change'}
                  </Button>
                </div>
              </div>
            </GlassCard>
          </TabsContent>
        </Tabs>
      </FadeIn>
    </div>
  );
}
