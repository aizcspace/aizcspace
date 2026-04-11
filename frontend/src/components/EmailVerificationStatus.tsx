import { useState, useEffect } from 'react';
import { Button } from './ui/button';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { Mail, CheckCircle, AlertCircle, RefreshCw } from 'lucide-react';

interface EmailVerificationStatusProps {
  userId: string;
  userEmail?: string;
  onVerified?: () => void;
}

export function EmailVerificationStatus({
  userId,
  userEmail,
  onVerified
}: EmailVerificationStatusProps) {
  const [verificationStatus, setVerificationStatus] = useState<{
    emailVerified: boolean;
    needsVerification: boolean;
    email: string;
  } | null>(null);
  const [loading, setLoading] = useState(true);
  const [resending, setResending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 检查EMAIL验证状态
  const checkVerificationStatus = async () => {
    try {
      setLoading(true);
      setError(null);
      
      const response = await fetch(`/api/auth/user/email-verification/${userId}`);
      if (!response.ok) {
        throw new Error('检查验证状态失败');
      }
      
      const data = await response.json();
      setVerificationStatus(data);
      
      // 如果已验证，调用回调
      if (data.emailVerified && onVerified) {
        onVerified();
      }
    } catch (error: any) {
      console.error('检查EMAIL验证状态失败:', error);
      setError(error.message);
    } finally {
      setLoading(false);
    }
  };

  // 重新发送验证邮件
  const resendVerification = async () => {
    try {
      setResending(true);
      setError(null);
      
      const response = await fetch('/api/auth/user/resend-verification', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ userId }),
      });
      
      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || '重新发送验证邮件失败');
      }
      
      // 重新检查状态
      await checkVerificationStatus();
    } catch (error: any) {
      console.error('重新发送验证邮件失败:', error);
      setError(error.message);
    } finally {
      setResending(false);
    }
  };

  useEffect(() => {
    checkVerificationStatus();
  }, [userId]);

  if (loading) {
    return (
      <Card className="w-full max-w-md">
        <CardContent className="p-6">
          <div className="flex items-center justify-center space-x-2">
            <RefreshCw className="h-4 w-4 animate-spin" />
            <span>检查验证状态...</span>
          </div>
        </CardContent>
      </Card>
    );
  }

  if (!verificationStatus) {
    return (
      <Card className="w-full max-w-md">
        <CardContent className="p-6">
          <div className="flex items-center space-x-2 text-red-600">
            <AlertCircle className="h-4 w-4" />
            <span>无法获取验证状态</span>
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle className="text-lg flex items-center space-x-2">
          <Mail className="h-5 w-5" />
          <span>邮箱验证</span>
        </CardTitle>
      </CardHeader>
      
      <CardContent>
        {verificationStatus.emailVerified ? (
          // 已验证
          <div className="space-y-4">
            <div className="flex items-center space-x-2 text-green-600 bg-green-50 p-3 rounded-lg">
              <CheckCircle className="h-5 w-5" />
              <span className="font-medium">邮箱已验证</span>
            </div>
            <div className="text-sm text-gray-600">
              您的邮箱 <strong>{verificationStatus.email || userEmail}</strong> 已验证成功
            </div>
          </div>
        ) : (
          // 需要验证
          <div className="space-y-4">
            <div className="flex items-center space-x-2 text-orange-600 bg-orange-50 p-3 rounded-lg">
              <AlertCircle className="h-5 w-5" />
              <span className="font-medium">需要验证邮箱</span>
            </div>
            
            <div className="text-sm text-gray-600">
              我们已向 <strong>{verificationStatus.email || userEmail}</strong> 发送了验证邮件
            </div>
            
            <div className="text-xs text-gray-500">
              请检查您的邮箱（包括垃圾邮件文件夹），点击验证链接完成验证
            </div>
            
            {error && (
              <div className="text-sm text-red-600 bg-red-50 p-2 rounded">
                {error}
              </div>
            )}
            
            <div className="pt-2">
              <Button
                onClick={resendVerification}
                disabled={resending}
                className="w-full"
                variant="outline"
              >
                {resending ? (
                  <>
                    <RefreshCw className="h-4 w-4 animate-spin mr-2" />
                    正在发送...
                  </>
                ) : (
                  '重新发送验证邮件'
                )}
              </Button>
            </div>
            
            <div className="text-xs text-gray-500 text-center">
              验证完成后，请刷新页面
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
