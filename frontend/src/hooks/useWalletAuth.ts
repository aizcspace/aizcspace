import { useState } from 'react';
import { apiClient } from '../services/api-simple';
import { useLanguage } from '../context/LanguageContext';
import { useAuthStore } from '../stores/authStore';
import { config } from '../lib/wagmi';
import { signMessage, connect, disconnect, getAccount } from '@wagmi/core';
import { injected, walletConnect, coinbaseWallet } from 'wagmi/connectors';
import { vertexWallet } from '../services/vertexWallet';
import {
  createAuthData,
  saveAuthData,
  isAdmin,
  emitAuthChange,
  setAuthCookie,
  clearAuthData,
} from '../utils/auth';

export function useWalletAuth() {
  const { isZh } = useLanguage();
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showUserInfoModal, setShowUserInfoModal] = useState(false);
  const [walletData, setWalletData] = useState<{
    address: string;
    provider: string;
    chainId: number;
    suggestEmail?: string;
  } | null>(null);

  // 添加连接锁定状态
  const [isConnecting, setIsConnecting] = useState(false);

  const completeLogin = async (verify: any, address: string, provider: string, chainId: number) => {
    // 检查响应中的 _clearAuthCache 字段，如果存在则清除旧的认证信息
    if (verify._clearAuthCache === true) {
      console.log('🧹 completeLogin: 清除旧的认证信息');
      clearAuthData();
    }

    // 使用统一的认证数据格式
    const authData = createAuthData({
      accessToken: verify.access_token,
      refreshToken: verify.refresh_token,
      userId: verify.user?.id || address,
      userInfo: verify.user,
      expiresIn: verify.expires_in,
      chainId: chainId,
      walletProvider: provider,
    });

    // 保存认证信息
    saveAuthData(authData);

    // 设置 Cookie 便于同域共享
    setAuthCookie(verify.access_token);

    // 通过 postMessage 广播 Token 给同源/受信前端
    try {
      if (typeof window !== 'undefined') {
        const message = {
          type: 'AIHUB_AUTH_TOKEN',
          payload: {
            accessToken: verify.access_token,
            refreshToken: verify.refresh_token || null,
            address,
            chainId,
            walletProvider: provider,
            issuedAt: Date.now(),
          }
        };
        window.postMessage(message, window.location.origin);
      }
    } catch (e) {
      console.warn('⚠️ postMessage 广播 Token 失败:', e);
    }

    // 同步到全局认证状态
    try {
      const login = useAuthStore.getState().login;
      const isAdminUser = isAdmin(verify.user);

      const userData = {
        id: verify.user?.id || address,
        email: verify.user?.email || '',
        name: verify.user?.name || 'Wallet User',
        role: isAdminUser ? 'admin' : 'user' as 'user' | 'admin',
        address,
        walletProvider: provider as any,
        is_superuser: isAdminUser
      };

      console.log('🔑 钱包登录 - 同步到认证状态:', userData);
      await login(userData);

      // 触发认证状态变化事件（只触发一次）
      emitAuthChange();

      console.log('🔑 钱包登录 - 认证状态已同步');
    } catch (error) {
      console.warn('⚠️ 同步认证状态失败:', error);
    }

    // 返回完整的登录结果
    const loginResult = {
      address,
      user: {
        ...verify.user,
        access_token: verify.access_token,
        refresh_token: verify.refresh_token,
        chainId: chainId,
        walletProvider: provider as any
      },
      access_token: verify.access_token,
      refresh_token: verify.refresh_token,
      expires_in: verify.expires_in,
      token_type: verify.token_type || 'Bearer'
    };

    console.log('🔑 completeLogin 返回结果:', {
      hasAccessToken: !!loginResult.access_token,
      hasUser: !!loginResult.user,
      userId: loginResult.user?.id,
      address: loginResult.address
    });

    return loginResult;
  };

  const updateUserInfo = async (userInfo: { email: string; password: string; name: string; bindToExisting?: boolean }) => {
    try {
      console.log('📝 创建钱包用户:', userInfo, {
        bindToExisting: userInfo.bindToExisting || false
      });

      // 如果是 Vertex 钱包，使用 vertexWallet 服务
      if (walletData?.provider === 'vertex') {
        const result = await vertexWallet.createUserWithInfo(userInfo);

        // 使用 completeLogin 统一处理认证状态同步
        if (result.access_token && walletData) {
          const connection = vertexWallet.getConnection();
          if (connection) {
            await completeLogin(result, connection.address, 'vertex', connection.chainId);
          } else {
            // 如果无法获取连接信息，手动保存（降级方案）
            const authData = createAuthData({
              accessToken: result.access_token,
              refreshToken: result.refresh_token,
              userId: result.user?.id || walletData.address,
              userInfo: result.user,
              expiresIn: (result as any).expires_in,
              chainId: walletData.chainId,
              walletProvider: 'vertex',
            });
            saveAuthData(authData);

            // 同步到全局认证状态
            const login = useAuthStore.getState().login;
            await login({
              id: result.user?.id || walletData.address,
              email: result.user?.email || userInfo.email,
              name: result.user?.name || userInfo.name,
              role: 'user',
              address: walletData.address,
              walletProvider: 'vertex' as any
            });
            emitAuthChange();
          }
        }

        // 关闭弹窗
        setShowUserInfoModal(false);
        setWalletData(null);

        // 用户创建成功，返回结果用于后续跳转
        return result;
      }

      // 其他钱包：调用后端 API 创建钱包用户
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      if (!emailRegex.test(userInfo.email)) {
        throw new Error('请输入有效的邮箱地址');
      }
      const response = await fetch('/api/v1/auth/wallet/create-user', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          email: userInfo.email,
          password: userInfo.password,
          name: userInfo.name,
          bindToExisting: userInfo.bindToExisting || false,
          walletAddress: walletData?.address,
          walletProvider: walletData?.provider,
          chainId: walletData?.chainId
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));

        // 如果用户已存在，返回特殊错误
        if (response.status === 409 && (errorData?.suggestion === 'bind_existing_account' || errorData?.error === '用户已存在')) {
          throw new Error(`USER_EXISTS:${errorData.message || '该邮箱已被注册，请使用"绑定现有账号"功能'}`);
        }

        // 邮箱已存在，则提示走邮箱密码登录
        if (response.status === 409 && errorData?.needsPasswordLogin && errorData?.email) {
          setShowUserInfoModal(false);
          try { (window as any).toast?.info?.('该邮箱已注册，请改为邮箱+密码登录'); } catch {}
          return {
            success: false,
            user: { needsPasswordLogin: true, email: errorData.email }
          } as any;
        }

        throw new Error(errorData.message || errorData.error || '创建用户失败');
      }

      const result = await response.json();
      console.log('✅ 钱包用户创建成功:', result);

      // 如果有 access_token，使用 completeLogin 统一处理
      if (result.access_token && walletData) {
        await completeLogin(result, walletData.address, walletData.provider, walletData.chainId);
      } else {
        // 如果没有 access_token，手动保存（降级方案）
        const authData = createAuthData({
          accessToken: result.access_token || null,
          refreshToken: result.refresh_token,
          userId: result.user?.id || walletData?.address,
          userInfo: result.user,
          expiresIn: (result as any).expires_in,
          chainId: walletData?.chainId,
          walletProvider: walletData?.provider,
        });
        saveAuthData(authData);

        // 同步到全局认证状态
        const login = useAuthStore.getState().login;
        await login({
          id: result.user?.id || walletData?.address,
          email: result.user?.email || userInfo.email,
          name: result.user?.name || userInfo.name,
          role: 'user',
          address: walletData?.address,
          walletProvider: walletData?.provider as any
        });
        emitAuthChange();
      }

      // 关闭弹窗
      setShowUserInfoModal(false);
      setWalletData(null);

      // 用户创建成功，返回结果用于后续跳转
      return result;
    } catch (error) {
      console.error('❌ 创建钱包用户失败:', error);
      throw error;
    }
  };

  const connectAndLogin = async (provider: 'metamask' | 'walletconnect' | 'coinbase' | 'vertex' = 'metamask') => {
    // Vertex 钱包登录（使用独立的流程）
    if (provider === 'vertex') {
      return await connectVertexWallet();
    }

    // 在开始登录前，强制清除所有旧的认证信息
    console.log('🧹 钱包登录开始: 清除所有旧的认证信息');
    clearAuthData();

    // 严格的连接锁定检查
    if (connecting || isConnecting) {
      console.log('⚠️ 钱包连接正在进行中，请等待...');
      throw new Error('钱包连接正在进行中，请等待...');
    }

    // 设置双重锁定
    setConnecting(true);
    setIsConnecting(true);
    setError(null);

    try {
      console.log(`🔗 开始连接钱包: ${provider}`);
      console.log(`🔗 当前域名: ${window.location.origin}`);

      // 检查钱包环境
      if (typeof window === 'undefined') {
        throw new Error('窗口对象不可用');
      }

      if (!window.ethereum) {
        throw new Error('未检测到钱包，请安装 MetaMask 等钱包');
      }

      console.log('🔍 钱包环境检查通过');

      // 检查是否有 pending 的请求，如果有则先等待或清理
      try {
        // 先断开之前的连接，避免冲突
        await disconnect(config);
        console.log('🔌 已断开之前的连接');
        // 等待断开完成，确保清理干净
        await new Promise(resolve => setTimeout(resolve, 500));
      } catch (e) {
        console.log('🔌 无需断开连接:', e);
      }

      // 选择 connector
      let connector: any = injected();
      if (provider === 'walletconnect') {
        connector = walletConnect({
          projectId: import.meta.env.VITE_WC_PROJECT_ID || 'demo-project-id',
          showQrModal: true,
          metadata: {
            name: 'AI Innovation Hub',
            description: 'Login via WalletConnect',
            url: typeof window !== 'undefined' ? window.location.origin : 'http://localhost:3003',
            icons: ['https://walletconnect.com/walletconnect-logo.png'],
          }
        });
      }
      if (provider === 'coinbase') {
        connector = coinbaseWallet({
          appName: 'AI Innovation Hub',
          preference: { options: 'eoaOnly' }
        });
      }

      // 优先使用已连接账户，避免触发 "already pending"
      let connectResult: any;
      let accounts: string[] | undefined;
      try {
        accounts = await (window as any).ethereum?.request?.({ method: 'eth_accounts' });
      } catch {}

      if (accounts && accounts.length > 0) {
        // 已有连接，构造与 wagmi connect 一致的结果结构
        const chainIdNow = await (window as any).ethereum?.request?.({ method: 'eth_chainId' }).catch(() => null);
        connectResult = { accounts, chainId: chainIdNow ? parseInt(chainIdNow, 16) : undefined };
      } else {
        // 添加连接超时处理（60秒超时）
        try {
          const connectPromise = connect(config, { connector });
          const timeoutPromise = new Promise((_, reject) =>
            setTimeout(() => reject(new Error('连接超时，请重试')), 60000)
          );

          connectResult = await Promise.race([connectPromise, timeoutPromise]);
        } catch (connectError: any) {
          console.error('❌ wagmi connect() 失败:', connectError);
          // already pending: 等待钱包完成再复查账户
          if (String(connectError?.message || '').includes('already pending')) {
            await new Promise(r => setTimeout(r, 2000));
            try {
              accounts = await (window as any).ethereum?.request?.({ method: 'eth_accounts' });
            } catch {}
            if (accounts && accounts.length > 0) {
              const chainIdNow = await (window as any).ethereum?.request?.({ method: 'eth_chainId' }).catch(() => null);
              connectResult = { accounts, chainId: chainIdNow ? parseInt(chainIdNow, 16) : undefined };
            } else {
              throw new Error('钱包连接请求已在进行中，请等待完成后再试');
            }
          } else if (connectError?.code === 4001 ||
                     connectError?.name === 'UserRejectedRequestError' ||
                     String(connectError?.message || '').includes('User rejected')) {
            throw new Error('您取消了钱包连接，如需登录请重新点击连接钱包');
          } else {
            throw new Error(connectError?.message || '钱包连接失败，请重试');
          }
        }
      }

      const { accounts: connectedAccounts, chainId } = connectResult;
      if (!connectedAccounts || connectedAccounts.length === 0) {
        throw new Error('未获取到钱包账户，请重试');
      }

      console.log(`✅ 钱包连接成功: ${connectedAccounts?.[0]}, 链ID: ${chainId}`);

      // 如果连接到测试网，自动切换到主网
      const { defaultChainId } = await import('../lib/wagmi');
      const targetChainId = defaultChainId || 42161;
      let currentChainId = chainId;

      if (chainId && chainId !== targetChainId) {
        console.log(`⚠️ 检测到测试网连接 (链ID: ${chainId})，切换到主网 (链ID: ${targetChainId})...`);
        try {
          const { switchChain } = await import('@wagmi/core');
          await switchChain(config, { chainId: targetChainId });
          currentChainId = targetChainId;
          console.log(`✅ 已切换到主网 (链ID: ${targetChainId})`);
        } catch (switchError: any) {
          console.warn('⚠️ 切换网络失败:', switchError?.message);
          // 兜底处理...
        }
      }

      const address = connectedAccounts?.[0] as `0x${string}`;

      console.log(`🔗 开始钱包认证流程...`);
      console.log(`   地址: ${address}`);
      console.log(`   链ID: ${currentChainId}`);

      // 确保站点已获授权使用账号/方法
      try {
        const perms: any[] = await (window as any).ethereum?.request?.({ method: 'wallet_getPermissions' });
        const hasAccountsPerm = Array.isArray(perms) && perms.some(p => p?.parentCapability === 'eth_accounts');
        if (!hasAccountsPerm) {
          console.log('🔐 请求钱包权限: eth_accounts');
          await (window as any).ethereum.request({
            method: 'wallet_requestPermissions',
            params: [{ eth_accounts: {} }]
          });
        }
      } catch (permErr) {
        console.warn('⚠️ 获取/请求权限失败（将继续尝试签名）：', permErr);
      }

      // 获取 nonce
      const nonce = await apiClient.walletNonce(address, currentChainId);
      console.log(`📝 获取 nonce 成功: ${nonce.nonce}`);

      // 签名消息
      let signature: string;
      try {
        const signResult = await signMessage(config, { account: address as `0x${string}`, message: nonce.message });
        signature = typeof signResult === 'string' ? signResult : (signResult as any)?.raw || (signResult as any)?.signature || String(signResult);
        console.log(`✍️ 签名成功: ${signature.slice(0, 10)}...`);
      } catch (signError: any) {
        console.error('❌ 签名失败:', signError);
        const msg = String(signError?.message || '');
        const notAuthorized = msg.includes('has not been authorized') || msg.includes('not been authorized');
        if (notAuthorized) {
          try {
            console.log('🔐 由于未授权，尝试申请权限后重试签名');
            await (window as any).ethereum.request({
              method: 'wallet_requestPermissions',
              params: [{ eth_accounts: {} }]
            });
            const retryResult = await signMessage(config, { account: address as `0x${string}`, message: nonce.message });
            signature = typeof retryResult === 'string' ? retryResult : (retryResult as any)?.raw || (retryResult as any)?.signature || String(retryResult);
            console.log(`✍️ 签名成功(重试): ${signature.slice(0, 10)}...`);
          } catch (retryErr: any) {
            if (retryErr?.code === 4001 || String(retryErr?.message || '').includes('User rejected')) {
              throw new Error('您取消了签名请求，如需登录请重新点击连接钱包');
            }
            throw new Error(retryErr?.message || '签名失败，请重试');
          }
        } else if (signError?.code === 4001 ||
                   signError?.name === 'UserRejectedRequestError' ||
                   msg.includes('User rejected') ||
                   msg.includes('user rejected')) {
          throw new Error('您取消了签名请求，如需登录请重新点击连接钱包');
        } else {
          throw new Error(signError?.message || '签名失败，请重试');
        }
      }

      // 验证签名
      let verify: any;
      try {
        verify = await apiClient.walletVerify({
          address,
          signature,
          nonce: nonce.nonce,
          chainId: currentChainId,
          walletProvider: provider as any
        });
      } catch (verifyErr: any) {
        const msg = String(verifyErr?.message || verifyErr?.error || '');
        const isNonceProblem = msg.includes('nonce') || msg.includes('无效的 nonce') || msg.includes('nonce 已过期') || msg.includes('nonce 不匹配');
        if (isNonceProblem) {
          console.warn('⚠️ 验证失败疑似 nonce 问题，自动重取一次 nonce 并重试');
          const fresh = await apiClient.walletNonce(address, currentChainId);
          let retrySig: string;
          try {
            const retryResult = await signMessage(config, { account: address as `0x${string}`, message: fresh.message });
            retrySig = typeof retryResult === 'string' ? retryResult : (retryResult as any)?.raw || (retryResult as any)?.signature || String(retryResult);
          } catch (retrySignErr: any) {
            if (retrySignErr?.code === 4001 || String(retrySignErr?.message || '').includes('User rejected')) {
              throw new Error(isZh ? '您取消了签名请求，如需登录请重新点击连接钱包' : 'You cancelled the signature request. Click connect wallet again to login');
            }
            throw new Error(retrySignErr?.message || (isZh ? '签名失败，请重试' : 'Signature failed, please retry'));
          }
          verify = await apiClient.walletVerify({
            address,
            signature: retrySig,
            nonce: fresh.nonce,
            chainId: currentChainId,
            walletProvider: provider as any
          });
        } else {
          throw verifyErr;
        }
      }

      console.log(`✅ 钱包验证成功:`, verify);

      // 检查是否需要收集用户信息
      if (verify.needsUserInfo === true) {
        console.log(`📝 需要收集用户信息: ${address}`, {
          suggestEmail: (verify as any)?.suggestEmail,
          code: (verify as any)?.code
        });
        setWalletData({
          address,
          provider,
          chainId: currentChainId,
          suggestEmail: (verify as any)?.suggestEmail
        });
        setShowUserInfoModal(true);

        return {
          address,
          user: {
            needsUserInfo: true,
            walletData: {
              address,
              provider,
              chainId: currentChainId
            }
          }
        };
      }

      // 正常情况下，后端会直接返回 access_token
      if (verify?.access_token) {
        console.log(`✅ 用户信息完整，直接完成登录: ${address}`);
        return await completeLogin(verify, address, provider, currentChainId);
      }

      // 如果后端要求密码登录
      if (verify?.needsPasswordLogin) {
        console.log('ℹ️ 已存在用户需要邮箱密码登录，阻止自动跳转');
        return {
          address,
          user: {
            needsPasswordLogin: true,
            email: verify?.user?.email || ''
          }
        } as any;
      }

      // 其他情况
      console.warn('⚠️ 钱包验证响应异常，未返回 access_token 也未返回 needsUserInfo');
      throw new Error('需要使用邮箱和密码完成登录');
    } catch (e: any) {
      console.error('❌ 钱包认证失败:', e);
      console.error('🔍 错误详情:', {
        message: e?.message,
        code: e?.code,
        name: e?.name,
        shortMessage: e?.shortMessage,
        cause: e?.cause,
        stack: e?.stack
      });

      // 根据错误类型提供更具体的错误信息
      let errorMessage = isZh ? '钱包连接失败，请重试' : 'Wallet connection failed, please retry';
      let isUserCancel = false;

      // 检查各种用户取消的情况
      if (e?.code === 4001 ||
          e?.name === 'UserRejectedRequestError' ||
          e?.shortMessage === 'User rejected the request' ||
          e?.message?.includes('User rejected') ||
          e?.message?.includes('用户拒绝了连接请求') ||
          e?.message?.includes('User rejected the request') ||
          e?.message?.includes('您取消了钱包连接') ||
          e?.message?.includes('取消了签名请求')) {
        errorMessage = isZh ? '您取消了钱包操作，如需登录请重新点击连接钱包' : 'You cancelled the wallet operation. Click connect wallet again to login';
        isUserCancel = true;
      } else if (e?.message?.includes('No Ethereum provider') || e?.message?.includes('未检测到钱包')) {
        errorMessage = isZh ? '未检测到钱包，请安装 MetaMask 等钱包' : 'No wallet detected. Please install MetaMask or a compatible wallet';
      } else if (e?.message?.includes('network') || e?.message?.includes('网络')) {
        errorMessage = isZh ? '网络连接失败，请检查网络' : 'Network error, please check your connection';
      } else if (e?.message?.includes('signature') || e?.message?.includes('签名')) {
        errorMessage = isZh ? '签名失败，请重试' : 'Signature failed, please retry';
      } else if (e?.message?.includes('already pending')) {
        errorMessage = isZh ? '钱包连接请求已在进行中，请等待完成后再试' : 'Wallet connection already pending, please wait and retry';
      } else if (e?.message?.includes('正在进行中')) {
        errorMessage = isZh ? '钱包连接正在进行中，请等待...' : 'Wallet connection in progress, please wait...';
      } else if (e?.message?.includes('连接超时')) {
        errorMessage = isZh ? '钱包连接超时，请重试' : 'Wallet connection timed out, please retry';
      } else if (e?.code === 4900) {
        errorMessage = isZh ? '钱包未连接，请先连接钱包' : 'Wallet not connected, please connect first';
      } else if (e?.code === 4901) {
        errorMessage = isZh ? '钱包连接被拒绝，请检查 MetaMask 设置' : 'Wallet connection denied, please check MetaMask permissions';
      } else if (e?.message) {
        errorMessage = e.message;
      }

      // 清理可能的脏会话
      try {
        await disconnect(config);
        console.log('🔌 清理连接状态');
      } catch (disconnectError) {
        console.log('🔌 清理连接状态失败（可忽略）:', disconnectError);
      }

      setError(errorMessage);

      if (isUserCancel) {
        const cancelError = new Error(errorMessage);
        (cancelError as any).code = 4001;
        (cancelError as any).isUserCancel = true;
        throw cancelError;
      }

      throw new Error(errorMessage);
    } finally {
      setConnecting(false);
      setIsConnecting(false);
    }
  };

  // Vertex 钱包登录
  const connectVertexWallet = async () => {
    console.log('🧹 Vertex 钱包登录开始: 清除所有旧的认证信息');
    clearAuthData();

    if (connecting || isConnecting) {
      console.log('⚠️ 钱包连接正在进行中，请等待...');
      throw new Error('钱包连接正在进行中，请等待...');
    }

    setConnecting(true);
    setIsConnecting(true);
    setError(null);

    try {
      console.log('🔗 开始连接 Vertex 钱包...');

      // 先通过 wagmi 连接钱包
      let accounts: string[] = [];
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        try {
          accounts = await (window as any).ethereum.request({
            method: 'eth_accounts'
          });

          if (!accounts || accounts.length === 0) {
            accounts = await (window as any).ethereum.request({
              method: 'eth_requestAccounts'
            });
          }
        } catch (e: any) {
          const isUserCancel =
            e?.code === 4001 ||
            e?.name === 'UserRejectedRequestError' ||
            e?.shortMessage === 'User rejected the request' ||
            (typeof e?.message === 'string' && (
              e.message.includes('User rejected') ||
              e.message.includes('user rejected') ||
              e.message.includes('User denied')
            ));

          if (isUserCancel) {
            const cancelError = new Error('您取消了钱包连接');
            (cancelError as any).code = 4001;
            (cancelError as any).isUserCancel = true;
            throw cancelError;
          }
          throw new Error(`钱包连接失败: ${e?.message || '请重试'}`);
        }
      } else {
        throw new Error('未检测到钱包，请安装 MetaMask 等钱包');
      }

      if (!accounts || accounts.length === 0) {
        throw new Error('未获取到钱包账户');
      }

      console.log('✅ Vertex 钱包已连接:', accounts[0]);

      // 使用 vertexWallet 服务进行登录
      const result = await vertexWallet.loginWithWallet();
      console.log('✅ vertexWallet.loginWithWallet() 完成:', result);

      // 检查是否需要收集用户信息
      if (result.needsUserInfo === true) {
        console.log(`📝 需要收集用户信息: ${result.walletData?.address}`);
        setWalletData({
          address: result.walletData!.address,
          provider: 'vertex',
          chainId: result.walletData!.chainId,
          suggestEmail: (result as any)?.suggestEmail
        });
        setShowUserInfoModal(true);

        return {
          address: result.walletData!.address,
          user: {
            needsUserInfo: true,
            walletData: result.walletData
          }
        };
      }

      // 正常情况下，会直接返回 access_token
      if (result.access_token && result.user) {
        console.log(`✅ Vertex 用户信息完整，直接完成登录: ${result.walletData?.address}`);
        const connection = vertexWallet.getConnection();
        if (!connection) {
          throw new Error('钱包连接信息丢失');
        }
        return await completeLogin(result, connection.address, 'vertex', connection.chainId);
      }

      console.warn('⚠️ Vertex 钱包登录响应异常');
      throw new Error('登录响应数据不完整');
    } catch (error: any) {
      console.error('❌ Vertex 钱包登录失败:', error);

      let errorMessage = 'Vertex 钱包连接失败，请重试';
      let isUserCancel = false;

      const definitelyUserCancel =
        error?.code === 4001 ||
        error?.isUserCancel === true ||
        error?.name === 'UserRejectedRequestError' ||
        error?.shortMessage === 'User rejected the request' ||
        (typeof error?.message === 'string' && (
          error.message.includes('您取消了钱包连接') ||
          error.message.includes('您取消了签名请求') ||
          error.message === 'User rejected the request'
        ));

      if (definitelyUserCancel) {
        errorMessage = '您取消了钱包操作，如需登录请重新点击连接钱包';
        isUserCancel = true;
      } else if (error?.message?.includes('Wallet not connected')) {
        errorMessage = '钱包未连接，请先连接钱包';
      } else if (error?.message?.includes('not found') || error?.message?.includes('No wallet')) {
        errorMessage = '未检测到钱包，请安装 MetaMask 等钱包';
      } else if (error?.message?.includes('Failed to fetch') || error?.message?.includes('Network')) {
        errorMessage = '网络请求失败，请检查网络连接后重试';
      } else if (error?.message) {
        errorMessage = error.message;
      }

      setError(errorMessage);

      if (isUserCancel) {
        const cancelError = new Error(errorMessage);
        (cancelError as any).code = 4001;
        (cancelError as any).isUserCancel = true;
        throw cancelError;
      }

      throw new Error(errorMessage);
    } finally {
      setConnecting(false);
      setIsConnecting(false);
      console.log('🧹 Vertex 钱包登录流程结束');
    }
  };

  // 重置连接状态
  const resetConnection = async () => {
    try {
      await disconnect(config);
      console.log('🔄 重置连接状态');
    } catch (e) {
      console.log('🔄 无需重置连接');
    } finally {
      setConnecting(false);
      setIsConnecting(false);
      setError(null);
    }
  };

  return {
    connecting,
    error,
    connectAndLogin,
    updateUserInfo,
    showUserInfoModal,
    setShowUserInfoModal,
    walletData,
    resetConnection
  };
}
