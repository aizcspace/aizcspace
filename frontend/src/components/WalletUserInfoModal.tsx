import React, { useState } from 'react';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { X, Mail, Lock, User, Wallet, Copy, Check } from 'lucide-react';

interface WalletUserInfoModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (data: { email: string; password: string; name: string; bindToExisting?: boolean }) => Promise<void>;
  walletAddress: string;
  walletProvider: string;
  loading?: boolean;
  defaultBindToExisting?: boolean; // ✅ 允许外部设置默认绑定模式
  suggestEmail?: string; // ✅ 建议的邮箱地址（从数据库或后端返回）
}

export function WalletUserInfoModal({
  isOpen,
  onClose,
  onSubmit,
  walletAddress,
  walletProvider,
  loading = false,
  defaultBindToExisting = false,
  suggestEmail
}: WalletUserInfoModalProps) {
  // ✅ 添加绑定模式切换（支持外部默认值）
  const [bindToExisting, setBindToExisting] = useState(defaultBindToExisting);
  
  // ✅ 当 defaultBindToExisting（来自父组件）变化时，才同步内部模式；不因本地切换而回跳
  React.useEffect(() => {
    if (defaultBindToExisting !== undefined) {
      // 如果是从外部自动切换（比如检测到用户已存在）
      if (defaultBindToExisting && !bindToExisting) {
        setModeSwitchNotice('检测到该邮箱已注册，已自动切换到绑定模式');
        setTimeout(() => setModeSwitchNotice(null), 5000);
      }
      setBindToExisting(defaultBindToExisting);
      setFormData(prev => ({
        ...prev,
        password: '',
        confirmPassword: ''
      }));
    }
  }, [defaultBindToExisting]);
  
  // ✅ 当 suggestEmail 变化时，预填充邮箱（仅在弹窗打开且邮箱为空时）
  React.useEffect(() => {
    if (isOpen && suggestEmail && !formData.email) {
      setFormData(prev => ({
        ...prev,
        email: suggestEmail
      }));
    }
  }, [isOpen, suggestEmail]); // 注意：formData.email 不在依赖数组中，避免无限循环
  
  const [formData, setFormData] = useState({
    email: suggestEmail || '', // ✅ 初始化时使用 suggestEmail
    password: '',
    confirmPassword: '',
    name: ''
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [modeSwitchNotice, setModeSwitchNotice] = useState<string | null>(null); // ✅ 模式切换提示
  const [copied, setCopied] = useState(false); // ✅ 复制状态

  const validateForm = () => {
    const newErrors: Record<string, string> = {};

    if (!formData.email) {
      newErrors.email = '邮箱不能为空';
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.email)) {
      newErrors.email = '请输入有效的邮箱地址';
    }

    if (!formData.password) {
      newErrors.password = '密码不能为空';
    } else if (formData.password.length < 6) {
      newErrors.password = '密码至少需要6个字符';
    }

    // ✅ 只有创建新账号时才验证确认密码和姓名
    if (!bindToExisting) {
      if (formData.password !== formData.confirmPassword) {
        newErrors.confirmPassword = '两次输入的密码不一致';
      }

      if (!formData.name) {
        newErrors.name = '姓名不能为空';
      }
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    try {
      await onSubmit({
        email: formData.email,
        password: formData.password,
        name: formData.name || '', // ✅ 绑定现有账号时，name可以为空
        bindToExisting: bindToExisting // ✅ 传递绑定模式
      });
    } catch (error) {
      console.error('提交用户信息失败:', error);
    }
  };

  const handleInputChange = (field: string, value: string) => {
    setFormData(prev => ({ ...prev, [field]: value }));
    // 清除对应字段的错误
    if (errors[field]) {
      setErrors(prev => ({ ...prev, [field]: '' }));
    }
    
    // ✅ 实时验证邮箱格式
    if (field === 'email' && value) {
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      if (!emailRegex.test(value)) {
        setErrors(prev => ({ ...prev, email: '请输入有效的邮箱地址' }));
      }
    }
    
    // ✅ 实时验证密码长度
    if (field === 'password' && value && !bindToExisting) {
      if (value.length > 0 && value.length < 6) {
        setErrors(prev => ({ ...prev, password: '密码至少需要6个字符' }));
      } else if (formData.confirmPassword && value !== formData.confirmPassword) {
        setErrors(prev => ({ ...prev, confirmPassword: '两次输入的密码不一致' }));
      } else {
        setErrors(prev => ({ ...prev, password: '', confirmPassword: '' }));
      }
    }
    
    // ✅ 实时验证确认密码
    if (field === 'confirmPassword' && value && !bindToExisting) {
      if (formData.password && value !== formData.password) {
        setErrors(prev => ({ ...prev, confirmPassword: '两次输入的密码不一致' }));
      } else {
        setErrors(prev => ({ ...prev, confirmPassword: '' }));
      }
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-semibold">
              {bindToExisting ? '绑定现有账号' : '完善用户信息'}
            </CardTitle>
            <Button
              variant="ghost"
              size="sm"
              onClick={onClose}
              className="h-8 w-8 p-0"
            >
              <X className="h-4 w-4" />
            </Button>
          </div>
          <p className="text-sm text-gray-600 mt-2">
            {bindToExisting 
              ? '请输入您的邮箱和密码，将钱包绑定到现有账号'
              : suggestEmail
                ? `检测到该钱包曾关联邮箱 ${suggestEmail}，请输入邮箱和密码以重新创建账户或绑定现有账号`
                : '账户不存在或已删除，请输入邮箱和密码以创建新账户或绑定现有账号'}
          </p>
          {/* ✅ 模式切换提示横幅 */}
          {modeSwitchNotice && (
            <div className="mt-3 p-3 bg-yellow-50 border border-yellow-200 rounded-lg animate-pulse">
              <div className="flex items-center space-x-2">
                <div className="flex-shrink-0">
                  <svg className="h-5 w-5 text-yellow-600" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
                  </svg>
                </div>
                <p className="text-sm text-yellow-800 flex-1">{modeSwitchNotice}</p>
                <button
                  type="button"
                  onClick={() => setModeSwitchNotice(null)}
                  className="text-yellow-600 hover:text-yellow-800"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            </div>
          )}
          
          {/* ✅ 添加模式切换按钮 */}
          <div className="mt-3">
            <button
              type="button"
              onClick={() => {
                setBindToExisting(!bindToExisting);
                setErrors({});
                setModeSwitchNotice(null); // 清除提示
                setFormData(prev => ({
                  ...prev,
                  confirmPassword: '',
                  name: bindToExisting ? prev.name : '', // 切换模式时清空name，保留邮箱和密码
                  // 保留邮箱和密码，方便用户切换
                }));
              }}
              className="text-xs text-blue-600 hover:text-blue-800 underline transition-colors"
            >
              {bindToExisting ? '创建新账号' : '绑定现有账号'}
            </button>
          </div>
        </CardHeader>
        
        <CardContent>
          {/* 钱包信息显示 */}
          <div className="mb-6 p-3 bg-gradient-to-r from-blue-50 to-purple-50 rounded-lg border border-blue-200">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-2 text-sm text-blue-700">
                <Wallet className="h-4 w-4" />
                <span className="font-medium">已连接钱包: {walletProvider}</span>
              </div>
              <button
                type="button"
                onClick={async () => {
                  try {
                    await navigator.clipboard.writeText(walletAddress);
                    setCopied(true);
                    setTimeout(() => setCopied(false), 2000);
                  } catch (err) {
                    console.error('复制失败:', err);
                  }
                }}
                className="text-xs text-blue-600 hover:text-blue-800 underline flex items-center space-x-1 transition-colors"
                title="复制钱包地址"
              >
                {copied ? (
                  <>
                    <Check className="h-3 w-3" />
                    <span>已复制</span>
                  </>
                ) : (
                  <>
                    <Copy className="h-3 w-3" />
                    <span>复制</span>
                  </>
                )}
              </button>
            </div>
            <div className="text-xs text-blue-600 mt-1 font-mono break-all">
              {walletAddress}
            </div>
            {!bindToExisting && (
              <div className="text-xs text-orange-600 mt-2 flex items-center space-x-1">
                <svg className="h-3 w-3" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
                </svg>
                <span>请确保邮箱地址正确</span>
              </div>
            )}
          </div>

          <form onSubmit={handleSubmit} className="space-y-4">
            {/* ✅ 姓名 - 只在创建新账号时显示 */}
            {!bindToExisting && (
              <div>
                <Label htmlFor="name" className="text-sm font-medium">
                  <User className="h-4 w-4 inline mr-1" />
                  姓名 *
                </Label>
                <Input
                  id="name"
                  type="text"
                  value={formData.name}
                  onChange={(e) => handleInputChange('name', e.target.value)}
                  placeholder="请输入您的姓名"
                  className={errors.name ? 'border-red-500 focus:ring-red-500' : 'focus:ring-blue-500'}
                  disabled={loading}
                  autoComplete="name"
                />
                {errors.name && (
                  <p className="text-red-500 text-xs mt-1">{errors.name}</p>
                )}
              </div>
            )}

            {/* 邮箱 */}
            <div>
              <Label htmlFor="email" className="text-sm font-medium">
                <Mail className="h-4 w-4 inline mr-1" />
                邮箱地址 *
              </Label>
              <Input
                id="email"
                type="email"
                value={formData.email}
                onChange={(e) => handleInputChange('email', e.target.value)}
                placeholder="请输入您的邮箱地址"
                className={errors.email ? 'border-red-500 focus:ring-red-500' : 'focus:ring-blue-500'}
                disabled={loading}
                autoComplete="email"
              />
              {errors.email && (
                <p className="text-red-500 text-xs mt-1">{errors.email}</p>
              )}
            </div>

            {/* ✅ 密码 */}
            <div>
              <Label htmlFor="password" className="text-sm font-medium">
                <Lock className="h-4 w-4 inline mr-1" />
                {bindToExisting ? '密码 *' : '设置密码 *'}
              </Label>
              <Input
                id="password"
                type="password"
                value={formData.password}
                onChange={(e) => handleInputChange('password', e.target.value)}
                placeholder={bindToExisting ? '请输入您的密码' : '请设置您的密码（至少6个字符）'}
                className={errors.password ? 'border-red-500 focus:ring-red-500' : 'focus:ring-blue-500'}
                disabled={loading}
                autoComplete={bindToExisting ? 'current-password' : 'new-password'}
              />
              {errors.password && (
                <p className="text-red-500 text-xs mt-1">{errors.password}</p>
              )}
            </div>

            {/* ✅ 确认密码 - 只在创建新账号时显示 */}
            {!bindToExisting && (
              <div>
                <Label htmlFor="confirmPassword" className="text-sm font-medium">
                  <Lock className="h-4 w-4 inline mr-1" />
                  确认密码 *
                </Label>
                <Input
                  id="confirmPassword"
                  type="password"
                  value={formData.confirmPassword}
                  onChange={(e) => handleInputChange('confirmPassword', e.target.value)}
                  placeholder="请再次输入密码"
                  className={errors.confirmPassword ? 'border-red-500 focus:ring-red-500' : 'focus:ring-blue-500'}
                  disabled={loading}
                  autoComplete="new-password"
                />
                {errors.confirmPassword && (
                  <p className="text-red-500 text-xs mt-1">{errors.confirmPassword}</p>
                )}
              </div>
            )}

            {/* 提交按钮 */}
            <div className="pt-4">
              <Button
                type="submit"
                className="w-full bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 transition-all duration-200 disabled:opacity-50 disabled:cursor-not-allowed"
                disabled={loading}
              >
                {loading ? (
                  <>
                    <div className="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
                    <span>{bindToExisting ? '正在绑定...' : '正在创建账户...'}</span>
                  </>
                ) : (
                  <span className="flex items-center justify-center">
                    {bindToExisting ? (
                      <>
                        <Lock className="h-4 w-4 mr-2" />
                        绑定账号
                      </>
                    ) : (
                      <>
                        <User className="h-4 w-4 mr-2" />
                        完成注册
                      </>
                    )}
                  </span>
                )}
              </Button>
            </div>
            
            {/* 帮助提示 */}
            {bindToExisting && (
              <div className="mt-3 p-2 bg-blue-50 border border-blue-200 rounded-lg">
                <p className="text-xs text-blue-700">
                  💡 忘记密码？请使用邮箱密码登录页面的"忘记密码"功能
                </p>
              </div>
            )}
          </form>

          <div className="mt-4 text-xs text-gray-500 text-center">
            此信息将用于账户管理和服务通知
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
