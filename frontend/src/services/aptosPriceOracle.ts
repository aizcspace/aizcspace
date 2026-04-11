import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function getPrice(asset: string): Promise<number> {
  try {
    const [price] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::price_oracle::get_price`,
        functionArguments: [asset]
      }
    });
    return Number(price) / 1e9;
  } catch {
    return 0;
  }
}

export async function getPriceInfo(asset: string) {
  try {
    const [price, lastUpdate, sourceCount] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::price_oracle::get_price_info`,
        functionArguments: [asset]
      }
    });
    return { price: Number(price) / 1e9, lastUpdate: Number(lastUpdate), sourceCount: Number(sourceCount) };
  } catch {
    return { price: 0, lastUpdate: 0, sourceCount: 0 };
  }
}

export async function updateFromSpotDex(keeper: any, asset: string, marketId: number) {
  return await aptosClient.transaction.build.simple({
    sender: keeper.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::price_oracle::update_from_spot_dex`,
      functionArguments: [asset, marketId]
    }
  });
}

export async function updateExternalPrice(keeper: any, asset: string, price: number, confidence: number) {
  return await aptosClient.transaction.build.simple({
    sender: keeper.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::price_oracle::update_external_price`,
      functionArguments: [asset, BigInt(Math.floor(price * 1e9)).toString(), confidence]
    }
  });
}
