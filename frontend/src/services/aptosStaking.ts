import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function stake(account: any, amount: number, lockWeeks: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::staking::stake`,
      functionArguments: [Math.floor(amount * 1e8), lockWeeks]
    }
  });
}

export async function claimReward(account: any) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::staking::claim_reward`,
      functionArguments: []
    }
  });
}

export async function unstake(account: any) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::staking::unstake`,
      functionArguments: []
    }
  });
}

export async function getUserInfo(address: string) {
  try {
    const [exists, amount, lockWeeks, unlockTs, boostBps, rewardAccrued] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::staking::get_user_info`,
        functionArguments: [address]
      }
    });
    return { exists: exists as boolean, amount: Number(amount) / 1e8, lockWeeks: Number(lockWeeks), unlockTs: Number(unlockTs), boostBps: Number(boostBps), rewardAccrued: Number(rewardAccrued) / 1e8 };
  } catch {
    return { exists: false, amount: 0, lockWeeks: 0, unlockTs: 0, boostBps: 0, rewardAccrued: 0 };
  }
}
