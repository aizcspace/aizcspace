/**
 * ⚠️ 废弃模块 (DEPRECATED)
 *
 * 此模块已被废弃，不再维护。
 * 请使用 src/features/console/wallet/ 替代。
 *
 * 废弃原因:
 * - 使用 wagmi hooks 导致连接错误
 * - 缺乏 Mock 数据支持
 * - 与主控制台风格不一致
 *
 * 替代方案:
 * import { WalletPage } from '@/features/console/wallet/WalletPage';
 *
 * 保留此文件仅作参考，将在未来版本中删除。
 */

export { default as WalletPage } from './WalletPage';
export { default as PortfolioOverview } from './components/PortfolioOverview';
export { default as TokenList } from './components/TokenList';
export { default as TransactionHistory } from './components/TransactionHistory';
export { default as SendTransaction } from './components/SendTransaction';
export { default as ReceiveModal } from './components/ReceiveModal';
export { default as NetworkSwitcher } from './components/NetworkSwitcher';
export { default as WalletConnectModal } from './components/WalletConnectModal';
