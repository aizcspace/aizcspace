# GAAS Platform Mobile

<div align="center">
  <h3>Aptos Wallet + AI Chat Application</h3>
  <p>Your gateway to the GAAS ecosystem on mobile</p>
</div>

## Overview

GAAS Platform Mobile is a comprehensive mobile application that combines a secure Aptos blockchain wallet with an intelligent AI chat assistant. Built with React Native and Expo, it serves as the unified mobile entry point for all GAAS platform services.

### Key Features

- **🔐 Secure Aptos Wallet**
  - Create and import wallets with mnemonic phrases
  - Support for APT, AIZC, and AIT tokens
  - Secure storage with biometric authentication
  - Transaction history and real-time balance updates

- **🤖 AI Chat Assistant**
  - ChatGPT-style conversational interface
  - Streaming responses for real-time interaction
  - Multi-turn conversations with context
  - Integration with GAAS AI services

- **💰 Token Economy**
  - APT: Aptos native token for gas fees
  - AIZC: Governance token for platform benefits
  - AIT: Consumption token for AI services

- **🌐 GAAS Ecosystem Integration**
  - Access AI Model Market
  - Browse API Market
  - Use Skill Market
  - Run AI Workflows

## Technology Stack

- **Framework**: React Native 0.73 + Expo SDK 50
- **Language**: TypeScript 5.3
- **Navigation**: Expo Router (file-based routing)
- **State Management**: Zustand + React Query
- **UI Components**: React Native Paper + Custom Components
- **Blockchain**: Aptos SDK (@aptos-labs/ts-sdk)
- **Security**: expo-secure-store, expo-local-authentication

## Project Structure

```
frontend-mobile/
├── src/
│   ├── app/                    # Expo Router pages
│   │   ├── (tabs)/            # Bottom tab navigation
│   │   │   ├── index.tsx      # Home (AI Chat)
│   │   │   ├── wallet.tsx     # Wallet
│   │   │   ├── discover.tsx   # Discover (GAAS Projects)
│   │   │   └── profile.tsx    # Profile
│   │   ├── auth/              # Authentication flows
│   │   ├── chat/              # Chat screens
│   │   └── wallet/            # Wallet screens
│   ├── components/            # Reusable components
│   ├── services/              # API services
│   ├── stores/                # State management
│   ├── hooks/                 # Custom hooks
│   ├── utils/                 # Utility functions
│   ├── types/                 # TypeScript types
│   ├── config/                # Configuration
│   └── theme/                 # Theme configuration
├── assets/                    # Static assets
├── app.json                   # Expo configuration
├── package.json               # Dependencies
└── README.md                  # This file
```

## Getting Started

### Prerequisites

- Node.js >= 18.0.0
- npm or yarn
- Expo CLI
- iOS Simulator (for iOS development)
- Android Studio (for Android development)

### Installation

1. **Clone the repository**
   ```bash
   cd /www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform/frontend-mobile
   ```

2. **Install dependencies**
   ```bash
   npm install
   ```

3. **Configure environment variables**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` with your configuration:
   ```env
   EXPO_PUBLIC_GATEWAY_URL=https://api.aizcspace.com
   EXPO_PUBLIC_APTOS_NETWORK=mainnet
   EXPO_PUBLIC_APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com
   EXPO_PUBLIC_LITELLM_URL=https://litellm.aizcspace.com
   ```

4. **Start the development server**
   ```bash
   npm start
   ```

### Running on Devices

**iOS Simulator**
```bash
npm run ios
```

**Android Emulator**
```bash
npm run android
```

**Physical Device**
1. Install Expo Go app from App Store or Google Play
2. Scan the QR code from the terminal
3. App will load on your device

## Development

### Available Scripts

```bash
# Development
npm start              # Start Expo dev server
npm run ios            # Run on iOS simulator
npm run android        # Run on Android emulator
npm run web            # Run in web browser

# Testing
npm test               # Run tests
npm run test:watch     # Run tests in watch mode
npm run test:coverage  # Generate coverage report

# Code Quality
npm run lint           # Run ESLint
npm run lint:fix       # Fix ESLint issues
npm run type-check     # Run TypeScript type checking
npm run format         # Format code with Prettier

# Building
npm run build:ios      # Build for iOS
npm run build:android  # Build for Android
npm run build:all      # Build for all platforms
```

### Code Style

This project follows strict TypeScript and React Native best practices:

- **TypeScript**: Strict mode enabled
- **ESLint**: Airbnb React Native configuration
- **Prettier**: Automatic code formatting
- **Naming Conventions**:
  - Components: PascalCase (e.g., `WalletCard.tsx`)
  - Hooks: camelCase with `use` prefix (e.g., `useWallet.ts`)
  - Utils: camelCase (e.g., `formatAddress.ts`)
  - Types: PascalCase (e.g., `WalletAccount`)
  - Constants: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`)

## Core Features

### 1. Wallet Management

**Create Wallet**
- Generate secure 12 or 24-word mnemonic phrase
- Derive Aptos account from mnemonic
- Store encrypted in secure storage

**Import Wallet**
- Import from mnemonic phrase
- Import from private key
- Support multiple accounts

**Token Management**
- View APT, AIZC, AIT balances
- Add custom Aptos tokens
- Real-time balance updates

**Transactions**
- Send tokens to any Aptos address
- Receive with QR code
- View transaction history
- Gas fee estimation

### 2. AI Chat

**Conversation**
- ChatGPT-style interface
- Streaming responses
- Multi-turn context
- Conversation history

**AI Models**
- GPT-3.5 Turbo (0.1 AIT/message)
- GPT-4 (1 AIT/message)
- Claude (0.5 AIT/message)
- Custom GAAS models

**Features**
- Code generation and explanation
- Text translation and summarization
- General knowledge Q&A
- GAAS service integration

### 3. GAAS Integration

**Markets**
- AI Model Market: Browse and purchase AI models
- API Market: Access various APIs
- Skill Market: Use pre-built AI skills
- Talent Market: Connect with AI experts

**Services**
- Workflow orchestration
- Knowledge base management
- Real-time collaboration
- Cloud synchronization

### 4. User Profile

**Account**
- Wallet address display
- Asset overview
- Usage statistics
- Membership level

**Settings**
- Security (biometric, password)
- Network (mainnet/testnet)
- Language preferences
- Theme (light/dark mode)

## Token Economy

### APT (Aptos Coin)
- **Purpose**: Native Aptos blockchain token
- **Use Cases**: Gas fees, network operations
- **Acquisition**: Exchange purchase, transfers

### AIZC (AI Zone Coin)
- **Purpose**: GAAS platform governance token
- **Benefits**:
  - Platform governance voting
  - Service discounts
  - Staking rewards
  - Membership perks
- **Acquisition**: Exchange, platform rewards, referrals

### AIT (AI Token)
- **Purpose**: AI service consumption token
- **Use Cases**:
  - Pay for AI conversations
  - Purchase AI models and APIs
  - Access premium features
- **Acquisition**: Exchange APT/AIZC, top-up, task rewards

### Pricing Model

**Free Tier**
- Basic AI chat (daily limit)
- Wallet features
- GAAS browsing

**Pay-per-Use**
- GPT-3.5: 0.1 AIT/message
- GPT-4: 1 AIT/message
- Claude: 0.5 AIT/message
- Image generation: 5 AIT/image
- Voice recognition: 0.5 AIT/minute

**Subscription**
- Monthly: 100 AIT/month (unlimited chat)
- Annual: 1000 AIT/year (20% discount)

## Security

### Wallet Security
- **Mnemonic Storage**: Encrypted in expo-secure-store
- **Private Key**: Never exposed or logged
- **Biometric Auth**: Face ID / Touch ID / Fingerprint
- **Transaction Signing**: User confirmation required

### Network Security
- **HTTPS Only**: All API calls use HTTPS
- **Certificate Pinning**: Prevent MITM attacks
- **Request Validation**: Verify all responses

### Data Security
- **Sensitive Data**: Encrypted at rest
- **Secure Storage**: expo-secure-store for keys
- **Data Minimization**: Only store necessary data
- **Regular Cleanup**: Clear caches periodically

## API Integration

### GAAS Gateway API

**Authentication**
```typescript
POST /api/auth/wallet-login
{
  "address": "0x...",
  "signature": "0x...",
  "message": "Login to GAAS Platform"
}
```

**AI Chat**
```typescript
POST /api/ai/chat/completions
{
  "model": "gpt-3.5-turbo",
  "messages": [
    { "role": "user", "content": "Hello" }
  ],
  "stream": true
}
```

**Token Operations**
```typescript
GET /api/tokens/balance?address=0x...
POST /api/tokens/transfer
{
  "from": "0x...",
  "to": "0x...",
  "amount": "1000000",
  "token": "AIZC"
}
```

### Aptos RPC API

**Account Info**
```typescript
GET https://fullnode.mainnet.aptoslabs.com/v1/accounts/{address}
```

**Submit Transaction**
```typescript
POST https://fullnode.mainnet.aptoslabs.com/v1/transactions
```

## Building & Deployment

### Development Build

**iOS**
```bash
eas build --profile development --platform ios
```

**Android**
```bash
eas build --profile development --platform android
```

### Production Build

**iOS**
```bash
eas build --profile production --platform ios
```

**Android**
```bash
eas build --profile production --platform android
```

### Submission

**App Store**
```bash
eas submit --platform ios
```

**Google Play**
```bash
eas submit --platform android
```

### Over-the-Air Updates

```bash
eas update --branch production --message "Bug fixes and improvements"
```

## Testing

### Unit Tests
```bash
npm test
```

### Coverage Report
```bash
npm run test:coverage
```

### E2E Tests
```bash
# Install Detox
npm install -g detox-cli

# Run E2E tests
detox test --configuration ios.sim.debug
```

## Troubleshooting

### Common Issues

**Metro Bundler Issues**
```bash
npx expo start --clear
```

**iOS Build Fails**
```bash
cd ios
pod deintegrate
pod install
cd ..
```

**Android Build Fails**
```bash
cd android
./gradlew clean
cd ..
```

**Wallet Connection Issues**
- Check Aptos network configuration
- Verify node URL is accessible
- Ensure private key format is correct

**AI Chat Not Working**
- Verify GATEWAY_URL in .env
- Check API token validity
- Ensure network connectivity

## Contributing

We welcome contributions! Please follow these guidelines:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Commit Convention

Follow Conventional Commits:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes
- `refactor`: Code refactoring
- `test`: Test changes
- `chore`: Build/tooling changes

## License

MIT License - see LICENSE file for details

## Support

- **Documentation**: See CLAUDE.md for detailed documentation
- **Issues**: Report bugs on GitHub Issues
- **Community**: Join our Discord server
- **Email**: support@aizcspace.com

## Roadmap

### v1.1 (Q2 2026)
- [ ] Multi-language support
- [ ] Dark mode improvements
- [ ] Advanced chart visualizations
- [ ] NFT support

### v1.2 (Q3 2026)
- [ ] DeFi integration
- [ ] Staking features
- [ ] Social features
- [ ] Push notifications

### v2.0 (Q4 2026)
- [ ] Multi-chain support
- [ ] Advanced AI features
- [ ] Web3 social integration
- [ ] DAO governance

---

**Built with ❤️ by GAAS Platform Team**

**Version**: 1.0.0
**Last Updated**: 2026-01-24
**Platform**: React Native 0.73 + Expo SDK 50
