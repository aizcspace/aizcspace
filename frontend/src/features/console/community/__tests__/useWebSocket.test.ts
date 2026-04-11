/**
 * useWebSocket Hook 单元测试
 */

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook } from '@testing-library/react';
import { useCommunityStore } from '../store/communityStore';

// Use vi.hoisted for proper hoisting with mocks
const mocks = vi.hoisted(() => {
  return {
    mockConnect: vi.fn(),
    mockDisconnect: vi.fn(),
    mockOn: vi.fn(() => vi.fn()),
    mockEmit: vi.fn(),
    mockSubscribeChannel: vi.fn(),
    mockUnsubscribeChannel: vi.fn(),
    mockSendTyping: vi.fn(),
    mockUpdateStatus: vi.fn(),
  };
});

vi.mock('../api/websocket', () => ({
  wsClient: {
    connect: mocks.mockConnect,
    disconnect: mocks.mockDisconnect,
    on: mocks.mockOn,
    emit: mocks.mockEmit,
    subscribeChannel: mocks.mockSubscribeChannel,
    unsubscribeChannel: mocks.mockUnsubscribeChannel,
    sendTyping: mocks.mockSendTyping,
    updateStatus: mocks.mockUpdateStatus,
    connected: false,
  },
}));

vi.mock('@/lib/auth', () => ({
  getAuthToken: () => 'mock-token',
}));

import { useWebSocket } from '../hooks/useWebSocket';

describe('useWebSocket', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useCommunityStore.setState({
      currentChannel: null,
      ws: {
        connected: false,
        reconnecting: false,
        lastPingAt: 0,
        typingUsers: new Map(),
      },
    });
  });

  describe('Connection', () => {
    it('connects when token is provided', () => {
      renderHook(() => useWebSocket({ token: 'valid-token' }));
      expect(mocks.mockConnect).toHaveBeenCalledWith('valid-token');
    });

    it('does not connect when token is empty', () => {
      renderHook(() => useWebSocket({ token: '' }));
      expect(mocks.mockConnect).not.toHaveBeenCalled();
    });
  });

  describe('Disconnection', () => {
    it('disconnects on unmount', () => {
      const { unmount } = renderHook(() => useWebSocket({ token: 'valid-token' }));
      unmount();
      expect(mocks.mockDisconnect).toHaveBeenCalled();
    });
  });

  describe('Return Functions', () => {
    it('provides sendTyping function', () => {
      const { result } = renderHook(() => useWebSocket({ token: 'valid-token' }));
      expect(typeof result.current.sendTyping).toBe('function');
    });

    it('provides updateStatus function', () => {
      const { result } = renderHook(() => useWebSocket({ token: 'valid-token' }));
      expect(typeof result.current.updateStatus).toBe('function');
    });

    it('provides subscribeChannel function', () => {
      const { result } = renderHook(() => useWebSocket({ token: 'valid-token' }));
      expect(typeof result.current.subscribeChannel).toBe('function');
    });

    it('provides unsubscribeChannel function', () => {
      const { result } = renderHook(() => useWebSocket({ token: 'valid-token' }));
      expect(typeof result.current.unsubscribeChannel).toBe('function');
    });
  });
});
