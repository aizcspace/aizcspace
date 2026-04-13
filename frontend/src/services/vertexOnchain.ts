import { createPublicClient, http } from 'viem'
import { arbitrum } from 'viem/chains'
import { getVertexEndpointAddress, getVertexClearinghouseAddress } from '../config/vertexContracts'

// 最小 ABI 片段：Endpoint.getPriceX18(uint32) -> uint256
const endpointAbi = [
  {
    type: 'function',
    name: 'getPriceX18',
    stateMutability: 'view',
    inputs: [{ name: 'productId', type: 'uint32' }],
    outputs: [{ name: '', type: 'uint256' }]
  }
] as const

// 可扩展：根据需要添加 Clearinghouse 的只读方法 ABI 片段
const clearinghouseAbi = [
  // 示例：占位，后续根据需要添加 view 方法
] as const

// 创建公共客户端（默认使用 Arbitrum 主网；也可按需切换）
const publicClient = createPublicClient({ chain: arbitrum, transport: http() })

export async function getEndpointPriceX18(productId: number, chainId: number = 42161) {
  const endpoint = getVertexEndpointAddress(chainId)
  const value = await publicClient.readContract({
    address: endpoint as `0x${string}`,
    abi: endpointAbi,
    functionName: 'getPriceX18',
    args: [productId],
  } as any)
  return value // 1e18 精度
}

export async function readClearinghouseView<T = unknown>(
  functionName: string,
  args: readonly unknown[] = [],
  chainId: number = 42161
): Promise<T> {
  const clearinghouse = getVertexClearinghouseAddress(chainId)
  // @ts-expect-error 动态函数名调用，调用方需传入正确的 ABI 与函数名
  const result: T = await publicClient.readContract({
    address: clearinghouse as `0x${string}`,
    abi: clearinghouseAbi as any,
    functionName,
    args,
  } as any)
  return result
}
