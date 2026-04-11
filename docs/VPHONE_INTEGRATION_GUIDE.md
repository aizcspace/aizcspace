# 虚拟手机与工作台集成指南

## 快速配置指南

### 1. 开发工作台 (dev)

```yaml
# 最低配置
vphone:
  enabled: false        # 可选
  count: 0
  
# 推荐配置
vphone:
  enabled: true
  count: 1
  strategy: "least_used"
  platforms:
    - name: "2FA通用"
      apps: ["google-authenticator", "sms"]
```

### 2. 视频工作台 (video)

```yaml
# 最低配置
vphone:
  enabled: true
  count: 1
  strategy: "platform_bind"
  platforms:
    - index: 0
      platform: "抖音"
      
# 推荐配置
vphone:
  enabled: true
  count: 2
  strategy: "platform_bind"
  platforms:
    - index: 0
      platform: "抖音"
    - index: 1
      platform: "快手"
```

### 3. 量化工作台 (quant)

```yaml
# 最低配置 - 账户隔离
vphone:
  enabled: true
  count: 2
  strategy: "dedicated"
  platforms:
    - index: 0
      platform: "币安"
      network_isolation: true
    - index: 1
      platform: "OKX"
      network_isolation: true
      
# 推荐配置 - 多交易所+备份
vphone:
  enabled: true
  count: 3
  strategy: "dedicated"
  platforms:
    - index: 0
      platform: "币安"
      ip: "固定IP-1"
    - index: 1
      platform: "OKX"
      ip: "固定IP-2"
    - index: 2
      platform: "备用"
      ip: "动态IP"
```

### 4. 电商工作台 (ecommerce)

```yaml
# 最低配置 - 双平台
vphone:
  enabled: true
  count: 2
  strategy: "platform_bind"
  platforms:
    - index: 0
      platform: "淘宝"
    - index: 1
      platform: "京东"
      
# 推荐配置 - 四平台覆盖
vphone:
  enabled: true
  count: 4
  strategy: "platform_bind"
  platforms:
    - index: 0
      platform: "淘宝"
      account: "店铺A"
    - index: 1
      platform: "京东"
      account: "店铺B"
    - index: 2
      platform: "拼多多"
      account: "店铺C"
    - index: 3
      platform: "抖音电商"
      account: "店铺D"
      
# 企业配置 - 8台覆盖主流平台
vphone:
  enabled: true
  count: 8
  strategy: "dedicated"
  platforms:
    # 淘宝系
    - index: 0
      platform: "淘宝"
    - index: 1
      platform: "天猫"
    # 京东系
    - index: 2
      platform: "京东"
    - index: 3
      platform: "京喜"
    # 拼多多
    - index: 4
      platform: "拼多多"
    # 直播电商
    - index: 5
      platform: "抖音电商"
    - index: 6
      platform: "快手电商"
    # 跨境
    - index: 7
      platform: "Shopee"
```

## API 使用示例

### 创建项目时配置虚拟手机

```bash
POST /api/v2/projects

{
  "name": "量化交易项目",
  "description": "多交易所量化策略",
  "workbench_type": "quant",
  "vphone_config": {
    "enabled": true,
    "count": 3,
    "strategy": "dedicated",
    "platform_bindings": [
      {"phone_index": 0, "platform": "币安", "account_id": "binance_main"},
      {"phone_index": 1, "platform": "OKX", "account_id": "okx_main"},
      {"phone_index": 2, "platform": "Bybit", "account_id": "bybit_main"}
    ]
  },
  "gpu_config": {
    "enabled": true,
    "type": "4090"
  }
}
```

### 获取工作台虚拟手机需求

```bash
GET /api/v2/projects/workbenches/quant/vphone-requirement

Response:
{
  "requirement": {
    "workbench_type": "quant",
    "min_count": 2,
    "recommended": 3,
    "max_count": 5,
    "required": true,
    "use_cases": ["交易所APP操作", "资金密码验证", "2FA验证", "多账户隔离"]
  }
}
```

### 动态添加虚拟手机

```bash
POST /api/v2/projects/:id/vphones

{
  "count": 1,
  "platform": "币安",
  "account_id": "binance_backup"
}
```

### 获取虚拟手机状态

```bash
GET /api/v2/projects/:id/vphones

Response:
{
  "vphones": [
    {
      "id": "vp-123",
      "status": "in_use",
      "phone_index": 0,
      "platform": "币安",
      "ip": "1.2.3.4",
      "last_used_at": "2024-01-15T10:30:00Z",
      "remote_url": "https://vphone.aizcspace.com/vp-123"
    }
  ],
  "total": 3,
  "in_use": 1,
  "idle": 2
}
```

## 前端集成示例

### React 组件

```tsx
// 创建项目时的虚拟手机配置
function VPhoneConfigPanel({ workbenchType, value, onChange }) {
  const requirement = GetVPhoneRequirements(workbenchType);
  
  return (
    <div className="vphone-config-panel">
      <h3>虚拟手机配置</h3>
      
      {/* 需求说明 */}
      <Alert type={requirement.required ? "warning" : "info"}>
        {requirement.required 
          ? `${workbenchType} 工作台需要虚拟手机支持` 
          : `${workbenchType} 工作台可选虚拟手机`}
        <div>推荐配置: {requirement.recommended} 台</div>
        <div>使用场景: {requirement.use_cases.join(", ")}</div>
      </Alert>
      
      {/* 启用开关 */}
      <Switch 
        checked={value.enabled}
        onChange={(checked) => onChange({...value, enabled: checked})}
      />
      
      {value.enabled && (
        <>
          {/* 数量选择 */}
          <Slider
            min={requirement.min_count}
            max={requirement.max_count}
            value={value.count}
            onChange={(count) => onChange({...value, count})}
            marks={{
              [requirement.min_count]: '最低',
              [requirement.recommended]: '推荐',
              [requirement.max_count]: '最大'
            }}
          />
          
          {/* 分配策略 */}
          <Select
            value={value.strategy}
            onChange={(strategy) => onChange({...value, strategy})}
          >
            <Option value="round_robin">轮询</Option>
            <Option value="least_used">最少使用</Option>
            <Option value="platform_bind">平台绑定</Option>
            <Option value="dedicated">专属分配</Option>
          </Select>
          
          {/* 平台绑定配置 */}
          <PlatformBindingsConfig
            count={value.count}
            bindings={value.platform_bindings}
            onChange={(bindings) => onChange({...value, platform_bindings: bindings})}
          />
        </>
      )}
      
      {/* 费用估算 */}
      <CostEstimate 
        count={value.enabled ? value.count : 0}
        workbenchType={workbenchType}
      />
    </div>
  );
}

// 工作台中的虚拟手机控制面板
function VPhoneControlPanel({ projectId }) {
  const { vphones, refresh } = useVPhones(projectId);
  const [selectedPhone, setSelectedPhone] = useState(null);
  
  return (
    <div className="vphone-control-panel">
      <h3>虚拟手机管理</h3>
      
      <div className="phone-grid">
        {vphones.map((phone, index) => (
          <PhoneCard
            key={phone.id}
            phone={phone}
            index={index}
            onClick={() => setSelectedPhone(phone)}
            onWake={() => wakePhone(phone.id)}
            onSleep={() => sleepPhone(phone.id)}
          />
        ))}
      </div>
      
      {/* 远程控制弹窗 */}
      <Modal
        visible={!!selectedPhone}
        onClose={() => setSelectedPhone(null)}
        title={`虚拟手机 #${selectedPhone?.phone_index}`}
      >
        <VPhoneRemoteControl 
          phoneId={selectedPhone?.id}
          remoteUrl={selectedPhone?.remote_url}
        />
      </Modal>
    </div>
  );
}

// 虚拟手机卡片
function PhoneCard({ phone, index, onClick, onWake, onSleep }) {
  const statusColors = {
    idle: 'green',
    in_use: 'blue',
    reserved: 'orange',
    offline: 'gray',
    error: 'red'
  };
  
  return (
    <Card 
      className="phone-card"
      onClick={onClick}
      style={{ borderColor: statusColors[phone.status] }}
    >
      <div className="phone-header">
        <Badge status={statusColors[phone.status]} />
        <span>手机 #{index + 1}</span>
        <Tag>{phone.platform || '未绑定'}</Tag>
      </div>
      
      <div className="phone-info">
        <div>IP: {phone.ip || '-'}</div>
        <div>状态: {phone.status}</div>
        <div>最后使用: {formatTime(phone.last_used_at)}</div>
      </div>
      
      <div className="phone-actions">
        {phone.status === 'offline' && (
          <Button onClick={(e) => { e.stopPropagation(); onWake(); }}>
            唤醒
          </Button>
        )}
        {phone.status === 'idle' && (
          <Button onClick={(e) => { e.stopPropagation(); onSleep(); }}>
            休眠
          </Button>
        )}
      </div>
    </Card>
  );
}
```

## 计费规则

### 基础费用

| 工作台类型 | 包含手机数 | 基础月费 | 额外手机费用 |
|-----------|-----------|---------|-------------|
| dev | 1台 | 免费 | ¥49/台 |
| video | 2台 | ¥99 | ¥49/台 |
| quant | 3台 | ¥199 | ¥69/台 (含固定IP) |
| ecommerce | 4台 | ¥299 | ¥49/台 |

### 按量计费

- 短信接收: ¥0.1/条
- 流量超出: ¥10/GB
- 固定IP: ¥30/IP/月
- 国际线路: ¥50/月

## 安全建议

### 量化工作台

```yaml
security:
  # 网络隔离
  network_isolation: true
  
  # 固定IP防止风控
  fixed_ip: true
  
  # 设备指纹固定
  device_fingerprint: "static"
  
  # 操作审计
  audit_log: true
  
  # 敏感操作二次确认
  confirm_withdrawal: true
  confirm_api_key: true
```

### 电商工作台

```yaml
security:
  # 多账号防关联
  anti_association: true
  
  # Cookie隔离
  cookie_isolation: true
  
  # 缓存清理
  auto_clear_cache: true
  
  # 消息加密
  message_encryption: true
```

## 故障排查

### 虚拟手机无法连接

```bash
# 检查状态
curl /api/v2/projects/:id/vphones/:phone_id/status

# 唤醒手机
curl -X POST /api/v2/projects/:id/vphones/:phone_id/wake

# 重启手机
curl -X POST /api/v2/projects/:id/vphones/:phone_id/restart
```

### 平台风控处理

1. **IP被封**: 切换到备用IP
2. **设备被封**: 重置设备指纹
3. **账号受限**: 更换虚拟手机

## 常见问题

**Q: 一个项目可以配置多个工作台的虚拟手机吗？**
A: 不可以，一个项目只能关联一个工作台类型。

**Q: 虚拟手机可以随时增减吗？**
A: 可以增加，但减少可能导致数据丢失。

**Q: 虚拟手机支持哪些APP？**
A: 支持所有Android APP，预装常见APP。

**Q: 虚拟手机的数据如何备份？**
A: 自动每日备份，保留7天。

**Q: 可以同时操作多台虚拟手机吗？**
A: 可以，支持多开操作界面。
