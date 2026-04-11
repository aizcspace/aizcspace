import { create } from 'zustand';

export type WizardStep =
  | 'basic'
  | 'token'
  | 'round'
  | 'whitelist'
  | 'payment'
  | 'review';

export interface BasicInfoDraft {
  name: string;
  slug: string;
  logoUrl: string;
  brief: string;
  links: {
    site?: string;
    whitepaper?: string;
    twitter?: string;
  };
  tosAccepted: boolean;
  riskAccepted: boolean;
}

export interface TokenDraft {
  mode: 'existing' | 'template';
  address?: string;
  symbol?: string;
  decimals?: number;
  totalSupply?: string;
}

export interface WizardDraft {
  basic: BasicInfoDraft;
  token: TokenDraft;
  whitelist?: {
    kycRequired: boolean;
    restrictedRegions: string[];
    items: { address: string; quota?: string }[];
  };
  payment?: {
    networks: { chainId: number; token: string; recvAddress: string }[];
  };
  sale?: {
    mode: 'auction' | 'lbp';
    startAt?: string; // ISO
    endAt?: string;   // ISO
    // auction
    auction?: {
      price?: string;
      min?: string;
      max?: string;
      hardCap?: string;
    };
    // lbp
    lbp?: {
      tokenA?: string;
      tokenB?: string;
      startWeight?: string; // 0-1
      endWeight?: string;   // 0-1
      startPrice?: string;
    };
  };
}

export interface WizardState {
  projectId: string;
  current: WizardStep;
  saving: boolean;
  lastSavedAt?: number;
  draft: WizardDraft;
  setCurrent: (s: WizardStep) => void;
  updateDraft: (p: Partial<WizardDraft>) => void;
  replaceDraft: (d: WizardDraft) => void;
  markSaving: (b: boolean) => void;
  setLastSavedAt: (t: number) => void;
  reset: (projectId: string) => void;
}

const emptyDraft: WizardDraft = {
  basic: {
    name: '',
    slug: '',
    logoUrl: '',
    brief: '',
    links: {},
    tosAccepted: false,
    riskAccepted: false,
  },
  token: { mode: 'existing' },
  payment: { networks: [{ chainId: 42161, token: 'USDT', recvAddress: '' }] },
  sale: { mode: 'auction', auction: {}, lbp: {} },
};

export const useWizardStore = create<WizardState>((set) => ({
  projectId: 'draft',
  current: 'basic',
  saving: false,
  draft: emptyDraft,
  setCurrent: (s) => set({ current: s }),
  updateDraft: (p) => set((st) => ({ draft: { ...st.draft, ...p } })),
  replaceDraft: (d) => set({ draft: d }),
  markSaving: (b) => set({ saving: b }),
  setLastSavedAt: (t) => set({ lastSavedAt: t }),
  reset: (projectId: string) => set({ projectId, current: 'basic', draft: emptyDraft }),
}));


