/**
 * GAAS Platform SDK - 使用示例
 *
 * 本文件展示如何使用 GAAS SDK 进行各种区块链操作
 */

import {
  createGaasSDK,
  Network,
  VoteType,
  SaleStatus,
  VestingType,
  ProposalStatus,
  DexErrorCode,
} from './index';

// ============================================================================
// 配置和初始化
// ============================================================================

const CONTRACT_ADDRESS = '0x1234567890abcdef...'; // 替换为实际合约地址

// 创建 SDK 实例
const sdk = createGaasSDK({
  network: Network.TESTNET,
  contractAddress: CONTRACT_ADDRESS,
});

// ============================================================================
// 示例 1: 钱包操作
// ============================================================================

async function walletExamples() {
  console.log('=== 钱包操作示例 ===');

  // 创建新账户
  const account = await sdk.wallet.createAccount();
  console.log('新账户地址:', account.accountAddress.toString());

  // 从私钥导入账户
  // const importedAccount = await sdk.wallet.importAccount('0x...');

  // 查询 APT 余额
  const aptBalance = await sdk.wallet.getBalance(account.accountAddress.toString());
  console.log('APT 余额:', aptBalance.toString());

  // 查询 AIZC 余额
  const aizcBalance = await sdk.wallet.getTokenBalance(
    account.accountAddress.toString(),
    sdk.getAIZCTokenType()
  );
  console.log('AIZC 余额:', sdk.formatTokenAmount(aizcBalance));

  // 从 Faucet 获取测试代币
  await sdk.wallet.fundFromFaucet(account.accountAddress.toString(), 100000000);

  // 转账 APT
  // const txHash = await sdk.wallet.transferAPT(
  //   account,
  //   '0xrecipient...',
  //   BigInt(1000000)
  // );
}

// ============================================================================
// 示例 2: 代币操作
// ============================================================================

async function tokenExamples() {
  console.log('=== 代币操作示例 ===');

  // 获取代币信息
  const aizcInfo = await sdk.token.getAIZCInfo();
  console.log('AIZC 信息:', aizcInfo);

  const aitInfo = await sdk.token.getAITInfo();
  console.log('AIT 信息:', aitInfo);

  // 查询余额
  const address = '0x...';
  const aizcBalance = await sdk.token.getAIZCBalance(address);
  const aitBalance = await sdk.token.getAITBalance(address);

  console.log('AIZC 余额:', sdk.formatTokenAmount(aizcBalance));
  console.log('AIT 余额:', sdk.formatTokenAmount(aitBalance));

  // 转账 AIZC (需要账户私钥)
  // const account = await sdk.wallet.importAccount('0x...');
  // const txHash = await sdk.token.transferAIZC(
  //   account,
  //   '0xrecipient...',
  //   BigInt(100000000) // 1 AIZC
  // );
}

// ============================================================================
// 示例 3: DEX 交易
// ============================================================================

async function dexExamples() {
  console.log('=== DEX 交易示例 ===');

  // 初始化 AMM (仅管理员)
  // const admin = await sdk.wallet.importAccount('0x...');
  // await sdk.dex.initialize(admin);

  // 创建流动性池
  // await sdk.dex.createPool(
  //   admin,
  //   sdk.getAIZCTokenType(),
  //   sdk.getAITTokenType()
  // );

  // 获取池子信息
  try {
    const poolInfo = await sdk.dex.getPoolInfo(0);
    console.log('池子信息:', poolInfo);

    // 获取价格
    const price = await sdk.dex.getPrice(0);
    console.log('代币价格:', sdk.dex.formatPrice(price));

    // 预估交换输出
    const amountIn = BigInt(100000000); // 1 AIZC
    const estimatedOutput = await sdk.dex.estimateSwapOutput(0, amountIn, true);
    console.log('预估输出:', sdk.formatTokenAmount(estimatedOutput));

    // 计算最小输出 (1% 滑点容忍)
    const minOutput = sdk.dex.calculateMinOutput(estimatedOutput, 100);
    console.log('最小输出:', sdk.formatTokenAmount(minOutput));
  } catch (error) {
    console.error('获取池子信息失败:', error);
  }

  // 添加流动性
  // const provider = await sdk.wallet.importAccount('0x...');
  // await sdk.dex.addLiquidity(provider, {
  //   poolId: 0,
  //   amountADesired: BigInt(1000000000), // 10 AIZC
  //   amountBDesired: BigInt(1000000000), // 10 AIT
  //   amountAMin: BigInt(900000000),
  //   amountBMin: BigInt(900000000),
  // });

  // 执行现货交易
  // const trader = await sdk.wallet.importAccount('0x...');
  // const txHash = await sdk.dex.spotTrade(trader, {
  //   poolId: 0,
  //   amountIn: BigInt(100000000), // 1 AIZC
  //   minAmountOut: BigInt(90000000), // 至少 0.9 AIT
  //   isAToB: true, // AIZC -> AIT
  // });

  // 获取用户持仓
  const positions = await sdk.dex.getUserPositions('0x...');
  console.log('用户持仓:', positions);

  // 移除流动性
  // await sdk.dex.removeLiquidity(provider, {
  //   poolId: 0,
  //   lpTokens: BigInt(500000000),
  //   amountAMin: BigInt(400000000),
  //   amountBMin: BigInt(400000000),
  // });
}

// ============================================================================
// 示例 4: Launchpad 代币发行
// ============================================================================

async function launchpadExamples() {
  console.log('=== Launchpad 示例 ===');

  // 初始化 TokenSale (仅管理员)
  // const admin = await sdk.wallet.importAccount('0x...');
  // await sdk.launchpad.initializeTokenSale(admin);

  // 创建代币销售
  // const owner = await sdk.wallet.importAccount('0x...');
  // const now = Math.floor(Date.now() / 1000);
  // const txHash = await sdk.launchpad.createTokenSale(owner, {
  //   projectName: 'My Project',
  //   tokenAddress: '0x...',
  //   tokenSymbol: 'MYT',
  //   price: BigInt(10000000), // 0.1 AIZC per token
  //   tokensForSale: BigInt(100000000000), // 1000 MYT
  //   minPurchase: BigInt(1000000000), // 10 MYT
  //   maxPurchase: BigInt(10000000000), // 100 MYT
  //   softCap: BigInt(50000000000), // 500 MYT
  //   hardCap: BigInt(100000000000), // 1000 MYT
  //   startTime: now + 3600, // 1小时后开始
  //   endTime: now + 86400, // 24小时后结束
  //   claimTime: now + 90000, // 25小时后可领取
  //   whitelistEnabled: true,
  //   kycRequired: false,
  // });

  // 获取销售列表
  const sales = await sdk.launchpad.getSales(10);
  console.log('销售列表:', sales);

  // 获取销售详情
  try {
    const saleDetails = await sdk.launchpad.getSaleDetails(0);
    console.log('销售详情:', saleDetails);
    console.log('进度:', saleDetails.progress + '%');
  } catch (error) {
    console.error('获取销售详情失败:', error);
  }

  // 添加白名单
  // await sdk.launchpad.addToWhitelist(owner, 0, [
  //   '0xuser1...',
  //   '0xuser2...',
  // ]);

  // 检查白名单
  const isWhitelisted = await sdk.launchpad.isWhitelisted(0, '0xuser1...');
  console.log('是否在白名单:', isWhitelisted);

  // 参与代币销售
  // const buyer = await sdk.wallet.importAccount('0x...');
  // const participateTx = await sdk.launchpad.participate(buyer, {
  //   saleId: 0,
  //   tokenAmount: BigInt(1000000000), // 10 MYT
  // });

  // 计算支付金额
  const payment = await sdk.launchpad.calculatePayment(0, BigInt(1000000000));
  console.log('需要支付:', sdk.formatTokenAmount(payment), 'AIZC');

  // 结束销售
  // await sdk.launchpad.finalizeSale(owner, 0);

  // 领取代币
  // await sdk.launchpad.claimTokens(buyer, 0);

  // 退款 (如果销售失败)
  // await sdk.launchpad.refund(buyer, 0);

  // 获取用户参与记录
  const participations = await sdk.launchpad.getUserParticipations('0x...');
  console.log('用户参与记录:', participations);
}

// ============================================================================
// 示例 5: 代币释放 (Vesting)
// ============================================================================

async function vestingExamples() {
  console.log('=== 代币释放示例 ===');

  // 初始化 Vesting (仅管理员)
  // const admin = await sdk.wallet.importAccount('0x...');
  // await sdk.launchpad.initializeVesting(admin);

  // 创建释放计划
  // const creator = await sdk.wallet.importAccount('0x...');
  // const now = Math.floor(Date.now() / 1000);
  // await sdk.launchpad.createVesting(creator, {
  //   beneficiary: '0x...',
  //   tokenAddress: sdk.getAIZCTokenType(),
  //   totalAmount: BigInt(10000000000), // 100 AIZC
  //   startTime: now,
  //   cliffDuration: 30 * 24 * 60 * 60, // 30天锁定期
  //   vestingDuration: 365 * 24 * 60 * 60, // 1年释放期
  //   vestingType: VestingType.LINEAR, // 线性释放
  //   stepCount: 12, // 12个阶梯
  //   revocable: true,
  // });

  // 获取释放计划
  try {
    const vesting = await sdk.launchpad.getVesting(0);
    console.log('释放计划:', vesting);

    // 获取释放进度
    const progress = await sdk.launchpad.getVestingProgress(0);
    console.log('释放进度:', progress);

    // 获取可释放数量
    const releasable = await sdk.launchpad.getReleasableAmount(0);
    console.log('可释放数量:', sdk.formatTokenAmount(releasable));
  } catch (error) {
    console.error('获取释放计划失败:', error);
  }

  // 释放代币
  // const beneficiary = await sdk.wallet.importAccount('0x...');
  // await sdk.launchpad.releaseTokens(beneficiary, 0);

  // 撤销释放计划 (仅创建者)
  // await sdk.launchpad.revokeVesting(creator, 0);

  // 获取受益人的所有释放计划
  const schedules = await sdk.launchpad.getBeneficiarySchedules('0x...');
  console.log('释放计划列表:', schedules);
}

// ============================================================================
// 示例 6: DAO 治理
// ============================================================================

async function governanceExamples() {
  console.log('=== DAO 治理示例 ===');

  // 初始化 DAO (仅管理员)
  // const admin = await sdk.wallet.importAccount('0x...');
  // await sdk.governance.initializeDAO(admin, {
  //   minProposalStake: BigInt(1000000000), // 10 AIZC
  //   votingPeriod: 7 * 24 * 60 * 60, // 7天
  //   timelockPeriod: 2 * 24 * 60 * 60, // 2天
  //   quorum: 4000, // 40% 法定人数
  //   approvalThreshold: 5000, // 50% 通过阈值
  // });

  // 初始化投票模块
  // await sdk.governance.initializeVoting(admin);

  // 创建提案
  // const proposer = await sdk.wallet.importAccount('0x...');
  // const proposalTx = await sdk.governance.createProposal(proposer, {
  //   title: '增加流动性挖矿奖励',
  //   description: '建议将流动性挖矿奖励提高10%',
  //   actions: [
  //     {
  //       target: CONTRACT_ADDRESS,
  //       functionName: 'update_reward_rate',
  //       args: [10],
  //     },
  //   ],
  // });

  // 获取提案列表
  const proposals = await sdk.governance.getProposals(10);
  console.log('提案列表:', proposals);

  // 获取提案详情
  try {
    const proposalDetails = await sdk.governance.getProposalDetails(0);
    console.log('提案详情:', proposalDetails);
    console.log('是否可投票:', proposalDetails.canVote);
    console.log('是否可执行:', proposalDetails.canExecute);
    console.log('剩余时间:', sdk.governance.formatTimeRemaining(proposalDetails.timeRemaining));
  } catch (error) {
    console.error('获取提案详情失败:', error);
  }

  // 投票
  // const voter = await sdk.wallet.importAccount('0x...');
  // await sdk.governance.vote(voter, {
  //   proposalId: 0,
  //   support: VoteType.YES,
  //   votingPower: BigInt(1000000000), // 10 AIZC
  // });

  // 执行提案
  // const executor = await sdk.wallet.importAccount('0x...');
  // await sdk.governance.executeProposal(executor, 0);

  // 取消提案
  // await sdk.governance.cancelProposal(proposer, 0);

  // 委托投票权
  // const delegator = await sdk.wallet.importAccount('0x...');
  // await sdk.governance.delegate(
  //   delegator,
  //   '0xdelegatee...',
  //   BigInt(500000000) // 5 AIZC
  // );

  // 撤销委托
  // await sdk.governance.undelegate(delegator, '0xdelegatee...');

  // 获取委托信息
  const delegation = await sdk.governance.getDelegation('0xdelegator...', '0xdelegatee...');
  console.log('委托信息:', delegation);

  // 获取委托列表
  const delegatedTo = await sdk.governance.getDelegatedTo('0x...');
  console.log('委托给他人:', delegatedTo);

  const delegatedFrom = await sdk.governance.getDelegatedFrom('0x...');
  console.log('他人委托给我:', delegatedFrom);

  // 计算投票权
  const votingPower = await sdk.governance.calculateVotingPower(
    '0x...',
    BigInt(1000000000)
  );
  console.log('净投票权:', votingPower.toString());

  // 创建快照
  // await sdk.governance.createSnapshot(admin, 1000000);

  // 获取快照信息
  const snapshot = await sdk.governance.getSnapshot(1000000);
  console.log('快照信息:', snapshot);

  // 获取最新快照区块
  const latestBlock = await sdk.governance.getLatestSnapshotBlock();
  console.log('最新快照区块:', latestBlock);
}

// ============================================================================
// 示例 7: 错误处理
// ============================================================================

async function errorHandlingExamples() {
  console.log('=== 错误处理示例 ===');

  try {
    // 尝试获取不存在的池子
    const poolInfo = await sdk.dex.getPoolInfo(999);
    console.log(poolInfo);
  } catch (error: any) {
    if (error.code === DexErrorCode.POOL_NOT_FOUND) {
      console.log('池子不存在');
    } else {
      console.error('未知错误:', error);
    }
  }

  // 使用 try-catch 包装交易
  try {
    // const txHash = await sdk.dex.spotTrade(account, {
    //   poolId: 0,
    //   amountIn: BigInt(100000000),
    //   minAmountOut: BigInt(90000000),
    //   isAToB: true,
    // });
  } catch (error: any) {
    console.error('交易失败:', error.message);
    console.error('错误码:', error.code);
    console.error('原始错误:', error.originalError);
  }
}

// ============================================================================
// 示例 8: 高级用法
// ============================================================================

async function advancedExamples() {
  console.log('=== 高级用法示例 ===');

  // 监听事件 (需要使用 Aptos SDK 的事件订阅功能)
  // const client = sdk.wallet.getClient();
  // client.subscribeToEvents({
  //   eventType: `${CONTRACT_ADDRESS}::amm::SwapEvent`,
  //   callback: (event) => {
  //     console.log('交换事件:', event);
  //   },
  // });

  // 批量查询
  const addresses = ['0x1...', '0x2...', '0x3...'];
  const balances = await Promise.all(
    addresses.map((addr) => sdk.token.getAIZCBalance(addr))
  );
  console.log('批量余额查询:', balances);

  // 批量获取池子信息
  const poolIds = [0, 1, 2, 3, 4];
  const poolInfos = await Promise.all(
    poolIds.map(async (id) => {
      try {
        return await sdk.dex.getPoolInfo(id);
      } catch {
        return null;
      }
    })
  );
  console.log('池子信息:', poolInfos.filter(Boolean));

  // 计算 LP 价值
  const position = await sdk.dex.getUserLPPosition('0x...', 0);
  const poolInfo = await sdk.dex.getPoolInfo(0);
  const lpValue = sdk.dex.calculateLPValue(
    position,
    poolInfo.totalLPSupply,
    poolInfo.reserveA,
    poolInfo.reserveB
  );
  console.log('LP 价值:', {
    tokenA: sdk.formatTokenAmount(lpValue.amountA),
    tokenB: sdk.formatTokenAmount(lpValue.amountB),
  });
}

// ============================================================================
// 运行示例
// ============================================================================

async function runExamples() {
  console.log('GAAS Platform SDK 使用示例');
  console.log('==========================\n');

  // 注意: 以下示例需要连接到实际的区块链节点
  // 在测试环境中运行前请确保:
  // 1. 合约已部署
  // 2. 账户有足够的余额支付 gas
  // 3. 网络连接正常

  try {
    // await walletExamples();
    // await tokenExamples();
    // await dexExamples();
    // await launchpadExamples();
    // await vestingExamples();
    // await governanceExamples();
    // await errorHandlingExamples();
    // await advancedExamples();

    console.log('\n示例运行完成!');
  } catch (error) {
    console.error('示例运行失败:', error);
  }
}

// 导出示例函数供外部使用
export {
  walletExamples,
  tokenExamples,
  dexExamples,
  launchpadExamples,
  vestingExamples,
  governanceExamples,
  errorHandlingExamples,
  advancedExamples,
  runExamples,
};

// 如果直接运行此文件
if (require.main === module) {
  runExamples();
}
