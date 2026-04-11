---
name: move-coding-rules
description: Move 语言代码规范和最佳实践
---

# Move 代码规范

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

### 错误处理
```move
// 错误码定义在模块顶部
const EInsufficientBalance: u64 = 0;
const ENotAuthorized: u64 = 1;
const EInvalidAmount: u64 = 2;
const EDeadlinePassed: u64 = 3;

// 使用 assert! 进行验证
public fun transfer(
    sender: &mut Account,
    recipient: &mut Account,
    amount: u64,
) {
    assert!(amount > 0, EInvalidAmount);
    assert!(sender.balance >= amount, EInsufficientBalance);

    sender.balance = sender.balance - amount;
    recipient.balance = recipient.balance + amount;
}

// 使用 abort 直接终止
public fun admin_only(cap: &AdminCap) {
    if (!has_admin_role(cap)) {
        abort ENotAuthorized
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

## 事件处理

### 事件定义
```move
// 定义事件结构体
struct TransferEvent has copy, drop {
    from: address,
    to: address,
    amount: u64,
    timestamp: u64,
}

struct MintEvent has copy, drop {
    recipient: address,
    amount: u64,
}

// 触发事件
public fun transfer(
    sender: &mut Account,
    recipient: address,
    amount: u64,
    ctx: &TxContext
) {
    // transfer logic

    event::emit(TransferEvent {
        from: tx_context::sender(ctx),
        to: recipient,
        amount,
        timestamp: tx_context::epoch(ctx),
    });
}
```

## 数学运算

### 安全计算
```move
// 使用 checked 运算防止溢出
public fun safe_add(a: u64, b: u64): u64 {
    assert!(a <= MAX_U64 - b, EOverflow);
    a + b
}

// 使用 math 模块
use sui::math;

public fun calculate_percentage(value: u64, percentage: u64): u64 {
    // percentage is in basis points (1/10000)
    (value * percentage) / 10000
}

// 比较运算
public fun max(a: u64, b: u64): u64 {
    if (a > b) { a } else { b }
}

public fun min(a: u64, b: u64): u64 {
    if (a < b) { a } else { b }
}
```

## 测试规范

### 单元测试
```move
#[test_only]
module gaas::token_tests {
    use gaas::Token;
    use sui::test_scenario;

    #[test]
    fun test_mint() {
        let scenario = test_scenario::begin(@0x1);
        {
            let ctx = test_scenario::ctx(&mut scenario);
            let token = Token::mint(100, ctx);
            assert!(Token::get_value(&token) == 100, 0);
            Token::destroy(token);
        };
        test_scenario::end(scenario);
    }

    #[test]
    #[expected_failure(abort_code = Token::EInsufficientBalance)]
    fun test_transfer_insufficient_balance() {
        let scenario = test_scenario::begin(@0x1);
        // test implementation that should fail
        test_scenario::end(scenario);
    }
}
```

### 测试辅助函数
```move
#[test_only]
public fun create_test_token(value: u64, ctx: &mut TxContext): Token {
    Token {
        id: object::new(ctx),
        value,
    }
}

#[test_only]
public fun destroy_for_testing(token: Token) {
    let Token { id, value: _ } = token;
    object::delete(id);
}
```

## 最佳实践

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
