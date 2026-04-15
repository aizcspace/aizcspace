import React, { useState } from 'react';
import { useLocation } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import { Eye, EyeOff, Lock, Mail, CheckCircle, Sparkles, ArrowRight, Shield, SkipForward } from 'lucide-react';
import { toast, Toaster } from 'sonner';

import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Label } from '../../components/ui/label';
import { useLanguage } from '../../context/LanguageContext';
import { apiClient, API_CONFIG } from '../../services/api-simple';

interface PasswordSetupData {
  password: string;
  confirmPassword: string;
  email?: string;
}

interface LocationState {
  userInfo?: {
    id: string;
    name?: string;
    email?: string;
    provider: 'wallet' | 'google' | 'github';
    walletAddress?: string;
  };
  accessToken?: string;
  refreshToken?: string;
}

export function PasswordSetupPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const location = useLocation();
  const state = location.state as LocationState;

  const [formData, setFormData] = useState<PasswordSetupData>({
    password: '',
    confirmPassword: '',
    email: state?.userInfo?.email || '',
  });
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  // 如果没有用户信息，重定向到登录页
  if (!state?.userInfo) {
    navigation.replace('/auth/login');
    return null;
  }

  const { userInfo } = state;
  const isWalletLogin = userInfo.provider === 'wallet';

  const handleInputChange = (field: keyof PasswordSetupData, value: string) => {
    setFormData((prev) => ({ ...prev, [field]: value }));
  };

  const validateForm = (): boolean => {
    if (isWalletLogin && !formData.email) {
      toast.error(isZh ? '请输入邮箱地址' : 'Please enter email address');
      return false;
    }

    if (!formData.password) {
      toast.error(isZh ? '请输入密码' : 'Please enter password');
      return false;
    }

    if (formData.password.length < 8) {
      toast.error(isZh ? '密码长度至少8位' : 'Password must be at least 8 characters');
      return false;
    }

    if (formData.password !== formData.confirmPassword) {
      toast.error(isZh ? '两次输入的密码不一致' : 'Passwords do not match');
      return false;
    }

    const hasUpperCase = /[A-Z]/.test(formData.password);
    const hasLowerCase = /[a-z]/.test(formData.password);
    const hasNumbers = /\d/.test(formData.password);
    const hasSpecialChar = /[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]/.test(formData.password);

    if (!hasUpperCase || !hasLowerCase || !hasNumbers || !hasSpecialChar) {
      toast.error(
        isZh
          ? '密码必须包含大小写字母、数字和特殊字符'
          : 'Password must contain uppercase, lowercase, numbers and special characters'
      );
      return false;
    }

    return true;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!validateForm()) {
      return;
    }

    setIsLoading(true);

    try {
      const response = await fetch(`${API_CONFIG.BASE_URL}/api/v1/auth/setup-password`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${state.accessToken}`,
        },
        body: JSON.stringify({
          userId: userInfo.id,
          password: formData.password,
          email: isWalletLogin ? formData.email : undefined,
          provider: userInfo.provider,
          accessToken: state.accessToken,
          refreshToken: state.refreshToken,
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || errorData.error || `HTTP ${response.status}`);
      }

      const data = await response.json();

      if (data.success) {
        toast.success(
          isZh
            ? '密码设置成功！正在跳转...'
            : 'Password setup successful! Redirecting...'
        );

        const authData = {
          baseUrl: apiClient['baseUrl'],
          accessToken: data.access_token || state.accessToken,
          refreshToken: data.refresh_token || state.refreshToken,
          userId: userInfo.id,
          userInfo: data.user || {
            id: userInfo.id,
            email: userInfo.email || formData.email,
            name: userInfo.name,
          },
          isAuthenticated: true,
        };

        localStorage.setItem('r2r_auth', JSON.stringify(authData));
        localStorage.removeItem('r2r_logout');
        window.dispatchEvent(new CustomEvent('authChange'));

        setTimeout(() => {
          navigation.push('/console/dashboard');
        }, 1500);
      } else {
        throw new Error(data.message || 'Password setup failed');
      }
    } catch (error: any) {
      console.error('密码设置失败:', error);
      toast.error(
        isZh
          ? `密码设置失败：${error.message}`
          : `Password setup failed: ${error.message}`
      );
    } finally {
      setIsLoading(false);
    }
  };

  // 跳过密码设置（仅 OAuth 用户可用）
  const handleSkip = () => {
    if (isWalletLogin) {
      // 钱包用户不能跳过
      toast.error(isZh ? '钱包登录必须设置密码' : 'Wallet login requires password setup');
      return;
    }

    // OAuth 用户可以直接跳过
    const authData = {
      baseUrl: API_CONFIG.BASE_URL,
      accessToken: state.accessToken,
      refreshToken: state.refreshToken,
      userId: userInfo.id,
      userInfo: {
        id: userInfo.id,
        email: userInfo.email,
        name: userInfo.name,
        provider: userInfo.provider,
      },
      isAuthenticated: true,
    };

    localStorage.setItem('r2r_auth', JSON.stringify(authData));
    localStorage.removeItem('r2r_logout');
    window.dispatchEvent(new CustomEvent('authChange'));

    toast.success(isZh ? '登录成功！您可以在个人中心随时设置密码' : 'Login successful! You can set password in profile anytime');

    setTimeout(() => {
      navigation.push('/console/dashboard');
    }, 1500);
  };

  const getProviderDisplayName = () => {
    switch (userInfo.provider) {
      case 'wallet':
        return isZh ? '钱包' : 'Wallet';
      case 'google':
        return 'Google';
      case 'github':
        return 'GitHub';
      default:
        return isZh ? '第三方' : 'Third Party';
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 relative overflow-hidden flex flex-col">
      <Toaster position="top-right" richColors />

      {/* Top Navigation - 更紧凑 */}
      <div className="relative z-10 border-b border-white/10 bg-white/5 backdrop-blur-md flex-shrink-0">
        <div className="max-w-7xl mx-auto px-4 h-14 flex items-center">
          <div className="flex items-center space-x-2">
            <div className="w-8 h-8 bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 rounded-lg flex items-center justify-center">
              <Sparkles className="w-4 h-4 text-white" />
            </div>
            <span className="text-base font-bold bg-gradient-to-r from-white to-gray-300 bg-clip-text text-transparent">
              {isZh ? 'AI智创空间' : 'AI Innovation'}
            </span>
          </div>
        </div>
      </div>

      {/* Main Content - 紧凑布局 */}
      <div className="relative z-10 flex-1 flex items-center justify-center p-3">
        <motion.div
          initial={{ scale: 0.95, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          transition={{ duration: 0.3 }}
          className="w-full max-w-sm"
        >
          {/* 玻璃态卡片 */}
          <div className="relative">
            <div className="absolute -inset-0.5 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 rounded-xl opacity-30 blur" />

            <div className="relative bg-slate-900/80 backdrop-blur-xl rounded-xl border border-white/10 p-5 shadow-2xl">
              {/* Header - 更紧凑 */}
              <div className="text-center mb-4">
                <div className="w-12 h-12 mx-auto mb-2 rounded-xl bg-gradient-to-br from-green-500 via-emerald-500 to-teal-500 flex items-center justify-center shadow-lg shadow-green-500/25">
                  <CheckCircle className="w-6 h-6 text-white" />
                </div>
                <h2 className="text-xl font-bold text-white mb-1">
                  {isZh ? '设置密码' : 'Setup Password'}
                </h2>
                <p className="text-gray-400 text-sm">
                  {isZh
                    ? `为${getProviderDisplayName()}账户设置密码`
                    : `Setup password for ${getProviderDisplayName()}`
                  }
                </p>
                {!isWalletLogin && (
                  <p className="text-xs text-gray-500 mt-1">
                    {isZh ? '（可选，您也可以跳过此步骤）' : '(Optional, you can skip this step)'}
                  </p>
                )}
              </div>

              {/* 用户信息 - 单行显示 */}
              <div className="bg-white/5 border border-white/10 rounded-lg p-3 mb-4">
                <div className="flex items-center gap-2">
                  <Shield className="w-4 h-4 text-blue-400" />
                  <span className="text-gray-400 text-xs">{isZh ? '登录方式' : 'Login'}:</span>
                  <span className="text-white text-sm font-medium">{getProviderDisplayName()}</span>
                </div>
                {userInfo.email && (
                  <div className="mt-1 text-xs text-gray-400 truncate">
                    {userInfo.email}
                  </div>
                )}
              </div>

              {/* 表单 - 更紧凑 */}
              <form onSubmit={handleSubmit} className="space-y-3">
                {/* 邮箱输入（仅钱包登录需要） */}
                {isWalletLogin && (
                  <div className="space-y-1">
                    <Label htmlFor="email" className="text-gray-300 text-xs">
                      {isZh ? '邮箱地址' : 'Email'} *
                    </Label>
                    <div className="relative">
                      <Mail className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                      <Input
                        id="email"
                        type="email"
                        placeholder={isZh ? '请输入邮箱' : 'Enter email'}
                        value={formData.email}
                        onChange={(e) => handleInputChange('email', e.target.value)}
                        className="pl-9 h-10 bg-white/5 border-white/10 text-white text-sm placeholder:text-gray-500 focus:border-blue-500/50 rounded-lg"
                        required
                      />
                    </div>
                  </div>
                )}

                {/* 密码输入 */}
                <div className="space-y-1">
                  <Label htmlFor="password" className="text-gray-300 text-xs">
                    {isZh ? '密码' : 'Password'} *
                  </Label>
                  <div className="relative">
                    <Lock className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                    <Input
                      id="password"
                      type={showPassword ? 'text' : 'password'}
                      placeholder={isZh ? '请输入密码' : 'Enter password'}
                      value={formData.password}
                      onChange={(e) => handleInputChange('password', e.target.value)}
                      className="pl-9 pr-10 h-10 bg-white/5 border-white/10 text-white text-sm placeholder:text-gray-500 focus:border-blue-500/50 rounded-lg"
                      required
                    />
                    <button
                      type="button"
                      onClick={() => setShowPassword(!showPassword)}
                      className="absolute right-3 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300"
                    >
                      {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                    </button>
                  </div>
                </div>

                {/* 确认密码输入 */}
                <div className="space-y-1">
                  <Label htmlFor="confirmPassword" className="text-gray-300 text-xs">
                    {isZh ? '确认密码' : 'Confirm'} *
                  </Label>
                  <div className="relative">
                    <Lock className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                    <Input
                      id="confirmPassword"
                      type={showConfirmPassword ? 'text' : 'password'}
                      placeholder={isZh ? '再次输入密码' : 'Confirm password'}
                      value={formData.confirmPassword}
                      onChange={(e) => handleInputChange('confirmPassword', e.target.value)}
                      className="pl-9 pr-10 h-10 bg-white/5 border-white/10 text-white text-sm placeholder:text-gray-500 focus:border-blue-500/50 rounded-lg"
                      required
                    />
                    <button
                      type="button"
                      onClick={() => setShowConfirmPassword(!showConfirmPassword)}
                      className="absolute right-3 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300"
                    >
                      {showConfirmPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                    </button>
                  </div>
                </div>

                {/* 密码要求提示 - 更紧凑 */}
                <div className="bg-blue-500/10 border border-blue-500/20 rounded-lg p-2">
                  <p className="text-xs text-blue-300/80">
                    {isZh
                      ? '密码需≥8位，包含大小写字母、数字和特殊字符'
                      : 'Password ≥8 chars with uppercase, lowercase, number & special char'
                    }
                  </p>
                </div>

                {/* 提交按钮 */}
                <motion.button
                  type="submit"
                  disabled={isLoading}
                  whileHover={{ scale: 1.02 }}
                  whileTap={{ scale: 0.98 }}
                  className="w-full h-10 bg-gradient-to-r from-blue-600 via-purple-600 to-pink-600 hover:from-blue-500 hover:via-purple-500 hover:to-pink-500 text-white font-semibold rounded-lg shadow-lg shadow-purple-500/25 transition-all text-sm flex items-center justify-center gap-2 disabled:opacity-50"
                >
                  {isLoading ? (
                    <>
                      <div className="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent" />
                      <span>{isZh ? '设置中...' : 'Setting up...'}</span>
                    </>
                  ) : (
                    <>
                      <span>{isZh ? '设置密码' : 'Setup Password'}</span>
                      <ArrowRight className="w-4 h-4" />
                    </>
                  )}
                </motion.button>

                {/* 跳过按钮（仅 OAuth 用户显示） */}
                {!isWalletLogin && (
                  <Button
                    type="button"
                    variant="outline"
                    className="w-full h-10 bg-white/5 border-white/10 hover:bg-white/10 hover:border-white/20 text-gray-400 hover:text-white rounded-lg transition-all text-sm"
                    onClick={handleSkip}
                  >
                    <SkipForward className="w-4 h-4 mr-2" />
                    {isZh ? '跳过，稍后设置' : 'Skip for now'}
                  </Button>
                )}
              </form>
            </div>
          </div>
        </motion.div>
      </div>
    </div>
  );
}
