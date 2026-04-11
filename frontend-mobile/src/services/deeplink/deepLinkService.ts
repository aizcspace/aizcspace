/**
 * Deep Link Service
 * Handles URL scheme, Universal Links, and App Links
 */

import * as Linking from 'expo-linking';
import { Platform } from 'react-native';
import { storage } from '@utils/storage';

// Deep link routes
export enum DeepLinkRoute {
  HOME = 'home',
  WALLET = 'wallet',
  SEND = 'send',
  RECEIVE = 'receive',
  TRANSACTIONS = 'transactions',
  CHAT = 'chat',
  SETTINGS = 'settings',
  DEX = 'dex',
  LAUNCHPAD = 'launchpad',
  MARKETPLACE = 'marketplace',
  PROFILE = 'profile',
}

// Deep link action types
export enum DeepLinkAction {
  NAVIGATE = 'navigate',
  TRANSACTION = 'transaction',
  CONNECT = 'connect',
  AUTH = 'auth',
  PAYMENT = 'payment',
}

// Deep link data structure
export interface DeepLinkData {
  route: DeepLinkRoute;
  action?: DeepLinkAction;
  params?: Record<string, string>;
  query?: Record<string, string>;
}

// Parsed URL result
export interface ParsedDeepLink {
  valid: boolean;
  data?: DeepLinkData;
  error?: string;
}

// Route configuration
interface RouteConfig {
  path: string;
  params?: string[];
}

// Route mappings
const ROUTE_MAPPINGS: Record<DeepLinkRoute, RouteConfig> = {
  [DeepLinkRoute.HOME]: { path: '' },
  [DeepLinkRoute.WALLET]: { path: 'wallet' },
  [DeepLinkRoute.SEND]: { path: 'wallet/send', params: ['to', 'amount', 'token'] },
  [DeepLinkRoute.RECEIVE]: { path: 'wallet/receive' },
  [DeepLinkRoute.TRANSACTIONS]: { path: 'wallet/transactions' },
  [DeepLinkRoute.CHAT]: { path: 'chat', params: ['id'] },
  [DeepLinkRoute.SETTINGS]: { path: 'settings', params: ['section'] },
  [DeepLinkRoute.DEX]: { path: 'dex' },
  [DeepLinkRoute.LAUNCHPAD]: { path: 'launchpad', params: ['id'] },
  [DeepLinkRoute.MARKETPLACE]: { path: 'marketplace' },
  [DeepLinkRoute.PROFILE]: { path: 'profile' },
};

// Pending deep link (stored when app is not ready)
interface PendingDeepLink {
  url: string;
  timestamp: number;
}

/**
 * Deep Link Service
 * Manages URL handling and routing for deep links
 */
class DeepLinkService {
  private urlPrefix: string = 'gaas://';
  private httpsPrefix: string = 'https://aizcspace.com';
  private listeners: Array<(data: DeepLinkData) => void> = [];
  private unsubscribe: (() => void) | null = null;
  private isInitialized: boolean = false;

  /**
   * Initialize deep link service
   */
  async initialize(): Promise<void> {
    try {
      // Get initial URL (app opened via deep link)
      const initialUrl = await Linking.getInitialURL();
      if (initialUrl) {
        await this.handleUrl(initialUrl);
      }

      // Subscribe to URL events
      this.unsubscribe = Linking.addEventListener('url', ({ url }) => {
        this.handleUrl(url);
      });

      // Process any pending deep links
      await this.processPendingLinks();

      this.isInitialized = true;
      console.log('Deep link service initialized');
    } catch (error) {
      console.error('Failed to initialize deep link service:', error);
    }
  }

  /**
   * Handle incoming URL
   */
  private async handleUrl(url: string): Promise<void> {
    console.log('Received deep link:', url);

    const parsed = this.parseUrl(url);

    if (parsed.valid && parsed.data) {
      // Notify listeners
      this.listeners.forEach((listener) => listener(parsed.data!));
    } else {
      console.warn('Invalid deep link:', parsed.error);
    }
  }

  /**
   * Parse URL into deep link data
   */
  parseUrl(url: string): ParsedDeepLink {
    try {
      // Check if it's a valid GAAS deep link
      if (!url.startsWith(this.urlPrefix) && !url.startsWith(this.httpsPrefix)) {
        return { valid: false, error: 'Unknown URL scheme' };
      }

      // Parse URL
      const parsedUrl = new URL(url);
      const pathname = parsedUrl.pathname.replace(/^\//, '');
      const searchParams = parsedUrl.searchParams;

      // Find matching route
      const route = this.findRouteFromPath(pathname);
      if (!route) {
        return { valid: false, error: 'Unknown route' };
      }

      // Extract params from pathname
      const params: Record<string, string> = {};
      const pathParts = pathname.split('/');
      const routeParts = ROUTE_MAPPINGS[route].path.split('/');

      for (let i = 0; i < routeParts.length; i++) {
        if (routeParts[i].startsWith(':')) {
          const paramName = routeParts[i].slice(1);
          params[paramName] = pathParts[i];
        }
      }

      // Extract query params
      const query: Record<string, string> = {};
      searchParams.forEach((value, key) => {
        query[key] = value;
      });

      // Determine action
      const action = this.determineAction(route, query);

      const data: DeepLinkData = {
        route,
        action,
        params,
        query,
      };

      return { valid: true, data };
    } catch (error) {
      return {
        valid: false,
        error: error instanceof Error ? error.message : 'Failed to parse URL',
      };
    }
  }

  /**
   * Find route from pathname
   */
  private findRouteFromPath(pathname: string): DeepLinkRoute | null {
    for (const [route, config] of Object.entries(ROUTE_MAPPINGS)) {
      if (config.path === pathname || pathname.startsWith(config.path + '/')) {
        return route as DeepLinkRoute;
      }
    }
    return null;
  }

  /**
   * Determine action from route and query
   */
  private determineAction(route: DeepLinkRoute, query: Record<string, string>): DeepLinkAction {
    if (query.action) {
      return query.action as DeepLinkAction;
    }

    if (route === DeepLinkRoute.SEND || route === DeepLinkRoute.RECEIVE) {
      return DeepLinkAction.TRANSACTION;
    }

    if (query.connect) {
      return DeepLinkAction.CONNECT;
    }

    if (query.auth) {
      return DeepLinkAction.AUTH;
    }

    return DeepLinkAction.NAVIGATE;
  }

  /**
   * Add deep link listener
   */
  addListener(listener: (data: DeepLinkData) => void): () => void {
    this.listeners.push(listener);
    return () => {
      const index = this.listeners.indexOf(listener);
      if (index > -1) {
        this.listeners.splice(index, 1);
      }
    };
  }

  /**
   * Generate deep link URL
   */
  generateUrl(route: DeepLinkRoute, params?: Record<string, string>, query?: Record<string, string>): string {
    const config = ROUTE_MAPPINGS[route];
    let path = config.path;

    // Replace path params
    if (params) {
      for (const [key, value] of Object.entries(params)) {
        path = path.replace(`:${key}`, encodeURIComponent(value));
      }
    }

    // Build query string
    let queryString = '';
    if (query && Object.keys(query).length > 0) {
      const searchParams = new URLSearchParams();
      for (const [key, value] of Object.entries(query)) {
        searchParams.append(key, value);
      }
      queryString = '?' + searchParams.toString();
    }

    return `${this.urlPrefix}${path}${queryString}`;
  }

  /**
   * Generate web URL (Universal Link / App Link)
   */
  generateWebUrl(route: DeepLinkRoute, params?: Record<string, string>, query?: Record<string, string>): string {
    const config = ROUTE_MAPPINGS[route];
    let path = config.path;

    // Replace path params
    if (params) {
      for (const [key, value] of Object.entries(params)) {
        path = path.replace(`:${key}`, encodeURIComponent(value));
      }
    }

    // Build query string
    let queryString = '';
    if (query && Object.keys(query).length > 0) {
      const searchParams = new URLSearchParams();
      for (const [key, value] of Object.entries(query)) {
        searchParams.append(key, value);
      }
      queryString = '?' + searchParams.toString();
    }

    return `${this.httpsPrefix}/${path}${queryString}`;
  }

  /**
   * Store pending deep link (when app is not ready)
   */
  async storePendingLink(url: string): Promise<void> {
    try {
      const pending: PendingDeepLink = {
        url,
        timestamp: Date.now(),
      };
      await storage.setItem('pending_deep_link', pending);
    } catch (error) {
      console.error('Failed to store pending link:', error);
    }
  }

  /**
   * Process any pending deep links
   */
  private async processPendingLinks(): Promise<void> {
    try {
      const pending = await storage.getItem<PendingDeepLink>('pending_deep_link');
      if (pending) {
        // Only process if less than 5 minutes old
        if (Date.now() - pending.timestamp < 5 * 60 * 1000) {
          await this.handleUrl(pending.url);
        }
        await storage.removeItem('pending_deep_link');
      }
    } catch (error) {
      console.error('Failed to process pending links:', error);
    }
  }

  /**
   * Handle payment deep link
   */
  handlePaymentLink(address: string, amount?: string, token?: string, memo?: string): DeepLinkData {
    const query: Record<string, string> = { to: address };
    if (amount) query.amount = amount;
    if (token) query.token = token;
    if (memo) query.memo = memo;

    return {
      route: DeepLinkRoute.SEND,
      action: DeepLinkAction.PAYMENT,
      params: {},
      query,
    };
  }

  /**
   * Handle connection deep link (wallet connect)
   */
  handleConnectionLink(uri: string): DeepLinkData {
    return {
      route: DeepLinkRoute.WALLET,
      action: DeepLinkAction.CONNECT,
      params: {},
      query: { uri },
    };
  }

  /**
   * Handle authentication deep link
   */
  handleAuthLink(token: string, redirect?: string): DeepLinkData {
    const query: Record<string, string> = { token };
    if (redirect) query.redirect = redirect;

    return {
      route: DeepLinkRoute.HOME,
      action: DeepLinkAction.AUTH,
      params: {},
      query,
    };
  }

  /**
   * Open external URL
   */
  async openExternalUrl(url: string): Promise<boolean> {
    try {
      const supported = await Linking.canOpenURL(url);
      if (supported) {
        await Linking.openURL(url);
        return true;
      }
      return false;
    } catch (error) {
      console.error('Failed to open URL:', error);
      return false;
    }
  }

  /**
   * Open app settings
   */
  async openAppSettings(): Promise<void> {
    await Linking.openSettings();
  }

  /**
   * Get app URL prefix
   */
  getUrlPrefix(): string {
    return this.urlPrefix;
  }

  /**
   * Get web URL prefix
   */
  getWebUrlPrefix(): string {
    return this.httpsPrefix;
  }

  /**
   * Check if URL is a valid GAAS deep link
   */
  isValidDeepLink(url: string): boolean {
    return url.startsWith(this.urlPrefix) || url.startsWith(this.httpsPrefix);
  }

  /**
   * Share deep link
   */
  async shareDeepLink(route: DeepLinkRoute, params?: Record<string, string>, query?: Record<string, string>): Promise<void> {
    const url = this.generateWebUrl(route, params, query);
    // Note: Use expo-sharing or react-native-share in actual implementation
    console.log('Share URL:', url);
  }

  /**
   * Create payment request link
   */
  createPaymentRequest(address: string, amount: string, token: string = 'APT', memo?: string): string {
    const query: Record<string, string> = {
      to: address,
      amount,
      token,
    };
    if (memo) query.memo = memo;

    return this.generateWebUrl(DeepLinkRoute.SEND, {}, query);
  }

  /**
   * Create wallet connection link
   */
  createWalletConnectLink(uri: string): string {
    return this.generateUrl(DeepLinkRoute.WALLET, {}, { connect: uri });
  }

  /**
   * Cleanup
   */
  cleanup(): void {
    if (this.unsubscribe) {
      this.unsubscribe();
      this.unsubscribe = null;
    }
    this.listeners = [];
    this.isInitialized = false;
  }

  /**
   * Check if service is initialized
   */
  isServiceInitialized(): boolean {
    return this.isInitialized;
  }
}

export default new DeepLinkService();
