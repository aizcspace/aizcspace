# GAAS Platform - 快速启动指南

## 🚀 5分钟快速开始

本指南将帮助您快速启动 GAAS 平台的开发环境。

---

## 📋 前置要求

### 必需工具
- **Node.js**: >= 18.0.0 (推荐 20.x)
- **npm/yarn/pnpm**: 任意包管理器
- **Aptos CLI**: 最新版本
- **Git**: 版本控制

### 可选工具
- **Docker**: 用于本地 Aptos 节点
- **VS Code**: 推荐的 IDE
- **Claude Code**: AI 辅助开发

### 安装 Aptos CLI
```bash
# macOS/Linux
curl -fsSL "https://aptos.dev/scripts/install_cli.py" | python3

# 验证安装
aptos --version
```

---

## 🏗️ 项目设置

### 1. 克隆项目
```bash
cd /www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform
```

### 2. 查看项目结构
```bash
# 查看目录结构
tree -L 2 -I 'node_modules|.git|references'

# 查看已创建的文件
ls -la contracts/sources/token/
ls -la sdk/aptos-sdk/
```

---

## 🔗 部署智能合约

### 1. 启动本地 Aptos 节点 (可选)
```bash
# 使用 Docker 启动本地节点
docker run -d \
  --name aptos-node \
  -p 8080:8080 \
  -p 8081:8081 \
  aptoslabs/validator-testnet

# 验证节点运行
curl http://localhost:8080/v1
```

### 2. 配置部署账户
```bash
cd contracts

# 创建新账户 (测试网)
aptos init --profile gaas-admin --network testnet

# 查看账户地址
aptos account list --profile gaas-admin

# 从 Faucet 获取测试代币
aptos account fund-with-faucet --profile gaas-admin --amount 100000000
```

### 3. 更新合约地址
```bash
# 编辑 Move.toml，将 gaas 地址替换为你的账户地址
# [addresses]
# gaas = "0x<your_address>"
```

### 4. 编译和测试合约
```bash
# 编译合约
aptos move compile --named-addresses gaas=gaas-admin

# 运行测试
aptos move test --named-addresses gaas=gaas-admin
```

### 5. 部署合约
```bash
# 使用自动化脚本部署
chmod +x scripts/deploy-tokens.sh
PROFILE=gaas-admin NETWORK=testnet ./scripts/deploy-tokens.sh

# 或手动部署
aptos move publish \
  --profile gaas-admin \
  --named-addresses gaas=gaas-admin \
  --network testnet \
  --assume-yes
```

### 6. 初始化代币
```bash
# 初始化 AIZC
aptos move run \
  --function-id 'gaas-admin::aizc_token::initialize' \
  --profile gaas-admin \
  --network testnet \
  --assume-yes

# 初始化 AIT
aptos move run \
  --function-id 'gaas-admin::ait_token::initialize' \
  --profile gaas-admin \
  --network testnet \
  --assume-yes
```

### 7. 验证部署
```bash
# 查询 AIZC 代币信息
aptos move view \
  --function-id 'gaas-admin::aizc_token::token_info' \
  --profile gaas-admin \
  --network testnet

# 查询 AIT 代币信息
aptos move view \
  --function-id 'gaas-admin::ait_token::token_info' \
  --profile gaas-admin \
  --network testnet
```

---

## 📦 开发 SDK

### 1. 安装依赖
```bash
cd sdk
npm install
```

### 2. 配置合约地址
创建 `.env` 文件：
```bash
# sdk/.env
VITE_CONTRACT_ADDRESS=0x<your_contract_address>
VITE_NETWORK=testnet
```

### 3. 开发模式
```bash
# 启动开发模式 (自动重新编译)
npm run dev
```

### 4. 构建 SDK
```bash
# 构建生产版本
npm run build

# 查看构建产物
ls -la dist/
```

### 5. 测试 SDK
```bash
# 运行测试
npm run test

# 生成覆盖率报告
npm run test:coverage
```

---

## 💻 使用 SDK

### 1. 创建测试脚本
创建 `sdk/examples/test.ts`：
```typescript
import { createGaasSDK, Network } from '../src';

async function main() {
  // 初始化 SDK
  const sdk = createGaasSDK({
    network: Network.TESTNET,
    contractAddress: '0x<your_contract_address>',
  });

  // 创建账户
  const account = await sdk.wallet.createAccount();
  console.log('Account Address:', account.accountAddress.toString());

  // 从 Faucet 获取测试代币
  await sdk.wallet.fundFromFaucet(account.accountAddress.toString());
  console.log('Funded account with test tokens');

  // 查询 APT 余额
  const aptBalance = await sdk.wallet.getBalance(account.accountAddress.toString());
  console.log('APT Balance:', sdk.token.formatAmount(aptBalance));

  // 注册 AIZC 代币
  await sdk.wallet.registerToken(account, sdk.getAIZCTokenType());
  console.log('Registered AIZC token');

  // 查询 AIZC 余额
  const aizcBalance = await sdk.token.getAIZCBalance(account.accountAddress.toString());
  console.log('AIZC Balance:', sdk.token.formatAmount(aizcBalance));

  // 查询 AIZC 代币信息
  const aizcInfo = await sdk.token.getAIZCInfo();
  console.log('AIZC Info:', aizcInfo);
}

main().catch(console.error);
```

### 2. 运行测试脚本
```bash
# 使用 ts-node 运行
npx ts-node examples/test.ts
```

---

## 🌐 前端集成

### Web 前端
```bash
cd frontend

# 安装依赖
npm install

# 添加 SDK 依赖
npm install ../sdk

# 启动开发服务器
npm run dev
```

### 移动端
```bash
cd frontend-mobile

# 安装依赖
npm install

# 添加 SDK 依赖
npm install ../sdk

# 启动 Expo
npx expo start
```

### 桌面端
```bash
cd frontend-desktop

# 安装依赖
npm install

# 添加 SDK 依赖
npm install ../sdk

# 启动开发模式
npm run tauri dev
```

---

## 🧪 测试合约功能

### 铸造代币
```bash
# 铸造 1000 AIZC 给用户
aptos move run \
  --function-id 'gaas-admin::aizc_token::mint' \
  --args address:0x<user_address> u64:100000000000 \
  --profile gaas-admin \
  --network testnet \
  --assume-yes
```

### 转账代币
```bash
# 转账 100 AIZC
aptos move run \
  --function-id 'gaas-admin::aizc_token::transfer' \
  --args address:0x<to_address> u64:10000000000 \
  --profile gaas-admin \
  --network testnet \
  --assume-yes
```

### 锁定代币
```bash
# 锁定 500 AIZC (30天)
aptos move run \
  --function-id 'gaas-admin::token_lock::lock' \
  --type-arguments 'gaas-admin::aizc_token::AIZC' \
  --args u64:50000000000 \
  --profile gaas-admin \
  --network testnet \
  --assume-yes
```

### 查询锁定信息
```bash
# 查询总锁定金额
aptos move view \
  --function-id 'gaas-admin::token_lock::get_total_locked' \
  --type-arguments 'gaas-admin::aizc_token::AIZC' \
  --args address:0x<user_address> \
  --profile gaas-admin \
  --network testnet
```

---

## 🔍 调试和故障排查

### 查看交易详情
```bash
# 在 Aptos Explorer 查看
# https://explorer.aptoslabs.com/?network=testnet
```

### 常见问题

#### 1. 编译失败
```bash
# 清理缓存
rm -rf build/

# 重新编译
aptos move compile --named-addresses gaas=gaas-admin
```

#### 2. 部署失败
```bash
# 检查账户余额
aptos account list --profile gaas-admin

# 获取更多测试代币
aptos account fund-with-faucet --profile gaas-admin --amount 100000000
```

#### 3. SDK 连接失败
```bash
# 检查网络配置
curl https://fullnode.testnet.aptoslabs.com/v1

# 检查合约地址是否正确
```

---

## 📚 下一步

### 学习资源
1. 阅读 `.claude/CLAUDE.md` - 项目配置和规范
2. 阅读 `contracts/README.md` - 智能合约文档
3. 阅读 `sdk/README.md` - SDK 使用文档
4. 查看 `PROJECT_STRUCTURE.md` - 项目结构总结

### 开发任务
1. 开发市场合约 (marketplace/)
2. 开发 DEX 合约 (dex/)
3. 扩展 SDK 功能
4. 集成到前端应用

### 参考项目
- `references/vertex/` - Vertex DEX 实现
- `references/qlib/` - QLIB 量化框架
- `references/finrobot/` - FinRobot AI 交易

---

## 🆘 获取帮助

### 文档
- [Aptos 开发文档](https://aptos.dev)
- [Move 语言文档](https://move-language.github.io/move/)
- [Aptos SDK 文档](https://aptos.dev/sdks/ts-sdk/)

### 社区
- [Aptos Discord](https://discord.gg/aptoslabs)
- [Aptos Forum](https://forum.aptoslabs.com)

### 项目支持
- GitHub Issues: 提交 Bug 和功能请求
- 项目文档: 查看详细文档

---

## ✅ 检查清单

完成以下步骤后，您的开发环境就准备好了：

- [ ] 安装 Aptos CLI
- [ ] 创建部署账户
- [ ] 编译智能合约
- [ ] 运行合约测试
- [ ] 部署合约到测试网
- [ ] 初始化代币
- [ ] 安装 SDK 依赖
- [ ] 构建 SDK
- [ ] 运行 SDK 测试
- [ ] 测试合约功能 (铸造、转账、锁定)

---

**祝您开发愉快！** 🎉

如有问题，请查看项目文档或联系团队。
