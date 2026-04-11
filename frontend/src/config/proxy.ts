/**
 * 代理配置模块
 * 适用于中国网络环境，解决国外服务访问问题
 */

// 代理服务器地址
export const PROXY_CONFIG = {
  // HTTP/HTTPS 代理地址
  httpProxy: 'http://10.54.0.2:20171',
  httpsProxy: 'http://10.54.0.2:20171',

  // 不需要代理的地址列表
  noProxy: [
    // 本地地址
    'localhost',
    '127.0.0.1',
    // 私有 IP 段
    '10.*',
    '192.168.*',
    '172.16.*',
    '172.17.*',
    '172.18.*',
    '172.19.*',
    '172.20.*',
    '172.21.*',
    '172.22.*',
    '172.23.*',
    '172.24.*',
    '172.25.*',
    '172.26.*',
    '172.27.*',
    '172.28.*',
    '172.29.*',
    '172.30.*',
    '172.31.*',
    // 内部域名
    '*.local',
    '*.aizcspace.com',
    '*.gaas-platform.com',
    'aizcspace.com',
    'gaas-platform.com',
    'keycloak.aizcspace.com',
    'api.aizcspace.com',
    'localhost:8051',
    'localhost:8080',
    'localhost:3003',
    'localhost:8009',
  ],
};

// 需要通过代理访问的外部服务
export const PROXIED_SERVICES = {
  // Arbitrum RPC - 需要代理
  arbitrum: {
    url: 'https://arb1.arbitrum.io/rpc',
    requiresProxy: true,
  },
  // Ethereum Mainnet
  ethereum: {
    url: 'https://mainnet.infura.io/v3/your-infura-key',
    requiresProxy: true,
  },
  // Aptos - 可能需要代理
  aptos: {
    testnet: {
      url: 'https://fullnode.testnet.aptoslabs.com',
      requiresProxy: false,
    },
    mainnet: {
      url: 'https://fullnode.mainnet.aptoslabs.com',
      requiresProxy: false,
    },
  },
  // MetaMask 相关服务
  metamask: {
    infura: {
      url: 'https://infura.io',
      requiresProxy: true,
    },
  },
};

/**
 * 检查 URL 是否需要代理
 * @param url 要检查的 URL
 * @returns 是否需要代理
 */
export function requiresProxy(url: string): boolean {
  try {
    const hostname = new URL(url).hostname;

    // 检查是否在 noProxy 列表中
    for (const pattern of PROXY_CONFIG.noProxy) {
      if (matchPattern(hostname, pattern)) {
        return false;
      }
    }

    return true;
  } catch {
    return false;
  }
}

/**
 * 匹配通配符模式
 * @param hostname 主机名
 * @param pattern 模式（支持 * 通配符）
 * @returns 是否匹配
 */
function matchPattern(hostname: string, pattern: string): boolean {
  // 精确匹配
  if (pattern === hostname) {
    return true;
  }

  // 通配符匹配
  if (pattern.includes('*')) {
    const regex = new RegExp('^' + pattern.replace(/\*/g, '.*') + '$');
    return regex.test(hostname);
  }

  // 后缀匹配（如 .aizcspace.com 匹配所有子域名）
  if (pattern.startsWith('.')) {
    return hostname.endsWith(pattern) || hostname === pattern.slice(1);
  }

  return false;
}

/**
 * 获取带代理配置的 fetch 选项
 * @param url 请求 URL
 * @returns fetch 选项
 */
export function getFetchOptions(url: string): RequestInit {
  const needsProxy = requiresProxy(url);

  if (needsProxy) {
    // 在 Vite 开发服务器中，代理配置会自动处理
    // 这里返回的选项可用于特殊处理
    return {
      headers: {
        // 可以添加自定义头标识需要代理
        'X-Needs-Proxy': 'true',
      },
    };
  }

  return {};
}

/**
 * 创建 RPC URL（使用 Vite 代理）
 * @param network 网络名称
 * @returns 本地代理 URL
 */
export function getRpcProxyUrl(network: 'arbitrum' | 'ethereum' | 'aptos'): string {
  const proxyUrls: Record<string, string> = {
    arbitrum: '/rpc/arbitrum',
    ethereum: '/rpc/ethereum',
    aptos: '/rpc/aptos',
  };

  return proxyUrls[network] || '';
}

export default PROXY_CONFIG;
