/**
 * Exchange Rate API Service
 *
 * Provides real-time exchange rate data from the AI Router backend
 * Supports multiple tokens: AIT, AIZC, USDT, USDC, wBTC, ETH
 */

import axios from 'axios';

const EXCHANGE_RATE_BASE_URL = '/api/v1/exchange';

export interface TokenPrice {
  symbol: string;
  price_usd: number;
  ait_per_token: number;
  price_source: 'fixed' | 'chainlink' | 'uniswap';
  last_update: string;
}

export interface ExchangeRatesResponse {
  rates: Record<string, TokenPrice>;
  timestamp: string;
}

export interface ConversionRequest {
  from_token: string;
  to_token: string;
  amount: number;
}

export interface ConversionResponse {
  from_token: string;
  to_token: string;
  from_amount: number;
  to_amount: number;
  exchange_rate: number;
  timestamp: string;
}

export interface PaymentCalculationRequest {
  cost_usd: number;
  payment_token: string;
}

export interface PaymentCalculationResponse {
  cost_usd: number;
  payment_token: string;
  payment_amount: number;
  token_price_usd: number;
  timestamp: string;
}

/**
 * Get all current exchange rates
 */
export const getAllExchangeRates = async (): Promise<ExchangeRatesResponse> => {
  const response = await axios.get<ExchangeRatesResponse>(`${EXCHANGE_RATE_BASE_URL}/rates`);
  return response.data;
};

/**
 * Get exchange rate for a specific token
 */
export const getTokenPrice = async (symbol: string): Promise<TokenPrice> => {
  const response = await axios.get<TokenPrice>(`${EXCHANGE_RATE_BASE_URL}/rates/${symbol}`);
  return response.data;
};

/**
 * Convert amount from one token to another
 */
export const convertToken = async (
  fromToken: string,
  toToken: string,
  amount: number
): Promise<ConversionResponse> => {
  const response = await axios.post<ConversionResponse>(`${EXCHANGE_RATE_BASE_URL}/convert`, {
    from_token: fromToken,
    to_token: toToken,
    amount,
  });
  return response.data;
};

/**
 * Calculate payment amount in specific token for USD cost
 */
export const calculatePayment = async (
  costUSD: number,
  paymentToken: string
): Promise<PaymentCalculationResponse> => {
  const response = await axios.post<PaymentCalculationResponse>(
    `${EXCHANGE_RATE_BASE_URL}/calculate-payment`,
    {
      cost_usd: costUSD,
      payment_token: paymentToken,
    }
  );
  return response.data;
};

/**
 * Convert USD to AIT
 */
export const usdToAIT = async (usdAmount: number): Promise<number> => {
  const response = await axios.get<{ ait: number }>(
    `${EXCHANGE_RATE_BASE_URL}/usd-to-ait?amount=${usdAmount}`
  );
  return response.data.ait;
};

/**
 * Convert AIT to USD
 */
export const aitToUSD = async (aitAmount: number): Promise<number> => {
  const response = await axios.get<{ usd: number }>(
    `${EXCHANGE_RATE_BASE_URL}/ait-to-usd?amount=${aitAmount}`
  );
  return response.data.usd;
};

/**
 * Get AIT per token rate
 */
export const getAITPerToken = async (symbol: string): Promise<number> => {
  const response = await axios.get<{ ait_per_token: number }>(
    `${EXCHANGE_RATE_BASE_URL}/ait-per-token/${symbol}`
  );
  return response.data.ait_per_token;
};

// WebSocket support for real-time updates
export interface ExchangeRateUpdateEvent {
  symbol: string;
  price_usd: number;
  ait_per_token: number;
  timestamp: string;
}

export type ExchangeRateCallback = (event: ExchangeRateUpdateEvent) => void;

class ExchangeRateWebSocket {
  private ws: WebSocket | null = null;
  private callbacks: Set<ExchangeRateCallback> = new Set();
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 3000;

  connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/api/v1/exchange/ws`;

    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      console.log('Exchange rate WebSocket connected');
      this.reconnectAttempts = 0;
    };

    this.ws.onmessage = (event) => {
      try {
        const data: ExchangeRateUpdateEvent = JSON.parse(event.data);
        this.callbacks.forEach((callback) => callback(data));
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    this.ws.onclose = () => {
      console.log('Exchange rate WebSocket disconnected');
      this.attemptReconnect();
    };
  }

  private attemptReconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      console.log(`Attempting to reconnect... (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);
      setTimeout(() => this.connect(), this.reconnectDelay);
    } else {
      console.error('Max reconnection attempts reached');
    }
  }

  subscribe(callback: ExchangeRateCallback) {
    this.callbacks.add(callback);
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      this.connect();
    }
  }

  unsubscribe(callback: ExchangeRateCallback) {
    this.callbacks.delete(callback);
    if (this.callbacks.size === 0 && this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.callbacks.clear();
  }
}

export const exchangeRateWebSocket = new ExchangeRateWebSocket();
