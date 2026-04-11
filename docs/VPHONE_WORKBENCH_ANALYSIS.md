# 工作台虚拟手机需求分析与设计方案

## 需求分析

### 1. 开发工作台 (dev-workbench)

**虚拟手机需求: ★★☆☆☆ (中等)**

| 使用场景 | 需求说明 | 频率 |
|---------|---------|------|
| 移动端APP测试 | 在真机环境测试APP功能 | 偶尔 |
| 2FA验证码接收 | GitHub/GitLab/云服务商短信验证 | 经常 |
| 推送通知测试 | 测试推送服务集成 | 偶尔 |
| 小程序调试 | 微信/支付宝小程序真机调试 | 经常 |

**推荐配置**: 1台基础型虚拟手机

---

### 2. 视频工作台 (video-workbench)

**虚拟手机需求: ★★★☆☆ (中高)**

| 使用场景 | 需求说明 | 频率 |
|---------|---------|------|
| 短视频平台运营 | 抖音、快手、TikTok APP操作 | 每天 |
| 扫码上传视频 | 手机端扫码快速上传 | 经常 |
| 直播推流控制 | 手机作为直播控制器 | 经常 |
| 平台验证码 | 登录、提现、权限操作验证 | 经常 |
| 评论互动管理 | 移动端回复粉丝评论 | 每天 |

**推荐配置**: 1-2台（按平台数量）
- 国内平台专用机（抖音、快手、小红书）
- 海外平台专用机（TikTok、YouTube Shorts）

---

### 3. 量化工作台 (quant-workbench)

**虚拟手机需求: ★★★★★ (极高)**

| 使用场景 | 需求说明 | 频率 |
|---------|---------|------|
| 交易所APP操作 | 币安、OKX、Bybit 移动端交易 | 实时 |
| 资金密码验证 | 大额转账、提现验证 | 经常 |
| 2FA验证码 | 谷歌验证器备份、短信验证 | 经常 |
| 行情预警通知 | 价格预警APP推送 | 实时 |
| API密钥管理 | 移动端确认API操作 | 经常 |
| 多账户管理 | 不同交易所账户切换 | 经常 |

**推荐配置**: 2-4台（按交易所数量隔离）
- 主流交易所A（币安、OKX）
- 主流交易所B（Bybit、Bitget）
- DEX专用（Uniswap、PancakeSwap移动端）
- 备用/测试机

**安全要求**: 
- 每台手机绑定固定交易所账户
- 独立网络环境（不同IP）
- 硬件级隔离

---

### 4. 电商工作台 (ecommerce-workbench)

**虚拟手机需求: ★★★★★ (极高)**

| 使用场景 | 需求说明 | 频率 |
|---------|---------|------|
| 店铺管理APP | 淘宝、京东、拼多多卖家版 | 每天 |
| 扫码登录 | 千牛、京麦扫码登录PC端 | 经常 |
| 客服沟通 | 手机端回复买家消息 | 实时 |
| 订单处理 | 手机确认发货、退款 | 经常 |
| 直播带货 | 手机作为直播摄像头/控制器 | 每天 |
| 营销活动 | 手机端报名、设置活动 | 经常 |
| 多店铺管理 | 不同平台/账号切换 | 每天 |

**推荐配置**: 3-5台（按平台和店铺数量）
- 淘宝系专用（淘宝+天猫）
- 京东系专用
- 拼多多专用
- 抖音/快手电商
- 跨境电商（Amazon、Shopee）

**运营需求**:
- 24小时在线（客服需求）
- 消息推送实时接收
- 多账号防关联

---

## 虚拟手机配置矩阵

| 工作台 | 最低配置 | 推荐配置 | 最大配置 | 主要用途 |
|--------|---------|---------|---------|---------|
| dev | 0台 | 1台 | 2台 | 2FA、测试 |
| video | 1台 | 2台 | 3台 | 平台运营、上传 |
| quant | 2台 | 3台 | 5台 | 交易、多账户隔离 |
| ecommerce | 2台 | 4台 | 8台+ | 多店铺、客服、直播 |

---

## 技术架构设计

### 1. 虚拟手机池管理

```go
// VPhonePool 虚拟手机池
type VPhonePool struct {
    ID          string
    Name        string
    WorkbenchID string              // 关联工作台
    MaxCount    int                 // 最大数量
    Phones      []VirtualPhone      // 手机列表
    Strategy    AllocationStrategy  // 分配策略
}

// VirtualPhone 虚拟手机
type VirtualPhone struct {
    ID          string
    PoolID      string
    Status      VPhoneStatus        // 状态
    Platform    string              // 当前平台
    BoundApps   []string            // 已绑定APP
    LastUsedAt  time.Time
    IPAddress   string
    DeviceInfo  DeviceProfile       // 设备信息
}
```

### 2. 分配策略

```go
type AllocationStrategy string

const (
    StrategyRoundRobin    AllocationStrategy = "round_robin"     // 轮询
    StrategyLeastUsed     AllocationStrategy = "least_used"      // 最少使用
    StrategyPlatformBind  AllocationStrategy = "platform_bind"   // 平台绑定
    StrategyDedicated     AllocationStrategy = "dedicated"       // 专属分配
)
```

### 3. 工作流示例

#### 电商工作台多店铺运营

```
用户: 我需要操作淘宝店铺A

系统: 
1. 检查淘宝池可用手机
2. 优先分配已绑定淘宝的手机A
3. 如果没有，分配空闲手机并安装淘宝APP
4. 返回手机A的远程控制链接

用户: 同时操作京东店铺B

系统:
1. 检查京东池可用手机
2. 分配手机B（与A隔离）
3. 防止账号关联风险
```

#### 量化工作台多交易所

```
用户: 开启币安和OKX自动交易

系统:
1. 分配专用手机A给币安账户
2. 分配专用手机B给OKX账户
3. 两台手机网络隔离（不同IP出口）
4. API操作需要手机确认时，推送到对应手机
```

---

## 用户配置界面设计

### 1. 工作台创建时的虚拟手机配置

```tsx
interface VPhoneConfig {
  workbenchType: WorkbenchType;
  enableVPhone: boolean;
  count: number;
  allocationStrategy: AllocationStrategy;
  platformBindings: PlatformBinding[];
}

// 配置示例
const config: VPhoneConfig = {
  workbenchType: 'ecommerce',
  enableVPhone: true,
  count: 3,
  allocationStrategy: 'platform_bind',
  platformBindings: [
    { platform: '淘宝', phoneIndex: 0 },
    { platform: '京东', phoneIndex: 1 },
    { platform: '拼多多', phoneIndex: 2 },
  ]
};
```

### 2. 动态调整

```tsx
// 虚拟手机管理面板
function VPhoneManager() {
  return (
    <VPhonePanel>
      <PhoneList 
        phones={phones}
        onAdd={() => addPhone()}
        onRemove={(id) => removePhone(id)}
        onRebind={(id, platform) => rebindPlatform(id, platform)}
      />
      <UsageStats stats={usageStats} />
      <CostEstimator count={phones.length} />
    </VPhonePanel>
  );
}
```

---

## 安全与隔离方案

### 1. 账号防关联

| 隔离级别 | 措施 | 适用场景 |
|---------|------|---------|
| L1 - 基础 | 不同登录账号 | 一般测试 |
| L2 - 标准 | + 不同设备指纹 | 日常运营 |
| L3 - 高级 | + 不同IP出口 | 电商多店 |
| L4 - 严格 | + 硬件级隔离 | 量化交易 |

### 2. 数据安全

- 短信验证码自动识别，不存储原始短信
- APP数据定期清理（可配置）
- 敏感操作二次确认

### 3. 网络隔离

```
虚拟手机A (电商-淘宝)
  ↓ 专用网络隧道
出口IP: 1.1.1.1 (固定)

虚拟手机B (电商-京东)
  ↓ 专用网络隧道
出口IP: 2.2.2.2 (固定)

虚拟手机C (量化-币安)
  ↓ 加密代理
出口IP: 动态轮换
```

---

## 计费模型

### 1. 基础费用

| 配置 | 月费 | 包含资源 |
|-----|------|---------|
| 基础版 | ¥0 | 1台共享虚拟手机 |
| 标准版 | ¥99 | 2台专用虚拟手机 |
| 专业版 | ¥299 | 5台专用虚拟手机 |
| 企业版 | ¥999 | 15台+ 定制方案 |

### 2. 按量计费

- 基础费用外的额外手机: ¥49/台/月
- 短信接收: ¥0.1/条
- 流量超出: ¥10/GB

### 3. 工作台套餐

| 工作台 | 套餐名称 | 包含手机数 | 月费 |
|--------|---------|-----------|------|
| dev | 开发者套餐 | 1台 | 免费 |
| video | 创作者套餐 | 2台 | ¥99 |
| quant | 交易员套餐 | 3台 | ¥199 |
| ecommerce | 商家套餐 | 5台 | ¥299 |

---

## 实施建议

### Phase 1: 基础支持
- [ ] 开发工作台 1台虚拟手机（2FA支持）
- [ ] 虚拟手机基础API

### Phase 2: 核心场景
- [ ] 量化工作台多手机隔离
- [ ] 电商工作台多店铺支持

### Phase 3: 高级功能
- [ ] 智能分配策略
- [ ] 防关联检测
- [ ] 自动化运营

### Phase 4: 生态整合
- [ ] 视频工作台深度集成
- [ ] 直播推流支持
- [ ] AI自动化操作
