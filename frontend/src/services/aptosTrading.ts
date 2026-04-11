import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export interface OpenPositionParams {
  marketId: number;
  size: number;
  isLong: boolean;
  margin: number;
  maxLeverage: number;
}

export async function openPosition(account: any, params: OpenPositionParams) {
  const { marketId, size, isLong, margin, maxLeverage } = params;
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::perp_engine::open_position`,
      functionArguments: [marketId, BigInt(Math.floor(size * 1e9)).toString(), isLong, Math.floor(margin * 1e8), maxLeverage]
    }
  });
}

export async function closePosition(account: any, marketId: number, closeSize: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::perp_engine::close_position`,
      functionArguments: [marketId, BigInt(Math.floor(closeSize * 1e9)).toString()]
    }
  });
}

export async function settleFunding(keeper: any, marketId: number) {
  return await aptosClient.transaction.build.simple({
    sender: keeper.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::perp_engine::settle_funding`,
      functionArguments: [marketId]
    }
  });
}

export async function liquidate(liquidator: any, marketId: number, user: string) {
  return await aptosClient.transaction.build.simple({
    sender: liquidator.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::perp_engine::liquidate`,
      functionArguments: [marketId, user]
    }
  });
}

export async function getPosition(user: string, marketId: number) {
  try {
    const [size, isLong, entryPrice, margin] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::perp_engine::get_position`,
        functionArguments: [user, marketId]
      }
    });
    return { size: BigInt(size as string), isLong: isLong as boolean, entryPrice: BigInt(entryPrice as string), margin: BigInt(margin as string) };
  } catch {
    return { size: 0n, isLong: true, entryPrice: 0n, margin: 0n };
  }
}
