import { useState, useCallback } from 'react';
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { toast } from 'sonner';
import { useNavigationAdapter } from '@/packages/core/platform';

export function useAptosAuth() {
  const { account, signMessage, connected, connect, disconnect } = useWallet();
  const [loading, setLoading] = useState(false);
  const navigation = useNavigationAdapter();

  const loginWithAptos = useCallback(async () => {
    if (!connected || !account) {
      toast.error('请先连接APTOS钱包');
      return false;
    }

    setLoading(true);
    try {
      // 1. 获取nonce
      const nonceRes = await fetch('/api/auth/aptos/nonce', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ address: account.address })
      });

      if (!nonceRes.ok) {
        throw new Error('获取nonce失败');
      }

      const { nonce } = await nonceRes.json();

      // 2. 构造签名消息
      const message = `欢迎登录 AIZC 矿工平台\n\n请签名以验证您的身份\n\nNonce: ${nonce}\nAddress: ${account.address}`;

      // 3. 请求签名
      const response = await signMessage({ message, nonce });

      // 4. 验证签名并登录
      const verifyRes = await fetch('/api/auth/aptos/verify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          address: account.address,
          signature: response.signature,
          fullMessage: response.fullMessage || { message, address: account.address }
        })
      });

      if (!verifyRes.ok) {
        const error = await verifyRes.json();
        throw new Error(error.error || '登录失败');
      }

      const { user } = await verifyRes.json();

      toast.success('登录成功！');
      console.log('✅ APTOS登录成功:', user);

      // 跳转到矿工控制台
      navigation.push('/miner/dashboard');
      return true;

    } catch (error: any) {
      console.error('APTOS登录失败:', error);
      toast.error(error.message || '登录失败，请重试');
      return false;
    } finally {
      setLoading(false);
    }
  }, [account, connected, signMessage, navigation]);

  const logoutAptos = useCallback(async () => {
    try {
      await disconnect();
      // 清除后端会话
      await fetch('/api/auth/logout', {
        method: 'POST',
        credentials: 'include'
      });
      toast.success('已退出登录');
      navigation.replace('/login');
    } catch (error) {
      console.error('退出登录失败:', error);
    }
  }, [disconnect, navigation]);

  return {
    loginWithAptos,
    logoutAptos,
    loading,
    connected,
    account,
    connect
  };
}
