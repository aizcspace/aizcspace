/**
 * User Types
 */

export interface User {
  id: string;
  address: string;
  email?: string;
  username?: string;
  avatar?: string;
  createdAt: number;
  updatedAt: number;
}

export interface UserProfile extends User {
  bio?: string;
  website?: string;
  twitter?: string;
  discord?: string;
  membershipLevel: MembershipLevel;
  totalSpent: number;
  totalEarned: number;
}

export type MembershipLevel = 'free' | 'bronze' | 'silver' | 'gold' | 'platinum';

export interface UserBalance {
  apt: string;
  aizc: string;
  ait: string;
  totalUsd: number;
}

export interface UserUsage {
  chat: {
    totalMessages: number;
    dailyMessages: number;
    dailyLimit: number;
  };
  api: {
    totalCalls: number;
    monthlyCalls: number;
    monthlyLimit: number;
  };
  storage: {
    used: number;
    limit: number;
  };
}

export interface UserSettings {
  theme: 'light' | 'dark' | 'auto';
  language: string;
  currency: string;
  notifications: {
    push: boolean;
    email: boolean;
    transaction: boolean;
    marketing: boolean;
  };
  security: {
    biometric: boolean;
    autoLock: boolean;
    autoLockTimeout: number;
  };
  privacy: {
    showBalance: boolean;
    showActivity: boolean;
  };
}

export interface UserState {
  user: UserProfile | null;
  balance: UserBalance | null;
  usage: UserUsage | null;
  settings: UserSettings;
  isLoading: boolean;
  error: string | null;
}
