/**
 * Wallet Service
 * Handles wallet creation, import, and management
 */

import { Aptos, AptosConfig, Network, Account, Ed25519PrivateKey } from '@aptos-labs/ts-sdk';
import * as SecureStore from 'expo-secure-store';
import { generateMnemonic, mnemonicToSeedSync } from '@scure/bip39';
import { wordlist } from '@scure/bip39/wordlists/english';
import { HDKey } from '@scure/bip32';
import { STORAGE_KEYS } from '@config/constants';
import { WALLET_CONFIG, getCurrentNetwork, APTOS_NETWORKS } from '@config/aptos';
import type {
  WalletAccount,
  WalletMnemonic,
  CreateWalletParams,
  ImportWalletParams,
} from '@types/wallet';

class WalletService {
  private aptos: Aptos;

  constructor() {
    const network = getCurrentNetwork();
    const config = new AptosConfig({ network: network as Network });
    this.aptos = new Aptos(config);
  }

  /**
   * Create a new wallet with mnemonic phrase
   */
  async createWallet(params?: CreateWalletParams): Promise<{
    account: WalletAccount;
    mnemonic: string;
  }> {
    try {
      const strength = params?.mnemonicStrength || WALLET_CONFIG.mnemonicStrength;
      const mnemonic = generateMnemonic(wordlist, strength);

      const account = await this.deriveAccountFromMnemonic(mnemonic);

      // Store encrypted mnemonic and account info
      await this.storeWalletSecurely(mnemonic, account);

      return {
        account: {
          address: account.accountAddress.toString(),
          publicKey: account.publicKey.toString(),
          name: params?.name,
          createdAt: Date.now(),
        },
        mnemonic,
      };
    } catch (error) {
      console.error('Failed to create wallet:', error);
      throw new Error('Failed to create wallet');
    }
  }

  /**
   * Import wallet from mnemonic or private key
   */
  async importWallet(params: ImportWalletParams): Promise<WalletAccount> {
    try {
      let account: Account;

      if (params.mnemonic) {
        account = await this.deriveAccountFromMnemonic(params.mnemonic);
        await SecureStore.setItemAsync(STORAGE_KEYS.WALLET_MNEMONIC, params.mnemonic);
      } else if (params.privateKey) {
        const privateKey = new Ed25519PrivateKey(params.privateKey);
        account = Account.fromPrivateKey({ privateKey });
        await SecureStore.setItemAsync(STORAGE_KEYS.WALLET_PRIVATE_KEY, params.privateKey);
      } else {
        throw new Error('Either mnemonic or private key is required');
      }

      await SecureStore.setItemAsync(
        STORAGE_KEYS.WALLET_ADDRESS,
        account.accountAddress.toString()
      );

      return {
        address: account.accountAddress.toString(),
        publicKey: account.publicKey.toString(),
        name: params.name,
        createdAt: Date.now(),
      };
    } catch (error) {
      console.error('Failed to import wallet:', error);
      throw new Error('Failed to import wallet');
    }
  }

  /**
   * Get current wallet account
   */
  async getCurrentAccount(): Promise<WalletAccount | null> {
    try {
      const address = await SecureStore.getItemAsync(STORAGE_KEYS.WALLET_ADDRESS);
      if (!address) return null;

      const mnemonic = await SecureStore.getItemAsync(STORAGE_KEYS.WALLET_MNEMONIC);
      if (mnemonic) {
        const account = await this.deriveAccountFromMnemonic(mnemonic);
        return {
          address: account.accountAddress.toString(),
          publicKey: account.publicKey.toString(),
          createdAt: Date.now(),
        };
      }

      return null;
    } catch (error) {
      console.error('Failed to get current account:', error);
      return null;
    }
  }

  /**
   * Delete wallet (logout)
   */
  async deleteWallet(): Promise<void> {
    try {
      await SecureStore.deleteItemAsync(STORAGE_KEYS.WALLET_MNEMONIC);
      await SecureStore.deleteItemAsync(STORAGE_KEYS.WALLET_PRIVATE_KEY);
      await SecureStore.deleteItemAsync(STORAGE_KEYS.WALLET_ADDRESS);
    } catch (error) {
      console.error('Failed to delete wallet:', error);
      throw new Error('Failed to delete wallet');
    }
  }

  /**
   * Derive account from mnemonic using BIP44
   */
  private async deriveAccountFromMnemonic(mnemonic: string): Promise<Account> {
    const seed = mnemonicToSeedSync(mnemonic);
    const hdKey = HDKey.fromMasterSeed(seed);
    const derivedKey = hdKey.derive(WALLET_CONFIG.derivationPath);

    if (!derivedKey.privateKey) {
      throw new Error('Failed to derive private key');
    }

    const privateKey = new Ed25519PrivateKey(derivedKey.privateKey);
    return Account.fromPrivateKey({ privateKey });
  }

  /**
   * Store wallet securely
   */
  private async storeWalletSecurely(mnemonic: string, account: Account): Promise<void> {
    await SecureStore.setItemAsync(STORAGE_KEYS.WALLET_MNEMONIC, mnemonic);
    await SecureStore.setItemAsync(
      STORAGE_KEYS.WALLET_ADDRESS,
      account.accountAddress.toString()
    );
  }

  /**
   * Get Aptos client instance
   */
  getAptosClient(): Aptos {
    return this.aptos;
  }

  /**
   * Switch network
   */
  switchNetwork(network: keyof typeof APTOS_NETWORKS): void {
    const config = new AptosConfig({ network: network as Network });
    this.aptos = new Aptos(config);
  }
}

export default new WalletService();
