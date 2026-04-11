# GAAS Platform Mobile - Quick Start Guide

## Project Overview

This is the mobile application for the GAAS Platform, combining an Aptos blockchain wallet with AI chat capabilities. Built with React Native and Expo.

## Prerequisites

- Node.js >= 18.0.0
- npm or yarn
- Expo CLI: `npm install -g expo-cli`
- iOS Simulator (Mac only) or Android Studio

## Quick Start

### 1. Install Dependencies

```bash
cd /www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform/frontend-mobile
npm install
```

### 2. Configure Environment

```bash
cp .env.example .env
```

Edit `.env` with your configuration:
```env
EXPO_PUBLIC_GATEWAY_URL=https://api.aizcspace.com
EXPO_PUBLIC_APTOS_NETWORK=mainnet
EXPO_PUBLIC_APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com
```

### 3. Start Development Server

```bash
npm start
```

This will open Expo DevTools in your browser.

### 4. Run on Device/Simulator

**iOS Simulator (Mac only):**
```bash
npm run ios
```

**Android Emulator:**
```bash
npm run android
```

**Physical Device:**
1. Install "Expo Go" app from App Store or Google Play
2. Scan the QR code from the terminal
3. App will load on your device

## Project Structure

```
frontend-mobile/
├── src/
│   ├── config/          # Configuration files
│   ├── theme/           # Theme and styling
│   ├── types/           # TypeScript types
│   ├── services/        # API services
│   │   ├── api/         # API client
│   │   ├── ai/          # AI chat service
│   │   └── wallet/      # Wallet service
│   ├── stores/          # Zustand state management
│   ├── hooks/           # Custom React hooks
│   └── utils/           # Utility functions
├── app.json             # Expo configuration
├── package.json         # Dependencies
└── README.md            # Full documentation
```

## Key Features

### 1. Wallet Management
- Create new Aptos wallet with mnemonic
- Import existing wallet
- Support for APT, AIZC, AIT tokens
- Secure storage with biometric authentication

### 2. AI Chat
- ChatGPT-style interface
- Streaming responses
- Multiple AI models (GPT-3.5, GPT-4, Claude)
- Conversation history

### 3. Token Economy
- **APT**: Aptos native token (gas fees)
- **AIZC**: Governance token (platform benefits)
- **AIT**: Consumption token (AI services)

## Development Commands

```bash
# Development
npm start              # Start Expo dev server
npm run ios            # Run on iOS simulator
npm run android        # Run on Android emulator

# Testing
npm test               # Run tests
npm run lint           # Run ESLint
npm run type-check     # TypeScript type checking

# Building
npm run build:ios      # Build for iOS
npm run build:android  # Build for Android
```

## Core Services

### Wallet Service
```typescript
import walletService from '@services/wallet/walletService';

// Create wallet
const { account, mnemonic } = await walletService.createWallet();

// Import wallet
const account = await walletService.importWallet({ mnemonic });
```

### Chat Service
```typescript
import chatService from '@services/ai/chatService';

// Send message
const response = await chatService.sendMessage({
  model: 'gpt-3.5-turbo',
  messages: [{ role: 'user', content: 'Hello' }],
});
```

### API Client
```typescript
import apiClient from '@services/api/client';

// Make API request
const response = await apiClient.get('/api/users/profile');
```

## State Management

### Wallet Store
```typescript
import { useWalletStore } from '@stores/walletStore';

const { account, balances, createWallet } = useWalletStore();
```

### Chat Store
```typescript
import { useChatStore } from '@stores/chatStore';

const { conversations, sendMessage } = useChatStore();
```

## Custom Hooks

### useWallet Hook
```typescript
import { useWallet } from '@hooks/useWallet';

const { account, isConnected, getBalance } = useWallet();
```

## Utilities

### Format Utilities
```typescript
import { formatAddress, formatBalance, formatUSD } from '@utils/format';

formatAddress('0x1234...5678'); // "0x1234...5678"
formatBalance('100000000', 'APT'); // "1.0000"
formatUSD(123.45); // "$123.45"
```

### Validation Utilities
```typescript
import { isValidAddress, isValidAmount } from '@utils/validation';

isValidAddress('0x...'); // true/false
isValidAmount('1.5'); // true/false
```

## Configuration

### Aptos Configuration
Located in `src/config/aptos.ts`:
- Network settings (mainnet/testnet/devnet)
- Token addresses
- Gas configuration

### API Configuration
Located in `src/config/api.ts`:
- Gateway URL
- API endpoints
- Request configuration

### Constants
Located in `src/config/constants.ts`:
- Storage keys
- Pricing models
- Validation rules

## Theme System

### Colors
```typescript
import { colors } from '@theme/colors';

colors.primary[500]; // Primary color
colors.success[500]; // Success color
```

### Typography
```typescript
import { typography } from '@theme/typography';

typography.fontSize.lg; // 18
typography.fontFamily.bold; // 'Inter-Bold'
```

### Spacing
```typescript
import { spacing } from '@theme/spacing';

spacing[4]; // 16
spacing[8]; // 32
```

## Security Best Practices

1. **Never hardcode private keys or mnemonics**
2. **Use SecureStore for sensitive data**
3. **Implement biometric authentication**
4. **Validate all user inputs**
5. **Use HTTPS for all API calls**

## Troubleshooting

### Metro Bundler Issues
```bash
npx expo start --clear
```

### iOS Build Issues
```bash
cd ios && pod install && cd ..
```

### Android Build Issues
```bash
cd android && ./gradlew clean && cd ..
```

## Next Steps

1. **Read Full Documentation**: See `README.md` for complete details
2. **Review Architecture**: Check `CLAUDE.md` for architecture documentation
3. **Implement Features**: Start building app screens in `src/app/`
4. **Add Components**: Create reusable components in `src/components/`
5. **Write Tests**: Add tests for critical functionality

## Resources

- **Expo Documentation**: https://docs.expo.dev
- **React Native**: https://reactnative.dev
- **Aptos SDK**: https://aptos.dev
- **TypeScript**: https://www.typescriptlang.org

## Support

- **Issues**: Report bugs on GitHub
- **Email**: support@aizcspace.com
- **Documentation**: See `CLAUDE.md` and `README.md`

---

**Happy Coding!** 🚀

Built with ❤️ by GAAS Platform Team
