import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function registerUser(account: any, projectId: number, allocationHint: number, whitelistProof: string[], kycProof: string[]) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::launchpad::register_user`,
      functionArguments: [projectId, Math.floor(allocationHint * 1e8), whitelistProof.map(p => Array.from(Buffer.from(p, 'hex'))), kycProof.map(p => Array.from(Buffer.from(p, 'hex')))]
    }
  });
}

export async function participate(account: any, projectId: number, amount: number, merkleProof: string[], kycProof: string[]) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::launchpad::participate`,
      functionArguments: [projectId, Math.floor(amount * 1e8), merkleProof.map(p => Array.from(Buffer.from(p, 'hex'))), kycProof.map(p => Array.from(Buffer.from(p, 'hex')))]
    }
  });
}

export async function claim(account: any, projectId: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::launchpad::claim`,
      functionArguments: [projectId]
    }
  });
}

export async function refund(account: any, projectId: number) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::launchpad::refund`,
      functionArguments: [projectId]
    }
  });
}
