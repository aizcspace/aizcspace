/**
 * Aptos Gateway Client - 对接Go网关的合约调用服务
 * Go网关地址: http://contract-gateway:8080 (K8S内部) 或配置的外部地址
 */

import axios, { AxiosInstance } from 'axios';

const GATEWAY_BASE_URL = import.meta.env.VITE_CONTRACT_GATEWAY_URL || 'http://localhost:8080';
const API_KEY = import.meta.env.VITE_CONTRACT_GATEWAY_API_KEY || '';

class AptosGatewayClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: GATEWAY_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
        ...(API_KEY && { 'Authorization': `Bearer ${API_KEY}` })
      },
      timeout: 30000,
    });
  }

  // ========== 质押 (Staking) ==========

  async stake(user: string, amount: string, lockWeeks: number) {
    const response = await this.client.post('/api/v1/aptos/staking/stake', {
      user,
      amount,
      lock_weeks: lockWeeks
    });
    return response.data;
  }

  async claimReward(user: string) {
    const response = await this.client.post('/api/v1/aptos/staking/claim', {
      user
    });
    return response.data;
  }

  async unstake(user: string) {
    const response = await this.client.post('/api/v1/aptos/staking/unstake', {
      user
    });
    return response.data;
  }

  async getStakingUserInfo(user: string) {
    const response = await this.client.get('/api/v1/aptos/staking/user_info', {
      params: { user }
    });
    return response.data;
  }

  // ========== 跨链桥 (Bridge) ==========

  async bridgeDeposit(params: {
    from_chain: string;
    to_chain: string;
    asset: string;
    amount: string;
    recipient: string;
  }) {
    const response = await this.client.post('/api/v1/bridge/deposit', params);
    return response.data;
  }

  async bridgeWithdraw(params: {
    from_chain: string;
    to_chain: string;
    asset: string;
    amount: string;
    recipient: string;
  }) {
    const response = await this.client.post('/api/v1/bridge/withdraw', params);
    return response.data;
  }

  async getBridgeStatus(nonce: number) {
    const response = await this.client.get('/api/v1/bridge/status', {
      params: { nonce }
    });
    return response.data;
  }

  // ========== 现货DEX (Spot) ==========

  async swap(params: {
    market_id: number;
    user: string;
    is_buy: boolean;
    amount_in: string;
    min_amount_out: string;
  }) {
    const response = await this.client.post('/api/v1/aptos/spot/swap', params);
    return response.data;
  }

  async getSpotMarket(marketId: number) {
    const response = await this.client.get(`/api/v1/aptos/spot/market/${marketId}`);
    return response.data;
  }

  // ========== 价格预言机 (Oracle) ==========

  async getAggregatedPrice(asset: string, chain: string = 'all') {
    const response = await this.client.get('/api/v1/oracle/price', {
      params: { asset, chain }
    });
    return response.data;
  }

  async getPrices(assets: string[], chain: string = 'all') {
    const response = await this.client.post('/api/v1/oracle/prices', {
      assets,
      chain
    });
    return response.data;
  }
}

export const aptosGatewayClient = new AptosGatewayClient();
export default aptosGatewayClient;
