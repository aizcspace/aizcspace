# 担保交易机制设计

## 核心原则

**先质押，后释放** —— 全交易环节通过代币质押保障用户权益

```
用户付款 → 资金质押(锁定) → 工厂生产 → 物流运输 → 用户收货/评价 → 资金释放 → 可转提
                ↑                                                      ↓
                └────────── 任意环节出问题可申诉退款 ─────────────────────┘
```

## 交易状态流转

```
┌─────────┐    付款     ┌─────────┐   生产完成   ┌─────────┐   发货    ┌─────────┐
│  待付款  │ ─────────→ │ 质押中  │ ──────────→ │ 生产中  │ ──────→ │ 已发货  │
└─────────┘            └─────────┘             └─────────┘          └─────────┘
     ↑                                                      收货/评价     │
     └─────────────────────────────────────────────────────────────────────┘
                                      ↓
                                ┌─────────┐
                                │ 已完成  │ ←── 资金释放，可转提
                                └─────────┘
                                      ↓
                                ┌─────────┐
                                │ 申诉中  │ ←── 争议处理中
                                └─────────┘
                                      ↓
                    ┌─────────────────┼─────────────────┐
                    ↓                 ↓                 ↓
               ┌─────────┐      ┌─────────┐      ┌─────────┐
               │ 用户胜诉 │      │ 双方和解 │      │ 工厂胜诉 │
               │ 全额退款 │      │ 部分释放 │      │ 资金释放 │
               └─────────┘      └─────────┘      └─────────┘
```

## 智能合约实现

### 1. 交易合约

```move
module gaas::escrow_transaction {
    use sui::object::{Self, UID};
    use sui::tx_context::{Self, TxContext};
    use sui::clock::{Self, Clock};
    use sui::coin::{Self, Coin};
    use sui::balance::{Self, Balance};
    use std::string::{String};

    // ======== 错误码 ========
    const ENotAuthorized: u64 = 0;
    const EInvalidState: u64 = 1;
    const EDeadlineNotReached: u64 = 2;
    const EAlreadyReleased: u64 = 3;
    const EDisputeInProgress: u64 = 4;

    // ======== 交易状态 ========
    const STATE_PENDING_PAYMENT: u8 = 0;      // 待付款
    const STATE_STAKED: u8 = 1;               // 已质押（资金锁定）
    const STATE_PRODUCING: u8 = 2;            // 生产中
    const STATE_SHIPPED: u8 = 3;              // 已发货
    const STATE_DELIVERED: u8 = 4;            // 已送达（待确认）
    const STATE_COMPLETED: u8 = 5;            // 已完成（资金释放）
    const STATE_DISPUTE: u8 = 6;              // 申诉中
    const STATE_REFUNDED: u8 = 7;             // 已退款

    // ======== 质押状态 ========
    struct StakeStatus has store, copy, drop {
        amount: u64,              // 质押金额
        staked_at: u64,           // 质押时间
        released_at: u64,         // 释放时间（0表示未释放）
        can_withdraw: bool,       // 是否可提取
    }

    // ======== 交易订单 ========
    struct TransactionOrder has key {
        id: UID,
        // 参与方
        consumer: address,        // 消费者地址
        consumer_did: String,     // 消费者AGENT DID
        factory: address,         // 工厂地址
        factory_did: String,      // 工厂AGENT DID
        
        // 交易信息
        product_name: String,
        amount: u64,              // 交易金额
        currency: String,         // 代币类型
        
        // 状态
        state: u8,
        stake_status: StakeStatus,
        
        // 时间戳
        created_at: u64,
        paid_at: u64,             // 付款时间
        shipped_at: u64,          // 发货时间
        delivered_at: u64,        // 送达时间
        confirmed_at: u64,        // 确认收货时间
        auto_confirm_at: u64,     // 自动确认时间（7天）
        
        // 评价
        consumer_rated: bool,
        factory_rated: bool,
        consumer_rating: u8,      // 1-5星
        factory_rating: u8,
        
        // 争议
        dispute_reason: String,
        dispute_evidence: vector<String>,
        dispute_resolved: bool,
        dispute_winner: address,  // 胜诉方
        
        // 资金托管
        escrow: Balance<GAAS_TOKEN>,
    }

    // ======== 创建订单 ========
    entry fun create_order(
        consumer_did: String,
        factory_did: String,
        product_name: String,
        amount: u64,
        currency: String,
        clock: &Clock,
        ctx: &mut TxContext
    ): TransactionOrder {
        let sender = tx_context::sender(ctx);
        let now = clock::timestamp_ms(clock);
        
        TransactionOrder {
            id: object::new(ctx),
            consumer: sender,
            consumer_did,
            factory: @0x0,            // 待工厂确认
            factory_did,
            product_name,
            amount,
            currency,
            state: STATE_PENDING_PAYMENT,
            stake_status: StakeStatus {
                amount: 0,
                staked_at: 0,
                released_at: 0,
                can_withdraw: false,
            },
            created_at: now,
            paid_at: 0,
            shipped_at: 0,
            delivered_at: 0,
            confirmed_at: 0,
            auto_confirm_at: 0,
            consumer_rated: false,
            factory_rated: false,
            consumer_rating: 0,
            factory_rating: 0,
            dispute_reason: string::utf8(b""),
            dispute_evidence: vector::empty(),
            dispute_resolved: false,
            dispute_winner: @0x0,
            escrow: balance::zero(),
        }
    }

    // ======== 付款质押 ========
    entry fun stake_payment(
        order: &mut TransactionOrder,
        payment: Coin<GAAS_TOKEN>,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        let sender = tx_context::sender(ctx);
        
        // 验证付款人
        assert!(sender == order.consumer, ENotAuthorized);
        assert!(order.state == STATE_PENDING_PAYMENT, EInvalidState);
        
        let amount = coin::value(&payment);
        assert!(amount >= order.amount, EInvalidState);
        
        let now = clock::timestamp_ms(clock);
        
        // 将资金转入托管账户（锁定）
        balance::join(&mut order.escrow, coin::into_balance(payment));
        
        // 更新质押状态
        order.stake_status = StakeStatus {
            amount,
            staked_at: now,
            released_at: 0,
            can_withdraw: false,
        };
        
        order.state = STATE_STAKED;
        order.paid_at = now;
        
        // 触发事件
        event::emit(PaymentStaked {
            order_id: object::uid_to_inner(&order.id),
            consumer: sender,
            amount,
            staked_at: now,
        });
    }

    // ======== 工厂确认生产 ========
    entry fun confirm_production(
        order: &mut TransactionOrder,
        factory_address: address,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        assert!(order.state == STATE_STAKED, EInvalidState);
        
        order.factory = factory_address;
        order.state = STATE_PRODUCING;
        
        event::emit(ProductionStarted {
            order_id: object::uid_to_inner(&order.id),
            factory: factory_address,
            started_at: clock::timestamp_ms(clock),
        });
    }

    // ======== 发货 ========
    entry fun mark_shipped(
        order: &mut TransactionOrder,
        tracking_number: String,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        let sender = tx_context::sender(ctx);
        assert!(sender == order.factory, ENotAuthorized);
        assert!(order.state == STATE_PRODUCING, EInvalidState);
        
        let now = clock::timestamp_ms(clock);
        
        order.state = STATE_SHIPPED;
        order.shipped_at = now;
        
        event::emit(OrderShipped {
            order_id: object::uid_to_inner(&order.id),
            tracking_number,
            shipped_at: now,
        });
    }

    // ======== 送达 ========
    entry fun mark_delivered(
        order: &mut TransactionOrder,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        assert!(order.state == STATE_SHIPPED, EInvalidState);
        
        let now = clock::timestamp_ms(clock);
        
        order.state = STATE_DELIVERED;
        order.delivered_at = now;
        order.auto_confirm_at = now + 7 * 24 * 60 * 60 * 1000; // 7天后自动确认
        
        event::emit(OrderDelivered {
            order_id: object::uid_to_inner(&order.id),
            delivered_at: now,
            auto_confirm_at: order.auto_confirm_at,
        });
    }

    // ======== 确认收货（释放资金） ========
    entry fun confirm_receipt(
        order: &mut TransactionOrder,
        rating: u8,  // 1-5星评价
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        let sender = tx_context::sender(ctx);
        assert!(sender == order.consumer, ENotAuthorized);
        assert!(order.state == STATE_DELIVERED, EInvalidState);
        
        let now = clock::timestamp_ms(clock);
        
        // 更新状态
        order.state = STATE_COMPLETED;
        order.confirmed_at = now;
        order.consumer_rated = true;
        order.consumer_rating = rating;
        
        // 释放资金 - 关键步骤
        release_funds(order, now);
        
        // 更新工厂信誉分
        update_factory_reputation(order.factory, rating);
        
        event::emit(OrderCompleted {
            order_id: object::uid_to_inner(&order.id),
            confirmed_at: now,
            rating,
            funds_released: true,
        });
    }

    // ======== 自动确认（7天） ========
    entry fun auto_confirm(
        order: &mut TransactionOrder,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        assert!(order.state == STATE_DELIVERED, EInvalidState);
        
        let now = clock::timestamp_ms(clock);
        assert!(now >= order.auto_confirm_at, EDeadlineNotReached);
        
        order.state = STATE_COMPLETED;
        order.confirmed_at = now;
        
        // 释放资金
        release_funds(order, now);
        
        event::emit(OrderAutoConfirmed {
            order_id: object::uid_to_inner(&order.id),
            confirmed_at: now,
        });
    }

    // ======== 释放资金（内部函数） ========
    fun release_funds(order: &mut TransactionOrder, now: u64) {
        // 更新质押状态为可提取
        order.stake_status.released_at = now;
        order.stake_status.can_withdraw = true;
        
        // 资金从托管转移到工厂可提取账户
        let released_amount = balance::value(&order.escrow);
        let released_balance = balance::split(&mut order.escrow, released_amount);
        
        // 转入工厂可提取余额
        transfer::public_transfer(
            coin::from_balance(released_balance, ctx),
            order.factory
        );
    }

    // ======== 发起申诉 ========
    entry fun dispute_order(
        order: &mut TransactionOrder,
        reason: String,
        evidence: vector<String>,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        let sender = tx_context::sender(ctx);
        assert!(sender == order.consumer || sender == order.factory, ENotAuthorized);
        assert!(
            order.state == STATE_PRODUCING || 
            order.state == STATE_SHIPPED || 
            order.state == STATE_DELIVERED,
            EInvalidState
        );
        
        order.state = STATE_DISPUTE;
        order.dispute_reason = reason;
        order.dispute_evidence = evidence;
        order.dispute_resolved = false;
        
        event::emit(DisputeOpened {
            order_id: object::uid_to_inner(&order.id),
            opened_by: sender,
            reason,
            opened_at: clock::timestamp_ms(clock),
        });
    }

    // ======== 解决申诉 ========
    entry fun resolve_dispute(
        order: &mut TransactionOrder,
        winner: address,  // 胜诉方
        refund_amount: u64,  // 退款金额（如果用户胜诉）
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        // 验证仲裁者权限（平台治理合约）
        assert!(is_arbitrator(tx_context::sender(ctx)), ENotAuthorized);
        assert!(order.state == STATE_DISPUTE, EInvalidState);
        
        order.dispute_resolved = true;
        order.dispute_winner = winner;
        
        let now = clock::timestamp_ms(clock);
        
        if (winner == order.consumer) {
            // 用户胜诉 - 退款
            order.state = STATE_REFUNDED;
            let refund_balance = balance::split(&mut order.escrow, refund_amount);
            
            transfer::public_transfer(
                coin::from_balance(refund_balance, ctx),
                order.consumer
            );
            
            // 剩余资金释放给工厂
            let remaining = balance::value(&order.escrow);
            if (remaining > 0) {
                let remaining_balance = balance::split(&mut order.escrow, remaining);
                transfer::public_transfer(
                    coin::from_balance(remaining_balance, ctx),
                    order.factory
                );
            };
            
            order.stake_status.released_at = now;
            order.stake_status.can_withdraw = true;
            
        } else {
            // 工厂胜诉 - 资金释放
            order.state = STATE_COMPLETED;
            release_funds(order, now);
        };
        
        event::emit(DisputeResolved {
            order_id: object::uid_to_inner(&order.id),
            winner,
            refund_amount,
            resolved_at: now,
        });
    }

    // ======== 查询资金状态 ========
    public fun get_fund_status(order: &TransactionOrder): (bool, u64, u64, bool) {
        (
            order.state == STATE_COMPLETED || order.state == STATE_REFUNDED,
            order.stake_status.staked_at,
            order.stake_status.released_at,
            order.stake_status.can_withdraw
        )
    }

    // ======== 事件定义 ========
    struct PaymentStaked has copy, drop {
        order_id: ID,
        consumer: address,
        amount: u64,
        staked_at: u64,
    }

    struct ProductionStarted has copy, drop {
        order_id: ID,
        factory: address,
        started_at: u64,
    }

    struct OrderShipped has copy, drop {
        order_id: ID,
        tracking_number: String,
        shipped_at: u64,
    }

    struct OrderDelivered has copy, drop {
        order_id: ID,
        delivered_at: u64,
        auto_confirm_at: u64,
    }

    struct OrderCompleted has copy, drop {
        order_id: ID,
        confirmed_at: u64,
        rating: u8,
        funds_released: bool,
    }

    struct OrderAutoConfirmed has copy, drop {
        order_id: ID,
        confirmed_at: u64,
    }

    struct DisputeOpened has copy, drop {
        order_id: ID,
        opened_by: address,
        reason: String,
        opened_at: u64,
    }

    struct DisputeResolved has copy, drop {
        order_id: ID,
        winner: address,
        refund_amount: u64,
        resolved_at: u64,
    }
}
```

### 2. 用户资金账户合约

```move
module gaas::user_funds {
    use sui::object::{Self, UID};
    use sui::tx_context::{Self, TxContext};
    use sui::coin::{Self, Coin};
    use sui::balance::{Self, Balance};
    use sui::table::{Self, Table};

    // ======== 用户资金账户 ========
    struct UserFundAccount has key {
        id: UID,
        owner: address,
        // 可提取余额（已完成交易的资金）
        available: Balance<GAAS_TOKEN>,
        // 质押中余额（未完成交易的资金）
        staked: Balance<GAAS_TOKEN>,
        // 交易记录
        transactions: Table<ID, TransactionRecord>,
    }

    // ======== 交易记录 ========
    struct TransactionRecord has store {
        order_id: ID,
        amount: u64,
        staked_at: u64,
        released_at: u64,
        status: u8,  // 0:质押中 1:可提取 2:已提取
    }

    // ======== 创建账户 ========
    entry fun create_account(ctx: &mut TxContext) {
        let account = UserFundAccount {
            id: object::new(ctx),
            owner: tx_context::sender(ctx),
            available: balance::zero(),
            staked: balance::zero(),
            transactions: table::new(ctx),
        };
        transfer::transfer(account, tx_context::sender(ctx));
    }

    // ======== 充值到质押账户 ========
    entry fun stake_funds(
        account: &mut UserFundAccount,
        payment: Coin<GAAS_TOKEN>,
        order_id: ID,
        clock: &Clock,
        ctx: &mut TxContext
    ) {
        assert!(account.owner == tx_context::sender(ctx), ENotAuthorized);
        
        let amount = coin::value(&payment);
        balance::join(&mut account.staked, coin::into_balance(payment));
        
        table::add(&mut account.transactions, order_id, TransactionRecord {
            order_id,
            amount,
            staked_at: clock::timestamp_ms(clock),
            released_at: 0,
            status: 0,  // 质押中
        });
    }

    // ======== 释放资金（由交易合约调用） ========
    public fun release_funds(
        account: &mut UserFundAccount,
        order_id: ID,
        amount: u64,
        clock: &Clock,
    ) {
        // 从质押转到可用
        let released = balance::split(&mut account.staked, amount);
        balance::join(&mut account.available, released);
        
        // 更新交易记录
        let record = table::borrow_mut(&mut account.transactions, order_id);
        record.released_at = clock::timestamp_ms(clock);
        record.status = 1;  // 可提取
    }

    // ======== 提取资金 ========
    entry fun withdraw(
        account: &mut UserFundAccount,
        amount: u64,
        ctx: &mut TxContext
    ) {
        assert!(account.owner == tx_context::sender(ctx), ENotAuthorized);
        assert!(balance::value(&account.available) >= amount, EInsufficientBalance);
        
        let withdrawn = balance::split(&mut account.available, amount);
        transfer::public_transfer(
            coin::from_balance(withdrawn, ctx),
            account.owner
        );
    }

    // ======== 查询余额 ========
    public fun get_balances(account: &UserFundAccount): (u64, u64) {
        (
            balance::value(&account.available),   // 可提取
            balance::value(&account.staked)       // 质押中
        )
    }
}
```

## 前端界面设计

### 资金状态展示

```typescript
interface FundStatus {
  available: bigint;      // 可提取余额
  staked: bigint;         // 质押中余额
  pendingRelease: bigint; // 待释放余额（已确认收货，等待链上确认）
}

interface TransactionWithFundStatus {
  orderId: string;
  amount: bigint;
  state: 'staked' | 'producing' | 'shipped' | 'delivered' | 'completed' | 'refunded';
  stakedAt: number;
  releasedAt: number | null;
  canWithdraw: boolean;
  estimatedReleaseTime: number | null;
}
```

### 用户资金面板

```tsx
function UserFundPanel() {
  const { available, staked, pendingRelease } = useFundStatus();
  
  return (
    <Card>
      <CardHeader>
        <CardTitle>我的资金</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-3 gap-4">
          {/* 可提取 */}
          <div className="p-4 bg-green-50 rounded-lg">
            <p className="text-sm text-green-600">可提取</p>
            <p className="text-2xl font-bold text-green-700">
              ${formatAmount(available)}
            </p>
            <Button size="sm" className="mt-2" disabled={available === 0n}>
              提现
            </Button>
          </div>
          
          {/* 质押中 */}
          <div className="p-4 bg-yellow-50 rounded-lg">
            <p className="text-sm text-yellow-600">质押中</p>
            <p className="text-2xl font-bold text-yellow-700">
              ${formatAmount(staked)}
            </p>
            <p className="text-xs text-yellow-500 mt-1">
              确认收货后可提取
            </p>
          </div>
          
          {/* 待释放 */}
          <div className="p-4 bg-blue-50 rounded-lg">
            <p className="text-sm text-blue-600">待释放</p>
            <p className="text-2xl font-bold text-blue-700">
              ${formatAmount(pendingRelease)}
            </p>
            <p className="text-xs text-blue-500 mt-1">
              链上确认中...
            </p>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
```

### 交易状态时间线

```tsx
function TransactionTimeline({ order }: { order: TransactionOrder }) {
  const steps = [
    { label: '付款质押', completed: order.paidAt > 0, time: order.paidAt },
    { label: '工厂生产', completed: order.state >= STATE_PRODUCING, time: order.shippedAt },
    { label: '发货运输', completed: order.state >= STATE_SHIPPED, time: order.shippedAt },
    { label: '确认收货', completed: order.state >= STATE_COMPLETED, time: order.confirmedAt },
    { label: '资金释放', completed: order.stakeStatus.canWithdraw, time: order.stakeStatus.releasedAt },
  ];
  
  return (
    <div className="space-y-4">
      {steps.map((step, index) => (
        <div key={step.label} className="flex items-center gap-4">
          <div className={cn(
            'w-8 h-8 rounded-full flex items-center justify-center',
            step.completed ? 'bg-green-500 text-white' : 'bg-gray-200'
          )}>
            {step.completed ? <CheckIcon /> : index + 1}
          </div>
          <div className="flex-1">
            <p className={cn(
              'font-medium',
              step.completed ? 'text-gray-900' : 'text-gray-500'
            )}>
              {step.label}
            </p>
            {step.time && (
              <p className="text-sm text-gray-500">
                {formatTime(step.time)}
              </p>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}
```

## 关键规则

### 1. 资金释放条件

| 场景 | 释放条件 | 时间限制 |
|------|----------|----------|
| 正常完成 | 用户主动确认收货 + 评价 | 无限制 |
| 自动确认 | 送达后7天用户未操作 | 7天 |
| 申诉胜诉 | 仲裁裁定工厂胜诉 | 视仲裁进度 |
| 部分释放 | 申诉裁定部分退款 | 视仲裁结果 |

### 2. 申诉机制

- **申诉窗口**：生产/发货/送达阶段均可申诉
- **申诉原因**：质量问题、未按时发货、货不对板等
- **证据提交**：图片/视频/物流记录
- **仲裁方**：平台治理DAO + AI辅助裁决
- **处理时间**：3-7个工作日

### 3. 工厂资金流转

```
质押资金 → 工厂生产 → 用户确认 → 资金释放 → 工厂账户 → 可提现
   ↓                                              ↑
   └────────── 申诉期冻结（7天） ──────────────────┘
```

工厂视角：
1. 订单确认后开始生产（资金已质押）
2. 发货后等待用户确认
3. 用户确认收货后7天内可申诉
4. 7天后资金自动释放到工厂账户
5. 工厂可随时提取已释放资金

## 安全机制

1. **资金托管**：所有交易资金由智能合约托管，平台无法挪用
2. **多重签名**：大额交易需要多方签名确认
3. **时间锁**：关键操作有时间延迟，防止恶意攻击
4. **紧急暂停**：发现漏洞可紧急暂停合约
5. **保险基金**：平台设立保险基金应对极端情况
