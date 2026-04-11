import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function initMining(admin: any) {
  return await aptosClient.transaction.build.simple({
    sender: admin.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::token_economy_mining::init`,
      functionArguments: []
    }
  });
}

export async function registerMiner(account: any) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::token_economy_mining::register_miner`,
      functionArguments: []
    }
  });
}

export async function recordRequest(account: any, minerAddr: string, success: boolean) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::token_economy_mining::record_request`,
      functionArguments: [minerAddr, success]
    }
  });
}

export async function recordEarnings(account: any, amount: number, requestId: string) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::token_economy_mining::record_earnings`,
      functionArguments: [Math.floor(amount * 1e8), Array.from(new TextEncoder().encode(requestId))]
    }
  });
}

export async function getMinerInfo(address: string) {
  try {
    const [score, total, successful, earnings] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::token_economy_mining::get_miner_info`,
        functionArguments: [address]
      }
    });
    return { reputationScore: Number(score), totalRequests: Number(total), successfulRequests: Number(successful), totalEarnings: Number(earnings) / 1e8 };
  } catch {
    return { reputationScore: 0, totalRequests: 0, successfulRequests: 0, totalEarnings: 0 };
  }
}
