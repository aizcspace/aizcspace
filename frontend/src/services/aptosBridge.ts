import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

export async function mintWrapped(relayer: any, assetMetadata: string, recipient: string, amount: number, proofNonce: number, proofHash: string, signerAddrs: string[], signatures: string[]) {
  return await aptosClient.transaction.build.simple({
    sender: relayer.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::bridge_vault::mint_wrapped`,
      functionArguments: [assetMetadata, recipient, Math.floor(amount * 1e8), proofNonce, Array.from(Buffer.from(proofHash, 'hex')), signerAddrs, signatures.map(s => Array.from(Buffer.from(s, 'hex')))]
    }
  });
}

export async function burnWrapped(account: any, assetMetadata: string, amount: number, destChain: string) {
  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: `${AIZC_ADMIN_ADDRESS}::bridge_vault::burn_wrapped`,
      functionArguments: [assetMetadata, Math.floor(amount * 1e8), Array.from(new TextEncoder().encode(destChain))]
    }
  });
}
