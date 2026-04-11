import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function addLiquidity(account: any, marketId: number, baseAmount: number, quoteAmount: number, minLp: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::spot_dex::add_liquidity`,
      functionArguments: [marketId, Math.floor(baseAmount * 1e8), Math.floor(quoteAmount * 1e8), Math.floor(minLp * 1e8)]
    }
  });
}

export async function removeLiquidity(account: any, marketId: number, lpAmount: number, minBase: number, minQuote: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::spot_dex::remove_liquidity`,
      functionArguments: [marketId, Math.floor(lpAmount * 1e8), Math.floor(minBase * 1e8), Math.floor(minQuote * 1e8)]
    }
  });
}

export async function swapExactIn(account: any, marketId: number, baseIn: number, minQuoteOut: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::spot_dex::swap_exact_in`,
      functionArguments: [marketId, Math.floor(baseIn * 1e8), Math.floor(minQuoteOut * 1e8)]
    }
  });
}

export async function swapExactOut(account: any, marketId: number, quoteOut: number, maxBaseIn: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::spot_dex::swap_exact_out`,
      functionArguments: [marketId, Math.floor(quoteOut * 1e8), Math.floor(maxBaseIn * 1e8)]
    }
  });
}

export async function getMarket(marketId: number) {
  try {
    const [baseAsset, quoteAsset, baseReserve, quoteReserve, lpSupply, feeBps, paused] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::spot_dex::get_market`,
        functionArguments: [marketId]
      }
    });
    return { baseAsset: baseAsset as string, quoteAsset: quoteAsset as string, baseReserve: BigInt(baseReserve as string), quoteReserve: BigInt(quoteReserve as string), lpSupply: BigInt(lpSupply as string), feeBps: Number(feeBps), paused: paused as boolean };
  } catch {
    return { baseAsset: '', quoteAsset: '', baseReserve: 0n, quoteReserve: 0n, lpSupply: 0n, feeBps: 0, paused: false };
  }
}
