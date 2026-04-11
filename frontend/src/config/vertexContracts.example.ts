/**
 * VERTEX 合约地址使用示例
 * 
 * 使用方法：
 * import { getVertexContracts, getVertexEndpointAddress } from '@/config/vertexContracts';
 * 
 * // 获取当前链的合约地址
 * const contracts = getVertexContracts(42161); // Arbitrum
 * console.log('Endpoint:', contracts.endpoint);
 * console.log('Clearinghouse:', contracts.clearinghouse);
 * 
 * // 或者通过 vertexWallet 服务获取
 * import { vertexWallet } from '@/services/vertexWallet';
 * const contracts = vertexWallet.getCurrentContracts();
 * if (contracts) {
 *   console.log('Endpoint:', contracts.endpoint);
 * }
 */

