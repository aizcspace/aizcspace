---
name: move-contracts
description: Move 智能合约开发最佳实践。用于 Aptos 区块链的合约开发，涵盖模块设计、资源管理、访问控制和测试策略。
trigger:
  - "Move 合约"
  - "智能合约"
  - "Aptos"
  - "区块链"
  - "合约开发"
allowed-tools: Read, Edit, Bash, Agent
---

# Move 智能合约开发指南

## 何时使用

- 编写新的 Move 智能合约
- 审计现有合约安全性
- 设计代币经济模型
- 实现 DeFi 协议
- 编写合约测试

## 项目结构

```
contracts/
├── sources/              # 合约源码
│   ├── token.move       # 代币合约
│   ├── marketplace.move # 市场合约
│   └── staking.move     # 质押合约
├── tests/               # 测试文件
│   ├── token_tests.move
│   └── marketplace_tests.move
├── scripts/             # 部署脚本
│   └── deploy.ts
└── Move.toml           # 项目配置
```

## 命名规范

### 模块名
- 使用 PascalCase
- 反映模块功能

```move
// Good
module gaas::TokenModule {}
module gaas::Marketplace {}

// Bad
module gaas::token {}
module gaas::market_place {}
```

### 结构体名
- 使用 PascalCase
- 资源类型用名词
- 能力类型用动词 + "Cap"

```move
// 资源类型
struct User has key, store {
    id: UID,
    name: String,
}

struct Order has key {
    id: UID,
    amount: u64,
}

// 能力类型
struct AdminCap has key, store {
    id: UID,
}

struct MintCap has store {
    limit: u64,
}
```

### 函数名
- 使用 snake_case
- 获取数据: get_ + 属性名
- 设置数据: set_ + 属性名
- 检查条件: is_ + 条件
- 创建对象: new 或 create_ + 对象名

```move
// 获取数据
public fun get_balance(user: &User): u64 {}
public fun get_name(user: &User): String {}

// 设置数据
public fun set_name(user: &mut User, name: String) {}

// 检查条件
public fun is_active(user: &User): bool {}
public fun is_admin(addr: address): bool {}

// 创建对象
public fun new(ctx: &mut TxContext): User {}
public fun create_order(amount: u64, ctx: &mut TxContext): Order {}
```

### 常量名
- 使用 UPPER_SNAKE_CASE
- 包含类型信息

```move
const MAX_SUPPLY: u64 = 1000000;
const DECIMALS: u8 = 9;
const FEE_PERCENTAGE: u64 = 250; // 2.5%
```

## 代码结构

### 模块组织

```move
module gaas::Token {
    // ========== Imports ==========
    use sui::object::{Self, UID};
    use sui::tx_context::TxContext;

    // ========== Constants ==========
    const MAX_SUPPLY: u64 = 1000000;

    // ========== Errors ==========
    const EInsufficientBalance: u64 = 0;
    const ENotAuthorized: u64 = 1;

    // ========== Structs ==========
    struct Token has key, store {
        id: UID,
        balance: u64,
    }

    struct AdminCap has key {
        id: UID,
    }

    // ========== Public Functions ==========
    public fun mint(
        _: &AdminCap,
        amount: u64,
        ctx: &mut TxContext
    ): Token {
        // implementation
    }

    // ========== Entry Functions ==========
    entry fun transfer(
        token: &mut Token,
        recipient: address,
        amount: u64,
    ) {
        // implementation
    }

    // ========== Private Functions ==========
    fun calculate_fee(amount: u64): u64 {
        // implementation
    }

    // ========== Tests ==========
    #[test]
    fun test_mint() {
        // test implementation
    }
}
```

## 资源管理

### 资源设计

```move
// 关键资源使用 key + store
struct Token has key, store {
    id: UID,
    value: u64,
}

// 仅 key 表示必须存储在全局存储
struct AdminCap has key {
    id: UID,
}

// 仅 store 表示可以嵌套存储
struct Metadata has store {
    name: String,
    symbol: String,
}

// copy + drop 表示值类型
struct Point has copy, drop {
    x: u64,
    y: u64,
}
```

### 所有权管理

```move
// 传递所有权
public fun create_token(ctx: &mut TxContext): Token {
    Token {
        id: object::new(ctx),
        value: 0,
    }
}

// 不可变引用
public fun get_value(token: &Token): u64 {
    token.value
}

// 可变引用
public fun add_value(token: &mut Token, amount: u64) {
    token.value = token.value + amount;
}

// 销毁资源
public fun destroy(token: Token) {
    let Token { id, value: _ } = token;
    object::delete(id);
}
```

## 访问控制

### 能力模式

```move
// 管理员能力
struct AdminCap has key {
    id: UID,
}

// 铸造能力
struct MintCap has store {
    remaining: u64,
}

// 使用能力进行授权
public fun mint(
    _: &AdminCap,
    amount: u64,
    ctx: &mut TxContext
): Token {
    // 只有持有 AdminCap 才能调用
}

public fun limited_mint(
    cap: &mut MintCap,
    amount: u64,
    ctx: &mut TxContext
): Token {
    assert!(cap.remaining >= amount, EExceedsMintLimit);
    cap.remaining = cap.remaining - amount;
    // mint logic
}
```

### 地址验证

```move
// 存储管理员地址
struct Config has key {
    admin: address,
}

// 验证调用者地址
public fun admin_action(
    config: &Config,
    ctx: &TxContext
) {
    assert!(tx_context::sender(ctx) == config.admin, ENotAuthorized);
    // admin logic
}
```

## 代币合约示例

```move
module gaas::GAASToken {
    use std::string;
    use sui::object::{Self, UID};
    use sui::transfer;
    use sui::tx_context::{Self, TxContext};
    use sui::balance::{Self, Balance};
    use sui::coin::{Self, Coin, TreasuryCap};

    // ========== Constants ==========
    const DECIMALS: u8 = 9;
    const SYMBOL: vector<u8> = b"GAAS";
    const NAME: vector<u8> = b"GAAS Token";
    const DESCRIPTION: vector<u8> = b"GAAS Platform Token";
    const ICON_URL: vector<u8> = b"https://gaas.com/icon.png";

    // ========== Errors ==========
    const ENotAuthorized: u64 = 0;
    const EInsufficientBalance: u64 = 1;

    // ========== Structs ==========
    struct GAASTOKEN has drop {}

    struct AdminCap has key {
        id: UID,
    }

    struct TokenConfig has key {
        id: UID,
        admin: address,
        mint_enabled: bool,
    }

    // ========== Initialization ==========
    fun init(witness: GAASTOKEN, ctx: &mut TxContext) {
        let (treasury_cap, metadata) = coin::create_currency(
            witness,
            DECIMALS,
            SYMBOL,
            NAME,
            DESCRIPTION,
            option::some(url::new_unsafe_from_bytes(ICON_URL)),
            ctx
        );

        transfer::public_freeze_object(metadata);
        transfer::public_transfer(treasury_cap, tx_context::sender(ctx));

        let admin_cap = AdminCap {
            id: object::new(ctx),
        };
        transfer::transfer(admin_cap, tx_context::sender(ctx));

        let config = TokenConfig {
            id: object::new(ctx),
            admin: tx_context::sender(ctx),
            mint_enabled: true,
        };
        transfer::share_object(config);
    }

    // ========== Public Functions ==========
    public entry fun mint(
        treasury_cap: &mut TreasuryCap<GAASTOKEN>,
        config: &TokenConfig,
        amount: u64,
        recipient: address,
        ctx: &mut TxContext
    ) {
        assert!(config.mint_enabled, ENotAuthorized);
        assert!(tx_context::sender(ctx) == config.admin, ENotAuthorized);

        let coin = coin::mint(treasury_cap, amount, ctx);
        transfer::public_transfer(coin, recipient);
    }

    public entry fun transfer(
        coin: &mut Coin<GAASTOKEN>,
        recipient: address,
        amount: u64,
    ) {
        assert!(coin::value(coin) >= amount, EInsufficientBalance);
        let split = coin::split(coin, amount);
        transfer::public_transfer(split, recipient);
    }

    // ========== Admin Functions ==========
    public entry fun toggle_mint(
        _: &AdminCap,
        config: &mut TokenConfig,
    ) {
        config.mint_enabled = !config.mint_enabled;
    }
}
```

## 测试规范

### 单元测试

```move
#[test_only]
module gaas::token_tests {
    use gaas::GAASToken;
    use sui::test_scenario;
    use sui::coin::{Self, Coin};

    #[test]
    fun test_mint() {
        let scenario = test_scenario::begin(@0x1);
        {
            let ctx = test_scenario::ctx(&mut scenario);
            GAASToken::test_init(ctx);
        };

        test_scenario::next_tx(&mut scenario, @0x1);
        {
            let treasury_cap = test_scenario::take_from_sender<TreasuryCap<GAASTOKEN>>(&scenario);
            let config = test_scenario::take_shared<TokenConfig>(&scenario);
            let ctx = test_scenario::ctx(&mut scenario);

            GAASToken::mint(&mut treasury_cap, &config, 1000, @0x2, ctx);

            test_scenario::return_to_sender(&scenario, treasury_cap);
            test_scenario::return_shared(config);
        };

        test_scenario::next_tx(&mut scenario, @0x2);
        {
            let coin = test_scenario::take_from_sender<Coin<GAASTOKEN>>(&scenario);
            assert!(coin::value(&coin) == 1000, 0);
            test_scenario::return_to_sender(&scenario, coin);
        };

        test_scenario::end(scenario);
    }

    #[test]
    #[expected_failure(abort_code = GAASToken::ENotAuthorized)]
    fun test_mint_unauthorized() {
        let scenario = test_scenario::begin(@0x1);
        // ... test implementation that should fail
        test_scenario::end(scenario);
    }
}
```

## 安全最佳实践

### 1. 资源安全
- 永远不要泄漏具有 `key` 能力的资源
- 明确资源的创建和销毁逻辑
- 使用 `store` 能力控制可嵌套性

### 2. 访问控制
- 使用能力模式而非地址检查
- 最小权限原则
- 关键操作需要多重验证

### 3. 错误处理
- 所有错误码集中定义
- 提供清晰的错误信息
- 使用有意义的错误码命名

### 4. 事件记录
- 所有状态变更触发事件
- 包含完整的上下文信息
- 使用索引字段便于查询

### 5. Gas 优化
- 避免不必要的存储操作
- 批量处理而非单条处理
- 及时清理无用资源

### 6. 可升级性

```move
// 使用 Config 存储可升级参数
struct Config has key {
    admin: address,
    fee_percentage: u64,
    paused: bool,
}

public fun update_fee(
    _: &AdminCap,
    config: &mut Config,
    new_fee: u64
) {
    config.fee_percentage = new_fee;
}
```

## 常用命令

```bash
# 初始化项目
aptos init

# 编译合约
aptos move compile

# 运行测试
aptos move test

# 发布到测试网
aptos move publish --profile testnet

# 发布到主网
aptos move publish --profile mainnet
```
