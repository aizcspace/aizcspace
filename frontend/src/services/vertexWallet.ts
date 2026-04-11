import { apiClient } from './api-simple';
import { getVertexContracts } from '../config/vertexContracts';

export interface VertexWalletConfig {
  projectId: string;
  chains: Array<{
    id: number;
    name: string;
    rpcUrl: string;
    blockExplorerUrl: string;
  }>;
}

export interface VertexWalletConnection {
  address: string;
  chainId: number;
  isConnected: boolean;
  balance: string;
  network: string;
}

export interface VertexTransaction {
  hash: string;
  from: string;
  to: string;
  value: string;
  gasUsed: string;
  gasPrice: string;
  status: 'pending' | 'confirmed' | 'failed';
  timestamp: number;
  blockNumber: number;
}

class VertexWalletService {
  private config: VertexWalletConfig = {
    projectId: '4a7c4028d27dfe7966bd1c55cabcb146', // VERTEX WalletConnect 项目 ID
    chains: [
      {
        id: 42161, // Arbitrum 主网
        name: 'Arbitrum',
        rpcUrl: 'https://arb1.arbitrum.io/rpc',
        blockExplorerUrl: 'https://arbiscan.io'
      },
      {
        id: 8453, // Base 主网
        name: 'Base',
        rpcUrl: 'https://base-rpc.publicnode.com',
        blockExplorerUrl: 'https://basescan.org'
      },
      {
        id: 81457, // Blast 主网
        name: 'Blast',
        rpcUrl: 'https://rpc.blast.io',
        blockExplorerUrl: 'https://blastscan.io'
      }
    ]
  };

  private connection: VertexWalletConnection | null = null;

  // 初始化钱包连接
  async initializeWallet(): Promise<void> {
    try {
      // 检查是否已连接
      const savedConnection = localStorage.getItem('vertex_wallet_connection');
      if (savedConnection) {
        this.connection = JSON.parse(savedConnection);
        await this.validateConnection();
      }
    } catch (error) {
      console.error('Failed to initialize wallet:', error);
    }
  }

  // 连接钱包
  async connectWallet(): Promise<VertexWalletConnection> {
    try {
      // ✅ 修复：不再直接调用 eth_requestAccounts，而是检查是否已有连接
      // 如果已经通过 wagmi 或其他方式连接，直接获取连接信息
      
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        // 首先检查是否已经有连接（避免重复请求）
        try {
          const accounts = await (window as any).ethereum.request({
            method: 'eth_accounts' // 使用 eth_accounts 而不是 eth_requestAccounts，不会触发连接弹窗
          });
          
          if (accounts && accounts.length > 0) {
            // 已经连接，获取链ID和余额
            const chainId = await (window as any).ethereum.request({
              method: 'eth_chainId'
            });

            const address = accounts[0];
            const balance = await this.getBalance(address);
            
            this.connection = {
              address,
              chainId: parseInt(chainId, 16),
              isConnected: true,
              balance,
              network: this.getNetworkName(parseInt(chainId, 16))
            };

            // 保存连接状态
            localStorage.setItem('vertex_wallet_connection', JSON.stringify(this.connection));
            
            return this.connection;
          }
        } catch (e) {
          console.log('检查已有连接失败:', e);
        }
        
        // 如果没有连接，需要通过 wagmi 的 connect() 来连接，这里只返回错误提示
        throw new Error('Wallet not connected. Please use wagmi connect() first.');
      } else {
        throw new Error('No wallet found');
      }
    } catch (error) {
      console.error('Failed to connect wallet:', error);
      throw error;
    }
  }

  // 断开钱包连接
  async disconnectWallet(): Promise<void> {
    try {
      this.connection = null;
      localStorage.removeItem('vertex_wallet_connection');
    } catch (error) {
      console.error('Failed to disconnect wallet:', error);
    }
  }

  // 获取当前连接状态
  getConnection(): VertexWalletConnection | null {
    return this.connection;
  }

  // 验证连接
  async validateConnection(): Promise<boolean> {
    if (!this.connection) return false;

    try {
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        const accounts = await (window as any).ethereum.request({
          method: 'eth_accounts'
        });
        
        const chainId = await (window as any).ethereum.request({
          method: 'eth_chainId'
        });

        if (accounts.length === 0 || accounts[0] !== this.connection.address) {
          this.connection = null;
          localStorage.removeItem('vertex_wallet_connection');
          return false;
        }

        if (parseInt(chainId, 16) !== this.connection.chainId) {
          this.connection.chainId = parseInt(chainId, 16);
          this.connection.network = this.getNetworkName(parseInt(chainId, 16));
        }

        return true;
      }
    } catch (error) {
      console.error('Failed to validate connection:', error);
    }

    return false;
  }

  // 获取余额
  async getBalance(address: string): Promise<string> {
    try {
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        const balance = await (window as any).ethereum.request({
          method: 'eth_getBalance',
          params: [address, 'latest']
        });
        return balance;
      }
    } catch (error) {
      console.error('Failed to get balance:', error);
    }
    return '0';
  }

  // 获取网络名称
  private getNetworkName(chainId: number): string {
    const chain = this.config.chains.find(c => c.id === chainId);
    return chain ? chain.name : 'Unknown';
  }

  // 切换网络
  async switchNetwork(chainId: number): Promise<void> {
    try {
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        await (window as any).ethereum.request({
          method: 'wallet_switchEthereumChain',
          params: [{ chainId: `0x${chainId.toString(16)}` }]
        });

        if (this.connection) {
          this.connection.chainId = chainId;
          this.connection.network = this.getNetworkName(chainId);
          localStorage.setItem('vertex_wallet_connection', JSON.stringify(this.connection));
        }
      }
    } catch (error) {
      console.error('Failed to switch network:', error);
      throw error;
    }
  }

  // 签名消息
  async signMessage(message: string): Promise<string> {
    if (!this.connection) {
      throw new Error('Wallet not connected');
    }

    try {
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        const signature = await (window as any).ethereum.request({
          method: 'personal_sign',
          params: [message, this.connection.address]
        });
        return signature;
      }
    } catch (error: any) {
      console.error('❌ 签名失败:', error);
      console.error('签名错误详情:', {
        code: error?.code,
        name: error?.name,
        message: error?.message,
        shortMessage: error?.shortMessage
      });
      
      // 检查是否是用户取消签名
      if (error?.code === 4001 || 
          error?.name === 'UserRejectedRequestError' ||
          error?.shortMessage === 'User rejected the request' ||
          error?.message?.includes('User rejected') ||
          error?.message?.includes('user rejected')) {
        const cancelError = new Error('您取消了签名请求，如需登录请重新点击连接钱包');
        (cancelError as any).code = 4001;
        (cancelError as any).isUserCancel = true;
        throw cancelError;
      }
      
      // 其他错误直接抛出
      throw error;
    }
    throw new Error('No wallet found');
  }

  // 发送交易
  async sendTransaction(transaction: {
    to: string;
    value?: string;
    data?: string;
    gasLimit?: string;
    gasPrice?: string;
  }): Promise<string> {
    if (!this.connection) {
      throw new Error('Wallet not connected');
    }

    try {
      if (typeof window !== 'undefined' && (window as any).ethereum) {
        const txHash = await (window as any).ethereum.request({
          method: 'eth_sendTransaction',
          params: [{
            from: this.connection.address,
            to: transaction.to,
            value: transaction.value || '0x0',
            data: transaction.data || '0x',
            gasLimit: transaction.gasLimit,
            gasPrice: transaction.gasPrice
          }]
        });
        return txHash;
      }
    } catch (error) {
      console.error('Failed to send transaction:', error);
      throw error;
    }
    throw new Error('No wallet found');
  }

  // 获取交易历史
  async getTransactionHistory(_address: string, _limit: number = 50): Promise<VertexTransaction[]> {
    try {
      // 这里应该调用 VERTEX API 获取交易历史
      // 示例实现
      return [];
    } catch (error) {
      console.error('Failed to get transaction history:', error);
      return [];
    }
  }

  // 监听钱包事件
  setupWalletEventListeners(): void {
    if (typeof window !== 'undefined' && (window as any).ethereum) {
      // 监听账户变化
      (window as any).ethereum.on('accountsChanged', (accounts: string[]) => {
        if (accounts.length === 0) {
          this.disconnectWallet();
        } else if (this.connection && accounts[0] !== this.connection.address) {
          this.connectWallet();
        }
      });

      // 监听网络变化
      (window as any).ethereum.on('chainChanged', (chainId: string) => {
        if (this.connection) {
          this.connection.chainId = parseInt(chainId, 16);
          this.connection.network = this.getNetworkName(parseInt(chainId, 16));
          localStorage.setItem('vertex_wallet_connection', JSON.stringify(this.connection));
        }
      });
    }
  }

  // 获取配置
  getConfig(): VertexWalletConfig {
    return this.config;
  }

  // ✅ 新增：获取指定链的 VERTEX 合约地址
  getContracts(chainId: number): {
    endpoint: string;
    clearinghouse: string;
  } | null {
    const contracts = getVertexContracts(chainId);
    return {
      endpoint: contracts.endpoint,
      clearinghouse: contracts.clearinghouse
    };
  }

  // ✅ 新增：获取当前连接的 VERTEX 合约地址
  getCurrentContracts(): {
    endpoint: string;
    clearinghouse: string;
    spotEngine?: string;
    perpEngine?: string;
  } | null {
    if (!this.connection) {
      return null;
    }
    return this.getContracts(this.connection.chainId);
  }

  // 检查是否支持当前网络
  isSupportedNetwork(chainId: number): boolean {
    return this.config.chains.some(chain => chain.id === chainId);
  }

  // 获取推荐网络（Arbitrum）
  getRecommendedNetwork() {
    return this.config.chains.find(chain => chain.id === 42161);
  }

  // Vertex钱包登录：连接钱包并完成认证
  // 注意：此方法假设钱包已经通过 wagmi 连接，不再调用 connectWallet()
  async loginWithWallet(): Promise<{
    success: boolean;
    needsUserInfo?: boolean;
    walletData?: {
      address: string;
      provider: string;
      chainId: number;
    };
    access_token?: string;
    refresh_token?: string;
    user?: any;
  }> {
    try {
      // ✅ 修复：不调用 connectWallet()（避免重复请求），而是检查已有连接
      let connection = this.getConnection();
      
      // 如果没有连接，尝试获取已有账户（不触发连接弹窗）
      if (!connection && typeof window !== 'undefined' && (window as any).ethereum) {
        console.log('🔍 loginWithWallet: 检查已有账户...');
        try {
          const accounts = await (window as any).ethereum.request({
            method: 'eth_accounts' // 只检查已有账户，不触发连接
          });
          console.log('📋 loginWithWallet: 已有账户:', accounts);
          
          if (accounts && accounts.length > 0) {
            const chainId = await (window as any).ethereum.request({
              method: 'eth_chainId'
            });
            console.log('🔗 loginWithWallet: 链ID:', chainId);
            
            connection = {
              address: accounts[0],
              chainId: parseInt(chainId, 16),
              isConnected: true,
              balance: '0',
              network: this.getNetworkName(parseInt(chainId, 16))
            };
            
            this.connection = connection;
            localStorage.setItem('vertex_wallet_connection', JSON.stringify(connection));
            console.log('✅ loginWithWallet: 连接已建立:', connection);
          } else {
            console.log('⚠️ loginWithWallet: 没有已有账户');
          }
        } catch (e: any) {
          console.error('❌ loginWithWallet: 检查已有账户失败:', e);
          console.error('错误详情:', {
            code: e?.code,
            name: e?.name,
            message: e?.message
          });
        }
      }
      
      if (!connection) {
        console.error('❌ loginWithWallet: 钱包未连接');
        throw new Error('Wallet not connected. Please connect wallet first.');
      }
      
      const address = connection.address;
      const chainId = connection.chainId;

      console.log(`🔗 Vertex钱包连接成功: ${address}, 链ID: ${chainId}`);

      // 2. 获取nonce
      const nonce = await apiClient.walletNonce(address, chainId);
      console.log(`📝 获取nonce成功: ${nonce.nonce}`);

      // 3. 签名消息
      let signature: string;
      try {
        console.log('✍️ 开始签名消息...');
        console.log('📝 签名消息内容:', nonce.message?.substring(0, 100) + '...');
        signature = await this.signMessage(nonce.message);
        console.log(`✍️ 签名成功: ${signature.slice(0, 10)}...`);
      } catch (signError: any) {
        console.error('❌ Vertex钱包签名失败:', signError);
        console.error('🔍 签名错误详情:', {
          code: signError?.code,
          name: signError?.name,
          message: signError?.message,
          shortMessage: signError?.shortMessage,
          isUserCancel: signError?.isUserCancel
        });
        // 签名错误直接抛出，由上层处理
        throw signError;
      }

      // 4. 验证签名
      console.log('🔍 开始验证签名...');
      const verify = await apiClient.walletVerify({
        address,
        signature,
        nonce: nonce.nonce,
        chainId: chainId,
        walletProvider: 'vertex'
      });

      console.log(`✅ Vertex钱包验证成功:`, verify);

      // 5. 检查是否需要收集用户信息
      if (verify.needsUserInfo) {
        return {
          success: true,
          needsUserInfo: true,
          walletData: {
            address,
            provider: 'vertex',
            chainId: chainId
          }
        };
      } else {
        // 用户信息完整，直接返回登录信息
        return {
          success: true,
          access_token: verify.access_token,
          refresh_token: verify.refresh_token,
          user: verify.user
        };
      }
    } catch (error: any) {
      console.error('❌ Vertex钱包登录失败:', error);
      throw error;
    }
  }

  // 创建钱包用户（完成Email和密码配置）
  async createUserWithInfo(userInfo: {
    email: string;
    password: string;
    name: string;
  }): Promise<{
    success: boolean;
    access_token: string;
    refresh_token?: string;
    user: any;
  }> {
    try {
      if (!this.connection) {
        throw new Error('钱包未连接');
      }

      const response = await fetch('/api/v1/auth/wallet/create-user', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          ...userInfo,
          walletAddress: this.connection.address,
          walletProvider: 'vertex',
          chainId: this.connection.chainId
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || '创建用户失败');
      }

      const result = await response.json();
      console.log('✅ Vertex钱包用户创建成功:', result);

      return {
        success: true,
        access_token: result.access_token,
        refresh_token: result.refresh_token,
        user: result.user
      };
    } catch (error: any) {
      console.error('❌ 创建Vertex钱包用户失败:', error);
      throw error;
    }
  }
}

export const vertexWallet = new VertexWalletService();




