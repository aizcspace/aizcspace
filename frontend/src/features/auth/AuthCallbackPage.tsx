import { useEffect, useState, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { toast } from 'sonner';
import { CheckCircle, AlertCircle } from 'lucide-react';

import { Button } from '../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { useLanguage } from '../../context/LanguageContext';
import { API_CONFIG } from '../../services/api-simple';

export function AuthCallbackPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [searchParams] = useSearchParams();
  const [status, setStatus] = useState<'loading' | 'success' | 'error'>('loading');
  const [errorMessage, setErrorMessage] = useState('');
  const processingRef = useRef(false);

  useEffect(() => {
    // 防止重复处理
    if (processingRef.current) {
      console.log('Callback already processing, skipping...');
      return;
    }

    const code = searchParams.get('code');
    if (!code) {
      return;
    }

    processingRef.current = true;
    handleCallback();
  }, [searchParams]);

  const handleCallback = async () => {
    try {
      const code = searchParams.get('code');
      const state = searchParams.get('state');
      const error = searchParams.get('error');

      if (error) {
        throw new Error(`Authentication error: ${error}`);
      }

      if (!code) {
        throw new Error('No authorization code received');
      }

      console.log('Processing callback with code:', code.substring(0, 10) + '...');

      // 解析state参数
      let stateData: any = {};
      try {
        stateData = state ? JSON.parse(state) : {};
      } catch (e) {
        console.warn('Failed to parse state parameter');
      }

      // 交换授权码获取token
      // 注意：前端是公开客户端，不应该使用 client_secret
      const tokenResponse = await fetch(`${import.meta.env.VITE_KEYCLOAK_URL}/realms/${import.meta.env.VITE_KEYCLOAK_REALM}/protocol/openid-connect/token`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded',
        },
        body: new URLSearchParams({
          grant_type: 'authorization_code',
          client_id: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
          // 公开客户端不应该使用 client_secret
          code: code,
          redirect_uri: `${window.location.origin}/auth/callback`,
        }),
      });

      if (!tokenResponse.ok) {
        const errorText = await tokenResponse.text();
        console.error('Token exchange error:', tokenResponse.status, errorText);
        throw new Error(`Failed to exchange authorization code: ${tokenResponse.status} ${errorText}`);
      }

      const tokenData = await tokenResponse.json();
      console.log('Token response:', { ...tokenData, access_token: tokenData.access_token?.substring(0, 20) + '...', refresh_token: tokenData.refresh_token?.substring(0, 20) + '...' });
      const { access_token, refresh_token } = tokenData;

      // 获取用户信息
      const userinfoUrl = `${import.meta.env.VITE_KEYCLOAK_URL}/realms/${import.meta.env.VITE_KEYCLOAK_REALM}/protocol/openid-connect/userinfo`;
      console.log('Fetching userinfo from:', userinfoUrl);
      console.log('Access token (first 50 chars):', access_token?.substring(0, 50) + '...');

      const userResponse = await fetch(userinfoUrl, {
        headers: {
          'Authorization': `Bearer ${access_token}`,
        },
      });

      if (!userResponse.ok) {
        const errorText = await userResponse.text();
        console.error('Userinfo error:', userResponse.status, errorText);
        throw new Error(`Failed to get user information: ${userResponse.status} ${errorText}`);
      }

      const userInfo = await userResponse.json();
      console.log('Userinfo response:', userInfo);

      // 检查必需的字段
      if (!userInfo.sub) {
        console.error('Userinfo missing sub field:', userInfo);
        throw new Error('Invalid user information: missing user ID');
      }

      // OAuth 登录（Google/GitHub）不强制设置密码，用户可以在个人中心设置
      // 只有钱包登录才强制要求设置密码
      const provider = stateData.provider || 'oauth';
      const isWalletLogin = provider === 'wallet';

      if (isWalletLogin) {
        // 钱包登录：检查是否需要设置密码
        const needsPasswordSetup = await checkPasswordSetupRequired(userInfo.sub, access_token);

        if (needsPasswordSetup) {
          // 跳转到密码设置页面
          navigation.push('/auth/password-setup', {
            state: {
              userInfo: {
                id: userInfo.sub,
                name: userInfo.name || userInfo.preferred_username,
                email: userInfo.email,
                provider: provider,
              },
              accessToken: access_token,
              refreshToken: refresh_token,
            }
          });
          return;
        }
      }

      // 调用后端 sync-user，获取平台 JWT（含 AIZC 钱包地址）
      let platformToken = access_token;
      let platformUserId = userInfo.sub;
      let aizcAddress = '';
      let arbitrumAddress = '';

      try {
        const syncResp = await fetch(`${API_CONFIG.BASE_URL}/api/v1/auth/sync-user`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ access_token }),
        });

        if (syncResp.ok) {
          const syncData = await syncResp.json();
          platformToken = syncData.access_token || access_token;
          platformUserId = syncData.user_id || userInfo.sub;
          aizcAddress = syncData.aizc_address || '';
          arbitrumAddress = syncData.arbitrum_address || '';
        } else {
          console.warn('sync-user failed, using keycloak token directly', await syncResp.text());
        }
      } catch (syncError) {
        console.warn('sync-user request failed, using keycloak token directly', syncError);
      }

      // 保存平台认证信息
      const authData = {
        baseUrl: API_CONFIG.BASE_URL,
        accessToken: platformToken,
        refreshToken: refresh_token,
        userId: platformUserId,
        userInfo: {
          id: platformUserId,
          email: userInfo.email,
          name: userInfo.name || userInfo.preferred_username,
          is_superuser: false,
          provider: provider,
          aizc_address: aizcAddress,
          arbitrum_address: arbitrumAddress,
        },
        isAuthenticated: true,
      };

      localStorage.setItem('r2r_auth', JSON.stringify(authData));
      localStorage.removeItem('r2r_logout');

      // 触发认证状态变化事件
      window.dispatchEvent(new CustomEvent('authChange'));

      setStatus('success');
      toast.success(isZh ? '登录成功！' : 'Login successful!');

      // 延迟跳转
      setTimeout(() => {
        navigation.push(stateData.returnTo || '/console/dashboard');
      }, 1500);
    } catch (error: any) {
      console.error('Authentication callback error:', error);
      const errorMessage = error instanceof Error ? error.message : error?.message || error?.detail || '登录失败';
      setErrorMessage(errorMessage);
      setStatus('error');
      toast.error(isZh ? `登录失败：${errorMessage}` : `Login failed: ${errorMessage}`);
    }
  };

  const checkPasswordSetupRequired = async (userId: string, accessToken: string): Promise<boolean> => {
    try {
      // 调用后端API检查用户是否需要设置密码
      const response = await fetch(`${API_CONFIG.BASE_URL}/api/v1/auth/check-password-setup?user_id=${userId}`, {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${accessToken}`,
        },
      });

      if (response.ok) {
        const data = await response.json();
        return data.needsPasswordSetup || false;
      }
    } catch (error) {
      console.warn('Failed to check password setup requirement:', error);
    }

    // 默认返回true，要求设置密码
    return true;
  };

  const handleRetry = () => {
    navigation.replace('/auth/login');
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          {status === 'loading' && (
            <div className="mx-auto mb-4 w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center">
              <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
            </div>
          )}
          {status === 'success' && (
            <div className="mx-auto mb-4 w-12 h-12 bg-green-100 rounded-full flex items-center justify-center">
              <CheckCircle className="w-6 h-6 text-green-600" />
            </div>
          )}
          {status === 'error' && (
            <div className="mx-auto mb-4 w-12 h-12 bg-red-100 rounded-full flex items-center justify-center">
              <AlertCircle className="w-6 h-6 text-red-600" />
            </div>
          )}

          <CardTitle className="text-2xl font-bold text-gray-900">
            {status === 'loading' && (isZh ? '处理登录中...' : 'Processing login...')}
            {status === 'success' && (isZh ? '登录成功' : 'Login Successful')}
            {status === 'error' && (isZh ? '登录失败' : 'Login Failed')}
          </CardTitle>
        </CardHeader>

        <CardContent className="text-center">
          {status === 'loading' && (
            <p className="text-gray-600">
              {isZh ? '正在验证您的身份，请稍候...' : 'Verifying your identity, please wait...'}
            </p>
          )}

          {status === 'success' && (
            <div className="space-y-4">
              <p className="text-gray-600">
                {isZh ? '登录成功！正在跳转到控制台...' : 'Login successful! Redirecting to console...'}
              </p>
              <div className="animate-pulse">
                <div className="h-2 bg-blue-200 rounded-full">
                  <div className="h-2 bg-blue-600 rounded-full animate-pulse"></div>
                </div>
              </div>
            </div>
          )}

          {status === 'error' && (
            <div className="space-y-4">
              <p className="text-red-600">
                {isZh ? '登录过程中出现错误：' : 'An error occurred during login:'}
              </p>
              <p className="text-sm text-gray-600 bg-gray-50 p-3 rounded">
                {errorMessage}
              </p>
              <Button onClick={handleRetry} className="w-full">
                {isZh ? '重新登录' : 'Try Again'}
              </Button>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
