import { z } from "zod";
import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  Eye,
  EyeOff,
  Mail,
  Lock,
  User,
  Wallet,
  ArrowRight,
  Sparkles,
  Shield,
  Zap,
  Chrome,
  Github,
} from 'lucide-react';
import { toast, Toaster } from 'sonner';

import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Label } from '../../components/ui/label';
import { useLanguage } from '../../context/LanguageContext';
import { useAuth } from '../../hooks/useAuth';
import { useWalletAuth } from '../../hooks/useWalletAuth';
import { WalletUserInfoModal } from '../../components/WalletUserInfoModal';
import { WalletBindingModal } from '../../components/WalletBindingModal';
import { useAptosAuth } from '../../hooks/useAptosAuth';
import { redirectAfterLogin } from '../../utils/auth';

// 添加检测邮箱是否可能是OAuth账户的辅助函数
const isPossibleOAuthUser = (email: string): boolean => {
  // 常见的OAuth邮箱域名
  const oauthDomains = ['gmail.com', 'googlemail.com'];
  const domain = email.split('@')[1]?.toLowerCase();
  return domain ? oauthDomains.includes(domain) : false;
};

const formSchema = z.object({
  name: z.string().min(1, "名称不能为空"),
  email: z.string().email("请输入有效的邮箱地址").optional(),
});

// 粒子背景组件
const ParticleBackground = () => {
  return (
    <div className="absolute inset-0 overflow-hidden pointer-events-none">
      {[...Array(20)].map((_, i) => (
        <motion.div
          key={i}
          className="absolute w-1 h-1 bg-blue-400/30 rounded-full"
          initial={{
            x: Math.random() * (typeof window !== 'undefined' ? window.innerWidth : 1000),
            y: Math.random() * (typeof window !== 'undefined' ? window.innerHeight : 800),
          }}
          animate={{
            y: [null, -20, 20],
            opacity: [0.2, 0.8, 0.2],
          }}
          transition={{
            duration: 3 + Math.random() * 2,
            repeat: Infinity,
            ease: "linear",
            delay: Math.random() * 2,
          }}
        />
      ))}
      {/* 网格背景 */}
      <div className="absolute inset-0 bg-[linear-gradient(rgba(59,130,246,0.03)_1px,transparent_1px),linear-gradient(90deg,rgba(59,130,246,0.03)_1px,transparent_1px)] bg-[size:50px_50px]" />
    </div>
  );
};

// 霓虹光效装饰
const NeonGlow = ({ className }: { className?: string }) => (
  <div className={`absolute blur-3xl opacity-20 ${className}`}>
    <div className="w-96 h-96 bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 rounded-full" />
  </div>
);

export function LoginPage() {
  const { isZh } = useLanguage();
  const { isLoading, signInWithPassword, signInWithGoogle } = useAuth();
  const navigation = useNavigationAdapter();

  const [formData, setFormData] = useState({
    email: '',
    password: '',
  });
  const [showPassword, setShowPassword] = useState(false);
  const [walletLoading, setWalletLoading] = useState<string | null>(null);
  const [showWalletBinding, setShowWalletBinding] = useState(false);
  const [currentUser, setCurrentUser] = useState<{ id: string; email: string } | null>(null);
  const [shouldBindExisting, setShouldBindExisting] = useState(false);
  const {
    connecting,
    connectAndLogin,
    updateUserInfo,
    showUserInfoModal,
    setShowUserInfoModal,
    walletData,
    resetConnection
  } = useWalletAuth();
  const { loginWithAptos, loading: aptosLoading, connected: aptosConnected, connect: connectAptos } = useAptosAuth();
  const SHOW_WALLET = true;

  // 读取上次保存的表单数据
  useEffect(() => {
    try {
      const r2rAuth = localStorage.getItem('r2r_auth');
      if (r2rAuth) {
        const parsed = JSON.parse(r2rAuth);
        if (parsed.userId) {
          setFormData((prev) => ({ ...prev, email: parsed.userId }));
        }
      }
      const saved = localStorage.getItem('r2r_login_form');
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed.userId && !r2rAuth) {
          setFormData((prev) => ({ ...prev, email: parsed.userId }));
        }
      }
    } catch (error) {
      console.error('读取保存的登录信息失败:', error);
    }
  }, []);

  // 保存表单数据
  useEffect(() => {
    try {
      localStorage.setItem(
        'r2r_login_form',
        JSON.stringify({
          userId: formData.email,
          apiKey: '',
          notes: '',
        })
      );
    } catch (error) {
      console.error('保存登录信息失败:', error);
    }
  }, [formData.email]);

  const handleInputChange = (field: string, value: string) => {
    setFormData((prev) => ({ ...prev, [field]: value }));
  };

  const handleWalletBind = async (walletData: { address: string; provider: string; chainId: number }) => {
    try {
      const response = await fetch('/api/auth/user/bind-wallet', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          userId: currentUser?.id,
          walletAddress: walletData.address,
          walletProvider: walletData.provider,
          chainId: walletData.chainId
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || '钱包绑定失败');
      }

      setShowWalletBinding(false);
      setCurrentUser(null);
      window.location.href = '/console';
    } catch (error: any) {
      throw error;
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await signInWithPassword(formData.email, formData.password);
    } catch (error: any) {
      const errorMessage = error instanceof Error ? error.message :
                          error?.message || error?.detail ||
                          (typeof error === 'string' ? error : '登录失败');

      // 检测是否是 OAuth 用户尝试密码登录
      const isOAuthError = errorMessage.includes('invalid_grant') ||
          errorMessage.includes('Invalid user credentials') ||
          errorMessage.includes('authentication failed');

      if (isOAuthError && isPossibleOAuthUser(formData.email)) {
        toast.error(
          <div className="space-y-2">
            <p className="font-medium">
              {isZh ? '该账户需要设置密码' : 'Password setup required'}
            </p>
            <p className="text-sm">
              {isZh
                ? '您的账户是通过 Google 登录创建的，尚未设置密码。请选择以下方式继续：'
                : 'Your account was created via Google login. Please choose an option:'}
            </p>
            <div className="flex gap-2 mt-2">
              <button
                onClick={() => {
                  toast.dismiss();
                  handleGoogleLogin();
                }}
                className="px-3 py-1.5 bg-blue-600 hover:bg-blue-500 text-white text-xs rounded transition-colors"
              >
                {isZh ? '使用 Google 登录' : 'Sign in with Google'}
              </button>
              <button
                onClick={() => {
                  toast.dismiss();
                  navigation.push('/auth/login-help', { state: { email: formData.email } });
                }}
                className="px-3 py-1.5 bg-white/10 hover:bg-white/20 text-white text-xs rounded transition-colors"
              >
                {isZh ? '查看帮助' : 'Get Help'}
              </button>
            </div>
          </div>,
          { duration: 10000, id: 'oauth-login-help' }
        );
        return;
      }

      toast.error(isZh ? `登录失败：${errorMessage}` : `Sign in failed: ${errorMessage}`);
    }
  };

  const handleWalletLogin = async (providerId: string) => {
    if (walletLoading) {
      toast.warning('钱包连接正在进行中，请等待...');
      return;
    }

    try {
      setWalletLoading(providerId);

      switch (providerId) {
        case 'metamask':
          try {
            const metamaskResult = await connectAndLogin('metamask');
            if (metamaskResult?.user) {
              if (metamaskResult.user.needsUserInfo) return;
              if ((metamaskResult.user as any).needsPasswordLogin) {
                const email = (metamaskResult.user as any).email || '';
                toast.info(isZh ? '请用邮箱和密码完成登录' : 'Please sign in with email & password');
                navigation.push('/auth/login', { state: { emailHint: email } });
                return;
              }

              const accessToken = (metamaskResult.user as any)?.access_token || (metamaskResult as any)?.access_token;
              if (accessToken || (metamaskResult as any)?.access_token) {
                toast.success(isZh ? '登录成功，正在跳转...' : 'Login successful, redirecting...');
                // 使用统一的跳转逻辑
                redirectAfterLogin(metamaskResult.user, { delay: 500 });
                return;
              }
            }
          } catch (error: any) {
            toast.error(isZh ? `登录失败：${error.message}` : `Login failed: ${error.message}`);
          }
          return;

        default:
          toast.error(isZh ? '不支持的钱包类型' : 'Unsupported wallet type');
          return;
      }
    } catch (error: any) {
      let errorMessage = error?.message || '钱包连接失败，请重试';

      if (errorMessage.includes('already pending')) {
        errorMessage = '钱包连接请求已在进行中，请等待MetaMask弹窗完成后再试';
      }

      if (errorMessage.includes('取消了钱包连接') ||
          errorMessage.includes('取消了签名请求') ||
          error?.code === 4001) {
        toast.info(isZh ? '您取消了钱包操作，如需登录请重新点击连接钱包' : 'You cancelled the wallet operation. Please click connect wallet again to login');
        setWalletLoading(null);
        return;
      }

      toast.error(isZh ? `登录失败：${errorMessage}` : `Login failed: ${errorMessage}`);
    } finally {
      setWalletLoading(null);
    }
  };

  // Google OAuth 登录
  const handleGoogleLogin = async () => {
    try {
      await signInWithGoogle();
    } catch (error: any) {
      toast.error(isZh ? `Google登录失败：${error.message}` : `Google login failed: ${error.message}`);
    }
  };

  // GitHub OAuth 登录
  const handleGithubLogin = async () => {
    try {
      const keycloakUrl = `${import.meta.env.VITE_KEYCLOAK_URL}/realms/${import.meta.env.VITE_KEYCLOAK_REALM}/protocol/openid-connect/auth`;
      const params = new URLSearchParams({
        client_id: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
        response_type: 'code',
        redirect_uri: `${window.location.origin}/auth/callback`,
        scope: 'openid email profile',
        kc_idp_hint: 'github',
        state: JSON.stringify({ provider: 'github', returnTo: '/console/dashboard' })
      });

      window.location.href = `${keycloakUrl}?${params.toString()}`;
    } catch (error: any) {
      toast.error(isZh ? `GitHub登录失败：${error.message}` : `GitHub login failed: ${error.message}`);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-slate-950 relative overflow-hidden">
      <Toaster position="top-right" richColors />
      <ParticleBackground />

      {/* 霓虹光效 */}
      <NeonGlow className="top-0 left-0 -translate-x-1/2 -translate-y-1/2" />
      <NeonGlow className="bottom-0 right-0 translate-x-1/2 translate-y-1/2" />

      {/* Top Navigation */}
      <motion.div
        initial={{ y: -20, opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        transition={{ duration: 0.5 }}
        className="relative z-10 border-b border-white/10 bg-white/5 backdrop-blur-md"
      >
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
          <Link to="/" className="flex items-center space-x-3 group">
            <motion.div
              whileHover={{ scale: 1.05, rotate: 5 }}
              className="w-10 h-10 bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 rounded-xl flex items-center justify-center shadow-lg shadow-blue-500/25"
            >
              <Sparkles className="w-5 h-5 text-white" />
            </motion.div>
            <div className="leading-tight">
              <span className="text-lg font-bold bg-gradient-to-r from-white to-gray-300 bg-clip-text text-transparent">
                {isZh ? 'AI智创空间' : 'AI Innovation'}
              </span>
              <div className="text-xs text-gray-400 -mt-0.5">
                {isZh ? 'AI Innovation Hub' : 'Next Gen Platform'}
              </div>
            </div>
          </Link>

          <Link
            to="/"
            className="text-sm text-gray-400 hover:text-white transition-colors flex items-center gap-2"
          >
            {isZh ? '返回首页' : 'Back Home'}
            <ArrowRight className="w-4 h-4" />
          </Link>
        </div>
      </motion.div>

      {/* Main Content */}
      <div className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 lg:py-20">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
          {/* Left - Hero Section */}
          <motion.div
            initial={{ x: -30, opacity: 0 }}
            animate={{ x: 0, opacity: 1 }}
            transition={{ duration: 0.6, delay: 0.2 }}
            className="order-2 lg:order-1"
          >
            <div className="space-y-6">
              <motion.div
                initial={{ scale: 0.9, opacity: 0 }}
                animate={{ scale: 1, opacity: 1 }}
                transition={{ duration: 0.5, delay: 0.3 }}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-blue-500/10 border border-blue-500/20 text-blue-400 text-sm"
              >
                <Zap className="w-4 h-4" />
                <span>{isZh ? '下一代 AI 平台' : 'Next Generation AI Platform'}</span>
              </motion.div>

              <h1 className="text-4xl sm:text-5xl lg:text-6xl font-bold tracking-tight leading-tight">
                <span className="text-white">{isZh ? '从创意到' : 'From Idea to'}</span>
                <br />
                <span className="bg-gradient-to-r from-blue-400 via-purple-400 to-pink-400 bg-clip-text text-transparent">
                  {isZh ? '生产级 AI 应用' : 'Production AI'}
                </span>
              </h1>

              <p className="text-gray-400 text-lg max-w-xl leading-relaxed">
                {isZh
                  ? '连接平台核心服务，获取知识检索、工作流编排与智能 Agent 能力，助力你的项目快速落地与规模化。'
                  : 'Connect to core platform services for knowledge retrieval, workflow orchestration, and intelligent agents to accelerate your projects.'}
              </p>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-4">
                {[
                  { icon: Shield, text: isZh ? '企业级安全' : 'Enterprise Security' },
                  { icon: Zap, text: isZh ? '即插即用' : 'Plug & Play' },
                  { icon: Sparkles, text: isZh ? 'AI 驱动' : 'AI Powered' },
                ].map((item, i) => (
                  <motion.div
                    key={i}
                    initial={{ y: 20, opacity: 0 }}
                    animate={{ y: 0, opacity: 1 }}
                    transition={{ duration: 0.4, delay: 0.5 + i * 0.1 }}
                    className="flex items-center gap-3 p-4 rounded-xl bg-white/5 border border-white/10 backdrop-blur-sm"
                  >
                    <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                      <item.icon className="w-5 h-5 text-blue-400" />
                    </div>
                    <span className="text-gray-300 text-sm font-medium">{item.text}</span>
                  </motion.div>
                ))}
              </div>
            </div>
          </motion.div>

          {/* Right - Login Card */}
          <motion.div
            initial={{ x: 30, opacity: 0 }}
            animate={{ x: 0, opacity: 1 }}
            transition={{ duration: 0.6, delay: 0.3 }}
            className="order-1 lg:order-2 flex justify-center"
          >
            <div className="w-full max-w-md">
              {/* 玻璃态卡片 */}
              <div className="relative">
                {/* 发光边框 */}
                <div className="absolute -inset-0.5 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 rounded-2xl opacity-30 blur" />

                <div className="relative bg-slate-900/80 backdrop-blur-xl rounded-2xl border border-white/10 p-8 shadow-2xl">
                  {/* Header */}
                  <div className="text-center mb-8">
                    <motion.div
                      initial={{ scale: 0.8, opacity: 0 }}
                      animate={{ scale: 1, opacity: 1 }}
                      transition={{ duration: 0.4, delay: 0.4 }}
                      className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 flex items-center justify-center shadow-lg shadow-purple-500/25"
                    >
                      <User className="w-8 h-8 text-white" />
                    </motion.div>
                    <h2 className="text-2xl font-bold text-white mb-2">
                      {isZh ? '欢迎回来' : 'Welcome Back'}
                    </h2>
                    <p className="text-gray-400">
                      {isZh ? '登录到您的 AI 工作空间' : 'Sign in to your AI workspace'}
                    </p>
                  </div>

                  {/* 邮箱密码登录表单 */}
                  <form onSubmit={handleSubmit} className="space-y-5">
                    <div className="space-y-2">
                      <Label htmlFor="email" className="text-gray-300 text-sm">
                        {isZh ? '邮箱地址' : 'Email Address'}
                      </Label>
                      <div className="relative group">
                        <Mail className="absolute left-4 top-1/2 transform -translate-y-1/2 text-gray-500 w-5 h-5 transition-colors group-focus-within:text-blue-400" />
                        <Input
                          id="email"
                          type="email"
                          placeholder={isZh ? 'name@company.com' : 'name@company.com'}
                          value={formData.email}
                          onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                            handleInputChange('email', e.target.value)
                          }
                          className="pl-12 h-12 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 focus:ring-blue-500/20 rounded-xl transition-all"
                          required
                        />
                      </div>
                    </div>

                    <div className="space-y-2">
                      <Label htmlFor="password" className="text-gray-300 text-sm">
                        {isZh ? '密码' : 'Password'}
                      </Label>
                      <div className="relative group">
                        <Lock className="absolute left-4 top-1/2 transform -translate-y-1/2 text-gray-500 w-5 h-5 transition-colors group-focus-within:text-blue-400" />
                        <Input
                          id="password"
                          type={showPassword ? 'text' : 'password'}
                          placeholder={isZh ? '输入您的密码' : 'Enter your password'}
                          value={formData.password}
                          onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                            handleInputChange('password', e.target.value)
                          }
                          className="pl-12 pr-12 h-12 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 focus:ring-blue-500/20 rounded-xl transition-all"
                          required
                        />
                        <button
                          type="button"
                          onClick={() => setShowPassword(!showPassword)}
                          className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300 transition-colors"
                        >
                          {showPassword ? (
                            <EyeOff className="w-5 h-5" />
                          ) : (
                            <Eye className="w-5 h-5" />
                          )}
                        </button>
                      </div>
                    </div>

                    {/* 主登录按钮 */}
                    <motion.button
                      type="submit"
                      disabled={isLoading}
                      whileHover={{ scale: 1.02 }}
                      whileTap={{ scale: 0.98 }}
                      className="w-full h-12 bg-gradient-to-r from-blue-600 via-purple-600 to-pink-600 hover:from-blue-500 hover:via-purple-500 hover:to-pink-500 text-white font-semibold rounded-xl shadow-lg shadow-purple-500/25 transition-all duration-300 flex items-center justify-center gap-2 disabled:opacity-50"
                    >
                      {isLoading ? (
                        <>
                          <div className="animate-spin rounded-full h-5 w-5 border-2 border-white border-t-transparent" />
                          <span>{isZh ? '登录中...' : 'Signing in...'}</span>
                        </>
                      ) : (
                        <>
                          <span>{isZh ? '登录' : 'Sign In'}</span>
                          <ArrowRight className="w-5 h-5" />
                        </>
                      )}
                    </motion.button>
                  </form>

                  {/* 第三方登录按钮 */}
                  <div className="mt-6 grid grid-cols-2 gap-3">
                    <motion.button
                      onClick={handleGoogleLogin}
                      disabled={isLoading}
                      whileHover={{ scale: 1.02 }}
                      whileTap={{ scale: 0.98 }}
                      className="h-12 bg-white/5 hover:bg-white/10 border border-white/10 hover:border-white/20 text-white font-medium rounded-xl transition-all duration-300 flex items-center justify-center gap-2 disabled:opacity-50"
                    >
                      <Chrome className="h-5 w-5 text-red-400" />
                      <span className="text-sm">Google</span>
                    </motion.button>

                    <motion.button
                      onClick={handleGithubLogin}
                      disabled={isLoading}
                      whileHover={{ scale: 1.02 }}
                      whileTap={{ scale: 0.98 }}
                      className="h-12 bg-white/5 hover:bg-white/10 border border-white/10 hover:border-white/20 text-white font-medium rounded-xl transition-all duration-300 flex items-center justify-center gap-2 disabled:opacity-50"
                    >
                      <Github className="h-5 w-5 text-gray-300" />
                      <span className="text-sm">GitHub</span>
                    </motion.button>
                  </div>

                  {/* 分隔线 */}
                  <div className="relative my-6">
                    <div className="absolute inset-0 flex items-center">
                      <div className="w-full border-t border-white/10" />
                    </div>
                    <div className="relative flex justify-center text-sm">
                      <span className="px-4 bg-slate-900/80 text-gray-500">
                        {isZh ? '或使用' : 'Or continue with'}
                      </span>
                    </div>
                  </div>

                  {/* 钱包登录 */}
                  {SHOW_WALLET && (
                    <div className="space-y-3">
                      <motion.button
                        onClick={() => handleWalletLogin('metamask')}
                        disabled={walletLoading !== null || aptosLoading}
                        whileHover={{ scale: 1.02 }}
                        whileTap={{ scale: 0.98 }}
                        className="w-full h-12 bg-white/5 hover:bg-white/10 border border-white/10 hover:border-white/20 text-white font-medium rounded-xl transition-all duration-300 flex items-center justify-center gap-3 disabled:opacity-50"
                      >
                        <Wallet className="h-5 w-5 text-blue-400" />
                        <span>{isZh ? 'MetaMask 钱包' : 'MetaMask Wallet'}</span>
                      </motion.button>

                      <p className="text-xs text-gray-500 text-center">
                        {isZh ? '支持 MetaMask、Coinbase、Trust 等主流钱包' : 'Supports MetaMask, Coinbase, Trust and more'}
                      </p>
                    </div>
                  )}
                </div>
              </div>
            </div>
          </motion.div>
        </div>
      </div>

      {/* 钱包用户信息收集弹窗 */}
      {walletData && (
        <WalletUserInfoModal
          isOpen={showUserInfoModal}
          onClose={() => {
            setShowUserInfoModal(false);
            setShouldBindExisting(false);
          }}
          defaultBindToExisting={shouldBindExisting}
          onSubmit={async (userInfo) => {
            try {
              const result = await updateUserInfo(userInfo);
              if (result?.access_token) {
                const successMsg = userInfo.bindToExisting
                  ? (isZh ? '钱包绑定成功，正在跳转...' : 'Wallet bound successfully, redirecting...')
                  : (isZh ? '账户创建成功，正在跳转...' : 'Account created, redirecting...');
                toast.success(successMsg);
                setTimeout(() => {
                  window.location.href = '/console/dashboard';
                }, 500);
                return;
              }
              const emailHint = result?.user?.email || userInfo.email;
              toast.info(isZh ? '账户已创建，请使用邮箱和密码登录' : 'Account created. Please sign in with email & password');
              navigation.push('/auth/login', { state: { emailHint } } as any);
            } catch (error: any) {
              if (error?.message?.startsWith('USER_EXISTS:')) {
                setShouldBindExisting(true);
                return;
              }
              toast.error(error?.message || 'Failed');
            }
          }}
          walletAddress={walletData.address}
          walletProvider={walletData.provider}
          loading={connecting}
          suggestEmail={walletData.suggestEmail}
        />
      )}

      {/* 钱包绑定弹窗 */}
      {currentUser && (
        <WalletBindingModal
          isOpen={showWalletBinding}
          onClose={() => {
            setShowWalletBinding(false);
            setCurrentUser(null);
          }}
          onBind={handleWalletBind}
          userId={currentUser.id}
          userEmail={currentUser.email}
          loading={connecting}
        />
      )}
    </div>
  );
}
