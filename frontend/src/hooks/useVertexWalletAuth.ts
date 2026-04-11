/**
 * VERTEX钱包登录联动Hook
 * 
 * 功能：
 * 1. 复用VERTEX已连接的钱包，无需重复连接
 * 2. 当VERTEX连接钱包时，自动完成我们的登录
 * 3. 统一管理钱包连接状态
 */

import { useEffect, useState } from 'react';
import { useAccount, useConnect, useDisconnect } from 'wagmi';
import { injected } from 'wagmi/connectors';
import { useWalletAuth } from './useWalletAuth';
import { vertexWallet } from '../services/vertexWallet';

export function useVertexWalletAuth() {
  // 使用wagmi的账户状态（VERTEX也在用）
  const { address, isConnected, chainId } = useAccount();
  const { connect: wagmiConnect } = useConnect();
  const { disconnect: wagmiDisconnect } = useDisconnect();
  
  // 使用我们的登录系统
  const walletAuth = useWalletAuth();
  
  const [autoLoginAttempted, setAutoLoginAttempted] = useState(false);

  /**
   * 连接钱包并登录
   * 如果VERTEX已经连接，直接使用；否则连接后再登录
   */
  const connectAndLogin = async () => {
    try {
      // 如果VERTEX已经连接钱包，直接使用
      if (isConnected && address) {
        console.log('✅ 检测到VERTEX已连接钱包，直接使用:', address);
        // 更新vertexWallet的连接状态
        await syncVertexWalletConnection();
        // 直接登录，无需再次连接
        return await walletAuth.connectAndLogin('vertex');
      }
      
      // 如果未连接，先连接钱包
      console.log('📱 VERTEX未连接钱包，开始连接...');
      await wagmiConnect({ connector: injected() });
      
      // 等待连接完成（wagmi会自动更新isConnected）
      // 然后自动触发登录（通过useEffect）
      
    } catch (error: any) {
      console.error('❌ VERTEX钱包连接失败:', error);
      throw error;
    }
  };

  /**
   * 同步VERTEX钱包服务的连接状态
   */
  const syncVertexWalletConnection = async () => {
    if (isConnected && address && chainId) {
      const connection = vertexWallet.getConnection();
      
      // 如果连接状态不一致，更新
      if (!connection || 
          connection.address !== address || 
          connection.chainId !== chainId) {
        console.log('🔄 同步VERTEX钱包连接状态...');
        const newConnection = {
          address,
          chainId,
          isConnected: true,
          balance: '0',
          network: getNetworkName(chainId)
        };
        
        // 更新vertexWallet内部状态
        (vertexWallet as any).connection = newConnection;
        localStorage.setItem('vertex_wallet_connection', JSON.stringify(newConnection));
      }
    }
  };

  /**
   * 获取网络名称
   */
  const getNetworkName = (chainId: number): string => {
    const networks: Record<number, string> = {
      42161: 'Arbitrum',
      8453: 'Base',
      81457: 'Blast',
    };
    return networks[chainId] || 'Unknown';
  };

  /**
   * 自动登录：当VERTEX连接钱包时，自动完成我们的登录
   */
  useEffect(() => {
    // 如果VERTEX已连接，但我们的登录系统未登录，自动登录
    if (isConnected && address && !autoLoginAttempted) {
      const accessToken = localStorage.getItem('access_token');
      const r2rAuth = localStorage.getItem('r2r_auth');
      
      // 如果未登录，自动触发登录
      if (!accessToken && !r2rAuth) {
        console.log('🔄 VERTEX已连接钱包，自动触发登录...');
        setAutoLoginAttempted(true);
        
        // 同步连接状态
        syncVertexWalletConnection().then(() => {
          // 自动登录
          walletAuth.connectAndLogin('vertex').catch((error) => {
            console.error('❌ 自动登录失败:', error);
            setAutoLoginAttempted(false); // 允许重试
          });
        });
      }
    }
    
    // 如果断开连接，重置状态
    if (!isConnected) {
      setAutoLoginAttempted(false);
    }
  }, [isConnected, address, autoLoginAttempted]);

  /**
   * 同步VERTEX连接状态（当钱包连接状态变化时）
   */
  useEffect(() => {
    if (isConnected && address && chainId) {
      syncVertexWalletConnection();
    }
  }, [isConnected, address, chainId]);

  /**
   * 断开连接
   */
  const disconnect = async () => {
    try {
      // 断开wagmi连接（VERTEX也会受影响）
      await wagmiDisconnect();
      // 清理我们的登录状态
      await walletAuth.resetConnection();
      // 清理VERTEX钱包连接
      await vertexWallet.disconnectWallet();
      setAutoLoginAttempted(false);
    } catch (error) {
      console.error('❌ 断开连接失败:', error);
    }
  };

  return {
    // wagmi状态
    address,
    isConnected,
    chainId,
    
    // 登录状态
    ...walletAuth,
    
    // 方法
    connectAndLogin,
    disconnect,
    
    // 状态
    autoLoginAttempted,
  };
}



