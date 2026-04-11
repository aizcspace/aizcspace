/**
 * React Hooks for Exchange Rate Management
 *
 * Provides easy-to-use hooks for components to access real-time exchange rates
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import {
  getAllExchangeRates,
  getTokenPrice,
  convertToken,
  calculatePayment,
  usdToAIT,
  aitToUSD,
  getAITPerToken,
  exchangeRateWebSocket,
  type TokenPrice,
  type ExchangeRatesResponse,
  type ConversionResponse,
  type PaymentCalculationResponse,
  type ExchangeRateUpdateEvent,
} from '@/services/exchangeRateApi';

/**
 * Hook to get all exchange rates
 * Auto-refreshes every 30 seconds
 */
export const useExchangeRates = () => {
  return useQuery<ExchangeRatesResponse>({
    queryKey: ['exchange-rates'],
    queryFn: getAllExchangeRates,
    refetchInterval: 30000, // Refresh every 30 seconds
    staleTime: 25000, // Consider stale after 25 seconds
  });
};

/**
 * Hook to get a specific token price
 */
export const useTokenPrice = (symbol: string, enabled = true) => {
  return useQuery<TokenPrice>({
    queryKey: ['token-price', symbol],
    queryFn: () => getTokenPrice(symbol),
    enabled: enabled && !!symbol,
    refetchInterval: 30000,
    staleTime: 25000,
  });
};

/**
 * Hook for token conversion
 */
export const useTokenConversion = () => {
  return useMutation<
    ConversionResponse,
    Error,
    { fromToken: string; toToken: string; amount: number }
  >({
    mutationFn: ({ fromToken, toToken, amount }) => convertToken(fromToken, toToken, amount),
  });
};

/**
 * Hook for payment calculation
 */
export const usePaymentCalculation = () => {
  return useMutation<
    PaymentCalculationResponse,
    Error,
    { costUSD: number; paymentToken: string }
  >({
    mutationFn: ({ costUSD, paymentToken }) => calculatePayment(costUSD, paymentToken),
  });
};

/**
 * Hook to convert USD to AIT
 */
export const useUSDToAIT = (usdAmount: number, enabled = true) => {
  return useQuery<number>({
    queryKey: ['usd-to-ait', usdAmount],
    queryFn: () => usdToAIT(usdAmount),
    enabled: enabled && usdAmount > 0,
    refetchInterval: 30000,
  });
};

/**
 * Hook to convert AIT to USD
 */
export const useAITToUSD = (aitAmount: number, enabled = true) => {
  return useQuery<number>({
    queryKey: ['ait-to-usd', aitAmount],
    queryFn: () => aitToUSD(aitAmount),
    enabled: enabled && aitAmount > 0,
    refetchInterval: 30000,
  });
};

/**
 * Hook to get AIT per token rate
 */
export const useAITPerToken = (symbol: string, enabled = true) => {
  return useQuery<number>({
    queryKey: ['ait-per-token', symbol],
    queryFn: () => getAITPerToken(symbol),
    enabled: enabled && !!symbol,
    refetchInterval: 30000,
  });
};

/**
 * Hook for real-time exchange rate updates via WebSocket
 */
export const useExchangeRateWebSocket = (symbols?: string[]) => {
  const [updates, setUpdates] = useState<Record<string, ExchangeRateUpdateEvent>>({});
  const queryClient = useQueryClient();

  useEffect(() => {
    const handleUpdate = (event: ExchangeRateUpdateEvent) => {
      // Filter by symbols if provided
      if (symbols && !symbols.includes(event.symbol)) {
        return;
      }

      // Update local state
      setUpdates((prev) => ({
        ...prev,
        [event.symbol]: event,
      }));

      // Invalidate related queries to trigger refetch
      queryClient.invalidateQueries({ queryKey: ['token-price', event.symbol] });
      queryClient.invalidateQueries({ queryKey: ['exchange-rates'] });
    };

    exchangeRateWebSocket.subscribe(handleUpdate);

    return () => {
      exchangeRateWebSocket.unsubscribe(handleUpdate);
    };
  }, [symbols, queryClient]);

  return updates;
};

/**
 * Hook to get live token price with WebSocket updates
 * Combines initial fetch with real-time updates
 */
export const useLiveTokenPrice = (symbol: string) => {
  const { data: initialPrice, isLoading, error } = useTokenPrice(symbol);
  const updates = useExchangeRateWebSocket([symbol]);

  const livePrice = updates[symbol]
    ? {
        symbol: updates[symbol].symbol,
        price_usd: updates[symbol].price_usd,
        ait_per_token: updates[symbol].ait_per_token,
        last_update: updates[symbol].timestamp,
        price_source: 'websocket' as const,
      }
    : initialPrice;

  return {
    price: livePrice,
    isLoading,
    error,
    isLive: !!updates[symbol],
  };
};

/**
 * Hook to calculate real-time investment value
 * Useful for investment forms showing USD equivalent
 */
export const useInvestmentValue = (amount: number, token: 'AIT' | 'AIZC') => {
  const { data: rates } = useExchangeRates();
  const [usdValue, setUsdValue] = useState<number>(0);

  useEffect(() => {
    if (rates && amount > 0) {
      const tokenPrice = rates.rates[token]?.price_usd || 0;
      setUsdValue(amount * tokenPrice);
    } else {
      setUsdValue(0);
    }
  }, [amount, token, rates]);

  return {
    usdValue,
    tokenPrice: rates?.rates[token]?.price_usd || 0,
    aitEquivalent: rates?.rates[token]?.ait_per_token ? amount * rates.rates[token].ait_per_token : 0,
  };
};

/**
 * Hook to format currency values with proper symbols
 */
export const useCurrencyFormatter = () => {
  const formatUSD = (amount: number): string => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 6,
    }).format(amount);
  };

  const formatToken = (amount: number, symbol: string): string => {
    return `${new Intl.NumberFormat('en-US', {
      minimumFractionDigits: 2,
      maximumFractionDigits: 8,
    }).format(amount)} ${symbol}`;
  };

  const formatCompact = (amount: number): string => {
    return new Intl.NumberFormat('en-US', {
      notation: 'compact',
      maximumFractionDigits: 2,
    }).format(amount);
  };

  return {
    formatUSD,
    formatToken,
    formatCompact,
  };
};
