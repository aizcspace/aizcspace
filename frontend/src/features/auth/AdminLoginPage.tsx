import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import {
  Eye,
  EyeOff,
  Mail,
  Lock,
  Shield,
  AlertTriangle,
  CheckCircle,
} from 'lucide-react';
import { toast, Toaster } from 'sonner';

import { Button } from '../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Input } from '../../components/ui/input';
import { Label } from '../../components/ui/label';
import { useLanguage } from '../../context/LanguageContext';
import { useAuth } from '../../hooks/useAuth';

// 双语言文本常量
const TEXT = {
  console: { zh: '控制台', en: 'Console' }
};
import { LoginNavigation } from '../../components/LoginNavigation';

export function AdminLoginPage() {
  const { isZh } = useLanguage();
  const { signInWithPassword } = useAuth();

  console.log('AdminLoginPage rendering...');

  const [formData, setFormData] = useState({
    email: '',
    password: '',
  });
  const [showPassword, setShowPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  // 读取上次保存的表单数据
  useEffect(() => {
    try {
      const saved = localStorage.getItem('r2r_admin_login_form');
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed.email) {
          setFormData((prev) => ({ ...prev, email: parsed.email }));
        }
      }
    } catch (error) {
      console.error('读取保存的管理员登录信息失败:', error);
    }
  }, []);

  // 保存表单数据
  useEffect(() => {
    try {
      localStorage.setItem(
        'r2r_admin_login_form',
        JSON.stringify({
          email: formData.email,
        })
      );
    } catch (error) {
      console.error('保存管理员登录信息失败:', error);
    }
  }, [formData.email]);

  const handleInputChange = (field: string, value: string) => {
    setFormData((prev) => ({ ...prev, [field]: value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!formData.email || !formData.password) {
      toast.error(
        isZh ? '请填写邮箱和密码' : 'Please fill in email and password'
      );
      return;
    }

    setIsLoading(true);

    try {
      console.log('管理员登录，邮箱:', formData.email);

      // 使用统一认证登录（支持 Keycloak/平台认证）
      await signInWithPassword(formData.email, formData.password);

      // signInWithPassword 内部已处理：
      // 1. Token 存储
      // 2. Admin 角色检查
      // 3. 自动跳转到 /admin（如果是管理员）
      // 如果用户不是管理员，useAuth 会抛出错误

    } catch (error: any) {
      console.error('管理员登录错误详情:', error);

      // 显示错误信息
      const errorMessage = error instanceof Error ? error.message :
                          error?.message || error?.detail || '登录失败';

      // 检查是否是权限错误（非管理员尝试登录）
      if (errorMessage.includes('not an admin') || errorMessage.includes('不是管理员')) {
        toast.error(
          isZh ? '此账户不是管理员账户，请使用管理员账户登录' : 'This account is not an admin account'
        );
      } else {
        toast.error(
          isZh ? `登录失败：${errorMessage}` : `Login failed: ${errorMessage}`
        );
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-900 via-blue-900 to-slate-900">
      <Toaster position="top-right" richColors />

      {/* Top bar */}
      <div className="border-b border-white/10 bg-white/5 backdrop-blur">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
          <Link to="/" className="flex items-center space-x-3">
            <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center">
              <Shield className="w-6 h-6 text-white" />
            </div>
            <div className="leading-tight">
              {isZh ? (
                <>
                  <span className="text-xl font-bold text-white">AI智创空间</span>
                  <div className="text-sm text-blue-200 -mt-0.5">
                    管理后台
                  </div>
                </>
              ) : (
                <>
                  <span className="text-xl font-bold text-white">AI Innovation</span>
                  <div className="text-sm text-blue-200 -mt-0.5">Admin Panel</div>
                </>
              )}
            </div>
          </Link>

          <LoginNavigation />
        </div>
      </div>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 lg:py-20">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
          {/* Left - Admin Info Section */}
          <div className="order-2 lg:order-1">
            <AdminInfo />
          </div>

          {/* Right - Login Card */}
          <div className="order-1 lg:order-2 flex justify-center">
            <Card className="w-full max-w-md rounded-2xl shadow-2xl border-0 bg-white/10 backdrop-blur-xl">
              <CardHeader className="text-center pb-8">
                <div className="w-16 h-16 bg-gradient-to-br from-blue-500 to-purple-600 rounded-2xl flex items-center justify-center mx-auto mb-4">
                  <Shield className="w-8 h-8 text-white" />
                </div>
                <CardTitle className="text-2xl font-bold text-white">
                  {isZh ? '管理员登录' : 'Admin Login'}
                </CardTitle>
                <p className="text-blue-200 mt-2">
                  {isZh
                    ? '请使用管理员账户登录管理后台'
                    : 'Please login with admin account to access admin panel'
                  }
                </p>
              </CardHeader>

              <CardContent className="space-y-6">
                {/* 管理员登录表单 */}
                <form onSubmit={handleSubmit} className="space-y-4">
                  <div className="space-y-2">
                    <Label htmlFor="email" className="text-white">
                      <span className="text-sm font-medium">
                        {isZh ? '管理员邮箱' : 'Admin Email'}
                      </span>
                    </Label>
                    <div className="relative">
                      <Mail className="absolute left-3 top-1/2 transform -translate-y-1/2 text-blue-300 w-4 h-4" />
                      <Input
                        id="email"
                        type="text"
                        placeholder={isZh ? '输入管理员邮箱或用户名' : 'Enter admin email or username'}
                        value={formData.email}
                        onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                          handleInputChange('email', e.target.value)
                        }
                        className="pl-10 bg-white/10 border-white/20 text-white placeholder:text-blue-200 focus:border-blue-400 focus:ring-blue-400"
                        required
                      />
                    </div>
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="password" className="text-white">
                      <span className="text-sm font-medium">
                        {isZh ? '密码' : 'Password'}
                      </span>
                    </Label>
                    <div className="relative">
                      <Lock className="absolute left-3 top-1/2 transform -translate-y-1/2 text-blue-300 w-4 h-4" />
                      <Input
                        id="password"
                        type={showPassword ? 'text' : 'password'}
                        placeholder={isZh ? '输入密码' : 'Enter password'}
                        value={formData.password}
                        onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                          handleInputChange('password', e.target.value)
                        }
                        className="pl-10 pr-10 bg-white/10 border-white/20 text-white placeholder:text-blue-200 focus:border-blue-400 focus:ring-blue-400"
                        required
                      />
                      <button
                        type="button"
                        onClick={() => setShowPassword(!showPassword)}
                        className="absolute right-3 top-1/2 transform -translate-y-1/2 text-blue-300 hover:text-white transition-colors"
                      >
                        {showPassword ? (
                          <EyeOff className="w-4 h-4" />
                        ) : (
                          <Eye className="w-4 h-4" />
                        )}
                      </button>
                    </div>
                  </div>

                  {/* 管理员登录按钮 */}
                  <Button
                    type="submit"
                    disabled={isLoading}
                    className="w-full h-12 bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 text-white font-semibold rounded-xl shadow-lg hover:shadow-xl transition-all duration-200 transform hover:scale-[1.02]"
                  >
                    {isLoading ? (
                      <div className="flex items-center justify-center">
                        <div className="animate-spin rounded-full h-5 w-5 border-2 border-white border-t-transparent mr-3"></div>
                        <span>{isZh ? '登录中...' : 'Signing in...'}</span>
                      </div>
                    ) : (
                      <div className="flex items-center justify-center">
                        <Shield className="w-5 h-5 mr-2" />
                        <span>{isZh ? '管理员登录' : 'Admin Login'}</span>
                      </div>
                    )}
                  </Button>
                </form>

                {/* 提示信息 */}
                <div className="bg-blue-500/20 border border-blue-400/30 rounded-lg p-4">
                  <div className="flex items-start space-x-3">
                    <AlertTriangle className="w-5 h-5 text-blue-300 mt-0.5 flex-shrink-0" />
                    <div className="text-sm text-blue-200">
                      <p className="font-medium mb-1">
                        {isZh ? '管理员权限说明' : 'Admin Access Notice'}
                      </p>
                      <p>
                        {isZh
                          ? '只有具有管理员权限的账户才能访问此页面。如果您是普通用户，请使用用户登录页面。'
                          : 'Only accounts with admin privileges can access this page. If you are a regular user, please use the user login page.'
                        }
                      </p>
                    </div>
                  </div>
                </div>

                {/* 快速链接 */}
                <div className="text-center space-y-2">
                  <p className="text-sm text-blue-200">
                    {isZh ? '不是管理员？' : 'Not an admin?'}
                    <Link
                      to="/auth/login"
                      className="ml-1 text-blue-300 hover:text-white font-medium hover:underline transition-colors"
                    >
                      {isZh ? '前往用户登录' : 'Go to User Login'}
                    </Link>
                  </p>
                  <p className="text-sm text-blue-200">
                    {isZh ? '忘记密码？' : 'Forgot password?'}
                    <Link
                      to="/auth/reset-password"
                      className="ml-1 text-blue-300 hover:text-white font-medium hover:underline transition-colors"
                    >
                      {isZh ? '重置密码' : 'Reset Password'}
                    </Link>
                  </p>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}

// 管理员信息组件
const AdminInfo: React.FC = () => {
  const { isZh } = useLanguage();

  if (isZh) {
    return (
      <div className="px-2">
        <h1 className="text-4xl sm:text-5xl lg:text-6xl font-extrabold tracking-tight leading-tight text-white">
          <div className="mb-2">管理员</div>
          <div>
            {TEXT.console[isZh ? 'zh' : 'en']}{' '}
            <span className="bg-gradient-to-r from-blue-400 to-purple-400 bg-clip-text text-transparent">
              管理后台
            </span>
          </div>
        </h1>
        <p className="mt-6 text-blue-200 text-base sm:text-lg max-w-2xl">
          全面的系统管理工具，提供用户管理、权限控制、系统监控和平台配置功能。
        </p>
        <ul className="mt-8 space-y-4 text-blue-100 text-sm sm:text-base">
          <li className="flex items-center space-x-3">
            <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
            <span>用户与权限管理</span>
          </li>
          <li className="flex items-center space-x-3">
            <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
            <span>系统监控与日志</span>
          </li>
          <li className="flex items-center space-x-3">
            <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
            <span>平台配置与设置</span>
          </li>
          <li className="flex items-center space-x-3">
            <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
            <span>安全审计与合规</span>
          </li>
        </ul>
      </div>
    );
  }

  return (
    <div className="px-2">
      <h1 className="text-4xl sm:text-5xl lg:text-6xl font-extrabold tracking-tight leading-tight text-white">
        <div className="mb-2">Admin</div>
        <div>
          Control{' '}
          <span className="bg-gradient-to-r from-blue-400 to-purple-400 bg-clip-text text-transparent">
            Panel
          </span>
        </div>
      </h1>
      <p className="mt-6 text-blue-200 text-base sm:text-lg max-w-2xl">
        Comprehensive system management tools providing user management, access control,
        system monitoring, and platform configuration.
      </p>
      <ul className="mt-8 space-y-4 text-blue-100 text-sm sm:text-base">
        <li className="flex items-center space-x-3">
          <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
          <span>User & Permission Management</span>
        </li>
        <li className="flex items-center space-x-3">
          <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
          <span>System Monitoring & Logs</span>
        </li>
        <li className="flex items-center space-x-3">
          <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
          <span>Platform Configuration</span>
        </li>
        <li className="flex items-center space-x-3">
          <CheckCircle className="w-5 h-5 text-green-400 flex-shrink-0" />
          <span>Security Audit & Compliance</span>
        </li>
      </ul>
    </div>
  );
};
