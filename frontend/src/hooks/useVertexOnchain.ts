import { useQuery } from '@tanstack/react-query'
import { getEndpointPriceX18 } from '../services/vertexOnchain'

export function useVertexPrice(productId: number, chainId: number = 42161) {
  return useQuery({
    queryKey: ['vertex-price-x18', productId, chainId],
    queryFn: () => getEndpointPriceX18(productId, chainId),
    staleTime: 30_000,
    refetchInterval: 30_000
  })
}
