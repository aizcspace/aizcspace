import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function userInvestAit(account: any, projectId: string, amount: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::project_investment::user_invest_ait`,
      functionArguments: [projectId, Math.floor(amount * 1e8)]
    }
  });
}

export async function userInvestAizc(account: any, projectId: string, amount: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::project_investment::user_invest_aizc`,
      functionArguments: [projectId, Math.floor(amount * 1e8)]
    }
  });
}

export async function minerInvest(account: any, projectId: string, amount: number, models: string[], endpoint: string) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::project_investment::miner_invest`,
      functionArguments: [projectId, Math.floor(amount * 1e8), models, endpoint]
    }
  });
}

export async function getInvestment(investmentId: number) {
  try {
    const [investor, investorType, investToken, amount, tokenAllocated, status] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::project_investment::get_investment`,
        functionArguments: [investmentId]
      }
    });
    return { investor: investor as string, investorType: Number(investorType), investToken: Number(investToken), amount: Number(amount) / 1e8, tokenAllocated: Number(tokenAllocated) / 1e8, status: Number(status) };
  } catch {
    return { investor: '', investorType: 0, investToken: 0, amount: 0, tokenAllocated: 0, status: 0 };
  }
}

export async function getMinerInvestment(investmentId: number) {
  try {
    const [availableQuota, usedQuota, overdraftAmount] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::project_investment::get_miner_investment`,
        functionArguments: [investmentId]
      }
    });
    return { availableQuota: Number(availableQuota) / 1e8, usedQuota: Number(usedQuota) / 1e8, overdraftAmount: Number(overdraftAmount) / 1e8 };
  } catch {
    return { availableQuota: 0, usedQuota: 0, overdraftAmount: 0 };
  }
}

export async function getProject(projectId: string) {
  try {
    const [fundingTarget, currentFunding, status] = await aptosClient.view({
      payload: {
        function: `${AIZC_ADMIN_ADDRESS}::project_investment::get_project`,
        functionArguments: [projectId]
      }
    });
    return { fundingTarget: Number(fundingTarget) / 1e8, currentFunding: Number(currentFunding) / 1e8, status: Number(status) };
  } catch {
    return { fundingTarget: 0, currentFunding: 0, status: 0 };
  }
}
